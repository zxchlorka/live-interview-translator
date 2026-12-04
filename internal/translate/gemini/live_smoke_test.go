//go:build live

package gemini

import (
	"context"
	"encoding/binary"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// TestLiveSmoke sends synthesized English speech to the real API and expects
// a Russian translation. Run: GEMINI_API_KEY=... go test -tags live ./internal/translate/gemini -run TestLiveSmoke -v
func TestLiveSmoke(t *testing.T) {
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		t.Skip("GEMINI_API_KEY not set")
	}
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = "gemini-4-live-translate"
	}
	wav := filepath.Join(t.TempDir(), "in.wav")
	if err := exec.Command("say", "-o", wav, "--data-format=LEI16@16000",
		"Tell me about your experience with distributed systems.").Run(); err != nil {
		t.Skipf("say unavailable: %v", err)
	}
	raw, err := os.ReadFile(wav)
	if err != nil {
		t.Fatal(err)
	}
	raw = raw[44:] // ponytail: assumes canonical 44-byte WAV header from `say`
	pcm := make([]int16, len(raw)/2)
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(raw[2*i:]))
	}
	pcm = append(pcm, make([]int16, 16000*2)...) // 2 s of silence to close the phrase

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	tr := New(key, model)
	if err := tr.Validate(ctx); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	s, err := tr.Open(ctx, translate.Config{TargetLang: "ru", ReturnAudio: true, Voice: translate.Voice{Mode: "preset", Preset: "Kore"}})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()

	start := time.Now()
	go func() {
		for i := 0; i+1600 <= len(pcm); i += 1600 { // 100 ms chunks, real time
			if s.Send(pcm[i:i+1600]) != nil {
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
	var audio int
	for ev := range s.Events() {
		switch ev.Kind {
		case translate.EvAudio:
			if audio == 0 {
				t.Logf("first audio after %v", time.Since(start))
			}
			audio += len(ev.Audio)
		case translate.EvSourcePartial, translate.EvTargetPartial:
			t.Logf("%v partial: %q", ev.Kind, ev.Text)
		case translate.EvSourceFinal:
			t.Logf("source final: %q", ev.Text)
		case translate.EvTargetFinal:
			t.Logf("target final: %q (audio %d samples)", ev.Text, audio)
			if ev.Text == "" || audio == 0 {
				t.Fatal("empty translation or no audio")
			}
			return
		case translate.EvError:
			t.Fatalf("error: %v", ev.Err)
		}
	}
	t.Fatal("session ended without a final translation")
}
