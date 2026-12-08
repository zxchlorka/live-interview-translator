// Package app holds the Wails bindings exposed to the frontend.
package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/export"
	"github.com/zxchlorka/live-interview-translator/internal/hotkey"
	"github.com/zxchlorka/live-interview-translator/internal/keystore"
	"github.com/zxchlorka/live-interview-translator/internal/review"
	"github.com/zxchlorka/live-interview-translator/internal/session"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
	"github.com/zxchlorka/live-interview-translator/internal/store"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/gemini"
	"github.com/zxchlorka/live-interview-translator/internal/vdevice"
)

// Deps are the seams tests replace. New fills them with the real thing.
type Deps struct {
	SettingsDir   string
	NewTranslator func(provider, key, model string) (translate.Translator, error)
	NewSystem     func(sourceID string) (audio.Capture, error)
	NewMic        func(deviceID string) (audio.Capture, error)          // nil: no "me" pipeline
	NewPlayer     func(deviceID string, rate int) (audio.Player, error) // virtual mic output
	ListInputs    func() ([]audio.Device, error)
	ListOutputs   func() ([]audio.Device, error)
	RegisterKey   func(spec string, onDown, onUp func()) (func(), error)
	AskKeyAccess  func() // macOS: the Accessibility prompt; adds the app to the list
	// DetectVirtualMic / InstallVirtualMic: the cable that carries speech into the call.
	Store             *store.Store // nil: no history
	NewTextModel      func(provider, key, model string) review.TextModel
	DefaultMic        audio.DefaultMic // nil: no default-mic fallback
	DetectVirtualMic  func() (vdevice.Status, error)
	InstallVirtualMic func(ctx context.Context) error
	Emit              func(event string, data any)
}

type App struct {
	ctx context.Context
	d   Deps

	mu       sync.Mutex
	sess     *session.Session
	player   audio.Player
	unhotkey func()
	hkGen    int  // bumped on every hotkey change: stale retries stop
	hkAsked  bool // the Accessibility prompt was shown in this run

	check       *session.Session // voice check: your speech into your own headphones
	checkPlayer audio.Player
	fallback    *audio.Fallback
	callID      string
	lvl         *levels
}

func New() *App {
	dir, err := settings.Dir()
	if err != nil {
		log.Printf("settings dir: %v", err)
	}
	a := &App{}
	var st *store.Store
	if path, err := store.DefaultPath(); err == nil {
		if st, err = store.Open(path); err != nil {
			log.Printf("history disabled: %v", err)
		}
	}
	a.d = realDeps(st, dir, func(event string, data any) {
		if a.ctx != nil {
			runtime.EventsEmit(a.ctx, event, data)
		}
	})
	return a
}

func realDeps(st *store.Store, dir string, emit func(string, any)) Deps {
	return Deps{
		Store:             st,
		SettingsDir:       dir,
		NewTranslator:     newTranslator,
		NewTextModel:      func(_, key, model string) review.TextModel { return gemini.NewText(key, model) },
		NewSystem:         audio.NewSystem,
		NewMic:            audio.NewMic,
		NewPlayer:         audio.NewPlayer,
		ListInputs:        audio.ListInputs,
		ListOutputs:       audio.ListOutputs,
		RegisterKey:       hotkey.Register,
		AskKeyAccess:      hotkey.AskAccess,
		DefaultMic:        audio.SystemDefaultMic{},
		DetectVirtualMic:  vdevice.Detect,
		InstallVirtualMic: vdevice.Install,
		Emit:              emit,
	}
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

// Startup is called by Wails when the window is ready. It undoes a default-mic
// switch left behind by a crash.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if a.d.DefaultMic != nil {
		if err := audio.RestoreAfterCrash(a.d.DefaultMic, a.markerPath()); err != nil {
			log.Printf("restore default mic after crash: %v", err)
		}
	}
}

// Shutdown is called by Wails on quit; it stops a running call.
func (a *App) Shutdown(context.Context) { a.StopCheck(); a.Stop() }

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

