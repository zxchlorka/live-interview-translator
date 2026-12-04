// Package fake is an in-memory translate.Translator for tests.
package fake

import (
	"context"
	"sync"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

type Fake struct {
	mu          sync.Mutex
	ValidateErr error
	// OpenErr, if set, is called with the 0-based attempt number; a non-nil
	// result fails that Open.
	OpenErr  func(attempt int) error
	attempts int
	configs  []translate.Config
	sessions []*Session
}

func New() *Fake { return &Fake{} }

func (f *Fake) Name() string                     { return "fake" }
func (f *Fake) Validate(context.Context) error { return f.ValidateErr }

func (f *Fake) Open(_ context.Context, c translate.Config) (translate.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := f.attempts
	f.attempts++
	if f.OpenErr != nil {
		if err := f.OpenErr(n); err != nil {
			return nil, err
		}
	}
	s := &Session{cfg: c, events: make(chan translate.Event, 1024), Rate: 24000}
	f.configs = append(f.configs, c)
	f.sessions = append(f.sessions, s)
	return s, nil
}

// Attempts counts Open calls, failed ones included.
func (f *Fake) Attempts() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.attempts
}

// Configs lists the configs of successful Opens, in order.
func (f *Fake) Configs() []translate.Config {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]translate.Config(nil), f.configs...)
}

// Sessions lists successfully opened sessions, in order.
func (f *Fake) Sessions() []*Session {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*Session(nil), f.sessions...)
}

// Last returns the most recently opened session, or nil.
func (f *Fake) Last() *Session {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.sessions) == 0 {
		return nil
	}
	return f.sessions[len(f.sessions)-1]
}

// Emit sends ev on the last session.
func (f *Fake) Emit(ev translate.Event) { f.Last().Emit(ev) }

// Sent returns frames sent to the last session.
func (f *Fake) Sent() [][]int16 { return f.Last().Sent() }

type Session struct {
	mu     sync.Mutex
	cfg    translate.Config
	events chan translate.Event
	sent   [][]int16
	closed bool
	Rate   int
}

func (s *Session) Config() translate.Config { return s.cfg }

func (s *Session) Send(pcm []int16) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return translate.ErrClosed
	}
	s.sent = append(s.sent, append([]int16(nil), pcm...))
	return nil
}

func (s *Session) Sent() [][]int16 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([][]int16(nil), s.sent...)
}

func (s *Session) Events() <-chan translate.Event { return s.events }
func (s *Session) OutputRate() int                { return s.Rate }

// Emit delivers an event unless the session is closed.
func (s *Session) Emit(ev translate.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.events <- ev
	}
}

// Drop simulates the server ending the session: EvClosed, then channel close.
func (s *Session) Drop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return
	}
	s.events <- translate.Event{Kind: translate.EvClosed}
	s.closed = true
	close(s.events)
}

func (s *Session) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.events)
	}
	return nil
}

func (s *Session) Closed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}
