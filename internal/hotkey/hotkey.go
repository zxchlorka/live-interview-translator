// Package hotkey registers the global push-to-talk shortcut.
package hotkey

import (
	"fmt"
	"strings"

	"golang.design/x/hotkey"
)

// keys maps upper-case names to key codes; letters and digits are added in init.
var keys = map[string]hotkey.Key{"SPACE": hotkey.KeySpace}

func init() {
	letters := []hotkey.Key{hotkey.KeyA, hotkey.KeyB, hotkey.KeyC, hotkey.KeyD, hotkey.KeyE, hotkey.KeyF, hotkey.KeyG,
		hotkey.KeyH, hotkey.KeyI, hotkey.KeyJ, hotkey.KeyK, hotkey.KeyL, hotkey.KeyM, hotkey.KeyN, hotkey.KeyO, hotkey.KeyP,
		hotkey.KeyQ, hotkey.KeyR, hotkey.KeyS, hotkey.KeyT, hotkey.KeyU, hotkey.KeyV, hotkey.KeyW, hotkey.KeyX, hotkey.KeyY, hotkey.KeyZ}
	for i, k := range letters {
		keys[string(rune('A'+i))] = k
	}
	digits := []hotkey.Key{hotkey.Key0, hotkey.Key1, hotkey.Key2, hotkey.Key3, hotkey.Key4, hotkey.Key5, hotkey.Key6, hotkey.Key7, hotkey.Key8, hotkey.Key9}
	for i, k := range digits {
		keys[string(rune('0'+i))] = k
	}
}

// parse reads specs like "Option+Space" or "Ctrl+Shift+Space" (case-insensitive).
func parse(spec string) ([]hotkey.Modifier, hotkey.Key, error) {
	parts := strings.Split(spec, "+")
	var ms []hotkey.Modifier
	for _, p := range parts[:len(parts)-1] {
		m, ok := mods[strings.ToUpper(strings.TrimSpace(p))]
		if !ok {
			return nil, 0, fmt.Errorf("hotkey: unknown modifier %q", p)
		}
		ms = append(ms, m)
	}
	name := strings.ToUpper(strings.TrimSpace(parts[len(parts)-1]))
	k, ok := keys[name]
	if !ok {
		return nil, 0, fmt.Errorf("hotkey: unknown key %q", name)
	}
	if len(ms) == 0 {
		return nil, 0, fmt.Errorf("hotkey: %q needs a modifier", spec)
	}
	return ms, k, nil
}

// Register installs a global hotkey. onDown/onUp run on a goroutine.
// On macOS this needs the Accessibility permission; without it, err != nil.
func Register(spec string, onDown, onUp func()) (unregister func(), err error) {
	ms, k, err := parse(spec)
	if err != nil {
		return nil, err
	}
	hk := hotkey.New(ms, k)
	if err := hk.Register(); err != nil {
		return nil, fmt.Errorf("hotkey: register %s: %w", spec, err)
	}
	done := make(chan struct{})
	go func() {
		for {
			select {
			case <-hk.Keydown():
				onDown()
			case <-hk.Keyup():
				onUp()
			case <-done:
				return
			}
		}
	}()
	return func() { close(done); _ = hk.Unregister() }, nil
}
