package audio

import (
	"errors"
	"io/fs"
	"os"
)

// DefaultMic reads and sets the OS default input device (IDs as in ListInputs).
type DefaultMic interface {
	Get() (string, error)
	Set(id string) error
}

// Fallback makes the virtual cable the system default mic for apps that
// can't pick a microphone, and puts the user's mic back afterwards. A marker
// file keeps the previous device so a crash can be undone on the next launch.
type Fallback struct {
	dm     DefaultMic
	marker string
	prev   string
}

func StartFallback(dm DefaultMic, marker, virtualID string) (*Fallback, error) {
	prev, err := dm.Get()
	if err != nil {
		return nil, err
	}
	f := &Fallback{dm: dm, marker: marker, prev: prev}
	if prev == virtualID {
		f.prev = "" // already the default: nothing to undo
		return f, nil
	}
	if err := os.WriteFile(marker, []byte(prev), 0o600); err != nil {
		return nil, err
	}
	if err := dm.Set(virtualID); err != nil {
		os.Remove(marker)
		return nil, err
	}
	return f, nil
}

// Previous is the default input before the switch ("" if nothing changed).
func (f *Fallback) Previous() string { return f.prev }

func (f *Fallback) Restore() error {
	if f.prev == "" {
		return nil
	}
	if err := f.dm.Set(f.prev); err != nil {
		return err
	}
	f.prev = ""
	return os.Remove(f.marker)
}

// RestoreAfterCrash puts back the default input left in the marker, if any.
func RestoreAfterCrash(dm DefaultMic, marker string) error {
	b, err := os.ReadFile(marker)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := dm.Set(string(b)); err != nil {
		return err
	}
	return os.Remove(marker)
}
