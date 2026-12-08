// Package gemini implements translate.Translator over the Gemini Live API
// (BidiGenerateContent WebSocket) with a live-translate model.
package gemini

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

const (
	wsEndpoint   = "wss://generativelanguage.googleapis.com/ws/google.ai.generativelanguage.v1beta.GenerativeService.BidiGenerateContent"
	restEndpoint = "https://generativelanguage.googleapis.com"
	outputRate   = 24000
)

// A dropped link often sends no TCP reset: without these the session would
// look "live" for minutes while nothing arrives. Vars so tests can shorten them.
var (
	pingEvery        = 5 * time.Second
	pingTimeout      = 5 * time.Second
	handshakeTimeout = 10 * time.Second
	writeTimeout     = 5 * time.Second
	// Live translate streams continuously and sends no turnComplete (seen on
	// the real API), so a pause in transcription closes the phrase.
	phraseGap = 1200 * time.Millisecond
)

// lateTranslation: how many gaps to wait for a translation that has not
// started yet before closing the phrase without it.
const lateTranslation = 3

type Live struct {
	apiKey, model string
	ws, rest      string
}

func New(apiKey, model string) translate.Translator {
	return newLive(apiKey, model, wsEndpoint, restEndpoint)
}

func newLive(apiKey, model, ws, rest string) *Live {
	return &Live{apiKey: apiKey, model: model, ws: ws, rest: rest}
}

func (l *Live) Name() string { return "gemini" }

// Validate checks the key with a cheap REST call (list models).
func (l *Live) Validate(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, l.rest+"/v1beta/models?pageSize=1", nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-goog-api-key", l.apiKey)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return statusErr(resp.StatusCode)
}

func statusErr(code int) error {
	switch {
	case code < 300:
		return nil
	case code == 400 || code == 401 || code == 403:
		return translate.ErrAuth
	case code == 429:
		return translate.ErrQuota
	default:
		return fmt.Errorf("gemini: http %d", code)
	}
}

func (l *Live) Open(ctx context.Context, c translate.Config) (translate.Session, error) {
	ctx, cancelHS := context.WithTimeout(ctx, handshakeTimeout)
	defer cancelHS()
	text := !c.ReturnAudio && !textRejected.Load()
	conn, err := l.handshake(ctx, c, text)
	if text && errors.Is(err, errTextRejected) {
		textRejected.Store(true)
		conn, err = l.handshake(ctx, c, false)
	}
	if err != nil {
		return nil, err
	}
	sctx, cancel := context.WithCancel(context.Background())
	s := &session{conn: conn, cfg: c, writeTimeout: writeTimeout, gap: phraseGap, events: make(chan translate.Event, 256), ctx: sctx, cancel: cancel}
	go s.readLoop()
	go s.pingLoop(pingEvery, pingTimeout)
	return s, nil
}

// textRejected: the model refused a TEXT-only session (the API stopped
// allowing it in Dec 2026). Subtitles then ask for AUDIO and drop the audio,
// until the app restarts and tries TEXT again.
var textRejected atomic.Bool

var errTextRejected = errors.New("gemini: TEXT-only output not supported")

func (l *Live) handshake(ctx context.Context, c translate.Config, text bool) (*websocket.Conn, error) {
	// The key goes in a header, so the URL is safe to appear in errors.
	conn, resp, err := websocket.Dial(ctx, l.ws, &websocket.DialOptions{
		HTTPHeader: http.Header{"x-goog-api-key": {l.apiKey}},
	})
	if err != nil {
		if resp != nil {
			if se := statusErr(resp.StatusCode); se != nil {
				return nil, se
			}
		}
		return nil, fmt.Errorf("gemini: dial: %w", err)
	}
	conn.SetReadLimit(8 << 20)
	if err := writeJSON(ctx, conn, setupMessage(l.model, c, text)); err != nil {
		conn.CloseNow()
		return nil, err
	}
	var first serverMsg
	if err := readJSON(ctx, conn, &first); err != nil {
		conn.CloseNow()
		var ce websocket.CloseError
		if text && errors.As(err, &ce) && strings.Contains(strings.ToLower(ce.Reason), "modalit") {
			return nil, errTextRejected
		}
		return nil, closeErr(err)
	}
	if first.SetupComplete == nil {
		conn.CloseNow()
		return nil, fmt.Errorf("gemini: expected setupComplete")
	}
	return conn, nil
}

