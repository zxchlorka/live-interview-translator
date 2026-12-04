package audio

import "errors"

// SystemDefaultMic: switching the default device on Windows needs the
// undocumented IPolicyConfig COM interface; not supported, the UI hides the option.
type SystemDefaultMic struct{}

var errNoDefaultMic = errors.New("audio: changing the default microphone is not supported on Windows")

func (SystemDefaultMic) Get() (string, error) { return "", errNoDefaultMic }
func (SystemDefaultMic) Set(string) error     { return errNoDefaultMic }
