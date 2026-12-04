package app

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zalando/go-keyring"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/keystore"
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