// pingLoop drops the connection when the peer stops answering; readLoop
// then reports EvClosed and the pipeline reconnects.
func (s *session) pingLoop(every, timeout time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-t.C:
		}
		ctx, cancel := context.WithTimeout(s.ctx, timeout)
		err := s.conn.Ping(ctx)
		cancel()
		if err != nil && s.ctx.Err() == nil {
			s.conn.CloseNow()
			return
		}
	}
}

// setupMessage: text asks for TEXT only. Subtitles need no speech, and TEXT
// skips the synthesized speech, the most expensive part of the output.
func setupMessage(model string, c translate.Config, text bool) map[string]any {
	mod := "AUDIO"
	if text {
		mod = "TEXT"
	}
	gen := map[string]any{
		"responseModalities": []string{mod},
		"translationConfig":  map[string]any{"targetLanguageCode": c.TargetLang},
	}
	// No speechConfig = instant voice replication ("echo").
	if c.ReturnAudio && c.Voice.Mode == "preset" && c.Voice.Preset != "" {
		gen["speechConfig"] = map[string]any{"voiceConfig": map[string]any{
			"prebuiltVoiceConfig": map[string]any{"voiceName": c.Voice.Preset},
		}}
	}
	return map[string]any{"setup": map[string]any{
		"model":                    "models/" + strings.TrimPrefix(model, "models/"),
		"inputAudioTranscription":  map[string]any{},
		"outputAudioTranscription": map[string]any{},
		"generationConfig":         gen,
	}}
}

type serverMsg struct {
	SetupComplete *struct{} `json:"setupComplete"`
	ServerContent *struct {
		ModelTurn *struct {
			Parts []struct {
				InlineData *struct {
					Data string `json:"data"`
				} `json:"inlineData"`
			} `json:"parts"`
		} `json:"modelTurn"`
		InputTranscription  *struct{ Text string } `json:"inputTranscription"`
		OutputTranscription *struct{ Text string } `json:"outputTranscription"`
		TurnComplete        bool                   `json:"turnComplete"`
		GenerationComplete  bool                   `json:"generationComplete"`
	} `json:"serverContent"`
}

type session struct {
	conn   *websocket.Conn
	cfg    translate.Config
	events chan translate.Event
	ctx    context.Context
	cancel context.CancelFunc
	once   sync.Once
	wmu    sync.Mutex

	writeTimeout time.Duration
	gap          time.Duration

	// Transcripts arrive as deltas; a turn boundary finalizes them.
	// ponytail: delta-vs-cumulative is undocumented, confirm on the spike.
	src, dst strings.Builder
}

func (s *session) Events() <-chan translate.Event { return s.events }
func (s *session) OutputRate() int                { return outputRate }

func (s *session) Send(pcm []int16) error {
	b := make([]byte, 2*len(pcm))
	for i, v := range pcm {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(v))
	}
	s.wmu.Lock()
	defer s.wmu.Unlock()
	ctx, cancel := context.WithTimeout(s.ctx, s.writeTimeout)
	defer cancel()
	err := writeJSON(ctx, s.conn, map[string]any{"realtimeInput": map[string]any{"audio": map[string]any{
		"data": base64.StdEncoding.EncodeToString(b), "mimeType": "audio/pcm;rate=16000",
	}}})
	if err != nil && s.ctx.Err() != nil {
		return translate.ErrClosed
	}
	return err
}

func (s *session) Close() error {
	s.once.Do(func() {
		s.cancel()
		s.conn.Close(websocket.StatusNormalClosure, "")
	})
	return nil
}

func (s *session) emit(ev translate.Event) bool {
	select {
	case s.events <- ev:
		return true
	case <-s.ctx.Done():
		return false
	}
}

