package store

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"time"

	"modernc.org/sqlite"
)

// sqliteConstraint is SQLite's primary result code for any constraint violation.
const sqliteConstraint = 19

func insertGame(s *Store, columns string, args ...any) error {
	placeholders := "?"
	for range len(args) - 1 {
		placeholders += ", ?"
	}
	_, err := s.db.Exec("INSERT INTO games ("+columns+") VALUES ("+placeholders+")", args...)
	return err
}

func mustInsertGame(t *testing.T, s *Store, columns string, args ...any) {
	t.Helper()
	if err := insertGame(s, columns, args...); err != nil {
		t.Fatalf("insert (%s) %v: %v", columns, args, err)
	}
}

func wantConstraintError(t *testing.T, err error) {
	t.Helper()
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) || sqliteErr.Code()&0xff != sqliteConstraint {
		t.Errorf("got error %v, want a constraint violation", err)
	}
}

func TestGamesTableHasTheAgreedColumns(t *testing.T) {
	s := openTestStore(t)

	rows, err := s.db.Query(`SELECT name || ' ' || upper(type) FROM pragma_table_info('games')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var column string
		if err := rows.Scan(&column); err != nil {
			t.Fatal(err)
		}
		got = append(got, column)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	want := []string{
		"id INTEGER", "public_id TEXT", "bgg_id INTEGER", "name TEXT", "year_published INTEGER",
		"image_url TEXT", "thumbnail_url TEXT", "min_players INTEGER", "max_players INTEGER",
		"min_playing_time_minutes INTEGER", "max_playing_time_minutes INTEGER", "weight REAL", "description TEXT", "add_description TEXT",
		"bgg_synced_at TEXT", "created_at TEXT", "updated_at TEXT",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("games columns:\n got %v\nwant %v", got, want)
	}
}

func TestGamesAllowsManyGamesWithoutABggID(t *testing.T) {
	s := openTestStore(t)

	mustInsertGame(t, s, "name", "Homemade One")
	mustInsertGame(t, s, "name", "Homemade Two")
}

func TestGamesGetsAUniquePublicUUID(t *testing.T) {
	s := openTestStore(t)
	uuidV4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

	seen := map[string]bool{}
	for range 200 {
		var publicID string
		if err := s.db.QueryRow("INSERT INTO games (name) VALUES ('Azul') RETURNING public_id").Scan(&publicID); err != nil {
			t.Fatal(err)
		}
		if !uuidV4.MatchString(publicID) {
			t.Fatalf("public_id = %q, want a lowercase version 4 UUID", publicID)
		}
		if seen[publicID] {
			t.Fatalf("public_id %q was generated twice", publicID)
		}
		seen[publicID] = true
	}

	for existing := range seen {
		wantConstraintError(t, insertGame(s, "public_id, name", existing, "Copy"))
		break
	}
	wantConstraintError(t, insertGame(s, "public_id, name", nil, "No public id"))
}

func TestGamesRejectsADuplicateBggID(t *testing.T) {
	s := openTestStore(t)
	mustInsertGame(t, s, "bgg_id, name", 13, "Catan")

	wantConstraintError(t, insertGame(s, "bgg_id, name", 13, "Catan again"))
}

func TestGamesRejectsAMissingOrBlankName(t *testing.T) {
	s := openTestStore(t)

	for label, name := range map[string]any{"null": nil, "empty": "", "spaces": "   "} {
		t.Run(label, func(t *testing.T) {
			wantConstraintError(t, insertGame(s, "name", name))
		})
	}
}

func TestGamesChecksPlayerCountAndPlayingTimeRanges(t *testing.T) {
	s := openTestStore(t)

	cases := []struct {
		label    string
		min, max any
		valid    bool
	}{
		{"range", 2, 4, true},
		{"fixed count", 2, 2, true},
		{"only min known", 2, nil, true},
		{"only max known", nil, 4, true},
		{"min above max", 5, 4, false},
		{"zero min", 0, 4, false},
		{"zero max", nil, 0, false},
	}
	for _, columns := range []string{"min_players, max_players", "min_playing_time_minutes, max_playing_time_minutes"} {
		for _, c := range cases {
			t.Run(columns+"/"+c.label, func(t *testing.T) {
				err := insertGame(s, "name, "+columns, "Azul", c.min, c.max)
				if !c.valid {
					wantConstraintError(t, err)
				} else if err != nil {
					t.Errorf("rejected a valid range: %v", err)
				}
			})
		}
	}
}

func TestGamesFillsTimestampsInUTC(t *testing.T) {
	s := openTestStore(t)
	mustInsertGame(t, s, "name", "Azul")

	var created, updated string
	if err := s.db.QueryRow("SELECT created_at, updated_at FROM games").Scan(&created, &updated); err != nil {
		t.Fatal(err)
	}
	for column, value := range map[string]string{"created_at": created, "updated_at": updated} {
		parsed, err := time.Parse(time.RFC3339, value)
		if err != nil {
			t.Errorf("%s = %q, want ISO-8601 like 2026-12-18T14:30:00Z", column, value)
			continue
		}
		if age := time.Since(parsed); age < -time.Minute || age > time.Minute {
			t.Errorf("%s = %q, want the current UTC time", column, value)
		}
	}
}

func TestReopeningKeepsStoredGames(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "rollc.sqlite")
	first, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { first.Close() })
	mustInsertGame(t, first, "name", "Azul")
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	t.Cleanup(func() { second.Close() })

	var name string
	if err := second.db.QueryRow("SELECT name FROM games").Scan(&name); err != nil || name != "Azul" {
		t.Errorf("after reopen: name = %q, err = %v", name, err)
	}
}

func TestGamesMigrationCanBeUndone(t *testing.T) {
	s := openTestStore(t)
	if !tableExists(t, s.db, "games") {
		t.Fatal("games table does not exist after Open")
	}

	rollBackAllMigrations(t, s.db)

	if tableExists(t, s.db, "games") {
		t.Error("games table still exists after rolling back")
	}
}

func rollBackAllMigrations(t *testing.T, db *sql.DB) {
	t.Helper()
	migrations, err := embeddedMigrations()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := newMigrationProvider(db, migrations)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(context.Background(), 0); err != nil {
		t.Fatalf("roll back: %v", err)
	}
}
