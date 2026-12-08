package session

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
	"github.com/zxchlorka/live-interview-translator/internal/translate/fake"
)

type meRig struct {
	tr     *fake.Fake
	sys    *audio.FakeCapture
	mic    *audio.FakeCapture
	player *audio.FakePlayer
	rec    *recorder
	meRec  *recorder
	s      *Session
}

func newMeRig(t *testing.T, mutate func(*settings.Settings)) *meRig {
	t.Helper()
	r := &meRig{tr: fake.New(), sys: audio.NewFakeCapture(), mic: audio.NewFakeCapture(),
		player: audio.NewFakePlayer(48000), rec: &recorder{}, meRec: &recorder{}}
	set := settings.Default()
	if mutate != nil {
		mutate(&set)
	}
	r.s = New(Deps{
		Translator: r.tr, System: r.sys, Mic: r.mic, VirtualMic: r.player, VirtualMicRate: 48000,
		OnLine: r.rec.onLine, OnStatus: r.rec.onStatus, OnMeStatus: r.meRec.onStatus,
	}, set)
	r.s.clock = &manualClock{}
	if err := r.s.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { r.s.Stop() })
	return r
}

// session returns the most recent fake session for the "me" (audio) or "them" pipeline.
func (r *meRig) session(t *testing.T, me bool) *fake.Session {
	t.Helper()
	var found *fake.Session
	waitFor(t, fmt.Sprintf("session me=%v", me), func() bool {
		found = nil
		for _, s := range r.tr.Sessions() {
			if s.Config().ReturnAudio == me {
				found = s
			}
		}
		return found != nil
	})
	return found
}

func TestMeSessionConfig(t *testing.T) {
	r := newMeRig(t, func(s *settings.Settings) { s.VoiceMode = settings.VoicePreset; s.VoicePreset = "Puck" })
	c := r.session(t, true).Config()
	if c.TargetLang != "en" || !c.ReturnAudio || c.Voice != (translate.Voice{Mode: "preset", Preset: "Puck"}) {
		t.Fatalf("me config = %+v", c)
	}
}

func TestMeAudioGoesOnlyToVirtualMic(t *testing.T) {
	r := newMeRig(t, nil)
	me := r.session(t, true)
	live := make([]int16, audio.FrameSamples)
	for i := range live {
		live[i] = 777 // the user's own voice
	}
	for i := 0; i < 20; i++ {
		r.mic.Push(live)
	}
	waitFor(t, "mic frames sent", func() bool { return len(me.Sent()) == 20 })
	me.Emit(translate.Event{Kind: translate.EvAudio, Audio: []int16{100, 200, 300, 400}})
	waitFor(t, "player write", func() bool { return len(r.player.Writes()) == 1 })
	time.Sleep(20 * time.Millisecond)
	ws := r.player.Writes()
	if len(ws) != 1 {
		t.Fatalf("writes = %d, want only the translated chunk", len(ws))
	}
	if len(ws[0]) != 8 { // 24 kHz → 48 kHz
		t.Fatalf("written %d samples, want 8 (resampled to player rate)", len(ws[0]))
	}
	for _, v := range ws[0] {
		if v == 777 {
			t.Fatal("live mic audio reached the virtual mic")
		}
	}
}

func TestPrompterNoPlayerWrites(t *testing.T) {
	r := newMeRig(t, func(s *settings.Settings) { s.SpeechMode = settings.SpeechPrompter })
	me := r.session(t, true)
	r.mic.Push(voice())
	waitFor(t, "frame sent in prompter mode", func() bool { return len(me.Sent()) == 1 })
	me.Emit(translate.Event{Kind: translate.EvAudio, Audio: []int16{1, 2, 3}})
	me.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "hello"})
	r.rec.waitLine(t, func(l Line) bool { return l.Speaker == Me && l.Final })
	if n := len(r.player.Writes()); n != 0 {
		t.Fatalf("player writes = %d in prompter mode", n)
	}
}

func TestMeLinesSpeakerMe(t *testing.T) {
	r := newMeRig(t, nil)
	me := r.session(t, true)
	me.Emit(translate.Event{Kind: translate.EvSourceFinal, Text: "Привет"})
	me.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "Hello"})
	l := r.rec.waitLine(t, func(l Line) bool { return l.Final })
	if l.Speaker != Me || l.Original != "Привет" || l.Translated != "Hello" {
		t.Fatalf("line = %+v", l)
	}
}

func TestSetVoiceReopensOnlyMe(t *testing.T) {
	r := newMeRig(t, nil)
	oldMe := r.session(t, true)
	them := r.session(t, false)
	if err := r.s.SetVoice(translate.Voice{Mode: "echo"}); err != nil {
		t.Fatalf("SetVoice: %v", err)
	}
	newMe := r.session(t, true)
	if newMe == oldMe {
		t.Fatal("me session was not reopened")
	}
	if newMe.Config().Voice.Mode != "echo" {
		t.Fatalf("new voice = %+v", newMe.Config().Voice)
	}
	if !oldMe.Closed() {
		t.Fatal("old me session left open")
	}
	if them.Closed() || r.session(t, false) != them {
		t.Fatal("them session was touched")
	}
	// The new session is live: its lines arrive.
	newMe.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "after"})
	r.rec.waitLine(t, func(l Line) bool { return l.Translated == "after" && l.Final })
}

func TestPipelinesIndependent(t *testing.T) {
	r := newMeRig(t, nil)
	me := r.session(t, true)
	them := r.session(t, false)
	me.Emit(translate.Event{Kind: translate.EvError, Err: fmt.Errorf("x: %w", translate.ErrQuota)})
	r.meRec.waitStatus(t, StatusError)
	them.Emit(translate.Event{Kind: translate.EvTargetFinal, Text: "still here"})
	r.rec.waitLine(t, func(l Line) bool { return l.Translated == "still here" && l.Final })
	r.rec.mu.Lock()
	defer r.rec.mu.Unlock()
	for _, st := range r.rec.statuses {
		if st == StatusError {
			t.Fatal("them pipeline reported error after me failed")
		}
	}
}

func TestSetModeAndPTT(t *testing.T) {
	r := newMeRig(t, func(s *settings.Settings) { s.SpeechMode = settings.SpeechHotkey })
	me := r.session(t, true)
	r.mic.Push(make([]int16, audio.FrameSamples))
	time.Sleep(20 * time.Millisecond)
	if n := len(me.Sent()); n != 0 {
		t.Fatalf("hotkey up: sent %d frames", n)
	}
	r.s.SetPTT(true)
	r.mic.Push(make([]int16, audio.FrameSamples))
	waitFor(t, "frame while PTT down", func() bool { return len(me.Sent()) == 1 })
	r.s.SetMode(settings.SpeechAlways)
	r.s.SetPTT(false)
	r.mic.Push(voice())
	waitFor(t, "frame in always mode", func() bool { return len(me.Sent()) >= 2 })
}

// A voice check has only the "me" pipeline: no system capture at all.
func TestStartWithoutSystem(t *testing.T) {
	tr := fake.New()
	mic := audio.NewFakeCapture()
	s := New(Deps{Translator: tr, Mic: mic}, settings.Default())
	if err := s.Start(context.Background()); err != nil {
		t.Fatalf("Start: %v", err)
	}
	if n := len(tr.Sessions()); n != 1 || !tr.Sessions()[0].Config().ReturnAudio {
		t.Fatalf("want one voice session, got %d", n)
	}
	s.Stop()
}
