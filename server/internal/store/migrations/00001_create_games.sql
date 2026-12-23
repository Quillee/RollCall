-- +goose Up
CREATE TABLE games (
    id                   INTEGER PRIMARY KEY,
    -- Random version 4 UUID; SQLite has no built-in uuid function.
    public_id            TEXT NOT NULL UNIQUE DEFAULT (lower(
        hex(randomblob(4)) || '-' ||
        hex(randomblob(2)) || '-4' ||
        substr(hex(randomblob(2)), 2) || '-' ||
        substr('89ab', 1 + (random() & 3), 1) ||
        substr(hex(randomblob(2)), 2) || '-' ||
        hex(randomblob(6))
    )),
    bgg_id               INTEGER UNIQUE,
    name                 TEXT NOT NULL CHECK (trim(name) <> ''),
    year_published       INTEGER,
    image_url            TEXT,
    thumbnail_url        TEXT,
    min_players          INTEGER CHECK (min_players > 0),
    max_players          INTEGER CHECK (max_players > 0),
    min_playing_time_minutes INTEGER CHECK (min_playing_time_minutes > 0),
    max_playing_time_minutes INTEGER CHECK (max_playing_time_minutes > 0),
    -- BGG reports 0 for unrated games; store those as NULL.
    weight               REAL CHECK (weight BETWEEN 1 AND 5),
    description          TEXT,
    -- Admin's own notes on the game. Used after M1; BGG imports never touch it.
    add_description      TEXT,
    bgg_synced_at        TEXT,
    created_at           TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at           TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CHECK (min_players <= max_players),
    CHECK (min_playing_time_minutes <= max_playing_time_minutes)
);

CREATE INDEX idx_games_name ON games (name COLLATE NOCASE);

-- +goose Down
DROP TABLE games;
