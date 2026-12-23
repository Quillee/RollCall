---
type: prd
repo: bgg_prices
task: database-foundation
prd: database-foundation
project: "[[bgg_prices/project-rollcall|Project RollCall]]"
feature: 1
status: done
created: 2026-12-09
updated: 2026-12-22
settings:
  grill: quick
  own: most
  hints: graduated
  stop: scaffold
  level: familiar
tags:
  - prd
  - step-by-step
---

# Database foundation

> [!info] Next up
> Nothing. Every task is done. Next: `/project-status next` to update the roadmap and pick the next feature.

## Tasks

| # | Task | Owner | Depends on | Status | Walkthrough | Notes |
|---|------|-------|------------|--------|-------------|-------|
| 01 | Dependencies | claude | none | done | n/a | Pure-Go SQLite driver and goose in go.mod. Review: None, mechanical |
| 02 | Test harness | claude | 01 | done | n/a | Temp-dir database helper for integration tests. Review: None, test-only code |
| 03 | Open the store | you | 01 | done | [[bgg_prices/database-foundation/03.01-open-the-store\|03 Open the store]] | Open and Close, SQLite settings, data directory creation |
| 04 | Migration runner | claude | 03 | done | n/a | Embedded migrations applied on every open, idempotent. Review: Light, applies migrations but relies on goose plus the store integration tests, and a defect fails loudly at startup. goose pinned to v3.29.0: newer versions raise modernc.org/libc above the version the SQLite driver requires |
| 05 | Games migration | you | 04 | done | [[bgg_prices/database-foundation/05.04-games-migration\|05 Games migration]] | First real table, per the M1 data model below |
| 06 | Shared Game type | claude | 05 | done | n/a | Go domain type and its api-contract mirror. Review: None, mechanical |
| 07 | Games queries | you | 05, 06 | done | [[bgg_prices/database-foundation/07.05.06-games-queries\|07 Games queries]] | Upsert by BGG id, manual create, get, list |
| 08 | Startup wiring | claude | 04 | done | n/a | DB_PATH config, open on startup, close on shutdown, fail fast. Review: Light, startup path with existing tests. Also add sql to air's include_ext so migration edits restart the dev server |

### Dependency tree

```mermaid
graph TD
  T01["01 Dependencies (claude)"]
  T02["02 Test harness (claude)"]
  T03["03 Open the store (you)"]
  T04["04 Migration runner (claude)"]
  T05["05 Games migration (you)"]
  T06["06 Shared Game type (claude)"]
  T07["07 Games queries (you)"]
  T08["08 Startup wiring (claude)"]
  T01 --> T02
  T01 --> T03
  T03 --> T04
  T04 --> T05
  T05 --> T06
  T05 --> T07
  T06 --> T07
  T04 --> T08
```

## Problem Statement

RollCall has no persistence. Every M1 feature (collection, reviews, game night schedule, menu) needs to store data, and the group wants the data model settled before those features are designed, so each one builds on the same picture instead of inventing its own.

## Solution

A single SQLite database that the server opens on startup, migrating itself to the current schema with no manual step, plus a `games` table and queries that the collection import (F03) and browser (F04) build on. The PRD also fixes the M1 data model that later features add their own tables against.

## User Stories

1. As the developer, I want the server to create and migrate its database on startup, so that dev and prod never need a manual migration step.
2. As the developer, I want restarting the server to leave an up-to-date database untouched, so that restarts are safe.
3. As the developer, I want foreign keys enforced on every connection, so that bad references fail loudly instead of corrupting data.
4. As the developer, I want concurrent reads during a write not to fail, so that the site stays responsive while the admin imports games.
5. As the admin, I want re-importing a BGG game to update it rather than duplicate it, so that imports can be repeated safely.
6. As the admin, I want to store games that are not on BGG, so that the collection can be complete.
7. As a feature developer, I want one agreed M1 data model, so that collection, reviews and schedule features fit together.
8. As the operator, I want the database location to be configurable, so that production can keep it on a persistent volume.
9. As the operator, I want the server to refuse to start when the database cannot be opened or migrated, so that failures are obvious.

## Implementation Decisions

**Store.** A store module owns the single database handle. Opening it creates the data directory if needed, applies the SQLite connection settings (write-ahead logging, foreign keys on, a busy timeout), and runs all pending migrations before returning. Closing it releases the handle. Opening a database that is already current is a no-op.

**Migrations.** Plain numbered SQL files with up and down sections, embedded in the server binary and applied on every open. Each later feature adds its own migration for its own tables, following the data model below. Migrations are append-only once merged.

**Configuration.** The database path comes from a `DB_PATH` environment variable with a local default under the server's data directory (already ignored by git). Startup fails fast if the store cannot be opened or migrated.

**Games queries.** Insert-or-update keyed on BGG id (the import path), create without a BGG id (the manual path), get by public id, and list. Names are required. BGG metadata is optional, so a manual game can leave it empty.

**Shared types.** A Go domain type for a game and its mirror in the api-contract package, kept in sync by hand (D1).

**M1 data model.** F01 builds only `games`. The other tables are agreed here and built by the feature named in brackets.

