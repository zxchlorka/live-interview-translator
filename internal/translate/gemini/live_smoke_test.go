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

	"github.com/zxchlorka/live-interview-translator/internal/keystore"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// liveKey: GEMINI_API_KEY, else the key the app saved in the keychain.
func liveKey(t *testing.T) (key, model string) {
	key = os.Getenv("GEMINI_API_KEY")
	if key == "" {
		var err error
		if key, err = keystore.Get("gemini"); err != nil {
			t.Skipf("no key: set GEMINI_API_KEY or save one in the app (%v)", err)
		}
	}
	model = os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = "gemini-4-live-translate"
	}
	return key, model
}

// speech is synthesized English, 16 kHz mono, followed by 2 s of silence.
func speech(t *testing.T) []int16 {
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
	return append(pcm, make([]int16, 16000*2)...) // 2 s of silence to close the phrase
}

func sendRealtime(s translate.Session, pcm []int16) {
	for i := 0; i+1600 <= len(pcm); i += 1600 { // 100 ms chunks, real time
		if s.Send(pcm[i:i+1600]) != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestLiveSmoke sends synthesized English speech to the real API and expects
// a Russian translation. Run: go test -tags live ./internal/translate/gemini -run TestLive -v
func TestLiveSmoke(t *testing.T) {
	key, model := liveKey(t)
	pcm := speech(t)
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
	go sendRealtime(s, pcm)
	var audio int
	for {
		var ev translate.Event
		select {
		case <-ctx.Done():
			t.Fatal("no final translation within 60 s")
		case e, ok := <-s.Events():
			if !ok {
				t.Fatal("session ended without a final translation")
			}
			ev = e
		}
		switch ev.Kind {
		case translate.EvAudio:
			if audio == 0 {
				t.Logf("first audio after %v", time.Since(start))
			}
			audio += len(ev.Audio)
		case translate.EvSourcePartial, translate.EvTargetPartial:
			t.Logf("%v partial: %q", ev.Kind, ev.Text)
		case translate.EvSourceFinal:
			t.Logf("source final after %v: %q", time.Since(start), ev.Text)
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
}

// TestLiveSubtitles: a text-only session (as for the other side's speech)
// gets a final translation and no audio.
func TestLiveSubtitles(t *testing.T) {
	key, model := liveKey(t)
	pcm := speech(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	s, err := New(key, model).Open(ctx, translate.Config{TargetLang: "ru"})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	start := time.Now()
	go sendRealtime(s, pcm)
	for {
		select {
		case <-ctx.Done():
			t.Fatal("no final translation within 60 s")
		case ev, ok := <-s.Events():
			if !ok {
				t.Fatal("session ended")
			}
			switch ev.Kind {
			case translate.EvAudio:
				t.Fatal("text-only session returned audio")
			case translate.EvError:
				t.Fatalf("error: %v", ev.Err)
			case translate.EvTargetFinal:
				t.Logf("target final after %v: %q", time.Since(start), ev.Text)
				if ev.Text == "" {
					t.Fatal("empty translation")
				}
				return
			}
		}
	}
}

// TestLiveTailSilence: the model translates the last words only after it hears
// silence. Speech cut right at the end (as the speech detector did) loses them.
func TestLiveTailSilence(t *testing.T) {
	key, model := liveKey(t)
	full := speech(t)
	voice := full[:len(full)-16000*2]
	for _, c := range []struct {
		name    string
		silence int
	}{{"no silence", 0}, {"1.5 s silence", 24000}} {
		t.Run(c.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
			defer cancel()
			s, err := New(key, model).Open(ctx, translate.Config{TargetLang: "ru", ReturnAudio: true})
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			defer s.Close()
			go sendRealtime(s, append(append([]int16(nil), voice...), make([]int16, c.silence)...))
			var src, dst string
			for {
				select {
				case <-ctx.Done():
					t.Logf("RESULT %s: source %q | target %q", c.name, src, dst)
					return
				case ev, ok := <-s.Events():
					if !ok {
						return
					}
					switch ev.Kind {
					case translate.EvSourcePartial, translate.EvSourceFinal:
						src = ev.Text
					case translate.EvTargetPartial, translate.EvTargetFinal:
						dst = ev.Text
					}
				}
			}
		})
	}
}
