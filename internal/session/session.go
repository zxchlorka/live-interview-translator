// Package session runs the translation pipelines of one call and turns
// provider events into dialogue lines.
package session

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/settings"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

type Speaker string

const (
	Them Speaker = "them"
	Me   Speaker = "me"
)

type Line struct {
	ID         string    `json:"id"`
	Speaker    Speaker   `json:"speaker"`
	Original   string    `json:"original"`
	Translated string    `json:"translated"`
	Final      bool      `json:"final"`
	At         time.Time `json:"at"`
}

type Status string

const (
	StatusConnecting   Status = "connecting"
	StatusLive         Status = "live"
	StatusReconnecting Status = "reconnecting"
	StatusOffline      Status = "offline"
	StatusStopped      Status = "stopped"
	StatusError        Status = "error"
)

type Deps struct {
	Translator translate.Translator
	System     audio.Capture // nil: no "them" pipeline (voice check)
	Mic        audio.Capture // nil: no "me" pipeline
	VirtualMic audio.Player  // nil: translated speech is not played anywhere
	// VirtualMicRate is the rate VirtualMic was opened at; translated audio
	// is resampled to it. 0 = the translator's output rate.
	VirtualMicRate int
	OnLine         func(Line)          // every new or updated line
	OnStatus       func(Status, error) // "them" pipeline
	OnMeStatus     func(Status, error) // "me" pipeline; its failures never stop "them"
}

type Session struct {
	d     Deps
	set   settings.Settings
	clock clock

	mu      sync.Mutex
	finals  []Line
	seq     int
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	them    *pipeline
	me      *pipeline // nil without Deps.Mic
	gate    *Gate
	ctx     context.Context
	started bool
}

func New(d Deps, s settings.Settings) *Session {
	return &Session{d: d, set: s, clock: realClock{}}
}

func voiceOf(s settings.Settings) translate.Voice {
	return translate.Voice{Mode: string(s.VoiceMode), Preset: s.VoicePreset}
}

// Start opens the "them" pipeline and, with a mic, the "me" pipeline.
// "them" failing to open fails Start; "me" failing is reported via OnMeStatus.
func (s *Session) Start(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	if s.d.System != nil {
		s.them = &pipeline{s: s, speaker: Them, capture: s.d.System, onStatus: s.d.OnStatus,
			cfg: translate.Config{TargetLang: s.set.MyLang}}
		s.them.status(StatusConnecting, nil)
		if err := s.them.start(ctx); err != nil {
			cancel()
			s.them.status(StatusError, err)
			return err
		}
	}
	if s.d.Mic != nil {
		s.gate = NewGate(s.set.SpeechMode)
		s.me = &pipeline{s: s, speaker: Me, capture: s.d.Mic, onStatus: s.d.OnMeStatus, gate: s.gate,
			player: s.d.VirtualMic, playerRate: s.d.VirtualMicRate,
			cfg: translate.Config{TargetLang: s.set.TheirLang, ReturnAudio: true, Voice: voiceOf(s.set)}}
		s.me.status(StatusConnecting, nil)
		if err := s.me.start(ctx); err != nil {
			s.me.status(StatusError, err)
			s.me = nil
		}
	}
	s.mu.Lock()
	s.ctx, s.cancel, s.started = ctx, cancel, true
	s.mu.Unlock()
	return nil
}

// SetMode switches the speech mode mid-call.
func (s *Session) SetMode(m settings.SpeechMode) {
	if s.gate != nil {
		s.gate.SetMode(m)
	}
}

// SetPTT reports the push-to-talk key state.
func (s *Session) SetPTT(down bool) {
	if s.gate != nil {
		s.gate.SetPTT(down)
	}
}

// SetVoice reopens only the "me" translator session with a new voice.
// The "them" pipeline and the dialogue are untouched.
func (s *Session) SetVoice(v translate.Voice) error {
	s.mu.Lock()
	me, ctx := s.me, s.ctx
	s.mu.Unlock()
	if me == nil {
		return nil
	}
	return me.replace(ctx, v)
}

// Stop ends all pipelines and returns final lines in the order they ended.
// A phrase cut off by Stop is kept as a final line.
func (s *Session) Stop() []Line {
	s.mu.Lock()
	started := s.started
	s.started = false
	cancel := s.cancel
	s.mu.Unlock()
	if started {
		cancel()
		for _, p := range []*pipeline{s.them, s.me} {
			if p != nil {
				p.capture.Stop()
			}
		}
		s.wg.Wait()
		if s.them != nil {
			s.them.status(StatusStopped, nil)
		}
		if s.me != nil {
			s.me.status(StatusStopped, nil)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Line(nil), s.finals...)
}

func (s *Session) emit(l Line) {
	if l.Final {
		s.mu.Lock()
		s.finals = append(s.finals, l)
		s.mu.Unlock()
	}
	if s.d.OnLine != nil {
		s.d.OnLine(l)
	}
}

func (s *Session) nextID(sp Speaker) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	return fmt.Sprintf("%s-%d", sp, s.seq)
}

