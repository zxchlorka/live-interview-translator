package session

import (
	"sync"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
)

// flushFrames of silence follow a push-to-talk release so the model hears the
// end of the phrase and finishes translating it (300 ms).
const flushFrames = 300 * audio.SampleRate / 1000 / audio.FrameSamples

// Gate decides which mic frames reach the translator for the current speech mode.
type Gate struct {
	mu    sync.Mutex
	mode  settings.SpeechMode
	ptt   bool
	flush int
}

func NewGate(m settings.SpeechMode) *Gate { return &Gate{mode: m} }

func (g *Gate) SetMode(m settings.SpeechMode) {
	g.mu.Lock()
	g.mode, g.flush = m, 0
	g.mu.Unlock()
}

func (g *Gate) SetPTT(down bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.ptt && !down {
		g.flush = flushFrames
	}
	g.ptt = down
}

// Pass returns the frame to send and whether to send it at all.
func (g *Gate) Pass(frame []int16) (out []int16, send bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.mode != settings.SpeechHotkey || g.ptt {
		return frame, true
	}
	if g.flush > 0 {
		g.flush--
		return make([]int16, len(frame)), true
	}
	return nil, false
}

// WantAudioOut is false in prompter mode: text only, nothing goes to the call.
func (g *Gate) WantAudioOut() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.mode != settings.SpeechPrompter
}