// ListInputs hides the cable: it is never the user's own microphone.
func (a *App) ListInputs() []audio.Device {
	ins := []audio.Device{}
	for _, d := range orEmpty(a.d.ListInputs()) {
		if !vdevice.IsCableMic(d.Name) {
			ins = append(ins, d)
		}
	}
	return ins
}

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

// playerRate is the rate the virtual mic player runs at: Gemini's output
// rate, so no resampling in Go; miniaudio converts to the device rate.
const playerRate = 24000

// Start begins a call. Errors come back to the frontend as codes via errorCode.
func (a *App) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sess != nil {
		return errors.New("call already running")
	}
	a.stopCheck()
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
	// Per call: the previous call's goroutines may still be finishing.
	a.lvl = &levels{emit: a.d.Emit}
	a.lvl.quiet.start(time.Now())
	callID := ""
	if a.d.Store != nil {
		if callID, err = a.d.Store.CreateCall(time.Now()); err != nil {
			log.Printf("history: %v", err)
		}
	}
	deps := session.Deps{
		Translator: tr,
		System:     a.lvl.tap(sys, &a.lvl.them),
		OnLine:     func(l session.Line) { a.onLine(callID, l) },
		OnStatus:   a.statusEmitter("them"),
		OnMeStatus: a.statusEmitter("me"),
	}
	if a.d.NewMic != nil {
		micID := s.MicID
		if id, ok := a.virtualMicID(s); ok {
			if p, err := a.d.NewPlayer(id, playerRate); err == nil {
				deps.VirtualMic, deps.VirtualMicRate, a.player = p, playerRate, p
			} else {
				log.Printf("virtual mic: %v", err)
			}
			if s.DefaultMicFallback && a.d.DefaultMic != nil {
				micID = a.startFallback(id, micID)
			}
		}
		if micID != fallbackNoMic && a.isCableMic(micID) {
			log.Printf("mic is the virtual cable: translation of your speech is off")
			a.d.Emit(EventWarning, WarningPayload{Code: string(WarnMicIsCable)})
			micID = fallbackNoMic
		}
		if micID != fallbackNoMic {
			if mic, err := a.d.NewMic(micID); err == nil {
				deps.Mic = a.lvl.tap(mic, &a.lvl.me)
			}
		}
	}
	sess := session.New(deps, s)
	if err := sess.Start(context.Background()); err != nil {
		a.closePlayer()
		a.restoreFallback()
		if callID != "" {
			a.d.Store.DeleteCall(callID) // nothing was said
		}
		return err
	}
	a.sess, a.callID = sess, callID
	a.syncHotkey(s)
	return nil
}

// checkLimit: the voice check uses the API key, so it never runs for long.
var checkLimit = 60 * time.Second

// errCheckMicIsCable: the chosen mic is the virtual cable, nothing to check.
var errCheckMicIsCable = errors.New(string(WarnMicIsCable))

// StartCheck translates your speech with the settings on screen (not yet
// saved) and plays it to the default output: hear how your translation sounds.
func (a *App) StartCheck(s settings.Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sess != nil {
		return errors.New("call already running")
	}
	a.stopCheck()
	key, err := keystore.Get(s.Provider)
	if errors.Is(err, keystore.ErrNotFound) {
		return ErrNoKey
	}
	if err != nil {
		return err
	}
	if a.isCableMic(s.MicID) {
		return errCheckMicIsCable
	}
	tr, err := a.d.NewTranslator(s.Provider, key, s.Model)
	if err != nil {
		return err
	}
	mic, err := a.d.NewMic(s.MicID)
	if err != nil {
		return err
	}
	p, err := a.d.NewPlayer("", playerRate) // the default output: your headphones
	if err != nil {
		return err
	}
	a.lvl = &levels{emit: a.d.Emit}
	s.SpeechMode = settings.SpeechAlways
	sess := session.New(session.Deps{
		Translator: tr, Mic: a.lvl.tap(mic, &a.lvl.me),
		VirtualMic: p, VirtualMicRate: playerRate,
		OnLine:     func(l session.Line) { a.d.Emit(EventLine, l) },
		OnMeStatus: a.statusEmitter("me"),
	}, s)
	if err := sess.Start(context.Background()); err != nil {
		p.Close()
		return err
	}
	a.check, a.checkPlayer = sess, p
	time.AfterFunc(checkLimit, func() {
		a.mu.Lock()
		mine := a.check == sess
		if mine {
			a.stopCheck()
		}
		a.mu.Unlock()
		if mine {
			a.d.Emit(EventCheck, "timeout")
		}
	})
	return nil
}

