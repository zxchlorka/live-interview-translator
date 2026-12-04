package audio

/*
#cgo LDFLAGS: -framework CoreAudio -framework CoreFoundation
#include <stdlib.h>
#include <CoreAudio/CoreAudio.h>

static AudioObjectPropertyAddress defIn = {kAudioHardwarePropertyDefaultInputDevice,
	kAudioObjectPropertyScopeGlobal, kAudioObjectPropertyElementMain};

// Writes the default input's UID into buf. Returns 0 on success.
static int dm_get(char *buf, int n) {
	AudioDeviceID dev = kAudioObjectUnknown;
	UInt32 sz = sizeof(dev);
	if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &defIn, 0, NULL, &sz, &dev) != noErr) return -1;
	CFStringRef uid = NULL;
	sz = sizeof(uid);
	AudioObjectPropertyAddress a = {kAudioDevicePropertyDeviceUID, kAudioObjectPropertyScopeGlobal, kAudioObjectPropertyElementMain};
	if (AudioObjectGetPropertyData(dev, &a, 0, NULL, &sz, &uid) != noErr || !uid) return -1;
	Boolean ok = CFStringGetCString(uid, buf, n, kCFStringEncodingUTF8);
	CFRelease(uid);
	return ok ? 0 : -1;
}

static int dm_set(const char *uidc) {
	CFStringRef uid = CFStringCreateWithCString(NULL, uidc, kCFStringEncodingUTF8);
	AudioObjectPropertyAddress a = {kAudioHardwarePropertyTranslateUIDToDevice, kAudioObjectPropertyScopeGlobal, kAudioObjectPropertyElementMain};
	AudioDeviceID dev = kAudioObjectUnknown;
	UInt32 sz = sizeof(dev);
	OSStatus st = AudioObjectGetPropertyData(kAudioObjectSystemObject, &a, sizeof(uid), &uid, &sz, &dev);
	CFRelease(uid);
	if (st != noErr || dev == kAudioObjectUnknown) return -1;
	return AudioObjectSetPropertyData(kAudioObjectSystemObject, &defIn, 0, NULL, sizeof(dev), &dev) == noErr ? 0 : -1;
}
*/
import "C"

import (
	"encoding/hex"
	"errors"
	"unsafe"
)

// SystemDefaultMic is the CoreAudio default input. IDs are malgo's: hex of the device UID.
type SystemDefaultMic struct{}

func (SystemDefaultMic) Get() (string, error) {
	buf := make([]byte, 512)
	if C.dm_get((*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf))) != 0 {
		return "", errors.New("audio: cannot read default input")
	}
	return hex.EncodeToString([]byte(C.GoString((*C.char)(unsafe.Pointer(&buf[0]))))), nil
}

func (SystemDefaultMic) Set(id string) error {
	uid, err := hex.DecodeString(id)
	if err != nil {
		return err
	}
	cs := C.CString(string(uid))
	defer C.free(unsafe.Pointer(cs))
	if C.dm_set(cs) != 0 {
		return errors.New("audio: cannot set default input")
	}
	return nil
}

func GetDefaultInput() (string, error) { return SystemDefaultMic{}.Get() }
func SetDefaultInput(id string) error  { return SystemDefaultMic{}.Set(id) }
