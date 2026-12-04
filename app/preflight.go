package app

import (
	"context"
	"log"
	"time"
)

type Warning string

const (
	WarnNoVirtualMic     Warning = "no_virtual_mic"
	WarnVirtualMicUnused Warning = "virtual_mic_unused" // nobody reads the cable: the call app's mic is something else
	WarnSourceSilent     Warning = "source_silent"
	WarnMicIsCable       Warning = "mic_is_cable" // the chosen mic is the cable itself: "me" is off
)

// Preflight runs before Start. The cable's "in use" flag means the call app
// already picked it as its microphone; once we start playing it is always true.
func (a *App) Preflight() []Warning {
	if a.d.DetectVirtualMic == nil {
		return []Warning{}
	}
	st, err := a.d.DetectVirtualMic()
	if err != nil {
		log.Printf("detect virtual mic: %v", err)
		return []Warning{}
	}
	switch {
	case !st.Installed:
		return []Warning{WarnNoVirtualMic}
	case !st.InUse:
		return []Warning{WarnVirtualMicUnused}
	}
	return []Warning{}
}

// VirtualMicName is the cable's device name, "" if none is installed.
func (a *App) VirtualMicName() string {
	if a.d.DetectVirtualMic == nil {
		return ""
	}
	st, _ := a.d.DetectVirtualMic()
	return st.Name
}

func (a *App) InstallVirtualMic() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.d.InstallVirtualMic(ctx)
}

const (
	silenceAfter = 15 * time.Second
	silenceLevel = 0.005 // RMS; below this the source counts as silent
)

// silence fires once when the source stays quiet for silenceAfter.
type silence struct {
	lastSound time.Time
	fired     bool
}

func (s *silence) start(now time.Time) { *s = silence{lastSound: now} }

func (s *silence) feed(rms float64, now time.Time) bool {
	if rms >= silenceLevel {
		s.lastSound = now
		return false
	}
	if s.fired || now.Sub(s.lastSound) < silenceAfter {
		return false
	}
	s.fired = true
	return true
}
