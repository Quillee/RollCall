# Database — Implementation Plan

Companion to [[Schema Design]]. This is the "how", not the "what shape" —
tracks against TASKS.md Phase 3 (price history) and Phase 4 (game night
hub).

## Stack

- **Driver:** `modernc.org/sqlite` — pure Go, no cgo. Cross-compiles
  cleanly, no C toolchain needed in the Phase 6 Docker build. A few % slower
  than `mattn/go-sqlite3`, irrelevant at this app's scale.
- **Migrations:** `github.com/pressly/goose/v3` — plain numbered `.sql`
  files, embedded into the binary via `go:embed`, run automatically on
  server startup. Idempotent, no separate migration binary needed in prod.
- Both deps are already pinned in `server/go.mod` (currently
  `// indirect` — unused until the code below lands).

## Package layout

```
server/internal/store/
  db.go              open/configure *sql.DB, run migrations on startup
  migrations/
    00001_init.sql   goose migration files (see Schema Design)
  games.go           game queries
  players.go         player queries
  results.go         leaderboard queries
  reviews.go         review queries
  sessions.go        game night scheduling queries
  prices.go          price_points queries (Phase 3)
```

One file per aggregate, plain `database/sql` + hand-written SQL (no ORM —
the query surface here is small enough that an ORM buys nothing but
indirection).

## Connecting

- Path from `DB_PATH` env var, default `./data/rollc.sqlite` (relative to
  `server/`, matches how `.env` loading was scoped). `data/*.sqlite` is
  already gitignored.
- On open, immediately run:
  ```sql
  PRAGMA journal_mode = WAL;
  PRAGMA foreign_keys = ON;
  ```
  WAL so readers don't block writers. `foreign_keys` is off by default in
  SQLite and has to be turned on per-connection — easy to forget.
- **Concurrency:** SQLite serializes writes internally no matter what
  connection pool you configure. Don't fight it — either
  `db.SetMaxOpenConns(1)`, or accept occasional `SQLITE_BUSY` and retry
  (goose itself and most SQLite drivers support a busy-timeout pragma,
  which is the simpler fix: `PRAGMA busy_timeout = 5000;`). At this app's
  traffic (one group of friends) this is a non-issue in practice, but
  configure it correctly anyway rather than silently getting it wrong.

## Migrations workflow

- goose file naming: `NNNNN_description.sql`, each with `-- +goose Up` /
  `-- +goose Down` sections.
- Embed the whole `migrations/` directory with `go:embed`, hand the
  embedded FS to `goose.Up()` on every server start — no manual migration
  step for a project this size, dev and prod both just start the binary.
- Author new migrations by hand (no `goose create` binary dependency
  needed — it's just a naming convention).

## Dev workflow

- `make db-shell` (to add): opens `server/data/rollc.sqlite` with the
  `sqlite3` CLI for ad-hoc `SELECT`s.
- Resetting local state during development: just delete the `.sqlite`
  file and restart — migrations recreate it from scratch.

## Deferred / not now

- **Backups:** once this is actually deployed (Phase 6), Litestream is the
  standard answer for continuous SQLite → object-storage replication.
  Not relevant while it's running on a laptop.
- **Auth:** see [[Schema Design]]#Players (\"users\") — there isn't any yet,
  by design.

## Build order

1. `store.Open(path string) (*Store, error)` — connect, pragmas, run
   migrations. Wire into `cmd/server/main.go`.
2. First migration: `games`, `players` (the two tables everything else
   hangs off of).
3. `price_points` migration + `store.RecordPrices` /
   `store.DetectSales` — unblocks TASKS.md Phase 3.
4. `game_results` / `reviews` / `sessions` migrations + queries, one
   per Phase 4 feature, each behind its own `GET/POST` handler in
   `internal/httpapi`.
