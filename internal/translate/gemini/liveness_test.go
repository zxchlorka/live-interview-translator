package gemini

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// stuckServer completes setup (or not) and then stops reading: like a peer
// behind a dropped Wi-Fi link, it never answers pings and never closes.
func stuckServer(t *testing.T, completeSetup bool) *Live {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		var m map[string]any
		readJSON(r.Context(), c, &m)
		if completeSetup {
			writeJSON(r.Context(), c, map[string]any{"setupComplete": map[string]any{}})
		}
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	return newLive("k", "m", "ws"+strings.TrimPrefix(srv.URL, "http"), srv.URL)
}

func shortTimers(t *testing.T) {
	oldEvery, oldTimeout, oldHandshake := pingEvery, pingTimeout, handshakeTimeout
	pingEvery, pingTimeout, handshakeTimeout = 50*time.Millisecond, 100*time.Millisecond, 200*time.Millisecond
	t.Cleanup(func() { pingEvery, pingTimeout, handshakeTimeout = oldEvery, oldTimeout, oldHandshake })
}

func TestDeadConnectionClosesSession(t *testing.T) {
	shortTimers(t)
	s, err := stuckServer(t, true).Open(context.Background(), translate.Config{TargetLang: "ru", ReturnAudio: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	timeout := time.After(2 * time.Second)
	for {
		select {
		case ev, ok := <-s.Events():
			if !ok || ev.Kind == translate.EvClosed {
				return
			}
		case <-timeout:
			t.Fatal("silent peer not detected: no EvClosed")
		}
	}
}

func TestHealthyConnectionStaysOpen(t *testing.T) {
	shortTimers(t)
	_, l := newFakeServer(t, nil) // reads continuously, so pings get answered
	s := open(t, l, translate.Config{TargetLang: "ru", ReturnAudio: true})
	select {
	case ev := <-s.Events():
		t.Fatalf("healthy session got %+v", ev)
	case <-time.After(400 * time.Millisecond):
	}
}

func TestOpenHandshakeTimeout(t *testing.T) {
	shortTimers(t)
	start := time.Now()
	if _, err := stuckServer(t, false).Open(context.Background(), translate.Config{ReturnAudio: true}); err == nil {
		t.Fatal("Open succeeded without setupComplete")
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("Open hung for %v", d)
	}
}