// CheckError is StartCheck for the frontend: "" on success, else an error code.
func (a *App) CheckError(s settings.Settings) string { return errorCode(a.StartCheck(s)) }

func (a *App) StopCheck() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.stopCheck()
}

// stopCheck: called with a.mu held.
func (a *App) stopCheck() {
	if a.check == nil {
		return
	}
	a.check.Stop()
	a.checkPlayer.Close()
	a.check, a.checkPlayer = nil, nil
}

// isCableMic: id "" means the OS default input, resolved here.
func (a *App) isCableMic(id string) bool {
	if id == "" && a.d.DefaultMic != nil {
		id, _ = a.d.DefaultMic.Get()
	}
	if id == "" || a.d.ListInputs == nil {
		return false
	}
	for _, d := range orEmpty(a.d.ListInputs()) {
		if d.ID == id {
			return vdevice.IsCableMic(d.Name)
		}
	}
	return false
}

// fallbackNoMic: the real mic is unknown (the cable already was the default),
// so the "me" pipeline is skipped rather than capturing the cable itself.
const fallbackNoMic = "\x00none"

func (a *App) markerPath() string { return filepath.Join(a.d.SettingsDir, "default-mic") }

// startFallback makes the cable the system default input and returns the mic
// to capture: the chosen one, or the previous default when "system default"
// was chosen (capturing the new default would capture the cable). a.mu held.
func (a *App) startFallback(cableID, micID string) string {
	fb, err := audio.StartFallback(a.d.DefaultMic, a.markerPath(), cableID)
	if err != nil {
		log.Printf("default mic fallback: %v", err)
		return micID
	}
	a.fallback = fb
	if micID != "" {
		return micID
	}
	if fb.Previous() == "" {
		return fallbackNoMic
	}
	return fb.Previous()
}

func (a *App) restoreFallback() {
	if a.fallback == nil {
		return
	}
	if err := a.fallback.Restore(); err != nil {
		log.Printf("restore default mic: %v", err)
	}
	a.fallback = nil
}

// onLine shows every line and writes final ones to its call's history at once.
func (a *App) onLine(id string, l session.Line) {
	a.d.Emit(EventLine, l)
	if l.Final && id != "" {
		if err := a.d.Store.AppendLine(id, l); err != nil {
			log.Printf("history: append: %v", err)
		}
	}
}

func (a *App) statusEmitter(speaker string) func(session.Status, error) {
	return func(st session.Status, err error) {
		a.d.Emit(EventStatus, StatusPayload{Speaker: speaker, Status: string(st), Error: errorCode(err)})
	}
}

// virtualMicID picks the output that feeds the call: the configured one, or
// the first BlackHole / VB-Cable device found.
func (a *App) virtualMicID(s settings.Settings) (string, bool) {
	if s.VirtualMicID != "" {
		return s.VirtualMicID, true
	}
	if a.d.ListOutputs == nil {
		return "", false
	}
	outs, err := a.d.ListOutputs()
	if err != nil {
		return "", false
	}
	d, ok := vdevice.Find(outs)
	return d.ID, ok
}

func (a *App) closePlayer() {
	if a.player != nil {
		a.player.Close()
		a.player = nil
	}
}

