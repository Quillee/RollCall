package store

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenCreatesMissingParentDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "data", "rollc.sqlite")

	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("database file not created: %v", err)
	}
}

func TestOpenEnforcesForeignKeysOnEveryConnection(t *testing.T) {
	s := openTestStore(t)

	for i, v := range pragmaOnConns(t, s, "foreign_keys", 3) {
		if v != "1" {
			t.Errorf("connection %d: foreign_keys = %s, want 1", i, v)
		}
	}
}

func TestOpenUsesWriteAheadLog(t *testing.T) {
	s := openTestStore(t)

	for i, v := range pragmaOnConns(t, s, "journal_mode", 2) {
		if v != "wal" {
			t.Errorf("connection %d: journal_mode = %s, want wal", i, v)
		}
	}
}

func TestOpenSetsBusyTimeoutOnEveryConnection(t *testing.T) {
	s := openTestStore(t)

	for i, v := range pragmaOnConns(t, s, "busy_timeout", 3) {
		if v != "5000" {
			t.Errorf("connection %d: busy_timeout = %s, want 5000", i, v)
		}
	}
}

func TestOpenFailsWhenPathIsUnusable(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	s, err := Open(context.Background(), filepath.Join(blocker, "rollc.sqlite"))
	if err == nil {
		s.Close()
		t.Fatal("Open succeeded under a regular file, want an error")
	}
}

func TestCloseReleasesTheDatabase(t *testing.T) {
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "rollc.sqlite"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := s.db.Ping(); err == nil {
		t.Fatal("database still usable after Close")
	}
}
