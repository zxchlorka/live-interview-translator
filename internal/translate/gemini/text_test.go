package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

func TestTextComplete(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models/gemini-2.5-flash:generateContent" || r.Header.Get("x-goog-api-key") != "k" {
			t.Errorf("path=%s key=%q", r.URL.Path, r.Header.Get("x-goog-api-key"))
		}
		json.NewDecoder(r.Body).Decode(&got)
		w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{\"a\":"},{"text":"1}"}]}}]}`))
	}))
	defer srv.Close()
	out, err := newText("k", "gemini-2.5-flash", srv.URL).Complete(context.Background(), "hi")
	if err != nil || out != `{"a":1}` {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if dig(got, "generationConfig", "responseMimeType") != "application/json" {
		t.Errorf("request = %v", got)
	}
}

func TestTextErrors(t *testing.T) {
	for code, want := range map[int]error{403: translate.ErrAuth, 429: translate.ErrQuota} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		_, err := newText("k", "m", srv.URL).Complete(context.Background(), "hi")
		srv.Close()
		if !errors.Is(err, want) {
			t.Errorf("%d: err = %v", code, err)
		}
	}
}
