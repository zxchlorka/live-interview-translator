// Package translate defines the speech translation provider contract.
package translate

import (
	"context"
	"errors"
)

type EventKind int

const (
	EvSourcePartial EventKind = iota // recognized original, draft
	EvSourceFinal
	EvTargetPartial // translation, draft
	EvTargetFinal
	EvAudio // chunk of translated audio
	EvError
	EvClosed
)

type Event struct {
	Kind  EventKind
	Text  string
	Audio []int16 // EvAudio, rate = Session.OutputRate()
	Err   error   // EvError; errors.Is(err, ErrAuth) / ErrQuota
}

type Voice struct {
	Mode   string // "preset" | "echo"
	Preset string
}

type Config struct {
	TargetLang  string
	Voice       Voice
	ReturnAudio bool // false for the "them" pipeline
}

type Session interface {
	Send(pcm []int16) error // 16 kHz mono
	Events() <-chan Event
	OutputRate() int
	Close() error
}

type Translator interface {
	Name() string
	Validate(ctx context.Context) error
	Open(ctx context.Context, c Config) (Session, error)
}

var (
	ErrAuth   = errors.New("translate: API key rejected")
	ErrQuota  = errors.New("translate: quota exceeded")
	ErrClosed = errors.New("translate: session closed")
)
