package app

import (
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

type checkRig struct {
	*testRig
	players map[string]*audio.FakePlayer // by device id
	systems int
}

func newCheckRig(t *testing.T) *checkRig {
	r := &checkRig{testRig: newTestRig(t), players: map[string]*audio.FakePlayer{}}
	r.app.d.NewSystem = func(string) (audio.Capture, error) { r.systems++; return audio.NewFakeCapture(), nil }
	r.app.d.NewMic = func(string) (audio.Capture, error) { return audio.NewFakeCapture(), nil }
	r.app.d.NewPlayer = func(id string, rate int) (audio.Player, error) {
		p := audio.NewFakePlayer(rate)
		r.players[id] = p
		return p, nil
	}
	r.app.d.ListOutputs = func() ([]audio.Device, error) { return []audio.Device{{ID: "bh", Name: cableName}}, nil }
	setKey(t)
	return r
}

// The check translates your speech into your own headphones (the default
// output), never into the call's cable, and listens to nothing else.
func TestCheckPlaysTranslationToDefaultOutput(t *testing.T) {
	r := newCheckRig(t)
	s := r.app.GetSettings()
	s.TheirLang, s.VoiceMode, s.VoicePreset = "de", settings.VoicePreset, "Kore"
	if err := r.app.StartCheck(s); err != nil {
		t.Fatal(err)
	}
	ss := r.tr.Sessions()
	if len(ss) != 1 || r.systems != 0 {
		t.Fatalf("sessions %d, system captures %d: want only the voice session", len(ss), r.systems)
	}
	c := ss[0].Config()
	if !c.ReturnAudio || c.TargetLang != "de" || c.Voice.Preset != "Kore" {
		t.Fatalf("config %+v: must use the settings on screen", c)
	}
	ss[0].Emit(translate.Event{Kind: translate.EvAudio, Audio: []int16{1, 2, 3}})
	deadline := time.Now().Add(2 * time.Second)
	for len(r.players[""].Writes()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("translated speech never reached the default output")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if _, ok := r.players["bh"]; ok {
		t.Fatal("the check opened the call's cable")
	}
	r.app.StopCheck()
	if !r.players[""].Closed() {
		t.Fatal("player left open after StopCheck")
	}
	if calls, _ := r.app.ListCalls(); len(calls) != 0 {
		t.Fatal("a check must not be saved as a call")
	}
}

// The check costs money: it stops on its own.
func TestCheckStopsByItself(t *testing.T) {
	old := checkLimit
	checkLimit = 50 * time.Millisecond
	t.Cleanup(func() { checkLimit = old })
	r := newCheckRig(t)
	if err := r.app.StartCheck(r.app.GetSettings()); err != nil {
		t.Fatal(err)
	}
	time.Sleep(200 * time.Millisecond)
	if !r.players[""].Closed() {
		t.Fatal("check still running after the limit")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.ev {
		if e.name == EventCheck {
			return
		}
	}
	t.Fatal("no event told the UI the check ended")
}

// Starting a call ends a running check: one mic, one translator at a time.
func TestStartEndsCheck(t *testing.T) {
	r := newCheckRig(t)
	if err := r.app.StartCheck(r.app.GetSettings()); err != nil {
		t.Fatal(err)
	}
	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	if !r.players[""].Closed() {
		t.Fatal("check kept running into the call")
	}
	if err := r.app.StartCheck(r.app.GetSettings()); err == nil {
		t.Fatal("check started during a call")
	}
}
