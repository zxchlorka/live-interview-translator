package session

import (
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
)

func voice() []int16 {
	f := make([]int16, audio.FrameSamples)
	for i := range f {
		f[i] = 1000
	}
	return f
}

func isSilent(f []int16) bool {
	for _, v := range f {
		if v != 0 {
			return false
		}
	}
	return true
}

func TestAlwaysPasses(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	out, send := g.Pass(voice())
	if !send || out[0] != 1000 {
		t.Fatalf("send=%v out[0]=%d", send, out[0])
	}
	if !g.WantAudioOut() {
		t.Fatal("always mode must want audio out")
	}
}

func TestHotkeyBlocksWhenUp(t *testing.T) {
	g := NewGate(settings.SpeechHotkey)
	if _, send := g.Pass(voice()); send {
		t.Fatal("hotkey up must not send")
	}
}

func TestHotkeyPassesWhenDown(t *testing.T) {
	g := NewGate(settings.SpeechHotkey)
	g.SetPTT(true)
	out, send := g.Pass(voice())
	if !send || out[0] != 1000 {
		t.Fatalf("send=%v out[0]=%d", send, out[0])
	}
}

func TestHotkeyReleaseFlush(t *testing.T) {
	g := NewGate(settings.SpeechHotkey)
	g.SetPTT(true)
	g.Pass(voice())
	g.SetPTT(false)
	flush := 300 * audio.SampleRate / 1000 / audio.FrameSamples // 15 frames
	for i := 0; i < flush; i++ {
		out, send := g.Pass(voice())
		if !send || !isSilent(out) {
			t.Fatalf("flush frame %d: send=%v silent=%v", i, send, isSilent(out))
		}
	}
	if _, send := g.Pass(voice()); send {
		t.Fatal("gate must close after 300 ms of silence")
	}
}

func TestPrompterPassesButNoAudioOut(t *testing.T) {
	g := NewGate(settings.SpeechPrompter)
	if _, send := g.Pass(voice()); !send {
		t.Fatal("prompter must send to the translator")
	}
	if g.WantAudioOut() {
		t.Fatal("prompter must not want audio out")
	}
}

func TestModeSwitchMidStream(t *testing.T) {
	g := NewGate(settings.SpeechAlways)
	if _, send := g.Pass(voice()); !send {
		t.Fatal("always: want send")
	}
	g.SetMode(settings.SpeechHotkey)
	if _, send := g.Pass(voice()); send {
		t.Fatal("switched to hotkey (up): want no send")
	}
	g.SetMode(settings.SpeechPrompter)
	if _, send := g.Pass(voice()); !send || g.WantAudioOut() {
		t.Fatal("switched to prompter: want send, no audio out")
	}
}
