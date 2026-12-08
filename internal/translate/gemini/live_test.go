package gemini

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// fakeServer accepts one Live connection, records the setup message and
// every client message after it, and runs script once setup is acknowledged.
type fakeServer struct {
	rejectText atomic.Bool // close like the real API does since Dec 2026
	setup      chan map[string]any
	msgs       chan map[string]any
	script     func(ctx context.Context, c *websocket.Conn)
}

func newFakeServer(t *testing.T, script func(ctx context.Context, c *websocket.Conn)) (*fakeServer, *Live) {
	t.Helper()
	fs := &fakeServer{setup: make(chan map[string]any, 4), msgs: make(chan map[string]any, 64), script: script}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		ctx := r.Context()
		var m map[string]any
		if err := readJSON(ctx, c, &m); err != nil {
			return
		}
		fs.setup <- m
		if mods, _ := dig(m, "setup", "generationConfig", "responseModalities").([]any); fs.rejectText.Load() && len(mods) == 1 && mods[0] == "TEXT" {
			c.Close(websocket.StatusInvalidFramePayloadData, "The requested combination of response modalities (TEXT) is not supported by the model. models/gemini-4-live-translate accep")
			return
		}
		_ = writeJSON(ctx, c, map[string]any{"setupComplete": map[string]any{}})
		go func() {
			for {
				var m map[string]any
				if err := readJSON(ctx, c, &m); err != nil {
					return
				}
				fs.msgs <- m
			}
		}()
		if fs.script != nil {
			fs.script(ctx, c)
		}
		<-ctx.Done()
	}))
	t.Cleanup(srv.Close)
	l := newLive("test-key", "gemini-4-live-translate", "ws"+strings.TrimPrefix(srv.URL, "http"), srv.URL)
	return fs, l
}

func open(t *testing.T, l *Live, c translate.Config) translate.Session {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	s, err := l.Open(ctx, c)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func nextEvent(t *testing.T, s translate.Session, kind translate.EventKind) translate.Event {
	t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case ev, ok := <-s.Events():
			if !ok {
				t.Fatalf("events closed while waiting for kind %d", kind)
			}
			if ev.Kind == kind {
				return ev
			}
		case <-timeout:
			t.Fatalf("timeout waiting for event kind %d", kind)
		}
	}
}

func dig(m map[string]any, path ...string) any {
	var cur any = m
	for _, p := range path {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[p]
	}
	return cur
}

func pcmB64(samples []int16) string {
	b := make([]byte, 2*len(samples))
	for i, s := range samples {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(s))
	}
	return base64.StdEncoding.EncodeToString(b)
}

func TestSetupMessage(t *testing.T) {
	fs, l := newFakeServer(t, nil)
	open(t, l, translate.Config{TargetLang: "en", Voice: translate.Voice{Mode: "preset", Preset: "Kore"}, ReturnAudio: true})
	m := <-fs.setup
	if got := dig(m, "setup", "model"); got != "models/gemini-4-live-translate" {
		t.Errorf("model = %v", got)
	}
	if got := dig(m, "setup", "generationConfig", "translationConfig", "targetLanguageCode"); got != "en" {
		t.Errorf("targetLanguageCode = %v", got)
	}
	if dig(m, "setup", "inputAudioTranscription") == nil || dig(m, "setup", "outputAudioTranscription") == nil {
		t.Errorf("transcription fields must be at setup top level: %v", m)
	}
	if got := dig(m, "setup", "generationConfig", "speechConfig", "voiceConfig", "prebuiltVoiceConfig", "voiceName"); got != "Kore" {
		t.Errorf("voiceName = %v", got)
	}

	fs2, l2 := newFakeServer(t, nil)
	open(t, l2, translate.Config{TargetLang: "en", Voice: translate.Voice{Mode: "echo"}, ReturnAudio: true})
	m2 := <-fs2.setup
	if dig(m2, "setup", "generationConfig", "speechConfig") != nil {
		t.Errorf("echo voice must not send speechConfig: %v", m2)
	}
}

