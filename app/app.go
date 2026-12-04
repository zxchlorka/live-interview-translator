// Package app holds the Wails bindings exposed to the frontend.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/keystore"
	"github.com/zxchlorka/live-interview-translator/internal/session"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/gemini"
)

// Deps are the seams tests replace. New fills them with the real thing.
type Deps struct {
	SettingsDir   string
	NewTranslator func(provider, key, model string) (translate.Translator, error)
	NewSystem     func(sourceID string) (audio.Capture, error)
	Emit          func(event string, data any)
}

type App struct {
	ctx context.Context
	d   Deps

	mu   sync.Mutex
	sess *session.Session
	lvl  levels
}

func New() *App {
	dir, err := settings.Dir()
	if err != nil {
		log.Printf("settings dir: %v", err)
	}
	a := &App{}
	a.d = Deps{
		SettingsDir:   dir,
		NewTranslator: newTranslator,
		NewSystem:     audio.NewSystem,
		Emit: func(event string, data any) {
			if a.ctx != nil {
				runtime.EventsEmit(a.ctx, event, data)
			}
		},
	}
	return a
}

func NewWithDeps(d Deps) *App { return &App{d: d} }

func newTranslator(provider, key, model string) (translate.Translator, error) {
	switch provider {
	case "gemini":
		return gemini.New(key, model), nil
	default:
		return nil, fmt.Errorf("unknown provider %q", provider)
	}
}

// Startup is called by Wails when the window is ready.
func (a *App) Startup(ctx context.Context) { a.ctx = ctx }

// Shutdown is called by Wails on quit; it stops a running call.
func (a *App) Shutdown(context.Context) { a.Stop() }

func (a *App) GetSettings() settings.Settings {
	s, err := settings.Load(a.d.SettingsDir)
	if err != nil {
		log.Printf("load settings: %v", err)
	}
	return s
}

func (a *App) SaveSettings(s settings.Settings) error {
	return settings.Save(a.d.SettingsDir, s)
}

// SetAPIKey checks the key with the provider and stores it only if valid.
func (a *App) SetAPIKey(provider, key string) error {
	s := a.GetSettings()
	tr, err := a.d.NewTranslator(provider, key, s.Model)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := tr.Validate(ctx); err != nil {
		return err
	}
	return keystore.Set(provider, key)
}

// APIKeyError is SetAPIKey for the frontend: "" on success, else an error code.
func (a *App) APIKeyError(provider, key string) string {
	return errorCode(a.SetAPIKey(provider, key))
}

func (a *App) HasAPIKey(provider string) bool {
	_, err := keystore.Get(provider)
	return err == nil
}

func (a *App) ListInputs() []audio.Device  { return orEmpty(audio.ListInputs()) }
func (a *App) ListOutputs() []audio.Device { return orEmpty(audio.ListOutputs()) }
func (a *App) ListSources() []audio.Source { return orEmpty(audio.ListSources()) }
func (a *App) SourcesError() string        { _, err := audio.ListSources(); return errorCode(err) }

func orEmpty[T any](v []T, err error) []T {
	if err != nil {
		log.Printf("list: %v", err)
	}
	if v == nil {
		return []T{}
	}
	return v
}

// Start begins a call. Errors come back to the frontend as codes via errorCode.
func (a *App) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sess != nil {
		return errors.New("call already running")
	}
	s := a.GetSettings()
	key, err := keystore.Get(s.Provider)
	if errors.Is(err, keystore.ErrNotFound) {
		return ErrNoKey
	}
	if err != nil {
		return err
	}
	tr, err := a.d.NewTranslator(s.Provider, key, s.Model)
	if err != nil {
		return err
	}
	sys, err := a.d.NewSystem(s.SourceID)
	if err != nil {
		return err
	}
	a.lvl = levels{emit: a.d.Emit}
	sess := session.New(session.Deps{
		Translator: tr,
		System:     a.lvl.tap(sys, &a.lvl.them),
		OnLine:     func(l session.Line) { a.d.Emit(EventLine, l) },
		OnStatus: func(st session.Status, err error) {
			a.d.Emit(EventStatus, StatusPayload{Status: string(st), Error: errorCode(err)})
		},
	}, s)
	if err := sess.Start(context.Background()); err != nil {
		return err
	}
	a.sess = sess
	return nil
}

// StartError is Start for the frontend: "" on success, else an error code.
func (a *App) StartError() string { return errorCode(a.Start()) }

// Stop ends the call. callID is empty until history exists (task 10).
func (a *App) Stop() (callID string, err error) {
	a.mu.Lock()
	sess := a.sess
	a.sess = nil
	a.mu.Unlock()
	if sess == nil {
		return "", nil
	}
	sess.Stop()
	return "", nil
}

// levels taps capture streams and emits throttled RMS levels for the UI.
type levels struct {
	emit     func(string, any)
	mu       sync.Mutex
	them, me float64
	last     time.Time
}

type tapped struct {
	audio.Capture
	l   *levels
	dst *float64
}

func (l *levels) tap(c audio.Capture, dst *float64) audio.Capture {
	return &tapped{Capture: c, l: l, dst: dst}
}

func (t *tapped) Start(ctx context.Context) (<-chan []int16, error) {
	in, err := t.Capture.Start(ctx)
	if err != nil {
		return nil, err
	}
	out := make(chan []int16, cap(in))
	go func() {
		defer close(out)
		for fr := range in {
			t.l.update(t.dst, audio.RMS(fr))
			out <- fr
		}
	}()
	return out, nil
}

func (l *levels) update(dst *float64, v float64) {
	l.mu.Lock()
	*dst = v
	if time.Since(l.last) < 100*time.Millisecond {
		l.mu.Unlock()
		return
	}
	l.last = time.Now()
	p := LevelPayload{Them: l.them, Me: l.me}
	l.mu.Unlock()
	l.emit(EventLevel, p)
}
