package session

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/fake"
)

// manualClock records every wait; the test releases them one by one.
type manualClock struct {
	mu    sync.Mutex
	waits []time.Duration
	chans []chan time.Time
}

func (c *manualClock) Now() time.Time { return time.Unix(0, 0) }

func (c *manualClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	c.waits = append(c.waits, d)
	c.chans = append(c.chans, ch)
	return ch
}

// fire waits until the n-th wait (0-based) is requested, checks its duration
// and releases it.
func (c *manualClock) fire(t *testing.T, n int, want time.Duration) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		if len(c.waits) > n {
			got, ch := c.waits[n], c.chans[n]
			c.mu.Unlock()
			if got != want {
				t.Fatalf("wait #%d = %v, want %v", n, got, want)
			}
			ch <- time.Time{}
			return
		}
		c.mu.Unlock()
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("wait #%d (%v) never requested", n, want)
}

type recorder struct {
	mu       sync.Mutex
	lines    []Line
	statuses []Status
	errs     []error
}

func (r *recorder) onLine(l Line) {
	r.mu.Lock()
	r.lines = append(r.lines, l)
	r.mu.Unlock()
}

func (r *recorder) onStatus(s Status, err error) {
	r.mu.Lock()
	r.statuses = append(r.statuses, s)
	r.errs = append(r.errs, err)
	r.mu.Unlock()
}

func (r *recorder) waitStatus(t *testing.T, want Status) {
	t.Helper()
	waitFor(t, fmt.Sprintf("status %s", want), func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return len(r.statuses) > 0 && r.statuses[len(r.statuses)-1] == want
	})
}

func (r *recorder) waitLine(t *testing.T, pred func(Line) bool) Line {
	t.Helper()
	var found Line
	waitFor(t, "line", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		for _, l := range r.lines {
			if pred(l) {
				found = l
				return true
			}
		}
		return false
	})
	return found
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timeout waiting for %s", what)
}

type rig struct {
	tr  *fake.Fake
	sys *audio.FakeCapture
	rec *recorder
	clk *manualClock
	s   *Session
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := &rig{tr: fake.New(), sys: audio.NewFakeCapture(), rec: &recorder{}, clk: &manualClock{}}
	r.s = New(Deps{Translator: r.tr, System: r.sys, OnLine: r.rec.onLine, OnStatus: r.rec.onStatus}, settings.Default())
	r.s.clock = r.clk
	if err := r.s.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { r.s.Stop() })
	return r
}

func TestThemLineFromEvents(t *testing.T) {
	r := newRig(t)
	r.tr.Emit(translate.Event{Kind: translate.EvSourcePartial, Text: "Tell me"})
	partial := r.rec.waitLine(t, func(l Line) bool { return l.Original == "Tell me" })
	if partial.Final || partial.Speaker != Them {
		t.Fatalf("partial = %+v", partial)
	}
	r.tr.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "Tell me about yourself"})
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "Расскажите о себе"})
	final := r.rec.waitLine(t, func(l Line) bool { return l.Final })
	if final.ID != partial.ID {
		t.Fatalf("final ID %q != partial ID %q", final.ID, partial.ID)
	}
	if final.Original != "Tell me about yourself" || final.Translated != "Расскажите о себе" {
		t.Fatalf("final = %+v", final)
	}
	lines := r.s.Stop()
	if len(lines) != 1 || lines[0].ID != final.ID {
		t.Fatalf("Stop() = %+v", lines)
	}
}

func TestThemSessionNoAudio(t *testing.T) {
	r := newRig(t)
	cfgs := r.tr.Configs()
	if len(cfgs) != 1 {
		t.Fatalf("opens = %d", len(cfgs))
	}
	if cfgs[0].ReturnAudio || cfgs[0].TargetLang != "ru" {
		t.Fatalf("config = %+v, want ReturnAudio=false TargetLang=ru", cfgs[0])
	}
}

func TestSystemFramesReachTranslator(t *testing.T) {
	r := newRig(t)
	r.sys.Push(make([]int16, audio.FrameSamples))
	waitFor(t, "frame sent", func() bool { return len(r.tr.Sent()) == 1 })
}

