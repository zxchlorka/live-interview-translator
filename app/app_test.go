package app

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/keystore"
	"github.com/zxchlorka/live-interview-translator/internal/review"
	"github.com/zxchlorka/live-interview-translator/internal/store"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/fake"
)

type emitted struct {
	name string
	data any
}

type testRig struct {
	app *App
	tr  *fake.Fake
	mu  sync.Mutex
	ev  []emitted
}

func newTestRig(t *testing.T) *testRig {
	t.Helper()
	keyring.MockInit()
	r := &testRig{tr: fake.New()}
	r.app = NewWithDeps(Deps{
		SettingsDir:   t.TempDir(),
		NewTranslator: func(provider, key, model string) (translate.Translator, error) { return r.tr, nil },
		NewSystem:     func(string) (audio.Capture, error) { return audio.NewFakeCapture(), nil },
		Emit: func(name string, data any) {
			r.mu.Lock()
			r.ev = append(r.ev, emitted{name, data})
			r.mu.Unlock()
		},
	})
	t.Cleanup(func() { r.app.Stop() })
	return r
}

func (r *testRig) waitStatus(t *testing.T, want string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		for _, e := range r.ev {
			if p, ok := e.data.(StatusPayload); ok && e.name == EventStatus && p.Status == want {
				r.mu.Unlock()
				return
			}
		}
		r.mu.Unlock()
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no %q status event; got %+v", want, r.ev)
}

func TestSetAPIKeyInvalidNotSaved(t *testing.T) {
	r := newTestRig(t)
	r.tr.ValidateErr = translate.ErrAuth
	if err := r.app.SetAPIKey("gemini", "bad"); !errors.Is(err, translate.ErrAuth) {
		t.Fatalf("SetAPIKey err = %v, want ErrAuth", err)
	}
	if _, err := keystore.Get("gemini"); !errors.Is(err, keystore.ErrNotFound) {
		t.Fatalf("invalid key was stored (err=%v)", err)
	}
	if r.app.HasAPIKey("gemini") {
		t.Fatal("HasAPIKey = true")
	}
}

func TestSetAPIKeyValidSaved(t *testing.T) {
	r := newTestRig(t)
	if err := r.app.SetAPIKey("gemini", "good"); err != nil {
		t.Fatalf("SetAPIKey: %v", err)
	}
	if !r.app.HasAPIKey("gemini") {
		t.Fatal("HasAPIKey = false")
	}
}

func TestStartWithoutKeyFails(t *testing.T) {
	r := newTestRig(t)
	if err := r.app.Start(); !errors.Is(err, ErrNoKey) {
		t.Fatalf("Start err = %v, want ErrNoKey", err)
	}
}

func TestStartEmitsStatusLive(t *testing.T) {
	r := newTestRig(t)
	if err := keystore.Set("gemini", "k"); err != nil {
		t.Fatal(err)
	}
	if err := r.app.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	r.waitStatus(t, "live")
	r.tr.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "hi"})
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "привет"})
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		n := 0
		for _, e := range r.ev {
			if e.name == EventLine {
				n++
			}
		}
		r.mu.Unlock()
		if n > 0 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("no line event")
}

func TestStatusErrorCode(t *testing.T) {
	if got := errorCode(translate.ErrAuth); got != "auth" {
		t.Fatalf("auth → %q", got)
	}
	if got := errorCode(translate.ErrQuota); got != "quota" {
		t.Fatalf("quota → %q", got)
	}
	if got := errorCode(audio.ErrPermission); got != "permission" {
		t.Fatalf("permission → %q", got)
	}
	if got := errorCode(nil); got != "" {
		t.Fatalf("nil → %q", got)
	}
}

func TestStartRoutesTranslationToVirtualMic(t *testing.T) {
	keyring.MockInit()
	tr := fake.New()
	player := audio.NewFakePlayer(playerRate)
	var playerID string
	a := NewWithDeps(Deps{
		SettingsDir:   t.TempDir(),
		NewTranslator: func(string, string, string) (translate.Translator, error) { return tr, nil },
		NewSystem:     func(string) (audio.Capture, error) { return audio.NewFakeCapture(), nil },
		NewMic:        func(string) (audio.Capture, error) { return audio.NewFakeCapture(), nil },
		NewPlayer: func(id string, rate int) (audio.Player, error) {
			playerID = id
			return player, nil
		},
		ListOutputs: func() ([]audio.Device, error) {
			return []audio.Device{{ID: "spk", Name: "MacBook Speakers"}, {ID: "bh", Name: cableName}}, nil
		},
		Emit: func(string, any) {},
	})
	t.Cleanup(func() { a.Stop() })
	if err := keystore.Set("gemini", "k"); err != nil {
		t.Fatal(err)
	}
	if err := a.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if playerID != "bh" {
		t.Fatalf("player opened on %q, want the virtual cable", playerID)
	}
	var me *fake.Session
	for _, s := range tr.Sessions() {
		if s.Config().ReturnAudio {
			me = s
		}
	}
	if me == nil {
		t.Fatal("no me session")
	}
	me.Emit(translate.Event{Kind: translate.EvAudio, Audio: []int16{1, 2, 3}})
	deadline := time.Now().Add(3 * time.Second)
	for len(player.Writes()) == 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if len(player.Writes()) != 1 {
		t.Fatal("translated audio did not reach the virtual mic")
	}
}