func TestSendsBase64PCM(t *testing.T) {
	fs, l := newFakeServer(t, nil)
	s := open(t, l, translate.Config{TargetLang: "en"})
	<-fs.setup
	in := []int16{1, -2, 32767, -32768}
	if err := s.Send(in); err != nil {
		t.Fatalf("Send: %v", err)
	}
	select {
	case m := <-fs.msgs:
		if got := dig(m, "realtimeInput", "audio", "mimeType"); got != "audio/pcm;rate=16000" {
			t.Errorf("mimeType = %v", got)
		}
		if got := dig(m, "realtimeInput", "audio", "data"); got != pcmB64(in) {
			t.Errorf("data = %v, want %v", got, pcmB64(in))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no audio message")
	}
}

func TestMapsTranscriptions(t *testing.T) {
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"inputTranscription": map[string]any{"text": "Tell me "}}})
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"inputTranscription": map[string]any{"text": "about yourself"}}})
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"outputTranscription": map[string]any{"text": "Расскажите о себе"}}})
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"turnComplete": true}})
	})
	s := open(t, l, translate.Config{TargetLang: "ru"})
	if ev := nextEvent(t, s, translate.EvSourcePartial); ev.Text != "Tell me" {
		t.Errorf("first partial = %q", ev.Text)
	}
	if ev := nextEvent(t, s, translate.EvSourceFinal); ev.Text != "Tell me about yourself" {
		t.Errorf("source final = %q", ev.Text)
	}
	if ev := nextEvent(t, s, translate.EvTargetFinal); ev.Text != "Расскажите о себе" {
		t.Errorf("target final = %q", ev.Text)
	}
}

func TestMapsAudio(t *testing.T) {
	want := []int16{100, -100, 2000}
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"modelTurn": map[string]any{"parts": []any{
			map[string]any{"inlineData": map[string]any{"mimeType": "audio/pcm;rate=24000", "data": pcmB64(want)}},
		}}}})
	})
	s := open(t, l, translate.Config{TargetLang: "en", ReturnAudio: true})
	ev := nextEvent(t, s, translate.EvAudio)
	if len(ev.Audio) != len(want) {
		t.Fatalf("audio = %v", ev.Audio)
	}
	for i := range want {
		if ev.Audio[i] != want[i] {
			t.Fatalf("audio = %v, want %v", ev.Audio, want)
		}
	}
	if s.OutputRate() != 24000 {
		t.Errorf("OutputRate = %d", s.OutputRate())
	}
}

func TestAuthErrorMapped(t *testing.T) {
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		c.Close(websocket.StatusPolicyViolation, "API key not valid. Please pass a valid API key.")
	})
	s := open(t, l, translate.Config{TargetLang: "en"})
	ev := nextEvent(t, s, translate.EvError)
	if !errors.Is(ev.Err, translate.ErrAuth) {
		t.Fatalf("err = %v, want ErrAuth", ev.Err)
	}
}

func TestQuotaErrorMapped(t *testing.T) {
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		c.Close(websocket.StatusTryAgainLater, "You exceeded your current quota (RESOURCE_EXHAUSTED)")
	})
	s := open(t, l, translate.Config{TargetLang: "en"})
	ev := nextEvent(t, s, translate.EvError)
	if !errors.Is(ev.Err, translate.ErrQuota) {
		t.Fatalf("err = %v, want ErrQuota", ev.Err)
	}
}

func TestPlainCloseEmitsClosed(t *testing.T) {
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		c.Close(websocket.StatusNormalClosure, "session expired")
	})
	s := open(t, l, translate.Config{TargetLang: "en"})
	nextEvent(t, s, translate.EvClosed)
}