func TestReconnectBackoff(t *testing.T) {
	r := newRig(t)
	var mu sync.Mutex
	allow := false
	r.tr.OpenErr = func(n int) error {
		mu.Lock()
		defer mu.Unlock()
		if n == 0 || allow {
			return nil
		}
		return errors.New("network down")
	}
	r.rec.waitStatus(t, StatusLive)
	r.tr.Last().Drop()
	r.rec.waitStatus(t, StatusReconnecting)
	r.clk.fire(t, 0, 1*time.Second)
	r.clk.fire(t, 1, 2*time.Second)
	r.clk.fire(t, 2, 4*time.Second)
	r.rec.waitStatus(t, StatusOffline)
	r.clk.fire(t, 3, 10*time.Second)
	r.clk.fire(t, 4, 10*time.Second)
	if a := r.tr.Attempts(); a != 1+5 {
		// attempts: initial + one after each released wait (the fifth still failing)
		waitFor(t, "6 attempts", func() bool { return r.tr.Attempts() == 6 })
	}
	mu.Lock()
	allow = true
	mu.Unlock()
	r.clk.fire(t, 5, 10*time.Second)
	r.rec.waitStatus(t, StatusLive)
}

func TestLinesSurviveReconnect(t *testing.T) {
	r := newRig(t)
	r.tr.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "one"})
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "один"})
	r.rec.waitLine(t, func(l Line) bool { return l.Final && l.Original == "one" })
	// A half-heard phrase when the connection drops is kept, not lost.
	r.tr.Emit(translate.Event{Kind: translate.EvSourcePartial, Text: "two"})
	r.rec.waitLine(t, func(l Line) bool { return l.Original == "two" })
	r.tr.Last().Drop()
	r.clk.fire(t, 0, time.Second)
	waitFor(t, "second session", func() bool { return len(r.tr.Sessions()) == 2 })
	r.tr.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "three"})
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "три"})
	r.rec.waitLine(t, func(l Line) bool { return l.Final && l.Original == "three" })
	lines := r.s.Stop()
	var got []string
	for _, l := range lines {
		got = append(got, l.Original)
	}
	if fmt.Sprint(got) != "[one two three]" {
		t.Fatalf("lines = %v", got)
	}
}

func TestAuthErrorStops(t *testing.T) {
	r := newRig(t)
	r.tr.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "hello"})
	r.tr.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "привет"})
	r.rec.waitLine(t, func(l Line) bool { return l.Final })
	r.tr.Emit(translate.Event{Kind: translate.EvError, Err: fmt.Errorf("x: %w", translate.ErrAuth)})
	r.tr.Last().Drop()
	r.rec.waitStatus(t, StatusError)
	time.Sleep(50 * time.Millisecond)
	if a := r.tr.Attempts(); a != 1 {
		t.Fatalf("attempts = %d, want no reconnect", a)
	}
	r.rec.mu.Lock()
	lastErr := r.rec.errs[len(r.rec.errs)-1]
	r.rec.mu.Unlock()
	if !errors.Is(lastErr, translate.ErrAuth) {
		t.Fatalf("status error = %v", lastErr)
	}
	if lines := r.s.Stop(); len(lines) != 1 {
		t.Fatalf("Stop() = %+v", lines)
	}
}

func TestStartFailsOnAuth(t *testing.T) {
	tr := fake.New()
	tr.OpenErr = func(int) error { return translate.ErrAuth }
	s := New(Deps{Translator: tr, System: audio.NewFakeCapture()}, settings.Default())
	if err := s.Start(context.Background()); !errors.Is(err, translate.ErrAuth) {
		t.Fatalf("Start err = %v", err)
	}
}

func TestNoAudioRetention(t *testing.T) {
	r := newRig(t)
	var mu sync.Mutex
	allow := false
	r.tr.OpenErr = func(n int) error {
		mu.Lock()
		defer mu.Unlock()
		if n == 0 || allow {
			return nil
		}
		return errors.New("down")
	}
	r.tr.Last().Drop()
	r.rec.waitStatus(t, StatusReconnecting)
	for i := 0; i < 10000; i++ {
		r.sys.Push(make([]int16, audio.FrameSamples))
	}
	// Every offline frame has reached the pipeline (and must be dropped there).
	waitFor(t, "offline frames consumed", func() bool { return r.sys.Pending() == 0 })
	mu.Lock()
	allow = true
	mu.Unlock()
	r.clk.fire(t, 0, time.Second)
	waitFor(t, "second session", func() bool { return len(r.tr.Sessions()) == 2 })
	time.Sleep(50 * time.Millisecond)
	// Frames captured while offline are dropped, never replayed: at most 1 s.
	if n := len(r.tr.Sessions()[1].Sent()); n > audio.SampleRate/audio.FrameSamples {
		t.Fatalf("new session got %d backlog frames (> 1 s of audio)", n)
	}
}
