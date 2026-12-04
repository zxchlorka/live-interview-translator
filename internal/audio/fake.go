package audio

import (
	"context"
	"sync"
)

// FakeCapture is a Capture whose frames come from Push. For tests.
type FakeCapture struct {
	mu       sync.Mutex
	ch       chan []int16
	started  bool
	StartErr error
	StopHook func() // runs at the start of Stop, e.g. to make it slow
}

func NewFakeCapture() *FakeCapture { return &FakeCapture{ch: make(chan []int16, 1024)} }

// Pending is the number of pushed frames the consumer has not read yet.
func (f *FakeCapture) Pending() int { return len(f.ch) }

func (f *FakeCapture) Start(context.Context) (<-chan []int16, error) {
	if f.StartErr != nil {
		return nil, f.StartErr
	}
	f.mu.Lock()
	f.started = true
	f.mu.Unlock()
	return f.ch, nil
}

func (f *FakeCapture) Stop() error {
	if f.StopHook != nil {
		f.StopHook()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.started {
		f.started = false
		close(f.ch)
	}
	return nil
}

// Push delivers one frame; blocks if 1024 frames are already queued.
func (f *FakeCapture) Push(frame []int16) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.started {
		f.ch <- frame
	}
}

// FakePlayer records everything written to it. For tests.
type FakePlayer struct {
	mu     sync.Mutex
	writes [][]int16
	closed bool
	Rate   int
}

func NewFakePlayer(rate int) *FakePlayer { return &FakePlayer{Rate: rate} }

func (p *FakePlayer) Write(pcm []int16) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.writes = append(p.writes, append([]int16(nil), pcm...))
	return nil
}

func (p *FakePlayer) Writes() [][]int16 {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([][]int16(nil), p.writes...)
}

func (p *FakePlayer) Closed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

func (p *FakePlayer) Close() error {
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	return nil
}
