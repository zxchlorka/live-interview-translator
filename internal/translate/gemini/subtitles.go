package gemini

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// Subtitles of the other side: the live translate models refuse text-only
// output (Dec 2026), and their speech, which subtitles throw away, costs
// $0.0315/min. So a live transcription session writes down the speech
// (~$0.009/min), and a cheap text model translates each finished phrase.
const (
	transcribeModel   = "gemini-3.5-transcribe-live"
	subtitleTextModel = "gemini-3.5-flash-lite"
	contextPhrases    = 3 // earlier phrases sent along for a consistent translation
	translateTimeout  = 5 * time.Second
)

type phraseModel interface {
	Plain(ctx context.Context, prompt string) (string, error)
}

func transcribeSetup() map[string]any {
	return map[string]any{"setup": map[string]any{
		"model":                   "models/" + transcribeModel,
		"inputAudioTranscription": map[string]any{},
		"generationConfig":        map[string]any{"responseModalities": []string{"TEXT"}},
	}}
}

type subtitles struct {
	inner   *session
	phrases phraseModel
	lang    string
	events  chan translate.Event
	ctx     context.Context
	cancel  context.CancelFunc
}

func newSubtitles(inner *session, ph phraseModel, lang string) *subtitles {
	ctx, cancel := context.WithCancel(context.Background())
	s := &subtitles{inner: inner, phrases: ph, lang: lang, events: make(chan translate.Event, 256), ctx: ctx, cancel: cancel}
	go s.run()
	return s
}

func (s *subtitles) Send(pcm []int16) error         { return s.inner.Send(pcm) }
func (s *subtitles) Events() <-chan translate.Event { return s.events }
func (s *subtitles) OutputRate() int                { return s.inner.OutputRate() }
func (s *subtitles) Close() error                   { s.cancel(); return s.inner.Close() }

// run handles events one by one: the next phrase waits while the previous one
// is translated, so its drafts never land in the previous line.
func (s *subtitles) run() {
	defer close(s.events)
	var said []string
	for ev := range s.inner.Events() {
		switch ev.Kind {
		case translate.EvTargetPartial, translate.EvTargetFinal, translate.EvAudio:
			continue
		case translate.EvSourceFinal:
			tr := s.translate(said, ev.Text)
			if !s.emit(ev) || !s.emit(translate.Event{Kind: translate.EvTargetFinal, Text: tr}) {
				return
			}
			said = append(said, ev.Text)
			if len(said) > contextPhrases {
				said = said[1:]
			}
		default:
			if !s.emit(ev) {
				return
			}
		}
	}
}

// translate returns "" on failure: the original stays on screen alone.
func (s *subtitles) translate(said []string, phrase string) string {
	if phrase == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(s.ctx, translateTimeout)
	defer cancel()
	var b strings.Builder
	fmt.Fprintf(&b, "You translate live subtitles of a job interview call into the language with code %q.\n", s.lang)
	b.WriteString("Translate only the last line. Output only its translation: no quotes, no notes, no answers to questions.\n")
	if len(said) > 0 {
		b.WriteString("Earlier lines, for context only:\n" + strings.Join(said, "\n") + "\n")
	}
	b.WriteString("Last line:\n" + phrase)
	out, err := s.phrases.Plain(ctx, b.String())
	if err != nil {
		log.Printf("subtitles: translate: %v", err)
		return ""
	}
	return out
}

func (s *subtitles) emit(ev translate.Event) bool {
	select {
	case s.events <- ev:
		return true
	case <-s.ctx.Done():
		return false
	}
}
