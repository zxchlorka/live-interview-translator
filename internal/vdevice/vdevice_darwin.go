package vdevice

/*
#cgo LDFLAGS: -framework CoreAudio -framework CoreFoundation
#include <stdlib.h>
#include <CoreAudio/CoreAudio.h>

// 1 = device is running in some process, 0 = idle, -1 = not found / error.
static int vd_running(const char *uid) {
	CFStringRef s = CFStringCreateWithCString(NULL, uid, kCFStringEncodingUTF8);
	AudioObjectPropertyAddress a = {kAudioHardwarePropertyTranslateUIDToDevice,
		kAudioObjectPropertyScopeGlobal, kAudioObjectPropertyElementMain};
	AudioDeviceID dev = kAudioObjectUnknown;
	UInt32 sz = sizeof(dev);
	OSStatus st = AudioObjectGetPropertyData(kAudioObjectSystemObject, &a, sizeof(s), &s, &sz, &dev);
	CFRelease(s);
	if (st != noErr || dev == kAudioObjectUnknown) return -1;
	UInt32 running = 0;
	sz = sizeof(running);
	AudioObjectPropertyAddress r = {kAudioDevicePropertyDeviceIsRunningSomewhere,
		kAudioObjectPropertyScopeGlobal, kAudioObjectPropertyElementMain};
	if (AudioObjectGetPropertyData(dev, &r, 0, NULL, &sz, &running) != noErr) return -1;
	return running ? 1 : 0;
}
*/
import "C"

import (
	"context"
	"encoding/hex"
	"os"
	"os/exec"
	"unsafe"
)

// VB-Cable also ships a macOS build; accept either.
var names = []string{"blackhole", "vb-cable"}

// Both sides of the cable carry the same name.
var micNames = names

// BlackHole has one name for both sides.
func micName(out string) string { return out }

// isRunning: malgo's CoreAudio device ID is the hex of the device UID.
// Checked before the call starts: once we play into the cable it runs anyway.
func isRunning(id string) bool {
	uid, err := hex.DecodeString(id)
	if err != nil {
		return false
	}
	cs := C.CString(string(uid))
	defer C.free(unsafe.Pointer(cs))
	return C.vd_running(cs) == 1
}

// GUI apps don't get the shell PATH, so check Homebrew's usual places too.
func hasBrew() bool {
	if _, err := exec.LookPath("brew"); err == nil {
		return true
	}
	for _, p := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

const blackHolePage = "https://existential.audio/blackhole/"

// Install runs the Homebrew cask in Terminal (it asks for the admin password
// there), or opens the official page when Homebrew is missing.
func Install(ctx context.Context) error {
	if hasBrew() {
		script := `tell application "Terminal" to do script "brew install --cask blackhole-2ch"
tell application "Terminal" to activate`
		return exec.CommandContext(ctx, "osascript", "-e", script).Run()
	}
	return exec.CommandContext(ctx, "open", blackHolePage).Run()
}