// hotkeyRetry: how often a failed hotkey is registered again, so it starts
// working once the user grants Accessibility, without a restart.
var hotkeyRetry = 2 * time.Second

// syncHotkey registers push-to-talk in hotkey mode and drops it otherwise.
// Called with a.mu held.
func (a *App) syncHotkey(s settings.Settings) {
	a.hkGen++
	if a.unhotkey != nil {
		a.unhotkey()
		a.unhotkey = nil
	}
	if a.sess == nil || s.SpeechMode != settings.SpeechHotkey || a.d.RegisterKey == nil {
		return
	}
	err := a.tryHotkey(s.Hotkey)
	if err == nil {
		return
	}
	log.Printf("hotkey: %v", err)
	a.d.Emit(EventWarning, WarningPayload{Code: "hotkey"})
	if !a.hkAsked && a.d.AskKeyAccess != nil {
		a.hkAsked = true
		a.d.AskKeyAccess()
	}
	gen, spec := a.hkGen, s.Hotkey
	go func() {
		t := time.NewTicker(hotkeyRetry)
		defer t.Stop()
		for range t.C {
			a.mu.Lock()
			if a.hkGen != gen {
				a.mu.Unlock()
				return
			}
			err := a.tryHotkey(spec)
			a.mu.Unlock()
			if err == nil {
				a.d.Emit(EventWarning, WarningPayload{Code: "hotkey_ok"})
				return
			}
		}
	}()
}

// tryHotkey registers the key for the current call. Called with a.mu held.
func (a *App) tryHotkey(spec string) error {
	sess := a.sess
	ptt := func(down bool) func() {
		return func() { sess.SetPTT(down); a.d.Emit(EventPTT, down) }
	}
	un, err := a.d.RegisterKey(spec, ptt(true), ptt(false))
	if err != nil {
		return err
	}
	a.unhotkey = un
	return nil
}

// OpenKeyAccess opens System Settings → Privacy & Security → Accessibility.
func (a *App) OpenKeyAccess() {
	if goruntime.GOOS == "darwin" {
		_ = exec.Command("open", "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility").Start()
	}
}

// StartError is Start for the frontend: "" on success, else an error code.
func (a *App) StartError() string { return errorCode(a.Start()) }

