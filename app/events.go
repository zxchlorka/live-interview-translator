package app

import (
	"errors"

	"github.com/zxchlorka/live-interview-translator/internal/audio"
	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

// Wails event names. Payloads: EventLine → session.Line, EventStatus →
// StatusPayload, EventLevel → LevelPayload.
const (
	EventLine    = "line"
	EventStatus  = "status"
	EventLevel   = "level"
	EventWarning = "warning"
	EventPTT     = "ptt" // bool: push-to-talk key down
	EventReview  = "review"
	EventCheck   = "check" // string: why the voice check ended ("timeout")
)

type ReviewPayload struct {
	CallID string `json:"callId"`
	Error  string `json:"error,omitempty"` // as in StatusPayload; empty = saved
}

type WarningPayload struct {
	Code string `json:"code"` // hotkey | no_virtual_mic | virtual_mic_unused | source_silent
}

type StatusPayload struct {
	Speaker string `json:"speaker"` // them | me
	Status  string `json:"status"`
	Error   string `json:"error,omitempty"` // code for the UI: auth | quota | permission | no_key | message
}

type LevelPayload struct {
	Them float64 `json:"them"`
	Me   float64 `json:"me"`
}

var ErrNoKey = errors.New("no API key for provider")

// errorCode turns an error into a short code the frontend translates.
// Unknown errors pass through as their message.
func errorCode(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, translate.ErrAuth):
		return "auth"
	case errors.Is(err, translate.ErrQuota):
		return "quota"
	case errors.Is(err, audio.ErrPermission):
		return "permission"
	case errors.Is(err, ErrNoKey):
		return "no_key"
	default:
		return err.Error()
	}
}
