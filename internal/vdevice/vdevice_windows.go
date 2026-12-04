package vdevice

import (
	"context"
	"os/exec"
	"strings"
)

// VB-Audio's cable plays into "CABLE Input (VB-Audio Virtual Cable)".
// Not "vb-audio": VoiceMeeter devices carry it too.
var names = []string{"cable input"}

var micNames = []string{"cable output"}

// We play into "CABLE Input"; call apps record from "CABLE Output".
func micName(out string) string { return strings.Replace(out, "CABLE Input", "CABLE Output", 1) }

// isRunning: Windows has no cheap "someone records from it" flag, so the
// cable counts as used and the "call app isn't listening" warning stays off.
func isRunning(string) bool { return true }

// VB-Cable is donationware without redistribution rights: open the official page.
const vbCablePage = "https://vb-audio.com/Cable/"

func Install(ctx context.Context) error {
	return exec.CommandContext(ctx, "rundll32", "url.dll,FileProtocolHandler", vbCablePage).Run()
}
