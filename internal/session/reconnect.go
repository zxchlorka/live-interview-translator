package session

import (
	"context"
	"errors"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/translate"
)

type clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

const offlineAfter = 3 // consecutive failed attempts before "offline"

// backoff: 1s, 2s, 4s, then every 10s.
func backoff(failures int) time.Duration {
	if failures >= offlineAfter {
		return 10 * time.Second
	}
	return time.Second << failures
}

// fatal reports errors that reconnecting cannot fix.
func fatal(err error) bool {
	return errors.Is(err, translate.ErrAuth) || errors.Is(err, translate.ErrQuota)
}

// reconnect reopens the translator session until it succeeds, ctx ends, or a
// fatal error comes back. It returns nil session in the last two cases.
func (p *pipeline) reconnect(ctx context.Context) (translate.Session, error) {
	p.status(StatusReconnecting, nil)
	for failures := 0; ; {
		select {
		case <-p.s.clock.After(backoff(failures)):
		case <-ctx.Done():
			return nil, nil
		}
		sess, err := p.s.d.Translator.Open(ctx, p.config())
		if err == nil {
			return sess, nil
		}
		if ctx.Err() != nil {
			return nil, nil
		}
		if fatal(err) {
			return nil, err
		}
		failures++
		if failures == offlineAfter {
			p.status(StatusOffline, err)
		}
	}
}
