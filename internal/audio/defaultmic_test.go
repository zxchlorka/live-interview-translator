package audio

import (
	"os"
	"path/filepath"
	"testing"
)

type fakeDefault struct{ id string }

func (f *fakeDefault) Get() (string, error) { return f.id, nil }
func (f *fakeDefault) Set(id string) error  { f.id = id; return nil }

func TestFallbackRestoresOnStop(t *testing.T) {
	dm := &fakeDefault{id: "builtin"}
	marker := filepath.Join(t.TempDir(), "default-mic")
	fb, err := StartFallback(dm, marker, "blackhole")
	if err != nil {
		t.Fatal(err)
	}
	if dm.id != "blackhole" {
		t.Fatalf("default = %q, want the virtual mic", dm.id)
	}
	if fb.Previous() != "builtin" {
		t.Fatalf("Previous = %q", fb.Previous())
	}
	if err := fb.Restore(); err != nil {
		t.Fatal(err)
	}
	if dm.id != "builtin" {
		t.Fatalf("default after restore = %q", dm.id)
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("marker left behind after restore")
	}
}

func TestFallbackRestoresAfterCrash(t *testing.T) {
	dm := &fakeDefault{id: "builtin"}
	marker := filepath.Join(t.TempDir(), "default-mic")
	if _, err := StartFallback(dm, marker, "blackhole"); err != nil {
		t.Fatal(err)
	}
	// process dies here; next launch:
	if err := RestoreAfterCrash(dm, marker); err != nil {
		t.Fatal(err)
	}
	if dm.id != "builtin" {
		t.Fatalf("default after crash recovery = %q", dm.id)
	}
	if err := RestoreAfterCrash(dm, marker); err != nil {
		t.Fatalf("second recovery with no marker: %v", err)
	}
}

func TestFallbackNoopWhenAlreadyVirtual(t *testing.T) {
	dm := &fakeDefault{id: "blackhole"}
	marker := filepath.Join(t.TempDir(), "default-mic")
	fb, err := StartFallback(dm, marker, "blackhole")
	if err != nil {
		t.Fatal(err)
	}
	if err := fb.Restore(); err != nil || dm.id != "blackhole" {
		t.Fatalf("restore changed default to %q (err %v)", dm.id, err)
	}
}