```mermaid
erDiagram
  games ||--o{ collection_items : "owned as"
  games ||--o{ reviews : "reviewed in"
  games {
    int id PK
    text public_id "unique, v4 UUID"
    int bgg_id "unique, nullable"
    text name
    int year_published
    text image_url
    text thumbnail_url
    int min_players
    int max_players
    int min_playing_time_minutes
    int max_playing_time_minutes
    real weight "BGG average weight"
    text description
    text add_description "admin notes, after M1"
    text bgg_synced_at
    text created_at
    text updated_at
  }
  collection_items {
    int id PK
    int game_id FK
    text acquired_at
    text notes
    text created_at
  }
  reviews {
    int id PK
    int game_id FK
    int rating "1 to 5"
    text comment
    text created_at
    text deleted_at "admin removal"
  }
  game_nights {
    int id PK
    text starts_at
    text host "free text"
    text location
    text notes
    text created_at
    text updated_at
  }
```

- `games` [F01]: one row per game the app knows about, owned or not. `id` is internal, for foreign keys; `public_id` is a random UUID for anything outside the server. `bgg_id` is unique and nullable, so imports cannot duplicate and manual games are allowed. The metadata columns keep what F07 menu discovery is likely to need (weight, playtime, player counts). `add_description` holds the admin's own notes on a game. The column exists now, but the feature comes after M1, so M1 code does not read or write it, and BGG imports must never overwrite it.
- `collection_items` [F03]: a game the group owns. Separate from `games`, so M2's wishlist can reference games the group does not own.
- `reviews` [F05]: attach to `games`, so they survive a game leaving the collection. No author and no IP columns, ever (D4). Admin removal is a soft delete.
- `game_nights` [F06]: information only, with the host as free text (D3). No RSVPs.
- **Not modeled here:** the menu (designed by F08 after F07 discovery), and anything for the admin account (F02 keeps credentials in the environment with a signed cookie, so it has no tables).

## Testing Decisions

- Follows project decision D7: integration tests first, unit tests only for shared or regression-critical code, about 30% coverage.
- **Seam:** the store module's public functions, run against a real SQLite file in a per-test temporary directory. No mocks.
- Behaviors to prove: a fresh open applies every migration; a second open is a no-op; foreign keys are enforced; insert-or-update by BGG id never duplicates and updates metadata; a game without a BGG id can be created; a missing name is rejected; list returns what was stored.
- Startup wiring is covered by the store tests plus a check that a bad database path stops the server.
- Task 01 added only the SQLite driver; goose is added with task 04, when it is first used.
- **Command:** `make test` (runs `go -C server test ./...`).
- Prior art: none yet. These are the backend's first tests, so the test harness sets the pattern.

## Assumptions and Open Questions

- Assumption: the `games` metadata columns are the likely set. F03's import confirms them against real BGG responses and may add a migration.
- Assumption: ratings are whole numbers from 1 to 5. F05 can revisit this before its migration exists.
- Assumption: one collection item per owned copy. Whether to record who owns a copy is F03's question.

> [!question] Q1: Should the earlier draft schema be retired?
> `old_docs/database/Schema Design.md` still shows players and RSVPs, which D3 superseded. This PRD is now the source of truth for M1 tables.

## Out of Scope

- Tables for collection, reviews and game nights (each built by its own feature).
- The menu model (F08, after F07).
- Admin credentials and sessions (F02).
- Backups and the production volume (F09).
- Any HTTP endpoint.
- Pagination and sorting for the game list. Requested during task 07 and deferred; the likely home is F04, the collection browser.

## Further Notes

Prior art: [[old_docs/database/Implementation Plan|Implementation Plan]] and [[old_docs/database/Schema Design|Schema Design]]. Feature F01 of [[bgg_prices/project-rollcall|Project RollCall]].

## Change Log

- 2026-12-09: Created. Settings: grill=quick, own=most, hints=graduated, stop=prd, level=familiar.
- 2026-12-09: Split approved with 04 Migration runner flipped to claude. Stop changed from prd to scaffold at the user's request.
- 2026-12-09: Walkthroughs written for 03, 05, 07. Stage 1 scaffolded: 01 and 02 done, 03 in progress with 5 red tests.
- 2026-12-18: 03 Open the store done, 6 tests green. Step 3's explanation requirement removed at the user's request.
- 2026-12-18: 04 Migration runner done. Stage for 05 scaffolded with 8 red tests.
- 2026-12-18: Added `games.public_id` (v4 UUID, generated by the database) at the user's request. Claude wrote the task 05 migration.
- 2026-12-18: 05 Games migration done. Unrated weight is stored as NULL, and `name` has a case-insensitive index.
- 2026-12-18: 06 Shared Game type done. `GetGame` looks up by public id. Stage for 07 scaffolded with 11 red tests.
- 2026-12-18: `games.playing_time_minutes` replaced by `min_playing_time_minutes` and `max_playing_time_minutes` at the user's request, matching BGG's minplaytime and maxplaytime.
- 2026-12-21: `games.add_description` added by the user: admin notes, a feature planned for after M1. The column exists in M1; the Go and TypeScript types and the queries leave it out.
- 2026-12-22: 07 Games queries done, all tests green. Optional pagination and sorting deferred to later at the user's request.
- 2026-12-22: 08 Startup wiring done: DB_PATH (default data/rollc.sqlite), open and migrate on startup, close on shutdown, exit on failure, air reloads on .sql changes. Three tests, two mutation checks, and a real run against a scratch database. Feature complete.
