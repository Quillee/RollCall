// Package store owns the SQLite database: opening it, migrating it, and querying it.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	db *sql.DB
}

const defaultDirPerm = 0o750

func Open(ctx context.Context, path string) (*Store, error) {
	parentDir := filepath.Dir(path)
	mkDirErr := os.MkdirAll(parentDir, defaultDirPerm)
	if mkDirErr != nil {
		return nil, fmt.Errorf("Error creating parent directory for DB: %w", mkDirErr)
	}

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(ON)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)

	db, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("Could not open DB. Exiting - %w", err)

	}
	pingErr := db.PingContext(ctx)
	if pingErr != nil {
		db.Close()
		return nil, fmt.Errorf("DB Not accessible - %w", pingErr)
	}
	migrations, err := embeddedMigrations()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}
	if err := migrate(ctx, db, migrations); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
