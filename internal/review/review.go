// Package review turns a call transcript into a post-call review.
package review

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/zxchlorka/live-interview-translator/internal/session"
)

type QA struct {
	Question           string `json:"question"`
	QuestionTranslated string `json:"questionTranslated"`
	Answer             string `json:"answer"`
}

type Weak struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Why      string `json:"why"`
	Better   string `json:"better"`
}

type Review struct {
	Summary    string   `json:"summary"`    // 3–5 lines
	Agreements []string `json:"agreements"` // next step, dates, who sends what; empty if none
	Questions  []QA     `json:"questions"`
	Weak       []Weak   `json:"weak"`
}

// TextModel is any LLM that answers a prompt with text.
type TextModel interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

var ErrBadJSON = errors.New("review: model did not return valid JSON")

// maxChars bounds one prompt's transcript; longer calls are reviewed in
// parts and merged. An hour of talk is ~150k characters, well under it.
const maxChars = 400_000

const mergeMarker = "ОБЪЕДИНИ РАЗБОРЫ"

func instructions(myLang string) string {
	return `Ты разбираешь запись созвона (часто это собеседование). "Он" — собеседник, "Ты" — пользователь.
Пиши разбор на языке с кодом "` + myLang + `". Верни только JSON без пояснений, строго по схеме:
{
  "summary": "резюме созвона в 3–5 строк",
  "agreements": ["договорённости: следующий этап, сроки, кто что пришлёт; пустой массив, если их не было"],
  "questions": [{"question": "вопрос собеседника в оригинале", "questionTranslated": "он же в переводе", "answer": "суть ответа пользователя"}],
  "weak": [{"question": "вопрос", "answer": "что ответил пользователь", "why": "почему ответ слабый", "better": "как ответить лучше"}]
}
`
}

func transcript(lines []session.Line) string {
	var b strings.Builder
	for _, l := range lines {
		who := "Он"
		if l.Speaker == session.Me {
			who = "Ты"
		}
		b.WriteString(who + ": " + l.Original)
		if l.Translated != "" {
			b.WriteString(" (" + l.Translated + ")")
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Generate reviews a call in myLang. Long transcripts are split and merged.
func Generate(ctx context.Context, m TextModel, lines []session.Line, myLang string) (Review, error) {
	return generate(ctx, m, lines, myLang, maxChars)
}

func generate(ctx context.Context, m TextModel, lines []session.Line, myLang string, limit int) (Review, error) {
	parts := split(lines, limit)
	if len(parts) == 1 {
		return ask(ctx, m, instructions(myLang)+"\nЗапись:\n"+parts[0])
	}
	var partial []Review
	for i, p := range parts {
		r, err := ask(ctx, m, instructions(myLang)+fmt.Sprintf("\nЭто часть %d из %d записи.\nЗапись:\n%s", i+1, len(parts), p))
		if err != nil {
			return Review{}, err
		}
		partial = append(partial, r)
	}
	js, _ := json.Marshal(partial)
	return ask(ctx, m, instructions(myLang)+"\n"+mergeMarker+": ниже разборы частей одного созвона по порядку. "+
		"Сведи их в один разбор по той же схеме, без повторов.\n"+string(js))
}

// split cuts the transcript at line boundaries into pieces of at most limit chars.
func split(lines []session.Line, limit int) []string {
	var parts []string
	var b strings.Builder
	for _, l := range lines {
		s := transcript([]session.Line{l})
		if b.Len() > 0 && b.Len()+len(s) > limit {
			parts = append(parts, b.String())
			b.Reset()
		}
		b.WriteString(s)
	}
	if b.Len() > 0 || len(parts) == 0 {
		parts = append(parts, b.String())
	}
	return parts
}

// ask calls the model and parses its JSON, asking once more to fix bad JSON.
func ask(ctx context.Context, m TextModel, prompt string) (Review, error) {
	out, err := m.Complete(ctx, prompt)
	if err != nil {
		return Review{}, err
	}
	if r, err := parse(out); err == nil {
		return r, nil
	}
	out, err = m.Complete(ctx, prompt+"\n\nТвой прошлый ответ не был валидным JSON по схеме. Верни только JSON. Прошлый ответ:\n"+out)
	if err != nil {
		return Review{}, err
	}
	return parse(out)
}

func parse(s string) (Review, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	var r Review
	if err := json.Unmarshal([]byte(strings.TrimSpace(s)), &r); err != nil {
		return Review{}, fmt.Errorf("%w: %v", ErrBadJSON, err)
	}
	if r.Summary == "" {
		return Review{}, fmt.Errorf("%w: empty summary", ErrBadJSON)
	}
	if r.Agreements == nil {
		r.Agreements = []string{}
	}
	if r.Questions == nil {
		r.Questions = []QA{}
	}
	if r.Weak == nil {
		r.Weak = []Weak{}
	}
	return r, nil
}