func TestSetModePersists(t *testing.T) {
	r := newTestRig(t)
	if err := r.app.SetMode("prompter"); err != nil {
		t.Fatal(err)
	}
	if got := r.app.GetSettings().SpeechMode; got != "prompter" {
		t.Fatalf("mode = %q", got)
	}
}

type fakeDefaultMic struct {
	mu sync.Mutex
	id string
}

func (f *fakeDefaultMic) Get() (string, error) { f.mu.Lock(); defer f.mu.Unlock(); return f.id, nil }
func (f *fakeDefaultMic) Set(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.id = id
	return nil
}

func fallbackApp(t *testing.T, tr *fake.Fake, dm *fakeDefaultMic, micID *string) *App {
	t.Helper()
	keyring.MockInit()
	if err := keystore.Set("gemini", "k"); err != nil {
		t.Fatal(err)
	}
	a := NewWithDeps(Deps{
		SettingsDir:   t.TempDir(),
		NewTranslator: func(string, string, string) (translate.Translator, error) { return tr, nil },
		NewSystem:     func(string) (audio.Capture, error) { return audio.NewFakeCapture(), nil },
		NewMic: func(id string) (audio.Capture, error) {
			*micID = id
			return audio.NewFakeCapture(), nil
		},
		NewPlayer:   func(string, int) (audio.Player, error) { return audio.NewFakePlayer(playerRate), nil },
		ListOutputs: func() ([]audio.Device, error) { return []audio.Device{{ID: "bh", Name: cableName}}, nil },
		DefaultMic:  dm,
		Emit:        func(string, any) {},
	})
	s := a.GetSettings()
	s.DefaultMicFallback = true
	if err := a.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.Stop() })
	return a
}

func TestFallbackRestoresOnStartError(t *testing.T) {
	tr := fake.New()
	tr.OpenErr = func(int) error { return translate.ErrAuth }
	dm := &fakeDefaultMic{id: "builtin"}
	var micID string
	a := fallbackApp(t, tr, dm, &micID)
	if err := a.Start(); err == nil {
		t.Fatal("Start succeeded")
	}
	if id, _ := dm.Get(); id != "builtin" {
		t.Fatalf("default mic after failed start = %q, want builtin", id)
	}
}

func TestFallbackSwapsAndRestores(t *testing.T) {
	dm := &fakeDefaultMic{id: "builtin"}
	var micID string
	a := fallbackApp(t, fake.New(), dm, &micID)
	if err := a.Start(); err != nil {
		t.Fatal(err)
	}
	if id, _ := dm.Get(); id != "bh" {
		t.Fatalf("default mic during call = %q, want the cable", id)
	}
	if micID != "builtin" {
		t.Fatalf("mic captured from %q: must be the real mic, never the cable", micID)
	}
	a.Stop()
	if id, _ := dm.Get(); id != "builtin" {
		t.Fatalf("default mic after stop = %q", id)
	}
}

func TestCallPersistedAsItGoes(t *testing.T) {
	r := newTestRig(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "interp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	r.app.d.Store = st
	keystore.Set("gemini", "k")
	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	r.tr.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "hi"})
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "привет"})
	// Written before Stop: a crash now would keep the line.
	deadline := time.Now().Add(3 * time.Second)
	var calls []store.Call
	for time.Now().Before(deadline) {
		calls, _ = st.ListCalls()
		if len(calls) == 1 {
			if c, _ := st.GetCall(calls[0].ID); len(c.Lines) == 1 {
				break
			}
		}
		time.Sleep(time.Millisecond)
	}
	if len(calls) != 1 {
		t.Fatalf("calls = %d", len(calls))
	}
	if c, _ := st.GetCall(calls[0].ID); len(c.Lines) != 1 || c.EndedAt != nil {
		t.Fatalf("mid-call: lines=%d ended=%v", len(c.Lines), c.EndedAt)
	}
	id, err := r.app.Stop()
	if err != nil || id != calls[0].ID {
		t.Fatalf("Stop = %q, %v", id, err)
	}
	if c, _ := st.GetCall(id); c.EndedAt == nil {
		t.Fatal("call not finished after Stop")
	}
}

type cannedModel struct{ out string }

func (m cannedModel) Complete(context.Context, string) (string, error) { return m.out, nil }

func TestReviewAfterStop(t *testing.T) {
	r := newTestRig(t)
	st, err := store.Open(filepath.Join(t.TempDir(), "interp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	r.app.d.Store = st
	r.app.d.NewTextModel = func(provider, key, model string) review.TextModel {
		return cannedModel{`{"summary":"готово","agreements":[],"questions":[],"weak":[]}`}
	}
	keystore.Set("gemini", "k")
	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "привет"})
	time.Sleep(50 * time.Millisecond)
	id, err := r.app.Stop()
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		for _, e := range r.ev {
			if p, ok := e.data.(ReviewPayload); ok && e.name == EventReview && p.CallID == id && p.Error == "" {
				r.mu.Unlock()
				if c, _ := st.GetCall(id); c.Review == nil || c.Review.Summary != "готово" {
					t.Fatalf("review not saved: %+v", c.Review)
				}
				return
			}
		}
		r.mu.Unlock()
		time.Sleep(time.Millisecond)
	}
	t.Fatal("no review event")
}

func openStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "interp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func setKey(t *testing.T) {
	t.Helper()
	if err := keystore.Set("gemini", "k"); err != nil {
		t.Fatal(err)
	}
}
