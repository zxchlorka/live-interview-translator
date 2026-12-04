// Package vdevice finds and installs the virtual audio cable that carries
// translated speech into the call: BlackHole on macOS, VB-Cable on Windows.
package vdevice

import (
	"strings"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
)

type Status struct {
	Installed bool
	OutputID  string // device we play translated speech into
	Name      string // as call apps list it among microphones
	InUse     bool // someone (the call app) reads it as a microphone
}

// Detect looks for the cable among output devices.
func Detect() (Status, error) {
	outs, err := audio.ListOutputs()
	if err != nil {
		return Status{}, err
	}
	return detect(outs, isRunning), nil
}

// Find returns the first output device that is a virtual cable.
func Find(outs []audio.Device) (audio.Device, bool) {
	for _, d := range outs {
		n := strings.ToLower(d.Name)
		for _, want := range names {
			if strings.Contains(n, want) {
				return d, true
			}
		}
	}
	return audio.Device{}, false
}

func detect(outs []audio.Device, running func(id string) bool) Status {
	d, ok := Find(outs)
	if !ok {
		return Status{}
	}
	return Status{Installed: true, OutputID: d.ID, Name: micName(d.Name), InUse: running(d.ID)}
}
