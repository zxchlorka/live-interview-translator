package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

// Text is the plain generateContent client used for post-call reviews.
type Text struct{ apiKey, model, rest string }

func NewText(apiKey, model string) *Text { return newText(apiKey, model, restEndpoint) }

func newText(apiKey, model, rest string) *Text { return &Text{apiKey, model, rest} }

// Complete asks for a JSON answer (reviews).
func (t *Text) Complete(ctx context.Context, prompt string) (string, error) {
	return t.generate(ctx, prompt, map[string]any{"responseMimeType": "application/json"})
}

// Plain asks for a plain-text answer (subtitle translation).
func (t *Text) Plain(ctx context.Context, prompt string) (string, error) {
	s, err := t.generate(ctx, prompt, map[string]any{})
	return strings.TrimSpace(s), err
}

func (t *Text) generate(ctx context.Context, prompt string, gen map[string]any) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"parts": []any{map[string]any{"text": prompt}}}},
		"generationConfig": gen,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.rest+"/v1beta/models/"+t.model+":generateContent", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-goog-api-key", t.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if err := statusErr(resp.StatusCode); err != nil {
		return "", err
	}
	var r struct {
		Candidates []struct {
			Content struct {
				Parts []struct{ Text string } `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	if len(r.Candidates) == 0 {
		return "", errors.New("gemini: empty response")
	}
	var b strings.Builder
	for _, p := range r.Candidates[0].Content.Parts {
		b.WriteString(p.Text)
	}
	return b.String(), nil
}
