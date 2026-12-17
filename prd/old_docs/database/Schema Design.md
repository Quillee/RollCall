# Database — Schema Design

Companion to [[Implementation Plan]]. This is the "what shape", covering
every feature on the README roadmap: price tracking, leaderboard,
collection + anonymous reviews, and game night scheduling.

Draft — not yet built, no migration numbers assigned. Treat table/column
names here as a starting proposal, not a contract.

## Players ("users")

Deliberately loose, per the brief: a player is just a name, nothing else.

```sql
CREATE TABLE players (
  id         INTEGER PRIMARY KEY,
  name       TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

No password, no email, no session/auth of any kind. Whoever picks a name
*is* that player — this is a trust-your-friends model, not an accounts
system. Trade-offs worth being explicit about:

- Nothing stops two people from picking the same name (unique constraint
  just means the *second* person to try gets rejected/asked to pick
  another — there's no ownership behind the name).
- No recovery story because there's nothing to recover — if someone wants
  to "become" a different existing player there's no gate stopping them.
- If this ever needs to be less loose (e.g. a private link per person so
  "Alex" can't accidentally submit as "Sam"), the natural next step is a
  `player_tokens` table (random token → player_id) checked via a cookie or
  localStorage value — still no password, just unguessable tokens. Not
  needed now; noting it so the loose version doesn't get load-bearing
  assumptions built on top of it later.

## Games

One row per board game the app knows about, whether it's a wishlist entry,
an owned copy, both, or neither yet.

```sql
CREATE TABLE games (
  id         INTEGER PRIMARY KEY,
  bgg_id     INTEGER UNIQUE,        -- nullable: not every game needs a BGG link
  name       TEXT NOT NULL,
  image_url  TEXT,
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

`bgg_id` is nullable + unique so BGG-sourced rows can't duplicate, while
still allowing a manually-added game with no BGG presence.

## Wishlist tracking (Phase 1–2)

```sql
CREATE TABLE wishlist_items (
  id                 INTEGER PRIMARY KEY,
  game_id            INTEGER NOT NULL REFERENCES games(id),
  wishlist_priority  INTEGER NOT NULL CHECK (wishlist_priority BETWEEN 1 AND 4),
  added_at           TEXT NOT NULL DEFAULT (datetime('now'))
);
```

`wishlistpriority = 5` ("Don't buy this") is filtered out before it ever
reaches the database — see TASKS.md Phase 1 — so the CHECK constraint caps
at 4 deliberately, as a second line of defense.

## Price history (Phase 3)

```sql
CREATE TABLE price_points (
  id           INTEGER PRIMARY KEY,
  game_id      INTEGER NOT NULL REFERENCES games(id),
  store        TEXT NOT NULL,
  price        REAL NOT NULL,
  currency     TEXT NOT NULL,
  in_stock     INTEGER NOT NULL,  -- 0/1, SQLite has no native boolean
  recorded_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX idx_price_points_game_store_time
  ON price_points (game_id, store, recorded_at);
```

Matches TASKS.md Phase 3's indexing note exactly. `store.DetectSales`
becomes: latest row vs. the row before it per `(game_id, store)`.

## Collection (owned games)

```sql
CREATE TABLE collection_items (
  id          INTEGER PRIMARY KEY,
  game_id     INTEGER NOT NULL REFERENCES games(id),
  acquired_at TEXT,
  notes       TEXT
);
```

Deliberately separate from `wishlist_items` — a game can be owned, wished
for, both (someone already has it but a friend wants their own copy), or
neither (just referenced by a game night session).

## Anonymous reviews

```sql
CREATE TABLE reviews (
  id         INTEGER PRIMARY KEY,
  game_id    INTEGER NOT NULL REFERENCES games(id),
  rating     INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
  comment    TEXT,
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

No `player_id` column, full stop — anonymity is structural, not a UI
choice layered on top of attributed data. Two things to actually respect
that in the implementation, not just the schema:

- Don't log request IPs (or anything else identifying) alongside review
  writes, even for debugging — a join against web server logs would
  quietly de-anonymize this.
- Basic abuse guardrails still need *something* per TASKS.md Phase 4 (rate
  limit by IP at the HTTP layer is fine — just don't persist that IP next
  to the review row).

## Leaderboard

```sql
CREATE TABLE game_results (
  id         INTEGER PRIMARY KEY,
  game_id    INTEGER NOT NULL REFERENCES games(id),
  played_at  TEXT NOT NULL DEFAULT (datetime('now')),
  notes      TEXT
);

CREATE TABLE game_result_players (
  game_result_id INTEGER NOT NULL REFERENCES game_results(id),
  player_id      INTEGER NOT NULL REFERENCES players(id),
  is_winner      INTEGER NOT NULL DEFAULT 0,  -- allows co-op/team ties: >1 winner per result
  score          INTEGER,                      -- nullable: not every game has a numeric score
  PRIMARY KEY (game_result_id, player_id)
);
```

`is_winner` is per-player rather than a single `winner_id` on
`game_results` so co-op wins/losses and team games (multiple winners) work
without a special case.

## Game night scheduling

```sql
CREATE TABLE sessions (
  id            INTEGER PRIMARY KEY,
  scheduled_at  TEXT NOT NULL,
  host_player_id INTEGER REFERENCES players(id),  -- nullable, matches loose players
  location      TEXT,
  notes         TEXT,
  created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE session_rsvps (
  session_id    INTEGER NOT NULL REFERENCES sessions(id),
  player_id     INTEGER NOT NULL REFERENCES players(id),
  status        TEXT NOT NULL CHECK (status IN ('yes', 'no', 'maybe')),
  responded_at  TEXT NOT NULL DEFAULT (datetime('now')),
  PRIMARY KEY (session_id, player_id)
);
```

"Next game night" (README's planned homepage banner) is just:
`SELECT * FROM sessions WHERE scheduled_at > now() ORDER BY scheduled_at LIMIT 1`.

## Open questions

- Should `collection_items` and `wishlist_items` collapse into one table
  with a status enum instead of two tables? Leaning no — the fields they
  need diverge (priority vs. acquired_at) and they're populated by
  different flows (BGG import vs. manual add).
- Does `game_results` need a `location`/`session_id` link back to
  `sessions`, so "who won at last Tuesday's game night" is queryable
  directly? Probably yes once both features exist — flagging now so it's
  not forgotten, not deciding it here.