// pipeline is one direction: capture → translator session → lines (+ audio).
type pipeline struct {
	s          *Session
	speaker    Speaker
	capture    audio.Capture
	onStatus   func(Status, error)
	gate       *Gate        // "me" only: speech mode filter
	player     audio.Player // "me" only: translated speech goes here, never the mic
	playerRate int

	mu   sync.Mutex
	cfg  translate.Config
	cur  translate.Session // nil while reconnecting: frames are dropped
	line *Line             // phrase in progress; owned by the run goroutine
}

func (p *pipeline) status(st Status, err error) {
	if p.onStatus != nil {
		p.onStatus(st, err)
	}
}

func (p *pipeline) config() translate.Config {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cfg
}

// replace opens a session with a new voice, swaps it in and closes the old
// one; run notices the swap and carries on without reconnecting.
func (p *pipeline) replace(ctx context.Context, v translate.Voice) error {
	p.mu.Lock()
	p.cfg.Voice = v
	cfg, old := p.cfg, p.cur
	p.mu.Unlock()
	if old == nil {
		return nil // reconnecting: the next Open picks up the new voice
	}
	sess, err := p.s.d.Translator.Open(ctx, cfg)
	if err != nil {
		return err
	}
	p.mu.Lock()
	if p.cur != old { // reconnect or another replace won the race
		p.mu.Unlock()
		sess.Close()
		return nil
	}
	p.cur = sess
	p.mu.Unlock()
	return old.Close()
}

func (p *pipeline) current() translate.Session {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cur
}

func (p *pipeline) setCurrent(t translate.Session) {
	p.mu.Lock()
	p.cur = t
	p.mu.Unlock()
}

func (p *pipeline) start(ctx context.Context) error {
	sess, err := p.s.d.Translator.Open(ctx, p.config())
	if err != nil {
		return err
	}
	frames, err := p.capture.Start(ctx)
	if err != nil {
		sess.Close()
		return err
	}
	p.setCurrent(sess)
	p.status(StatusLive, nil)
	p.s.wg.Add(2)
	go p.pump(frames)
	go p.run(ctx, sess)
	return nil
}

// pump forwards frames to the live translator session, dropping them while
// reconnecting. Audio is never buffered here.
func (p *pipeline) pump(frames <-chan []int16) {
	defer p.s.wg.Done()
	for fr := range frames {
		out := [][]int16{fr}
		if p.gate != nil {
			out = p.gate.Pass(fr)
		}
		for _, f := range out {
			if t := p.current(); t != nil {
				_ = t.Send(f) // failures surface as EvClosed on the event loop
			}
		}
	}
}

func (p *pipeline) run(ctx context.Context, sess translate.Session) {
	defer p.s.wg.Done()
	for {
		err := p.consume(ctx, sess)
		sess.Close()
		p.mu.Lock()
		next := p.cur
		if next == sess {
			p.cur = nil
		}
		p.mu.Unlock()
		p.finishLine()
		if next != nil && next != sess && ctx.Err() == nil { // swapped by replace
			sess = next
			continue
		}
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			p.status(StatusError, err)
			return
		}
		if sess, err = p.reconnect(ctx); sess == nil {
			if err != nil {
				p.status(StatusError, err)
			}
			return
		}
		p.setCurrent(sess)
		p.status(StatusLive, nil)
	}
}

// consume handles events until the session ends. Returns a fatal error, or
// nil when the session simply closed (or ctx ended).
func (p *pipeline) consume(ctx context.Context, sess translate.Session) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev, ok := <-sess.Events():
			if !ok || ev.Kind == translate.EvClosed {
				return nil
			}
			if ev.Kind == translate.EvError {
				if fatal(ev.Err) {
					return ev.Err
				}
				continue // a non-fatal error is followed by EvClosed
			}
			p.handle(ev, sess.OutputRate())
		}
	}
}

func (p *pipeline) handle(ev translate.Event, rate int) {
	switch ev.Kind {
	case translate.EvAudio:
		if p.player == nil || (p.gate != nil && !p.gate.WantAudioOut()) {
			return
		}
		to := p.playerRate
		if to == 0 {
			to = rate
		}
		_ = p.player.Write(audio.Resample(ev.Audio, rate, to))
	case translate.EvSourcePartial, translate.EvSourceFinal:
		l := p.ensureLine()
		l.Original = ev.Text
		p.s.emit(*l)
	case translate.EvTargetPartial:
		l := p.ensureLine()
		l.Translated = ev.Text
		p.s.emit(*l)
	case translate.EvTargetFinal:
		l := p.ensureLine()
		l.Translated = ev.Text
		p.finishLine()
	}
}

func (p *pipeline) ensureLine() *Line {
	if p.line == nil {
		p.line = &Line{ID: p.s.nextID(p.speaker), Speaker: p.speaker, At: p.s.clock.Now()}
	}
	return p.line
}

// finishLine finalizes the phrase in progress, if any.
func (p *pipeline) finishLine() {
	if p.line == nil {
		return
	}
	l := *p.line
	p.line = nil
	if l.Original == "" && l.Translated == "" {
		return
	}
	l.Final = true
	p.s.emit(l)
}