// SetMode saves the speech mode and applies it to a running call.
func (a *App) SetMode(m settings.SpeechMode) error {
	s := a.GetSettings()
	s.SpeechMode = m
	if err := a.SaveSettings(s); err != nil {
		return err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.sess != nil {
		a.sess.SetMode(m)
		a.syncHotkey(s)
	}
	return nil
}

// SetVoice saves the voice and reopens only the "me" pipeline of a running call.
func (a *App) SetVoice(mode settings.VoiceMode, preset string) error {
	s := a.GetSettings()
	s.VoiceMode, s.VoicePreset = mode, preset
	if err := a.SaveSettings(s); err != nil {
		return err
	}
	a.mu.Lock()
	sess := a.sess
	a.mu.Unlock()
	if sess == nil {
		return nil
	}
	return sess.SetVoice(translate.Voice{Mode: string(mode), Preset: preset})
}

// SetPTT lets the UI drive push-to-talk (button held with the mouse).
func (a *App) SetPTT(down bool) {
	a.mu.Lock()
	sess := a.sess
	a.mu.Unlock()
	if sess != nil {
		sess.SetPTT(down)
	}
}

// Stop ends the call and returns its history ID ("" without history).
func (a *App) Stop() (callID string, err error) {
	// Take everything this call owns at once: a new Start may run while the
	// teardown below is still in progress, and must keep its own state.
	a.mu.Lock()
	sess, player, fallback := a.sess, a.player, a.fallback
	callID = a.callID
	a.sess, a.player, a.fallback, a.callID = nil, nil, nil, ""
	a.hkGen++
	if a.unhotkey != nil {
		a.unhotkey()
		a.unhotkey = nil
	}
	a.mu.Unlock()
	if sess == nil {
		return "", nil
	}
	sess.Stop() // flushes the phrase in progress through onLine
	if player != nil {
		player.Close()
	}
	if fallback != nil {
		if err := fallback.Restore(); err != nil {
			log.Printf("restore default mic: %v", err)
		}
	}
	if callID != "" {
		if err := a.d.Store.FinishCall(callID, time.Now()); err != nil {
			return callID, err
		}
		if err := a.RunReview(callID); err != nil {
			a.d.Emit(EventReview, ReviewPayload{CallID: callID, Error: errorCode(err)})
		}
	}
	return callID, nil
}

// RunReview builds the post-call review in the background; EventReview
// reports the result. Also used for calls that ended without one (crash).
func (a *App) RunReview(callID string) error {
	if a.d.Store == nil || a.d.NewTextModel == nil {
		return errors.New("history is disabled")
	}
	s := a.GetSettings()
	key, err := keystore.Get(s.Provider)
	if errors.Is(err, keystore.ErrNotFound) {
		return ErrNoKey
	}
	if err != nil {
		return err
	}
	go func() {
		err := a.review(a.d.NewTextModel(s.Provider, key, s.TextModel), callID, s.MyLang)
		if err != nil {
			log.Printf("review %s: %v", callID, err)
		}
		a.d.Emit(EventReview, ReviewPayload{CallID: callID, Error: errorCode(err)})
	}()
	return nil
}

func (a *App) review(m review.TextModel, callID, lang string) error {
	c, err := a.d.Store.GetCall(callID)
	if err != nil {
		return err
	}
	if len(c.Lines) == 0 {
		return errors.New("nothing was said")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	r, err := review.Generate(ctx, m, c.Lines, lang)
	if err != nil {
		return err
	}
	return a.d.Store.SaveReview(callID, r)
}

// levels taps capture streams and emits throttled RMS levels for the UI.
type levels struct {
	emit     func(string, any)
	mu       sync.Mutex
	them, me float64
	last     time.Time
	quiet    silence // on the "them" stream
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
	if dst == &l.them && l.quiet.feed(v, time.Now()) {
		l.mu.Unlock()
		l.emit(EventWarning, WarningPayload{Code: string(WarnSourceSilent)})
		l.mu.Lock()
	}
	if time.Since(l.last) < 100*time.Millisecond {
		l.mu.Unlock()
		return
	}
	l.last = time.Now()
	p := LevelPayload{Them: l.them, Me: l.me}
	l.mu.Unlock()
	l.emit(EventLevel, p)
}

var errNoHistory = errors.New("history is disabled")

func (a *App) ListCalls() ([]store.Call, error) {
	if a.d.Store == nil {
		return []store.Call{}, nil
	}
	return a.d.Store.ListCalls()
}

func (a *App) GetCall(id string) (store.Call, error) {
	if a.d.Store == nil {
		return store.Call{}, errNoHistory
	}
	return a.d.Store.GetCall(id)
}

func (a *App) RenameCall(id, title string) error {
	if a.d.Store == nil {
		return errNoHistory
	}
	return a.d.Store.RenameCall(id, strings.TrimSpace(title))
}

func (a *App) DeleteCall(id string) error {
	if a.d.Store == nil {
		return errNoHistory
	}
	return a.d.Store.DeleteCall(id)
}

// ExportMarkdown asks where to save and writes the call there ("" if cancelled).
func (a *App) ExportMarkdown(id string) (string, error) {
	c, err := a.GetCall(id)
	if err != nil {
		return "", err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: strings.NewReplacer("/", "-", ":", "-").Replace(c.Title) + ".md",
		Filters:         []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, os.WriteFile(path, []byte(export.ToMarkdown(c)), 0o644)
}

func (a *App) CopyForAI(id string) error {
	c, err := a.GetCall(id)
	if err != nil {
		return err
	}
	return runtime.ClipboardSetText(a.ctx, export.ForAI(c))
}
