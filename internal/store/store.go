// Package store keeps call history in SQLite: lines are written as they
// become final, so a crash loses nothing that was already said.
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/zxchlorka/live-interview-translator/internal/review"
	"github.com/zxchlorka/live-interview-translator/internal/session"
)

type Call struct {
	ID        string         `json:"id"`
	Title     string         `json:"title"`
	StartedAt time.Time      `json:"startedAt"`
	EndedAt   *time.Time     `json:"endedAt"` // nil = never finished (crash)
	Lines     []session.Line `json:"lines"`
	Review    *review.Review `json:"review"`
}

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE IF NOT EXISTS calls (
	id         TEXT PRIMARY KEY,
	title      TEXT NOT NULL,
	started_at INTEGER NOT NULL,
	ended_at   INTEGER,
	review     TEXT
);
CREATE TABLE IF NOT EXISTS lines (
	seq        INTEGER PRIMARY KEY AUTOINCREMENT,
	call_id    TEXT NOT NULL REFERENCES calls(id) ON DELETE CASCADE,
	line_id    TEXT NOT NULL,
	speaker    TEXT NOT NULL,
	original   TEXT NOT NULL,
	translated TEXT NOT NULL,
	at         INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS lines_call ON lines(call_id, seq);`

// DefaultPath is <UserConfigDir>/interp/interp.db.
func DefaultPath() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "interp", "interp.db"), nil
}

func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	dsn := "file:" + path + "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // one writer; pragmas apply per connection
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: migrate: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

var months = [...]string{"янв", "фев", "мар", "апр", "мая", "июн", "июл", "авг", "сен", "окт", "ноя", "дек"}

func defaultTitle(t time.Time) string {
	return fmt.Sprintf("Созвон %d %s, %02d:%02d", t.Day(), months[t.Month()-1], t.Hour(), t.Minute())
}

func newID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) CreateCall(started time.Time) (string, error) {
	id := newID()
	_, err := s.db.Exec(`INSERT INTO calls(id, title, started_at) VALUES(?, ?, ?)`, id, defaultTitle(started), started.UnixMilli())
	return id, err
}

// AppendLine stores a final line; drafts are ignored.
func (s *Store) AppendLine(callID string, l session.Line) error {
	if !l.Final {
		return nil
	}
	_, err := s.db.Exec(`INSERT INTO lines(call_id, line_id, speaker, original, translated, at) VALUES(?, ?, ?, ?, ?, ?)`,
		callID, l.ID, string(l.Speaker), l.Original, l.Translated, l.At.UnixMilli())
	return err
}

func (s *Store) FinishCall(callID string, ended time.Time) error {
	return s.exec1(`UPDATE calls SET ended_at = ? WHERE id = ?`, ended.UnixMilli(), callID)
}

func (s *Store) SaveReview(callID string, r review.Review) error {
	b, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.exec1(`UPDATE calls SET review = ? WHERE id = ?`, string(b), callID)
}

func (s *Store) RenameCall(id, title string) error {
	return s.exec1(`UPDATE calls SET title = ? WHERE id = ?`, title, id)
}

func (s *Store) DeleteCall(id string) error {
	return s.exec1(`DELETE FROM calls WHERE id = ?`, id)
}

var ErrNotFound = fmt.Errorf("store: call not found")

func (s *Store) exec1(q string, args ...any) error {
	res, err := s.db.Exec(q, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface{ Scan(...any) error }

func scanCall(r scanner) (Call, error) {
	var c Call
	var started int64
	var ended sql.NullInt64
	var rev sql.NullString
	if err := r.Scan(&c.ID, &c.Title, &started, &ended, &rev); err != nil {
		return c, err
	}
	c.StartedAt = time.UnixMilli(started)
	if ended.Valid {
		t := time.UnixMilli(ended.Int64)
		c.EndedAt = &t
	}
	if rev.Valid {
		c.Review = &review.Review{}
		if err := json.Unmarshal([]byte(rev.String), c.Review); err != nil {
			return c, err
		}
	}
	return c, nil
}

// ListCalls returns calls without lines, newest first.
func (s *Store) ListCalls() ([]Call, error) {
	rows, err := s.db.Query(`SELECT id, title, started_at, ended_at, review FROM calls ORDER BY started_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	calls := []Call{}
	for rows.Next() {
		c, err := scanCall(rows)
		if err != nil {
			return nil, err
		}
		calls = append(calls, c)
	}
	return calls, rows.Err()
}

func (s *Store) GetCall(id string) (Call, error) {
	c, err := scanCall(s.db.QueryRow(`SELECT id, title, started_at, ended_at, review FROM calls WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return c, ErrNotFound
	}
	if err != nil {
		return c, err
	}
	rows, err := s.db.Query(`SELECT line_id, speaker, original, translated, at FROM lines WHERE call_id = ? ORDER BY seq`, id)
	if err != nil {
		return c, err
	}
	defer rows.Close()
	c.Lines = []session.Line{}
	for rows.Next() {
		l := session.Line{Final: true}
		var at int64
		var sp string
		if err := rows.Scan(&l.ID, &sp, &l.Original, &l.Translated, &at); err != nil {
			return c, err
		}
		l.Speaker, l.At = session.Speaker(sp), time.UnixMilli(at)
		c.Lines = append(c.Lines, l)
	}
	return c, rows.Err()
}
