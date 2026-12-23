package store

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

//go:embed migrations
var embedded embed.FS

func embeddedMigrations() (fs.FS, error) {
	return fs.Sub(embedded, "migrations")
}

func newMigrationProvider(db *sql.DB, migrations fs.FS) (*goose.Provider, error) {
	return goose.NewProvider(goose.DialectSQLite3, db, migrations)
}

func migrate(ctx context.Context, db *sql.DB, migrations fs.FS) error {
	provider, err := newMigrationProvider(db, migrations)
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
