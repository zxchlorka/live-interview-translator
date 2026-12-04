// Package review turns a call transcript into a post-call review.
package review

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
