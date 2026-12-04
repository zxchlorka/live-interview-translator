package vdevice

import (
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
)

func TestDetectFindsBlackHole(t *testing.T) {
	outs := []audio.Device{{ID: "spk", Name: "MacBook Pro Speakers"}, {ID: "bh", Name: "BlackHole 2ch"}}
	st := detect(outs, func(id string) bool { return id == "bh" })
	if !st.Installed || st.OutputID != "bh" || st.Name != "BlackHole 2ch" || !st.InUse {
		t.Fatalf("status = %+v", st)
	}
}

func TestDetectMissing(t *testing.T) {
	st := detect([]audio.Device{{ID: "spk", Name: "Speakers"}}, func(string) bool { return true })
	if st.Installed || st.OutputID != "" || st.InUse {
		t.Fatalf("status = %+v", st)
	}
}

func TestDetectNotInUse(t *testing.T) {
	st := detect([]audio.Device{{ID: "bh", Name: "BlackHole 2ch"}}, func(string) bool { return false })
	if !st.Installed || st.InUse {
		t.Fatalf("status = %+v", st)
	}
}