func (s *session) readLoop() {
	defer close(s.events)
	msgs := make(chan serverMsg)
	errc := make(chan error, 1)
	go func() {
		for {
			var m serverMsg
			if err := readJSON(s.ctx, s.conn, &m); err != nil {
				errc <- err
				return
			}
			select {
			case msgs <- m:
			case <-s.ctx.Done():
				return
			}
		}
	}()
	idle := time.NewTimer(time.Hour)
	idle.Stop()
	waited := 0 // gaps passed with source text but no translation yet
	for {
		select {
		case m := <-msgs:
			if !s.handle(m) {
				return
			}
			if hasText(m) {
				idle.Reset(s.gap)
				waited = 0
			}
		case <-idle.C:
			if s.dst.Len() == 0 && waited < lateTranslation {
				waited++
				idle.Reset(s.gap)
				continue
			}
			if !s.finalize() {
				return
			}
		case err := <-errc:
			if s.ctx.Err() != nil {
				return
			}
			if ce := closeErr(err); ce != nil {
				s.emit(translate.Event{Kind: translate.EvError, Err: ce})
			}
			s.emit(translate.Event{Kind: translate.EvClosed})
			return
		case <-s.ctx.Done():
			return
		}
	}
}

// hasText: new transcription arrived. Metadata and audio keep flowing after
// the speaker stops, so only text means "still speaking".
func hasText(m serverMsg) bool {
	sc := m.ServerContent
	return sc != nil && ((sc.InputTranscription != nil && sc.InputTranscription.Text != "") ||
		(sc.OutputTranscription != nil && sc.OutputTranscription.Text != ""))
}

func (s *session) handle(m serverMsg) bool {
	sc := m.ServerContent
	if sc == nil {
		return true
	}
	if sc.ModelTurn != nil && s.cfg.ReturnAudio {
		for _, p := range sc.ModelTurn.Parts {
			if p.InlineData == nil {
				continue
			}
			pcm, err := decodePCM(p.InlineData.Data)
			if err == nil && !s.emit(translate.Event{Kind: translate.EvAudio, Audio: pcm}) {
				return false
			}
		}
	}
	if t := sc.InputTranscription; t != nil && t.Text != "" {
		s.src.WriteString(t.Text)
		if !s.emit(translate.Event{Kind: translate.EvSourcePartial, Text: strings.TrimSpace(s.src.String())}) {
			return false
		}
	}
	if t := sc.OutputTranscription; t != nil && t.Text != "" {
		s.dst.WriteString(t.Text)
		if !s.emit(translate.Event{Kind: translate.EvTargetPartial, Text: strings.TrimSpace(s.dst.String())}) {
			return false
		}
	}
	if sc.TurnComplete || sc.GenerationComplete {
		return s.finalize()
	}
	return true
}

func (s *session) finalize() bool {
	src, dst := strings.TrimSpace(s.src.String()), strings.TrimSpace(s.dst.String())
	s.src.Reset()
	s.dst.Reset()
	if src == "" && dst == "" {
		return true
	}
	return s.emit(translate.Event{Kind: translate.EvSourceFinal, Text: src}) &&
		s.emit(translate.Event{Kind: translate.EvTargetFinal, Text: dst})
}

func decodePCM(b64 string) ([]int16, error) {
	b, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	out := make([]int16, len(b)/2)
	for i := range out {
		out[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return out, nil
}

// closeErr maps a server close reason to ErrAuth / ErrQuota.
// Returns nil for a plain close (expired session, normal closure).
// ponytail: Google does not document close codes; matching on reason text.
func closeErr(err error) error {
	var ce websocket.CloseError
	if !errors.As(err, &ce) {
		return fmt.Errorf("gemini: %w", err)
	}
	r := strings.ToLower(ce.Reason)
	switch {
	case strings.Contains(r, "api key"), strings.Contains(r, "permission"), strings.Contains(r, "unauthenticated"):
		return fmt.Errorf("%w: %s", translate.ErrAuth, ce.Reason)
	case strings.Contains(r, "quota"), strings.Contains(r, "resource_exhausted"), strings.Contains(r, "billing"):
		return fmt.Errorf("%w: %s", translate.ErrQuota, ce.Reason)
	case ce.Code == websocket.StatusNormalClosure || ce.Code == websocket.StatusGoingAway:
		return nil
	default:
		return fmt.Errorf("gemini: closed %d: %s", ce.Code, ce.Reason)
	}
}

func readJSON(ctx context.Context, c *websocket.Conn, v any) error {
	_, b, err := c.Read(ctx)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

func writeJSON(ctx context.Context, c *websocket.Conn, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.Write(ctx, websocket.MessageText, b)
}
