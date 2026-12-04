package audio

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -mmacosx-version-min=14.0
#cgo LDFLAGS: -framework ScreenCaptureKit -framework CoreMedia -framework Foundation
#include <stdlib.h>
#include "sck_darwin.h"
*/
import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"runtime/cgo"
	"sync"
	"unsafe"
)

func cErr(e *C.char, perm C.int) error {
	msg := C.GoString(e)
	C.free(unsafe.Pointer(e))
	if perm != 0 {
		return ErrPermission
	}
	return errors.New("audio: screencapturekit: " + msg)
}

// ListSources returns apps with windows, plus "" for all system audio.
// SCK cannot tell which apps are currently making sound.
func ListSources() ([]Source, error) {
	var js, e *C.char
	var perm C.int
	if C.sck_list_apps(&js, &e, &perm) != 0 {
		return nil, cErr(e, perm)
	}
	defer C.free(unsafe.Pointer(js))
	var apps []Source
	if err := json.Unmarshal([]byte(C.GoString(js)), &apps); err != nil {
		return nil, err
	}
	return append([]Source{{ID: "", Name: ""}}, apps...), nil
}

type system struct {
	source string
	mu     sync.Mutex // guards stream
	stream unsafe.Pointer

	chMu    sync.Mutex // guards out, stopped, f; callbacks may race Stop
	stopped bool
	out     chan []int16
	f       framer
}

// NewSystem captures system audio (sourceID "" = everything, otherwise a
// bundle ID from ListSources). This process's own audio is always excluded.
func NewSystem(sourceID string) (Capture, error) { return &system{source: sourceID}, nil }

func (s *system) Start(ctx context.Context) (<-chan []int16, error) {
	s.out = make(chan []int16, 64)
	// ponytail: the handle is never deleted (a late SCK callback could hit a
	// deleted handle and panic); one tiny leak per capture start.
	h := cgo.NewHandle(s)
	bid := C.CString(s.source)
	defer C.free(unsafe.Pointer(bid))
	var e *C.char
	var perm C.int
	st := C.sck_start(bid, C.uintptr_t(h), &e, &perm)
	if st == nil {
		return nil, cErr(e, perm)
	}
	s.mu.Lock()
	s.stream = st
	s.mu.Unlock()
	go func() { <-ctx.Done(); s.Stop() }()
	return s.out, nil
}

func (s *system) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stream == nil {
		return nil
	}
	C.sck_stop(s.stream)
	s.stream = nil
	s.chMu.Lock()
	s.stopped = true
	close(s.out)
	s.chMu.Unlock()
	return nil
}

func (s *system) push(pcm []int16, rate int) {
	if rate != SampleRate {
		pcm = Resample(pcm, rate, SampleRate)
	}
	s.chMu.Lock()
	defer s.chMu.Unlock()
	if s.stopped {
		return
	}
	for _, fr := range s.f.push(pcm) {
		select {
		case s.out <- fr:
		default:
		}
	}
}

//export goSCKAudio
func goSCKAudio(h C.uintptr_t, pcm *C.int16_t, n C.int, rate C.int) {
	s, ok := cgo.Handle(h).Value().(*system)
	if !ok || n <= 0 {
		return
	}
	src := unsafe.Slice((*int16)(unsafe.Pointer(pcm)), int(n))
	s.push(append([]int16(nil), src...), int(rate))
}
