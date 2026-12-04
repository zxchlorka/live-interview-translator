package app

import (
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
)

var testInputs = []audio.Device{{ID: "builtin", Name: "MacBook Microphone"}, {ID: "bhin", Name: cableMicName}}

// micRig: the OS default input is defaultID; returns the app and the IDs NewMic was asked for.
func micRig(t *testing.T, micID, defaultID string) (*testRig, *[]string) {
	r := newTestRig(t)
	var opened []string
	r.app.d.NewMic = func(id string) (audio.Capture, error) {
		opened = append(opened, id)
		return audio.NewFakeCapture(), nil
	}
	r.app.d.NewPlayer = func(string, int) (audio.Player, error) { return audio.NewFakePlayer(playerRate), nil }
	r.app.d.ListOutputs = func() ([]audio.Device, error) { return []audio.Device{{ID: "bh", Name: cableName}}, nil }
	r.app.d.ListInputs = func() ([]audio.Device, error) { return testInputs, nil }
	r.app.d.DefaultMic = &fakeDefaultMic{id: defaultID}
	s := r.app.GetSettings()
	s.MicID = micID
	if err := r.app.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	setKey(t)
	return r, &opened
}

func TestMicNeverCapturesCable(t *testing.T) {
	for name, c := range map[string]struct{ mic, def string }{
		"cable chosen":            {"bhin", "builtin"},
		"system default is cable": {"", "bhin"},
	} {
		t.Run(name, func(t *testing.T) {
			r, opened := micRig(t, c.mic, c.def)
			if err := r.app.Start(); err != nil {
				t.Fatal(err)
			}
			if len(*opened) != 0 {
				t.Fatalf("mic opened %v: the cable would capture our own translation", *opened)
			}
			if !r.hasWarning(string(WarnMicIsCable)) {
				t.Fatal("no mic_is_cable warning")
			}
			for _, s := range r.tr.Sessions() {
				if s.Config().ReturnAudio {
					t.Fatal("me pipeline started without a real mic")
				}
			}
		})
	}
}

func TestRealMicStillUsed(t *testing.T) {
	r, opened := micRig(t, "", "builtin")
	if err := r.app.Start(); err != nil {
		t.Fatal(err)
	}
	if len(*opened) != 1 || (*opened)[0] != "" {
		t.Fatalf("mic opened %v, want the system default", *opened)
	}
}

func TestListInputsHidesCable(t *testing.T) {
	r, _ := micRig(t, "", "builtin")
	for _, d := range r.app.ListInputs() {
		if d.ID == "bhin" {
			t.Fatal("the cable is offered as the user's microphone")
		}
	}
}

func (r *testRig) hasWarning(code string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.ev {
		if p, ok := e.data.(WarningPayload); ok && p.Code == code {
			return true
		}
	}
	return false
}
