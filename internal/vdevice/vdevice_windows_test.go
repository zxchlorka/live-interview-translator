package vdevice

import (
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
)

func TestDetectFindsVBCable(t *testing.T) {
	outs := []audio.Device{
		{ID: "a", Name: "Speakers (Realtek(R) Audio)"},
		{ID: "v", Name: "VoiceMeeter Input (VB-Audio VoiceMeeter VAIO)"},
		{ID: "c", Name: "CABLE Input (VB-Audio Virtual Cable)"},
	}
	st := detect(outs, isRunning)
	if !st.Installed || st.OutputID != "c" {
		t.Fatalf("status = %+v", st)
	}
	if st.Name != "CABLE Output (VB-Audio Virtual Cable)" {
		t.Fatalf("Name = %q: call apps record from the cable's Output side", st.Name)
	}
	if !st.InUse {
		t.Fatal("InUse is not detectable on Windows and must not trigger the warning")
	}
}
