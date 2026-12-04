package app

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/settings"
)

// Without Accessibility the hotkey fails: the app asks macOS once (which adds
// it to the list in System Settings) and keeps retrying until access is granted.
func TestHotkeyAsksOnceAndRetriesUntilGranted(t *testing.T) {
	old := hotkeyRetry
	hotkeyRetry = 20 * time.Millisecond
	t.Cleanup(func() { hotkeyRetry = old })

	r := newTestRig(t)
	setKey(t)
	var mu sync.Mutex
	granted, tries, asks := false, 0, 0
	r.app.d.RegisterKey = func(string, func(), func()) (func(), error) {
		mu.Lock()
		defer mu.Unlock()
		tries++
		if !granted {
			return nil, errors.New("not trusted")
		}
		return func() {}, nil
	}
	r.app.d.AskKeyAccess = func() { mu.Lock(); asks++; mu.Unlock() }

	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	if err := r.app.SetMode(settings.SpeechHotkey); err != nil {
		t.Fatal(err)
	}
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	granted = true // the user flips the switch in System Settings
	mu.Unlock()

	deadline := time.Now().Add(2 * time.Second)
	for {
		r.app.mu.Lock()
		ok := r.app.unhotkey != nil
		r.app.mu.Unlock()
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("hotkey never registered after access was granted")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	defer mu.Unlock()
	if asks != 1 {
		t.Fatalf("asked for access %d times, want once", asks)
	}
	if tries < 3 {
		t.Fatalf("only %d tries: no retry", tries)
	}
	if !r.hasWarning("hotkey") || !r.hasWarning("hotkey_ok") {
		t.Fatal("want a hotkey warning, then hotkey_ok to clear it")
	}
}

// Leaving hotkey mode stops the retries.
func TestHotkeyRetryStopsOnModeChange(t *testing.T) {
	old := hotkeyRetry
	hotkeyRetry = 10 * time.Millisecond
	t.Cleanup(func() { hotkeyRetry = old })

	r := newTestRig(t)
	setKey(t)
	var mu sync.Mutex
	tries := 0
	r.app.d.RegisterKey = func(string, func(), func()) (func(), error) {
		mu.Lock()
		tries++
		mu.Unlock()
		return nil, errors.New("not trusted")
	}
	r.app.d.AskKeyAccess = func() {}
	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	_ = r.app.SetMode(settings.SpeechHotkey)
	time.Sleep(50 * time.Millisecond)
	_ = r.app.SetMode(settings.SpeechAlways)
	time.Sleep(30 * time.Millisecond)
	mu.Lock()
	n := tries
	mu.Unlock()
	time.Sleep(80 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if tries != n {
		t.Fatalf("retries continued after leaving hotkey mode: %d → %d", n, tries)
	}
}
