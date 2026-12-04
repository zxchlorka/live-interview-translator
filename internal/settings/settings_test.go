package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zalando/go-keyring"

	"github.com/zxchlorka/live-interview-translator/internal/keystore"
)

func TestLoadMissingReturnsDefault(t *testing.T) {
	s, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if s != Default() {
		t.Fatalf("got %+v, want Default()", s)
	}
	if s.MyLang != "ru" || s.TheirLang != "en" || s.SpeechMode != SpeechAlways || s.VoiceMode != VoicePreset {
		t.Fatalf("unexpected defaults: %+v", s)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	want := Default()
	want.TheirLang = "de"
	want.SpeechMode = SpeechHotkey
	want.VoiceMode = VoiceEcho
	want.MicID = "mic-1"
	if err := Save(dir, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestSettingsFileHasNoKey(t *testing.T) {
	keyring.MockInit()
	const secret = "AIza-secret-key-123"
	if err := keystore.Set("gemini", secret); err != nil {
		t.Fatalf("keystore.Set: %v", err)
	}
	dir := t.TempDir()
	if err := Save(dir, Default()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	b, err := os.ReadFile(filepath.Join(dir, fileName))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if strings.Contains(string(b), secret) {
		t.Fatal("settings file contains the API key")
	}
}

// gemini-2.5-flash is deprecated; files saved by earlier builds name it explicitly.
func TestLoadReplacesDeprecatedTextModel(t *testing.T) {
	dir := t.TempDir()
	s := Default()
	s.TextModel = "gemini-2.5-flash"
	if err := Save(dir, s); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.TextModel != "gemini-3.5-flash-lite" {
		t.Fatalf("TextModel = %q", got.TextModel)
	}
}
