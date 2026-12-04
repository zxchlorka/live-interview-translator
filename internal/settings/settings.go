// Package settings stores user preferences as JSON in the app config dir.
// API keys live in keystore, never here.
package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

type VoiceMode string

const (
	VoicePreset VoiceMode = "preset"
	VoiceEcho   VoiceMode = "echo"
)

type SpeechMode string

const (
	SpeechAlways   SpeechMode = "always"
	SpeechHotkey   SpeechMode = "hotkey"
	SpeechPrompter SpeechMode = "prompter"
)

type Settings struct {
	Provider           string     `json:"provider"`
	Model              string     `json:"model"`
	TextModel          string     `json:"textModel"`
	MyLang             string     `json:"myLang"`
	TheirLang          string     `json:"theirLang"`
	SpeechMode         SpeechMode `json:"speechMode"`
	VoiceMode          VoiceMode  `json:"voiceMode"`
	VoicePreset        string     `json:"voicePreset"`
	Hotkey             string     `json:"hotkey"`
	MicID              string     `json:"micId"`
	SourceID           string     `json:"sourceId"` // "" = all system audio
	VirtualMicID       string     `json:"virtualMicId"`
	DefaultMicFallback bool       `json:"defaultMicFallback"`
	UILang             string     `json:"uiLang"`
}

const fileName = "settings.json"

func Default() Settings {
	hk := "Option+Space"
	if runtime.GOOS == "windows" {
		hk = "Ctrl+Shift+Space"
	}
	return Settings{
		Provider:    "gemini",
		Model:       "gemini-4-live-translate",
		TextModel:   "gemini-3.5-flash-lite", // stable, cheap: ~2¢ per hour-long review
		MyLang:      "ru",
		TheirLang:   "en",
		SpeechMode:  SpeechAlways,
		VoiceMode:   VoicePreset,
		VoicePreset: "Kore",
		Hotkey:      hk,
		UILang:      "ru",
	}
}

// Dir is the default settings directory: <UserConfigDir>/interp.
func Dir() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "interp"), nil
}

// Load reads settings from dir. A missing file yields Default() and no error.
// Fields absent from the file keep their default values.
func Load(dir string) (Settings, error) {
	s := Default()
	b, err := os.ReadFile(filepath.Join(dir, fileName))
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(b, &s)
	if s.TextModel == "gemini-2.5-flash" { // deprecated; Google reroutes it here anyway
		s.TextModel = "gemini-3.5-flash-lite"
	}
	return s, err
}

// Save writes settings atomically (temp file + rename).
func Save(dir string, s Settings) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, fileName+".*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, fileName))
}
