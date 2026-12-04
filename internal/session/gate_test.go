package session

import (
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
)

func frameOf(v int16) []int16 {
	f := make([]int16, audio.FrameSamples)
	for i := range f {
		f[i] = v
	}
	return f
}

func voice() []int16 { return frameOf(1000) } // RMS ≈ 0.03: speech
func hush() []int16  { return frameOf(30) }   // RMS ≈ 0.001: room noise

func isSilent(f []int16) bool {
	for _, v := range f {
		if v != 0 {
			return false
		}
	}
	return true
}

func TestAlwaysPassesSpeech(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	out := g.Pass(voice())
	if len(out) == 0 || out[len(out)-1][0] != 1000 {
		t.Fatalf("out = %d frames", len(out))
	}
	if !g.WantAudioOut() {
		t.Fatal("always mode must want audio out")
	}
}

// Silence between phrases is never sent: the model invents text on it.
func TestAlwaysDropsSilence(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	for i := 0; i < 100; i++ {
		if out := g.Pass(hush()); len(out) != 0 {
			t.Fatalf("quiet frame %d sent", i)
		}
	}
}

// The quiet frames just before speech go out with it, so the first syllable survives.
func TestSpeechStartSendsPreRoll(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	for i := 0; i < 50; i++ {
		g.Pass(hush())
	}
	out := g.Pass(voice())
	if len(out) != preRollFrames+1 {
		t.Fatalf("speech start sent %d frames, want %d pre-roll + 1", len(out), preRollFrames)
	}
	if out[0][0] != 30 || out[len(out)-1][0] != 1000 {
		t.Fatal("pre-roll must precede the speech frame, in order")
	}
}

// Short pauses inside a phrase and its tail still go out. Then digital
// silence: the model holds the last words until it hears what follows, and
// without it the end of every phrase waited for the next one (real call).
func TestSpeechTailFlushThenClose(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	g.Pass(voice())
	for i := 0; i < tailFrames; i++ {
		if out := g.Pass(hush()); len(out) != 1 || out[0][0] != 30 {
			t.Fatalf("tail frame %d not sent as is", i)
		}
	}
	for i := 0; i < flushFrames; i++ {
		if out := g.Pass(hush()); len(out) != 1 || !isSilent(out[0]) {
			t.Fatalf("flush frame %d: want digital silence", i)
		}
	}
	if out := g.Pass(hush()); len(out) != 0 {
		t.Fatal("gate must close after the flush")
	}
	if out := g.Pass(voice()); len(out) == 0 {
		t.Fatal("gate must reopen on speech")
	}
}

func TestHotkeyBlocksWhenUp(t *testing.T) {
	g := NewGate(settings.SpeechHotkey)
	if out := g.Pass(voice()); len(out) != 0 {
		t.Fatal("hotkey up must not send")
	}
}

// While the key is down everything goes, pauses included: the user chose to speak.
func TestHotkeyPassesWhenDown(t *testing.T) {
	g := NewGate(settings.SpeechHotkey)
	g.SetPTT(true)
	if out := g.Pass(hush()); len(out) != 1 || out[0][0] != 30 {
		t.Fatalf("out = %v", len(out))
	}
}

func TestFlushIsLongEnough(t *testing.T) {
	if flushFrames*audio.FrameSamples < audio.SampleRate { // < 1 s
		t.Fatalf("flush %d frames: the model needs ~1.5 s of silence to finish a phrase", flushFrames)
	}
}

func TestHotkeyReleaseFlush(t *testing.T) {
	g := NewGate(settings.SpeechHotkey)
	g.SetPTT(true)
	g.Pass(voice())
	g.SetPTT(false)
	for i := 0; i < flushFrames; i++ {
		out := g.Pass(voice())
		if len(out) != 1 || !isSilent(out[0]) {
			t.Fatalf("flush frame %d: %d frames", i, len(out))
		}
	}
	if out := g.Pass(voice()); len(out) != 0 {
		t.Fatal("gate must close after the flush")
	}
}

func TestPrompterUsesSpeechDetection(t *testing.T) {
	g := NewGate(settings.SpeechPrompter)
	if out := g.Pass(voice()); len(out) == 0 {
		t.Fatal("prompter must send speech to the translator")
	}
	if g.WantAudioOut() {
		t.Fatal("prompter must not want audio out")
	}
	for i := 0; i < tailFrames+flushFrames; i++ {
		g.Pass(hush())
	}
	if out := g.Pass(hush()); len(out) != 0 {
		t.Fatal("prompter must drop silence too")
	}
}

func TestModeSwitchMidStream(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	if out := g.Pass(voice()); len(out) == 0 {
		t.Fatal("always: want send")
	}
	g.SetMode(settings.SpeechHotkey)
	if out := g.Pass(voice()); len(out) != 0 {
		t.Fatal("switched to hotkey (up): want no send")
	}
	g.SetMode(settings.SpeechPrompter)
	if out := g.Pass(voice()); len(out) == 0 || g.WantAudioOut() {
		t.Fatal("switched to prompter: want send, no audio out")
	}
}
