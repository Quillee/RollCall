---
type: project
repo: bgg_prices
project: rollcall
status: in-progress
created: 2026-12-09
updated: 2026-12-22
settings:
  grill: full
  mode: handoff
  feature-grill: quick
tags:
  - project
  - step-by-step
---

# RollCall

> [!info] Next up
> F02 Admin account is in-progress: [[bgg_prices/admin-account/prd-admin-account|F02 PRD]]. Next: 02 Admin setup command (you), step 1. Run /step-by-step resume admin-account.

## Vision

RollCall is the home page for our board gaming group. Anyone in the group can browse the games we own, say honestly what they think of them through anonymous reviews, see when and where the next game night is, and read that night's menu: a restaurant-style menu where the appetizers, entrées and desserts are games. One admin keeps it all current. Nobody else needs an account.

## Success Criteria

- The site is live at a public URL and works on a phone.
- The admin can bring the whole collection in from BGG, and add games BGG lacks, without touching the database.
- Every game night has its date, host and location published before it happens, with a menu attached.
- Members leave reviews that cannot be traced back to them, not even through server logs.
- Nobody but the admin can change the collection, the schedule or the menu.

## Milestones

| # | Milestone | Target | Exit criteria |
|---|-----------|--------|---------------|
| M1 | Game night launch | n/a | Deployed at a public URL with collection, reviews, schedule and menu working end to end |
| M2 | Wishlist prices | n/a | Wishlist shows current best prices, and price drops raise alerts |
| M3 | Leaderboard | n/a | Admin records results and standings are visible per game and overall |

## Features

| # | Feature | Milestone | Priority | Depends on | Status | PRD | Notes |
|---|---------|-----------|----------|------------|--------|-----|-------|
| F01 | Database foundation | M1 | P1 | none | done | [[bgg_prices/database-foundation/prd-database-foundation\|F01 PRD]] | SQLite store, embedded migrations on startup, games table. Prior art in old_docs/database |
| F02 | Admin account | M1 | P1 | none | in-progress | [[bgg_prices/admin-account/prd-admin-account\|F02 PRD]] | Single admin login guarding every write except reviews |
| F03 | Collection management | M1 | P1 | F01, F02 | not-started | n/a | Admin BGG collection import plus manual add, edit, remove |
| F04 | Collection browser | M1 | P1 | F01 | not-started | n/a | Public game list and game detail pages |
| F05 | Anonymous reviews | M1 | P1 | F02, F04 | not-started | n/a | Rating and comment on game detail, rate limited, admin removal |
| F06 | Game night schedule | M1 | P1 | F01, F02 | not-started | n/a | Info only. Date, host, location, notes. Next game night banner. No RSVPs |
| F07 | Menu discovery | M1 | P1 | none | not-started | n/a | Research spike: how a menu is generated and how games map to courses |
| F08 | Game night menu | M1 | P1 | F03, F06, F07 | not-started | n/a | Restaurant style menu per game night, admin edits it |
| F09 | Deployment | M1 | P1 | F01 | not-started | n/a | Single image, SQLite volume, HTTPS, CI. Parked: which host |
| F10 | Wishlist price tracking | M2 | P2 | F01 | not-started | n/a | TASKS.md phases 1 and 2 |
| F11 | Price history and alerts | M2 | P3 | F10 | not-started | n/a | TASKS.md phase 3 |
| F12 | Leaderboard | M3 | P3 | F01, F02 | not-started | n/a | Reintroduces players. Admin records results |

### Feature graph

```mermaid
graph TD
  subgraph M1["M1 Game night launch"]
    F01["F01 Database foundation (P1)"]
    F02["F02 Admin account (P1)"]
    F03["F03 Collection management (P1)"]
    F04["F04 Collection browser (P1)"]
    F05["F05 Anonymous reviews (P1)"]
    F06["F06 Game night schedule (P1)"]
    F07["F07 Menu discovery (P1)"]
    F08["F08 Game night menu (P1)"]
    F09["F09 Deployment (P1)"]
  end
  subgraph M2["M2 Wishlist prices"]
    F10["F10 Wishlist price tracking (P2)"]
    F11["F11 Price history and alerts (P3)"]
  end
  subgraph M3["M3 Leaderboard"]
    F12["F12 Leaderboard (P3)"]
  end
  F01 --> F03
  F02 --> F03
  F01 --> F04
  F02 --> F05
  F04 --> F05
  F01 --> F06
  F02 --> F06
  F03 --> F08
  F06 --> F08
  F07 --> F08
  F01 --> F09
  F01 --> F10
  F10 --> F11
  F01 --> F12
  F02 --> F12
```

## Cross-cutting Decisions

- **D1 Stack.** SolidJS and Vite frontend, Go `net/http` backend, shared JSON types in the api-contract package kept in step with the Go domain types. The existing design system and components are the UI vocabulary.
- **D2 Persistence.** One SQLite database, pure-Go driver, migrations embedded in the binary and run on startup. See [[old_docs/database/Implementation Plan|Implementation Plan]] and [[old_docs/database/Schema Design|Schema Design]] as prior art, not a contract.
- **D3 Identity.** Exactly one account: the admin. Every write except posting a review requires the admin. Visitors are anonymous. There are no player profiles in M1, so hosts are free text. This supersedes the players and RSVP tables in the old schema draft.
- **D4 Review anonymity is structural.** A review stores no author and no IP. Rate limiting happens in memory at the HTTP layer, and request logging must not record identifying data next to review writes.
- **D5 BGG is the source of truth for game data.** Imported games keep their BGG id and metadata. Calls respect BGG's queueing and rate limits through caching and retries. The API key comes from the environment.
- **D6 One deployable.** A single image serves the built frontend and the API, with the SQLite file on a persistent volume.
- **D7 Testing.** Aim for about 30% coverage. Most flows get an integration test. Unit tests only for shared code and regression-critical code. UI tests kept to a minimum.

## Constraints

- A hobby project for one friend group. Low traffic, small budget, one developer.
- No target dates yet. Milestones finish when their exit criteria are met.

## Assumptions and Open Questions

- Assumption: the admin also manages the collection, the schedule and review moderation, since nobody else can.
- Sequencing: F01's data model is settled first, because it shapes every other PRD. Once its PRD is approved, the ready features are pre-designed against it (orchestrate).
- Assumption: M2 and M3 follow the existing TASKS.md phases. They will be re-grilled before they start.

> [!question] Q1: How is a menu generated?
> Owned by F07 Menu discovery. Its answer sets F08's scope.

> [!question] Q2: Which host?
> Owned by F09 Deployment. Options already noted: Fly.io, Hetzner, home server.

## Out of Scope

- Accounts for anyone except the admin, player profiles, and RSVPs. Player profiles return only with the M3 leaderboard.
- Notifications of any kind in M1.
- Native mobile apps.

## Change Log

- 2026-12-09: Created. Settings: grill=full, mode=handoff, feature-grill=quick.
- 2026-12-09: Roadmap approved as proposed: 12 features across 3 milestones. Order: F01 first in handoff mode, then pre-design the other ready PRDs against its data model.
- 2026-12-09: Added D7 testing policy from the F01 grill.
