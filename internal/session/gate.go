package session

import (
	"sync"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
)

// flushFrames of digital silence follow the end of speech (push-to-talk release
// or the speech detector's tail). The model holds the last words until it hears
// what follows: without this the end of each phrase was lost on a real call.
const flushFrames = 1500 * audio.SampleRate / 1000 / audio.FrameSamples

// Speech detection for "always" and "prompter": the model invents text on
// silence and room noise, so only speech goes out.
const (
	speechLevel   = 0.01                                               // RMS; room noise ≈ 0.001–0.005, speech 0.02+
	preRollFrames = 200 * audio.SampleRate / 1000 / audio.FrameSamples // kept before speech: the first syllable
	tailFrames    = 500 * audio.SampleRate / 1000 / audio.FrameSamples // sent after speech: pauses inside a phrase
)

// Gate decides which mic frames reach the translator for the current speech mode.
type Gate struct {
	mu    sync.Mutex
	mode  settings.SpeechMode
	ptt   bool
	flush int

	pre  [][]int16 // last quiet frames, sent when speech starts
	tail int       // frames still to send after the last loud one
}

func NewGate(m settings.SpeechMode) *Gate { return &Gate{mode: m} }

func (g *Gate) SetMode(m settings.SpeechMode) {
	g.mu.Lock()
	g.mode, g.flush, g.pre, g.tail = m, 0, nil, 0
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

// Pass returns the frames to send for this mic frame, in order (often none).
func (g *Gate) Pass(frame []int16) [][]int16 {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.mode != settings.SpeechHotkey {
		return g.detect(frame)
	}
	if g.ptt {
		return [][]int16{frame}
	}
	if g.flush > 0 {
		g.flush--
		return [][]int16{make([]int16, len(frame))}
	}
	return nil
}

// ponytail: fixed RMS threshold; make it adaptive to the noise floor if a
// noisy mic keeps the gate open or a quiet one clips speech.
func (g *Gate) detect(frame []int16) [][]int16 {
	if audio.RMS(frame) >= speechLevel {
		out := append(g.pre, frame)
		g.pre, g.tail, g.flush = nil, tailFrames, flushFrames
		return out
	}
	if g.tail > 0 {
		g.tail--
		return [][]int16{frame}
	}
	g.pre = append(g.pre, append([]int16(nil), frame...))
	if len(g.pre) > preRollFrames {
		g.pre = g.pre[1:]
	}
	if g.flush > 0 {
		g.flush--
		return [][]int16{make([]int16, len(frame))}
	}
	return nil
}

// WantAudioOut is false in prompter mode: text only, nothing goes to the call.
func (g *Gate) WantAudioOut() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.mode != settings.SpeechPrompter
}
