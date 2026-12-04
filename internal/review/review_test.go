package review

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/session"
)

type fakeModel struct {
	prompts []string
	answers []string // returned in order; the last one repeats
}

func (f *fakeModel) Complete(_ context.Context, prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	i := len(f.prompts) - 1
	if i >= len(f.answers) {
		i = len(f.answers) - 1
	}
	return f.answers[i], nil
}

const okJSON = `{"summary":"Прошёл техсобес.","agreements":["Следующий этап в пятницу"],` +
	`"questions":[{"question":"Tell me about yourself","questionTranslated":"Расскажи о себе","answer":"Я бэкенд на Go"}],` +
	`"weak":[{"question":"Kafka lag?","answer":"Не помню","why":"нет конкретики","better":"Мониторили лаг консьюмера и масштабировали"}]}`

func dialogue() []session.Line {
	return []session.Line{
		{Speaker: session.Them, Original: "Tell me about yourself", Translated: "Расскажи о себе", Final: true},
		{Speaker: session.Me, Original: "Я бэкенд на Go", Translated: "I'm a Go backend engineer", Final: true},
		{Speaker: session.Them, Original: "Kafka lag?", Translated: "Лаг Kafka?", Final: true},
	}
}

func TestPromptContainsDialogue(t *testing.T) {
	m := &fakeModel{answers: []string{okJSON}}
	if _, err := Generate(context.Background(), m, dialogue(), "ru"); err != nil {
		t.Fatal(err)
	}
	p := m.prompts[0]
	i1 := strings.Index(p, "Он: Tell me about yourself")
	i2 := strings.Index(p, "Ты: Я бэкенд на Go")
	i3 := strings.Index(p, "Он: Kafka lag?")
	if i1 < 0 || i2 < 0 || i3 < 0 || !(i1 < i2 && i2 < i3) {
		t.Fatalf("dialogue missing or out of order in prompt:\n%s", p)
	}
	for _, want := range []string{`"summary"`, `"agreements"`, `"questions"`, `"weak"`, "JSON"} {
		if !strings.Contains(p, want) {
			t.Errorf("prompt lacks %s", want)
		}
	}
	if !strings.Contains(p, "ru") {
		t.Error("prompt does not name the review language")
	}
}

func TestParsesJSON(t *testing.T) {
	r, err := Generate(context.Background(), &fakeModel{answers: []string{okJSON}}, dialogue(), "ru")
	if err != nil {
		t.Fatal(err)
	}
	if r.Summary != "Прошёл техсобес." || len(r.Agreements) != 1 || r.Questions[0].QuestionTranslated != "Расскажи о себе" || r.Weak[0].Better == "" {
		t.Fatalf("review = %+v", r)
	}
}

func TestStripsCodeFences(t *testing.T) {
	r, err := Generate(context.Background(), &fakeModel{answers: []string{"```json\n" + okJSON + "\n```"}}, dialogue(), "ru")
	if err != nil || r.Summary == "" {
		t.Fatalf("r=%+v err=%v", r, err)
	}
}

func TestInvalidJSONRetriesOnce(t *testing.T) {
	m := &fakeModel{answers: []string{"Конечно! Вот разбор: ...", okJSON}}
	r, err := Generate(context.Background(), m, dialogue(), "ru")
	if err != nil || r.Summary == "" {
		t.Fatalf("r=%+v err=%v", r, err)
	}
	if len(m.prompts) != 2 || !strings.Contains(m.prompts[1], "JSON") {
		t.Fatalf("retry prompt = %v", m.prompts)
	}

	bad := &fakeModel{answers: []string{"nope"}}
	if _, err := Generate(context.Background(), bad, dialogue(), "ru"); !errors.Is(err, ErrBadJSON) {
		t.Fatalf("err = %v, want ErrBadJSON", err)
	}
	if len(bad.prompts) != 2 {
		t.Fatalf("calls = %d, want exactly one retry", len(bad.prompts))
	}
}

func TestEmptyAgreementsOK(t *testing.T) {
	r, err := Generate(context.Background(), &fakeModel{answers: []string{`{"summary":"s","questions":[],"weak":[]}`}}, dialogue(), "ru")
	if err != nil {
		t.Fatal(err)
	}
	if r.Agreements == nil || len(r.Agreements) != 0 {
		t.Fatalf("agreements = %#v, want empty non-nil", r.Agreements)
	}
}

type funcModel struct {
	prompts []string
	answer  func(prompt string) string
}

func (f *funcModel) Complete(_ context.Context, p string) (string, error) {
	f.prompts = append(f.prompts, p)
	return f.answer(p), nil
}

func TestLongTranscriptChunked(t *testing.T) {
	var lines []session.Line
	for i := 0; i < 40; i++ {
		lines = append(lines, session.Line{Speaker: session.Them, Original: strings.Repeat("q", 50), Translated: "в", Final: true})
	}
	merged := `{"summary":"merged","agreements":[],"questions":[],"weak":[]}`
	m := &funcModel{answer: func(p string) string {
		if strings.Contains(p, mergeMarker) {
			return merged
		}
		return okJSON
	}}
	r, err := generate(context.Background(), m, lines, "ru", 1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.prompts) < 3 {
		t.Fatalf("calls = %d, want several parts + a merge", len(m.prompts))
	}
	for _, p := range m.prompts[:len(m.prompts)-1] {
		if strings.Contains(p, mergeMarker) {
			t.Fatal("merge requested before all parts were reviewed")
		}
		if n := strings.Count(p, "Он: "); n == 0 || n == len(lines) {
			t.Fatalf("part has %d of %d lines", n, len(lines))
		}
	}
	last := m.prompts[len(m.prompts)-1]
	if !strings.Contains(last, mergeMarker) || !strings.Contains(last, "Прошёл техсобес.") {
		t.Fatal("last call must merge the partial reviews")
	}
	if r.Summary != "merged" {
		t.Fatalf("result = %+v, want the merge answer", r)
	}
}
