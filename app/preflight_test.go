package app

import (
	"slices"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/vdevice"
)

func preflightApp(t *testing.T, st vdevice.Status) *App {
	t.Helper()
	return NewWithDeps(Deps{SettingsDir: t.TempDir(), DetectVirtualMic: func() (vdevice.Status, error) { return st, nil }})
}

func TestPreflightNoVirtualMic(t *testing.T) {
	got := preflightApp(t, vdevice.Status{}).Preflight()
	if !slices.Equal(got, []Warning{WarnNoVirtualMic}) {
		t.Fatalf("Preflight = %v", got)
	}
}

func TestPreflightVirtualMicUnused(t *testing.T) {
	got := preflightApp(t, vdevice.Status{Installed: true, OutputID: "bh"}).Preflight()
	if !slices.Equal(got, []Warning{WarnVirtualMicUnused}) {
		t.Fatalf("Preflight = %v", got)
	}
}

func TestPreflightAllGood(t *testing.T) {
	if got := preflightApp(t, vdevice.Status{Installed: true, OutputID: "bh", InUse: true}).Preflight(); len(got) != 0 {
		t.Fatalf("Preflight = %v", got)
	}
}

func TestSilenceWarningAfter15s(t *testing.T) {
	t0 := time.Unix(1000, 0)
	var d silence
	d.start(t0)
	fired := 0
	for ms := 0; ms <= 30000; ms += 20 {
		if d.feed(0.001, t0.Add(time.Duration(ms)*time.Millisecond)) {
			fired++
			if ms < 15000 {
				t.Fatalf("fired at %d ms, before 15 s", ms)
			}
		}
	}
	if fired != 1 {
		t.Fatalf("fired %d times, want once", fired)
	}

	var loud silence
	loud.start(t0)
	for ms := 0; ms <= 30000; ms += 20 {
		lvl := 0.001
		if ms%10000 == 0 { // a sound every 10 s keeps it quiet
			lvl = 0.2
		}
		if loud.feed(lvl, t0.Add(time.Duration(ms)*time.Millisecond)) {
			t.Fatalf("fired at %d ms although sound arrives every 10 s", ms)
		}
	}
}
