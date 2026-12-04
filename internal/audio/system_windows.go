package audio

import "github.com/gen2brain/malgo"

// ListSources: WASAPI loopback captures the whole default output; per-app
// capture is not offered on Windows, so the only source is "all sound".
func ListSources() ([]Source, error) { return []Source{{ID: "", Name: ""}}, nil }

// NewSystem captures what plays on the default output device. Our translated
// speech goes to VB-Cable, not the speakers, so it is not captured back.
func NewSystem(string) (Capture, error) { return &mic{kind: malgo.Loopback}, nil }
