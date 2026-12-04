package keystore

import (
	"errors"
	"testing"

	"github.com/zalando/go-keyring"
)

func TestKeystoreRoundTrip(t *testing.T) {
	keyring.MockInit()
	if _, err := Get("gemini"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get before Set: err=%v, want ErrNotFound", err)
	}
	if err := Set("gemini", "k1"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	got, err := Get("gemini")
	if err != nil || got != "k1" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	if err := Delete("gemini"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := Get("gemini"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after Delete: err=%v, want ErrNotFound", err)
	}
}
