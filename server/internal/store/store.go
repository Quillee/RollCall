// Package store owns the SQLite database: opening it, migrating it, and querying it.
package store

import (
	"context"
	"database/sql"
	"errors"
)

type Store struct {
	db *sql.DB
}

func Open(ctx context.Context, path string) (*Store, error) {
	return nil, errors.New("TODO(you) 03: open SQLite with per-connection settings. See prd/bgg_prices/database-foundation/03.01-open-the-store.md")
}

func (s *Store) Close() error {
	return errors.New("TODO(you) 03: close the database. See prd/bgg_prices/database-foundation/03.01-open-the-store.md")
}
