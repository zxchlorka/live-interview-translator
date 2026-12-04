package hotkey

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>

static void askAccess(void) {
	const void *keys[] = {kAXTrustedCheckOptionPrompt};
	const void *vals[] = {kCFBooleanTrue};
	CFDictionaryRef opts = CFDictionaryCreate(NULL, keys, vals, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	AXIsProcessTrustedWithOptions(opts);
	CFRelease(opts);
}
*/
import "C"

// AskAccess shows the macOS Accessibility prompt. It also adds the app to the
// list in System Settings, so the user only flips its switch.
func AskAccess() { C.askAccess() }
