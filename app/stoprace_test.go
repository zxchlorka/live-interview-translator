package app

import (
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/session"
	"github.com/zxchlorka/live-interview-translator/internal/store"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/fake"
)

// The user clicks Start again while the previous call's Stop is still
// tearing down (ScreenCaptureKit can take seconds): the new call must keep
// its player, its history ID, and must not receive the old call's lines.
func TestStartDuringSlowStop(t *testing.T) {
	r := newTestRig(t)
	st := openStore(t)
	r.app.d.Store = st
	release := make(chan struct{})
	systems := 0
	r.app.d.NewSystem = func(string) (audio.Capture, error) {
		c := audio.NewFakeCapture()
		if systems++; systems == 1 {
			c.StopHook = func() { <-release }
		}
		return c, nil
	}
	var players []*audio.FakePlayer
	r.app.d.NewMic = func(string) (audio.Capture, error) { return audio.NewFakeCapture(), nil }
	r.app.d.NewPlayer = func(string, int) (audio.Player, error) {
		p := audio.NewFakePlayer(playerRate)
		players = append(players, p)
		return p, nil
	}
	r.app.d.ListOutputs = func() ([]audio.Device, error) { return []audio.Device{{ID: "bh", Name: cableName}}, nil }
	setKey(t)

	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	themA := themSession(t, r.tr, 0)
	themA.Emit(translate.Event{Kind: translate.EvTargetPartial, Text: "old call, unfinished"})
	r.waitLine(t, "old call, unfinished") // Stop must find the phrase in progress

	stopped := make(chan string)
	go func() { id, _ := r.app.Stop(); stopped <- id }()
	time.Sleep(50 * time.Millisecond) // first Stop is now blocked in capture teardown

	if err := r.app.Start(); err != nil {
		t.Fatalf("Start during Stop: %v", err)
	}
	themB := themSession(t, r.tr, 1)
	close(release)
	idA := <-stopped

	themB.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "new call"})
	time.Sleep(50 * time.Millisecond)
	if players[len(players)-1].Closed() {
		t.Fatal("old Stop closed the new call's player")
	}
	calls, _ := st.ListCalls()
	var b store.Call
	for _, c := range calls {
		if c.ID != idA {
			b, _ = st.GetCall(c.ID)
		}
	}
	if len(b.Lines) != 1 || b.Lines[0].Translated != "new call" {
		t.Fatalf("new call lines = %+v", b.Lines)
	}
	a, _ := st.GetCall(idA)
	if len(a.Lines) != 1 || a.Lines[0].Translated != "old call, unfinished" {
		t.Fatalf("old call lines = %+v", a.Lines)
	}
}

// waitLine waits until the UI got a line with this translation.
func (r *testRig) waitLine(t *testing.T, translated string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		r.mu.Lock()
		for _, e := range r.ev {
			if l, ok := e.data.(session.Line); ok && l.Translated == translated {
				r.mu.Unlock()
				return
			}
		}
		r.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no line %q", translated)
}

// themSession waits for the n-th "them" (text-only) session.
func themSession(t *testing.T, tr *fake.Fake, n int) *fake.Session {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		var them []*fake.Session
		for _, s := range tr.Sessions() {
			if !s.Config().ReturnAudio {
				them = append(them, s)
			}
		}
		if len(them) > n {
			return them[n]
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("no them session #%d", n)
	return nil
}
