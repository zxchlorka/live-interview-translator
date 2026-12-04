package export

import (
	"flag"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/review"
	"github.com/zxchlorka/live-interview-translator/internal/session"
	"github.com/zxchlorka/live-interview-translator/internal/store"
)

var update = flag.Bool("update", false, "rewrite golden files")

func call(withReview bool) store.Call {
	start := time.Date(2026, 12, 4, 14, 30, 0, 0, time.UTC)
	end := start.Add(42 * time.Minute)
	c := store.Call{ID: "c1", Title: "Техсобес · Backend Go", StartedAt: start, EndedAt: &end, Lines: []session.Line{
		{Speaker: session.Them, Original: "Tell me about yourself.", Translated: "Расскажи о себе.", Final: true, At: start.Add(time.Minute)},
		{Speaker: session.Me, Original: "Я бэкенд-разработчик на Go.", Translated: "I'm a Go backend developer.", Final: true, At: start.Add(2 * time.Minute)},
		{Speaker: session.Me, Original: "Пять лет опыта.", Translated: "Five years of experience.", Final: true, At: start.Add(3 * time.Minute)},
		{Speaker: session.Them, Original: "How do you handle Kafka lag?", Translated: "Как ты справляешься с лагом Kafka?", Final: true, At: start.Add(5 * time.Minute)},
	}}
	if withReview {
		c.Review = &review.Review{
			Summary:    "Техсобес на позицию Backend Go.\nОбсудили опыт и Kafka.",
			Agreements: []string{"Следующий этап — в пятницу"},
			Questions:  []review.QA{{Question: "Tell me about yourself.", QuestionTranslated: "Расскажи о себе.", Answer: "Go, пять лет"}},
			Weak:       []review.Weak{{Question: "How do you handle Kafka lag?", Answer: "Не ответил", Why: "Нет конкретики", Better: "Мониторинг лага и масштабирование консьюмеров"}},
		}
	} else {
		c.EndedAt = nil
	}
	return c
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	p := filepath.Join("testdata", name)
	if *update {
		os.WriteFile(p, []byte(got), 0o644)
	}
	want, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("%s differs:\n--- got\n%s\n--- want\n%s", name, got, want)
	}
}

func TestMarkdownGolden(t *testing.T)        { golden(t, "call.md", ToMarkdown(call(true))) }
func TestForAIGolden(t *testing.T)           { golden(t, "for_ai.txt", ForAI(call(true))) }
func TestMarkdownWithoutReview(t *testing.T) { golden(t, "call_no_review.md", ToMarkdown(call(false))) }
