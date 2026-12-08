package gemini

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// fakePhrases translates by prefixing the language; records the prompts.
type fakePhrases struct {
	mu      sync.Mutex
	prompts []string
	delay   time.Duration
	err     error
}

func (f *fakePhrases) Plain(_ context.Context, prompt string) (string, error) {
	time.Sleep(f.delay)
	f.mu.Lock()
	f.prompts = append(f.prompts, prompt)
	f.mu.Unlock()
	if f.err != nil {
		return "", f.err
	}
	line := prompt[strings.LastIndex(prompt, "\n")+1:]
	return "RU: " + line, nil
}

func subtitlesRig(t *testing.T, ph *fakePhrases, script func(ctx context.Context, c *websocket.Conn)) (*fakeServer, translate.Session) {
	shortGap(t)
	fs, l := newFakeServer(t, script)
	l.phrases = ph
	return fs, open(t, l, translate.Config{TargetLang: "ru"})
}

// The live translate models refuse text-only output, and speech we throw
// away costs $0.0315/min. Subtitles transcribe live and translate the text.
func TestSubtitlesTranscribeThenTranslate(t *testing.T) {
	ph := &fakePhrases{}
	fs, s := subtitlesRig(t, ph, func(ctx context.Context, c *websocket.Conn) {
		delta(ctx, c, "inputTranscription", "Tell me ")
		delta(ctx, c, "inputTranscription", "about yourself.")
	})
	m := <-fs.setup
	if got := dig(m, "setup", "model"); got != "models/"+transcribeModel {
		t.Errorf("model = %v, want the transcription model", got)
	}
	if dig(m, "setup", "generationConfig", "translationConfig") != nil || dig(m, "setup", "generationConfig", "speechConfig") != nil {
		t.Errorf("transcription setup must not ask for translation or speech: %v", m)
	}
	if ev := nextEvent(t, s, translate.EvSourcePartial); ev.Text != "Tell me" {
		t.Errorf("partial = %q", ev.Text)
	}
	start := time.Now()
	if ev := nextEvent(t, s, translate.EvSourceFinal); ev.Text != "Tell me about yourself." {
		t.Errorf("source final = %q", ev.Text)
	}
	if d := time.Since(start); d > 400*time.Millisecond {
		t.Errorf("phrase closed after %v: no translation is coming, so do not wait for one", d)
	}
	if ev := nextEvent(t, s, translate.EvTargetFinal); ev.Text != "RU: Tell me about yourself." {
		t.Errorf("target final = %q", ev.Text)
	}
}

// Earlier phrases go to the translator as context; the next phrase's drafts
// never overtake the previous phrase's translation.
func TestSubtitlesOrderAndContext(t *testing.T) {
	ph := &fakePhrases{delay: 150 * time.Millisecond}
	_, s := subtitlesRig(t, ph, func(ctx context.Context, c *websocket.Conn) {
		delta(ctx, c, "inputTranscription", "We use Kafka.")
		time.Sleep(250 * time.Millisecond)
		delta(ctx, c, "inputTranscription", "How do you handle lag?")
	})
	var kinds []translate.EventKind
	for len(kinds) < 6 {
		select {
		case ev := <-s.Events():
			if ev.Kind != translate.EvSourcePartial || len(kinds) == 0 || kinds[len(kinds)-1] != translate.EvSourcePartial {
				kinds = append(kinds, ev.Kind)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("events so far %v", kinds)
		}
	}
	want := []translate.EventKind{translate.EvSourcePartial, translate.EvSourceFinal, translate.EvTargetFinal,
		translate.EvSourcePartial, translate.EvSourceFinal, translate.EvTargetFinal}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("event order %v, want %v", kinds, want)
		}
	}
	ph.mu.Lock()
	defer ph.mu.Unlock()
	if !strings.Contains(ph.prompts[1], "We use Kafka.") {
		t.Fatalf("second prompt has no context:\n%s", ph.prompts[1])
	}
}

// A failed translation keeps the original on screen.
func TestSubtitlesTranslationFailureKeepsOriginal(t *testing.T) {
	_, s := subtitlesRig(t, &fakePhrases{err: errors.New("boom")}, func(ctx context.Context, c *websocket.Conn) {
		delta(ctx, c, "inputTranscription", "Hello.")
	})
	if ev := nextEvent(t, s, translate.EvSourceFinal); ev.Text != "Hello." {
		t.Fatalf("source final = %q", ev.Text)
	}
	if ev := nextEvent(t, s, translate.EvTargetFinal); ev.Text != "" {
		t.Fatalf("target = %q, want empty", ev.Text)
	}
}
