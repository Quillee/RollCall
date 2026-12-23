package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestDBPathDefaultsUnderTheDataDirectory(t *testing.T) {
	t.Setenv("DB_PATH", "")

	if got := dbPath(); got != defaultDBPath {
		t.Errorf("dbPath() = %q, want %q", got, defaultDBPath)
	}
}

func TestDBPathComesFromTheEnvironment(t *testing.T) {
	t.Setenv("DB_PATH", "/var/lib/rollc/rollc.sqlite")

	if got := dbPath(); got != "/var/lib/rollc/rollc.sqlite" {
		t.Errorf("dbPath() = %q, want the DB_PATH value", got)
	}
}

func TestRunStopsWhenTheDatabaseCannotBeOpened(t *testing.T) {
	blocker := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DB_PATH", filepath.Join(blocker, "rollc.sqlite"))
	t.Setenv("BGG_API_TOKEN", "test-token")
	t.Setenv("BGG_API_HOST", "https://bgg.example.com")
	t.Setenv("PORT", "0")

	result := make(chan error, 1)
	go func() { result <- run() }()

	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), "open store") {
			t.Fatalf("run() = %v, want an open store error", err)
		}
	case <-time.After(10 * time.Second):
		// run started serving; its signal handler shuts it down cleanly.
		syscall.Kill(os.Getpid(), syscall.SIGINT)
		<-result
		t.Fatal("run() started the server, want it to stop on the bad database path")
	}
}
