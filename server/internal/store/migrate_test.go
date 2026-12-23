package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"testing/fstest"
)

const createWidgets = `-- +goose Up
CREATE TABLE widgets (id INTEGER PRIMARY KEY);

-- +goose Down
DROP TABLE widgets;
`

const createGadgets = `-- +goose Up
CREATE TABLE gadgets (id INTEGER PRIMARY KEY);

-- +goose Down
DROP TABLE gadgets;
`

func openRawDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open(driverName, filepath.Join(t.TempDir(), "raw.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func tableExists(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n int
	err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type = 'table' AND name = ?", name).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n == 1
}

func TestMigrateAppliesOnlyPendingMigrations(t *testing.T) {
	ctx := context.Background()
	db := openRawDB(t)
	migrations := fstest.MapFS{"00001_widgets.sql": {Data: []byte(createWidgets)}}

	if err := migrate(ctx, db, migrations); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if _, err := db.Exec("INSERT INTO widgets (id) VALUES (7)"); err != nil {
		t.Fatalf("widgets not usable: %v", err)
	}

	migrations["00002_gadgets.sql"] = &fstest.MapFile{Data: []byte(createGadgets)}
	for range 2 {
		if err := migrate(ctx, db, migrations); err != nil {
			t.Fatalf("repeat migrate: %v", err)
		}
	}

	if !tableExists(t, db, "gadgets") {
		t.Error("pending migration was not applied")
	}
	var id int
	if err := db.QueryRow("SELECT id FROM widgets").Scan(&id); err != nil || id != 7 {
		t.Errorf("existing row lost: id = %d, err = %v", id, err)
	}
}

func TestMigrateReportsAndRollsBackABrokenMigration(t *testing.T) {
	db := openRawDB(t)
	migrations := fstest.MapFS{"00001_broken.sql": {Data: []byte(
		"-- +goose Up\nCREATE TABLE widgets (id INTEGER);\nINSERT INTO nowhere VALUES (1);\n\n-- +goose Down\nDROP TABLE widgets;\n",
	)}}

	if err := migrate(context.Background(), db, migrations); err == nil {
		t.Fatal("migrate succeeded with a broken migration, want an error")
	}
	if tableExists(t, db, "widgets") {
		t.Error("failed migration left a table behind")
	}
}
