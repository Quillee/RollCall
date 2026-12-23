package main

import (
	"encoding/base32"
	"encoding/base64"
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
	setRequiredEnv(t)

	runExpectingError(t, "open store")
}

func TestRunStopsWhenAdminSettingsAreMissing(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "rollc.sqlite")
	t.Setenv("DB_PATH", dbFile)
	setRequiredEnv(t)
	t.Setenv("ADMIN_PASSWORD_HASH", "")
	t.Setenv("ADMIN_TOTP_SECRET", "")
	t.Setenv("SESSION_SECRET", "")

	err := runExpectingError(t, "admin config")
	for _, name := range []string{"ADMIN_PASSWORD_HASH", "ADMIN_TOTP_SECRET", "SESSION_SECRET"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("run() = %v, want it to name %s", err, name)
		}
	}
	if _, statErr := os.Stat(dbFile); !os.IsNotExist(statErr) {
		t.Errorf("database file exists after a config failure (stat: %v), want config checked before the store opens", statErr)
	}
}

func TestRunStopsWhenAnAdminSettingIsMalformed(t *testing.T) {
	t.Setenv("DB_PATH", filepath.Join(t.TempDir(), "rollc.sqlite"))
	setRequiredEnv(t)
	t.Setenv("ADMIN_TOTP_SECRET", "not base32!")

	err := runExpectingError(t, "admin config")
	if !strings.Contains(err.Error(), "ADMIN_TOTP_SECRET") {
		t.Errorf("run() = %v, want it to name ADMIN_TOTP_SECRET", err)
	}
	if strings.Contains(err.Error(), "not base32!") {
		t.Errorf("run() = %v, leaks the secret value", err)
	}
}

// testPasswordHash is a well-formed bcrypt hash at cost 10, the lowest the loader accepts.
const testPasswordHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("BGG_API_TOKEN", "test-token")
	t.Setenv("BGG_API_HOST", "https://bgg.example.com")
	t.Setenv("PORT", "0")
	t.Setenv("ADMIN_PASSWORD_HASH", testPasswordHash)
	t.Setenv("ADMIN_TOTP_SECRET", base32.StdEncoding.EncodeToString([]byte("0123456789abcdefghij")))
	t.Setenv("SESSION_SECRET", base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef")))
	t.Setenv("APP_ENV", "development")
}

func runExpectingError(t *testing.T, want string) error {
	t.Helper()
	result := make(chan error, 1)
	go func() { result <- run() }()

	select {
	case err := <-result:
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("run() = %v, want an error containing %q", err, want)
		}
		return err
	case <-time.After(10 * time.Second):
		// run started serving; its signal handler shuts it down cleanly.
		syscall.Kill(os.Getpid(), syscall.SIGINT)
		<-result
		t.Fatalf("run() started the server, want it to stop with %q", want)
		return nil
	}
}