func TestNoAudioWhenReturnAudioFalse(t *testing.T) {
	_, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"modelTurn": map[string]any{"parts": []any{
			map[string]any{"inlineData": map[string]any{"mimeType": "audio/pcm;rate=24000", "data": pcmB64([]int16{1, 2, 3})}},
		}}}})
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"outputTranscription": map[string]any{"text": "x"}}})
	})
	s := open(t, l, translate.Config{TargetLang: "ru", ReturnAudio: false})
	timeout := time.After(3 * time.Second)
	for {
		select {
		case ev := <-s.Events():
			if ev.Kind == translate.EvAudio {
				t.Fatal("got EvAudio with ReturnAudio=false")
			}
			if ev.Kind == translate.EvTargetPartial {
				return
			}
		case <-timeout:
			t.Fatal("timeout")
		}
	}
}

func TestValidate(t *testing.T) {
	cases := []struct {
		code int
		want error
	}{{200, nil}, {400, translate.ErrAuth}, {403, translate.ErrAuth}, {429, translate.ErrQuota}}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Query().Get("key") != "test-key" && r.Header.Get("x-goog-api-key") != "test-key" {
				t.Errorf("key not passed")
			}
			w.WriteHeader(tc.code)
		}))
		l := newLive("test-key", "m", "", srv.URL)
		err := l.Validate(context.Background())
		srv.Close()
		if tc.want == nil && err != nil || tc.want != nil && !errors.Is(err, tc.want) {
			t.Errorf("code %d: err = %v, want %v", tc.code, err, tc.want)
		}
	}
}

// Subtitles need no synthesized speech: asking for TEXT cuts the costly
// audio output (verified on the real API: 0 audio messages, text transcripts).
func TestSubtitlesAskForTextOnly(t *testing.T) {
	fs, l := newFakeServer(t, nil)
	open(t, l, translate.Config{TargetLang: "ru", Voice: translate.Voice{Mode: "preset", Preset: "Kore"}})
	m := <-fs.setup
	mods, _ := dig(m, "setup", "generationConfig", "responseModalities").([]any)
	if len(mods) != 1 || mods[0] != "TEXT" {
		t.Errorf("responseModalities = %v, want [TEXT]", mods)
	}
	if dig(m, "setup", "generationConfig", "speechConfig") != nil {
		t.Error("text-only session must not configure a voice")
	}

	fs2, l2 := newFakeServer(t, nil)
	open(t, l2, translate.Config{TargetLang: "en", ReturnAudio: true})
	mods2, _ := dig(<-fs2.setup, "setup", "generationConfig", "responseModalities").([]any)
	if len(mods2) != 1 || mods2[0] != "AUDIO" {
		t.Errorf("voice session modalities = %v, want [AUDIO]", mods2)
	}
}

// The real API stopped accepting TEXT for live translate (seen 2026-12-08):
// subtitles fall back to AUDIO, drop the audio, and stop asking for TEXT.
func TestSubtitlesFallBackToAudio(t *testing.T) {
	t.Cleanup(func() { textRejected.Store(false) })
	fs, l := newFakeServer(t, func(ctx context.Context, c *websocket.Conn) {
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"modelTurn": map[string]any{
			"parts": []any{map[string]any{"inlineData": map[string]any{"mimeType": "audio/pcm", "data": "AQACAA=="}}}}}})
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"outputTranscription": map[string]any{"text": "Привет."}}})
		writeJSON(ctx, c, map[string]any{"serverContent": map[string]any{"turnComplete": true}})
	})
	fs.rejectText.Store(true)
	s := open(t, l, translate.Config{TargetLang: "ru"})
	mods := func() any { return dig(<-fs.setup, "setup", "generationConfig", "responseModalities") }
	if m := mods(); m.([]any)[0] != "TEXT" {
		t.Fatalf("first try = %v, want TEXT", m)
	}
	if m := mods(); m.([]any)[0] != "AUDIO" {
		t.Fatalf("retry = %v, want AUDIO", m)
	}
	for ev := range s.Events() {
		if ev.Kind == translate.EvAudio {
			t.Fatal("subtitles session passed audio on")
		}
		if ev.Kind == translate.EvTargetFinal {
			break
		}
	}
	open(t, l, translate.Config{TargetLang: "ru"})
	if m := mods(); m.([]any)[0] != "AUDIO" {
		t.Fatalf("next session asked for %v again", m)
	}
}
