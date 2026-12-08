package gemini

import (
	"context"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

func shortGap(t *testing.T) {
	old := phraseGap
	phraseGap = 100 * time.Millisecond
	t.Cleanup(func() { phraseGap = old })
}

func delta(ctx context.Context, c *websocket.Conn, field, text string) {
	writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{field: map[string]any{"text": text}}})
}

// Live translate never sends turnComplete in continuous mode (seen on the
// real API): a pause in transcription must close the phrase.
func TestPauseFinalizesPhrase(t *testing.T) {
	shortGap(t)
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		delta(ctx, c, "inputTranscription", "Tell me about yourself.")
		delta(ctx, c, "outputTranscription", "Расскажи о себе.")
		time.Sleep(300 * time.Millisecond) // speaker pauses
		delta(ctx, c, "inputTranscription", "Next question.")
		delta(ctx, c, "outputTranscription", "Следующий вопрос.")
	})
	s := open(t, l, translate.Config{TargetLang: "ru", ReturnAudio: true})
	if ev := nextEvent(t, s, translate.EvSourceFinal); ev.Text != "Tell me about yourself." {
		t.Fatalf("first final = %q", ev.Text)
	}
	if ev := nextEvent(t, s, translate.EvTargetFinal); ev.Text != "Расскажи о себе." {
		t.Fatalf("first target = %q", ev.Text)
	}
	if ev := nextEvent(t, s, translate.EvSourceFinal); ev.Text != "Next question." {
		t.Fatalf("second final = %q (phrases not split or text duplicated)", ev.Text)
	}
}

// The translation lags the speaker: a pause before it starts must not split
// the phrase into "source without translation" + "translation without source".
func TestPauseWaitsForLateTranslation(t *testing.T) {
	shortGap(t)
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		delta(ctx, c, "inputTranscription", "How do you handle Kafka lag?")
		time.Sleep(150 * time.Millisecond) // > gap, translation still coming
		delta(ctx, c, "outputTranscription", "Как ты справляешься с лагом Kafka?")
	})
	s := open(t, l, translate.Config{TargetLang: "ru", ReturnAudio: true})
	nextEvent(t, s, translate.EvSourceFinal)
	if ev := nextEvent(t, s, translate.EvTargetFinal); ev.Text != "Как ты справляешься с лагом Kafka?" {
		t.Fatalf("target final = %q", ev.Text)
	}
}

// The real server keeps sending usageMetadata and audio after the text ends:
// only new transcription text counts as "still speaking".
func TestPauseIgnoresNonTextMessages(t *testing.T) {
	shortGap(t)
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		delta(ctx, c, "inputTranscription", "Hello.")
		delta(ctx, c, "outputTranscription", "Привет.")
		for i := 0; i < 20; i++ {
			writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{}, "usageMetadata": map[string]any{"totalTokenCount": 25}})
			time.Sleep(30 * time.Millisecond)
		}
	})
	s := open(t, l, translate.Config{TargetLang: "ru", ReturnAudio: true})
	start := time.Now()
	nextEvent(t, s, translate.EvTargetFinal)
	if d := time.Since(start); d > 450*time.Millisecond {
		t.Fatalf("phrase closed after %v: metadata kept it open", d)
	}
}
