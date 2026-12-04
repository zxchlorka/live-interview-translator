package store

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/zxchlorka/live-interview-translator/internal/review"
	"github.com/zxchlorka/live-interview-translator/internal/session"
)

func open(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "interp.db")
	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func line(sp session.Speaker, n int) session.Line {
	return session.Line{ID: fmt.Sprintf("%s-%d", sp, n), Speaker: sp, Original: fmt.Sprint("orig ", n),
		Translated: fmt.Sprint("tr ", n), Final: true, At: time.Unix(int64(1000+n), 0)}
}

func TestAppendAndGetOrder(t *testing.T) {
	s, _ := open(t)
	id, err := s.CreateCall(time.Date(2026, 12, 4, 14, 30, 0, 0, time.Local))
	if err != nil {
		t.Fatal(err)
	}
	for i, sp := range []session.Speaker{session.Them, session.Me, session.Them} {
		if err := s.AppendLine(id, line(sp, i)); err != nil {
			t.Fatal(err)
		}
	}
	partial := line(session.Them, 99)
	partial.Final = false
	if err := s.AppendLine(id, partial); err != nil {
		t.Fatal(err)
	}
	c, err := s.GetCall(id)
	if err != nil {
		t.Fatal(err)
	}
	if c.Title != "Созвон 4 дек, 14:30" {
		t.Errorf("title = %q", c.Title)
	}
	if len(c.Lines) != 3 {
		t.Fatalf("lines = %d, want 3 (partials are not stored)", len(c.Lines))
	}
	for i, l := range c.Lines {
		if l.Original != fmt.Sprint("orig ", i) || !l.Final {
			t.Fatalf("line %d = %+v", i, l)
		}
	}
	if c.Lines[1].Speaker != session.Me {
		t.Errorf("speaker = %q", c.Lines[1].Speaker)
	}
}

func TestUnfinishedCallAfterCrash(t *testing.T) {
	s, path := open(t)
	id, _ := s.CreateCall(time.Now())
	s.AppendLine(id, line(session.Them, 1))
	s.AppendLine(id, line(session.Me, 2))
	s.Close() // no FinishCall: the app died

	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	c, err := s2.GetCall(id)
	if err != nil {
		t.Fatal(err)
	}
	if c.EndedAt != nil {
		t.Fatalf("EndedAt = %v, want nil", c.EndedAt)
	}
	if len(c.Lines) != 2 {
		t.Fatalf("lines = %d", len(c.Lines))
	}
}

func TestListNewestFirst(t *testing.T) {
	s, _ := open(t)
	t0 := time.Now()
	a, _ := s.CreateCall(t0.Add(-2 * time.Hour))
	b, _ := s.CreateCall(t0.Add(-1 * time.Hour))
	s.AppendLine(b, line(session.Them, 1))
	if err := s.FinishCall(b, t0); err != nil {
		t.Fatal(err)
	}
	calls, err := s.ListCalls()
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 || calls[0].ID != b || calls[1].ID != a {
		t.Fatalf("order = %+v", calls)
	}
	if calls[0].Lines != nil {
		t.Error("ListCalls must not load lines")
	}
	if calls[0].EndedAt == nil || calls[1].EndedAt != nil {
		t.Error("EndedAt not listed correctly")
	}
}

func TestRenameAndReview(t *testing.T) {
	s, _ := open(t)
	id, _ := s.CreateCall(time.Now())
	if err := s.RenameCall(id, "Техсобес · Backend Go"); err != nil {
		t.Fatal(err)
	}
	r := review.Review{Summary: "ok", Agreements: []string{"next round"}, Questions: []review.QA{{Question: "q", Answer: "a"}}}
	if err := s.SaveReview(id, r); err != nil {
		t.Fatal(err)
	}
	c, _ := s.GetCall(id)
	if c.Title != "Техсобес · Backend Go" || c.Review == nil || c.Review.Summary != "ok" || c.Review.Agreements[0] != "next round" {
		t.Fatalf("call = %+v", c)
	}
}

func TestDeleteRemovesLines(t *testing.T) {
	s, _ := open(t)
	id, _ := s.CreateCall(time.Now())
	s.AppendLine(id, line(session.Them, 1))
	if err := s.DeleteCall(id); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetCall(id); err == nil {
		t.Fatal("call still exists")
	}
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM lines`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("lines left = %d (err %v)", n, err)
	}
}

func TestLongCall(t *testing.T) {
	s, _ := open(t)
	id, _ := s.CreateCall(time.Now())
	start := time.Now()
	for i := 0; i < 3600; i++ {
		if err := s.AppendLine(id, line(session.Them, i)); err != nil {
			t.Fatal(err)
		}
	}
	// Loose: -race on a shared CI runner is ~20x slower; this catches per-line fsync stalls.
	if d := time.Since(start); d > 10*time.Second {
		t.Fatalf("3600 appends took %v (> 10 s)", d)
	}
	var mode string
	s.db.QueryRow(`PRAGMA journal_mode`).Scan(&mode)
	if mode != "wal" {
		t.Fatalf("journal_mode = %q, want wal", mode)
	}
}
