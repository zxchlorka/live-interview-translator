// Package export turns a stored call into Markdown or a prompt for an AI chat.
package export

import (
	"fmt"
	"strings"

	"github.com/zxchlorka/live-interview-translator/internal/session"
	"github.com/zxchlorka/live-interview-translator/internal/store"
)

var months = [...]string{"января", "февраля", "марта", "апреля", "мая", "июня", "июля", "августа", "сентября", "октября", "ноября", "декабря"}

func when(c store.Call) string {
	t := c.StartedAt
	s := fmt.Sprintf("%d %s %d, %02d:%02d", t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute())
	if c.EndedAt != nil {
		s += fmt.Sprintf(" · %d мин", int(c.EndedAt.Sub(t).Minutes()))
	}
	return s
}

// ToMarkdown: title, date, review (if any), then the transcript as turns.
func ToMarkdown(c store.Call) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", c.Title, when(c))
	if r := c.Review; r != nil {
		fmt.Fprintf(&b, "## Резюме\n\n%s\n\n", r.Summary)
		if len(r.Agreements) > 0 {
			b.WriteString("## Договорённости\n\n")
			for _, a := range r.Agreements {
				fmt.Fprintf(&b, "- %s\n", a)
			}
			b.WriteString("\n")
		}
		if len(r.Questions) > 0 {
			b.WriteString("## Вопросы\n\n")
			for i, q := range r.Questions {
				fmt.Fprintf(&b, "%d. **%s**", i+1, q.Question)
				if q.QuestionTranslated != "" {
					fmt.Fprintf(&b, " (%s)", q.QuestionTranslated)
				}
				fmt.Fprintf(&b, "\n   %s\n", q.Answer)
			}
			b.WriteString("\n")
		}
		if len(r.Weak) > 0 {
			b.WriteString("## Слабые ответы\n\n")
			for _, w := range r.Weak {
				fmt.Fprintf(&b, "### %s\n\n- Ответ: %s\n- Почему слабо: %s\n- Лучше: %s\n\n", w.Question, w.Answer, w.Why, w.Better)
			}
		}
	}
	b.WriteString("## Транскрипт\n\n")
	b.WriteString(transcript(c.Lines))
	return b.String()
}

// transcript groups consecutive lines of one speaker into a turn.
func transcript(lines []session.Line) string {
	var b strings.Builder
	for i, l := range lines {
		if i == 0 || lines[i-1].Speaker != l.Speaker {
			who := "Он"
			if l.Speaker == session.Me {
				who = "Ты"
			}
			fmt.Fprintf(&b, "**%s:**\n\n", who)
		}
		fmt.Fprintf(&b, "%s\n", l.Original)
		if l.Translated != "" {
			fmt.Fprintf(&b, "> %s\n", l.Translated)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// ForAI is a ready prompt to paste into any AI chat.
func ForAI(c store.Call) string {
	return "Ниже запись моего собеседования. «Он» — интервьюер, «Ты» — я, в цитатах перевод.\n" +
		"Оцени мои ответы: где я ответил слабо, чего не хватило и как ответить лучше. " +
		"Отдельно отметь вопросы, к которым стоит подготовиться перед следующим этапом.\n\n" +
		fmt.Sprintf("Созвон: %s, %s\n\n", c.Title, when(c)) + transcript(c.Lines)
}
