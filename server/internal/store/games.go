package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"rollc/internal/domain"
)

var ErrNotFound = errors.New("store: not found")
var ErrMissingBGGID = errors.New("Missing BGG ID")

type rowScanner interface {
	Scan(dest ...any) error
}

type SortDirection string

const (
	SortAsc  SortDirection = "asc"
	SortDesc SortDirection = "desc"
)

type PaginationOptions struct {
	Limit   int
	After   string   // public id of the last item received
	SortBy  []string // column to order by
	SortDir SortDirection
}

// gameColumns is the column order scanGame reads.
const gameColumns = "id, public_id, bgg_id, name, year_published, image_url, thumbnail_url, min_players, max_players, max_playing_time_minutes, min_playing_time_minutes, weight, description, bgg_synced_at, created_at, updated_at"

func getDefaultSelectQuery() string {
	return "SELECT " + gameColumns + " FROM games"
}

func getInsertQuery() string {
	return `
		INSERT INTO games (
			bgg_id, name, year_published, image_url, thumbnail_url,
			min_players, max_players, min_playing_time_minutes, max_playing_time_minutes,
			weight, description, bgg_synced_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
}

// formatOptionalTime turns a nil time into NULL and anything else into RFC 3339 text.
func formatOptionalTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC().Format(time.RFC3339)
}

func parseStringToTimestamp(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, s)
}

func scanGame(row rowScanner) (*domain.Game, error) {
	game := domain.Game{}
	var bggSyncedAt sql.NullString
	var createdAt string
	var updatedAt string

	if err := row.Scan(&game.ID, &game.PublicID, &game.BGGID,
		&game.Name, &game.YearPublished, &game.ImageURL,
		&game.ThumbnailURL, &game.MinPlayers, &game.MaxPlayers,
		&game.MaxPlayingTimeMinutes, &game.MinPlayingTimeMinutes,
		&game.Weight, &game.Description, &bggSyncedAt, &createdAt, &updatedAt); err != nil {
		return nil, fmt.Errorf("scan game: %w", err)
	}
	if bggSyncedAt.Valid {
		syncedAt, err := parseStringToTimestamp(bggSyncedAt.String)
		if err != nil {
			return nil, fmt.Errorf("parse bgg_synced_at %q: %w", bggSyncedAt.String, err)
		}
		game.BGGSyncedAt = &syncedAt
	}

	var err error
	if game.CreatedAt, err = parseStringToTimestamp(createdAt); err != nil {
		return nil, fmt.Errorf("parse created_at %q: %w", createdAt, err)
	}
	if game.UpdatedAt, err = parseStringToTimestamp(updatedAt); err != nil {
		return nil, fmt.Errorf("parse updated_at %q: %w", updatedAt, err)
	}

	return &game, nil
}

func (s *Store) UpsertGameByBGGID(ctx context.Context, g domain.Game) (domain.Game, error) {
	if g.BGGID == nil {
		return domain.Game{}, ErrMissingBGGID
	}

	row := s.db.QueryRowContext(ctx, getInsertQuery()+`
	ON CONFLICT (bgg_id) DO UPDATE SET
		name = excluded.name,
		year_published = excluded.year_published,
		image_url = excluded.image_url,
		thumbnail_url = excluded.thumbnail_url,
		min_players = excluded.min_players,
		max_players = excluded.max_players,
		min_playing_time_minutes = excluded.min_playing_time_minutes,
		max_playing_time_minutes = excluded.max_playing_time_minutes,
		weight = excluded.weight,
		description = excluded.description,
		bgg_synced_at = excluded.bgg_synced_at,
		updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
	RETURNING `+gameColumns,
		g.BGGID, g.Name, g.YearPublished, g.ImageURL, g.ThumbnailURL,
		g.MinPlayers, g.MaxPlayers, g.MinPlayingTimeMinutes, g.MaxPlayingTimeMinutes,
		g.Weight, g.Description, formatOptionalTime(g.BGGSyncedAt),
	)

	game, err := scanGame(row)
	if err != nil {
		return domain.Game{}, fmt.Errorf("upsert game by bggid: %w", err)
	}
	return *game, nil
}

func (s *Store) CreateGame(ctx context.Context, g domain.Game) (domain.Game, error) {
	row := s.db.QueryRowContext(ctx, getInsertQuery()+` RETURNING `+gameColumns,
		g.BGGID, g.Name, g.YearPublished, g.ImageURL, g.ThumbnailURL,
		g.MinPlayers, g.MaxPlayers, g.MinPlayingTimeMinutes, g.MaxPlayingTimeMinutes,
		g.Weight, g.Description, formatOptionalTime(g.BGGSyncedAt),
	)
	game, err := scanGame(row)
	if err != nil {
		return domain.Game{}, fmt.Errorf("create game %q: %w", g.Name, err)
	}
	return *game, nil
}

func (s *Store) GetGame(ctx context.Context, publicID string) (domain.Game, error) {
	row := s.db.QueryRowContext(ctx, getDefaultSelectQuery()+" WHERE public_id = ?", publicID)
	game, err := scanGame(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Game{}, ErrNotFound
	}
	if err != nil {
		return domain.Game{}, fmt.Errorf("get game. %w", err)
	}
	return *game, nil
}

func (s *Store) ListGames(ctx context.Context) ([]domain.Game, error) {
	rows, err := s.db.QueryContext(ctx, getDefaultSelectQuery()+" ORDER BY NAME collate nocase, id")
	if err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}
	defer rows.Close()

	games := []domain.Game{}
	for rows.Next() {
		game, err := scanGame(rows)
		if err != nil {
			return nil, fmt.Errorf("list games: %w", err)
		}
		games = append(games, *game)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list games: %w", err)
	}

	return games, nil
}
