package store

import (
	"context"
	"path/filepath"
	"testing"
)

// openTestStore opens a Store on a fresh SQLite file that lives only for this test.
func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "rollc.sqlite"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return s
}

// pragmaOnConns reads a PRAGMA on n distinct pooled connections held open at once.
func pragmaOnConns(t *testing.T, s *Store, pragma string, n int) []string {
	t.Helper()
	ctx := context.Background()
	values := make([]string, 0, n)
	for range n {
		conn, err := s.db.Conn(ctx)
		if err != nil {
			t.Fatalf("acquire connection: %v", err)
		}
		t.Cleanup(func() { conn.Close() })
		var v string
		if err := conn.QueryRowContext(ctx, "PRAGMA "+pragma).Scan(&v); err != nil {
			t.Fatalf("PRAGMA %s: %v", pragma, err)
		}
		values = append(values, v)
	}
	return values
}
