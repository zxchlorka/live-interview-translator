// Package audio captures microphone and system audio and plays PCM to devices.
// Inside the app every frame is []int16, mono, 16 kHz, FrameSamples long;
// resampling happens only here, at the edges.
package audio

import (
	"context"
	"errors"
)

const (
	SampleRate   = 16000
	FrameSamples = 320 // 20 ms
)

type Device struct{ ID, Name string }

// Source is an app producing sound. ID "" means all system audio.
type Source struct{ ID, Name string }

type Capture interface {
	// Start yields FrameSamples-long frames at SampleRate, mono.
	// The channel closes after Stop or on a fatal capture error.
	Start(ctx context.Context) (<-chan []int16, error)
	Stop() error
}

type Player interface {
	Write(pcm []int16) error // rate fixed at creation
	Close() error
}

// ErrPermission means the OS denied microphone or screen-recording access.
var ErrPermission = errors.New("audio: permission denied")
