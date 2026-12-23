---
type: prd
repo: bgg_prices
task: admin-account
prd: admin-account
project: "[[bgg_prices/project-rollcall|Project RollCall]]"
feature: 2
status: in-progress
created: 2026-12-22
updated: 2026-12-22
settings:
  grill: quick
  own: more
  stop: prd
  level: familiar
tags:
  - prd
  - step-by-step
---

# Admin account

> [!info] Next up
> [[bgg_prices/admin-account/02.01-admin-setup-command|02 Admin setup command]] (you), step 1. 8 red tests: `go -C server test ./cmd/admin-setup/`.

## Tasks

| # | Task | Owner | Depends on | Status | Walkthrough | Notes |
|---|------|-------|------------|--------|-------------|-------|
| 01 | Config and dependencies | claude | none | done | n/a | ADMIN_PASSWORD_HASH, ADMIN_TOTP_SECRET, SESSION_SECRET from the environment, fail fast when missing or malformed; hashing and TOTP libraries; shared JSON error helper for the `{ "error": ... }` shape. Review: Heavy, handles secrets |
| 02 | Admin setup command | you | 01 | in-progress | [[bgg_prices/admin-account/02.01-admin-setup-command\|02 Admin setup command]] | One-off CLI: prompts for a password, prints its hash, a new TOTP secret, a new SESSION_SECRET and a QR code for 1Password. Never part of the web server |
| 03 | Credential check | you | 01 | not-started | [[bgg_prices/admin-account/03.01-credential-check\|03 Credential check]] | Password hash plus TOTP code, clock drift window, reused codes refused, constant time |
| 04 | Session cookie | you | 01 | not-started | [[bgg_prices/admin-account/04.01-session-cookie\|04 Session cookie]] | Issue and verify a signed, expiring admin cookie with the agreed flags |
| 05 | Admin guard | you | 04 | not-started | [[bgg_prices/admin-account/05.04-admin-guard\|05 Admin guard]] | Deny-by-default middleware for non-GET /api/ requests with an allowlist, plus the Origin check (Q1: B) |
| 06 | Login rate limiter | claude | 01 | not-started | n/a | In-memory limit on login attempts, same error for every failure. Review: Heavy, guards authentication |
| 07 | Auth endpoints | claude | 03, 04, 05, 06 | not-started | n/a | POST /api/admin/login, POST /api/admin/logout, GET /api/admin/me, and the guard (05) in front of every /api/ route, wired into the router and startup; a test proves an unlisted write gets 401. Review: Heavy, authentication |
| 08 | Login page and admin state | claude | 07 | not-started | n/a | /admin/login form that 1Password can fill, an admin state the app reads, shared api-contract types. Review: Light, the server enforces access |
| 09 | Logged-in UI | claude | 08 | not-started | n/a | Header shows admin links and logout when logged in; /admin/* pages redirect to login otherwise. Review: Light, cosmetic gating only |
| 10 | 1Password end-to-end check | you | 02, 05, 09 | not-started | [[bgg_prices/admin-account/10.02.05.09-1password-end-to-end-check\|10 1Password end-to-end check]] | Manual: enrol TOTP from the setup command, log in with 1Password autofill, confirm a write is refused when logged out |

### Dependency tree

```mermaid
graph TD
  T01["01 Config and dependencies (claude)"]
  T02["02 Admin setup command (you)"]
  T03["03 Credential check (you)"]
  T04["04 Session cookie (you)"]
  T05["05 Admin guard (you)"]
  T06["06 Login rate limiter (claude)"]
  T07["07 Auth endpoints (claude)"]
  T08["08 Login page and admin state (claude)"]
  T09["09 Logged-in UI (claude)"]
  T10["10 1Password end-to-end check (you)"]
  T01 --> T02
  T01 --> T03
  T01 --> T04
  T04 --> T05
  T01 --> T06
  T03 --> T07
  T04 --> T07
  T05 --> T07
  T06 --> T07
  T07 --> T08
  T08 --> T09
  T02 --> T10
  T05 --> T10
  T09 --> T10
```

## Problem Statement

RollCall's API accepts any request from anyone. F03 (collection), F06 (schedule) and F08 (menu) are about to add writes, and the success criteria say nobody but the admin may change the collection, the schedule or the menu. There is no way to tell the admin apart from a visitor, and no page for the admin to log in from.

## Solution

One admin account, defined entirely by the server's environment. The admin logs in at `/admin/login` with a password and a six-digit TOTP code, both filled in by 1Password. The server answers with a signed cookie that lasts seven days. While it is valid, the site shows admin links and a logout button, and the server accepts the admin's writes. Every write from anyone else is refused, except posting a review (F05). A one-off setup command produces the password hash, the TOTP secret and a QR code to scan into 1Password; the website never shows them.

## User Stories

1. As the admin, I want to log in with my password and a code from 1Password, so that a leaked password alone cannot get anyone in.
2. As the admin, I want 1Password to fill both the password and the code, so that logging in takes one click.
3. As the admin, I want to stay logged in for seven days, including across deploys and restarts, so that I am not re-entering codes every day.
4. As the admin, I want to log out, so that a shared or borrowed device does not stay logged in.
5. As the admin, I want to end every session at once by changing one secret, so that a stolen cookie can be cut off.
6. As the admin, I want a setup command that generates my password hash, TOTP secret and QR code, so that enrolling 1Password needs no manual crypto.
7. As the admin, I want the site to show admin controls only when I am logged in, so that visitors see a clean public site.
8. As a visitor, I want to browse without an account, so that the group can use the site with no sign-up (D3).
9. As the operator, I want the server to refuse to start when the admin settings are missing or malformed, so that a misconfigured deploy fails loudly instead of running unprotected.
10. As the operator, I want repeated failed logins to be slowed down, so that the password and the six-digit code cannot be brute-forced.
11. As the operator, I want a failed login to say the same thing whatever was wrong, so that an attacker cannot learn which part was right.
12. As a feature developer (F03, F05, F06, F08), I want one guard that protects admin-only writes, so that each feature does not reinvent access control.
13. As a feature developer, I want to know on the frontend whether the admin is logged in, so that pages can show or hide admin controls.

## Implementation Decisions

**Credentials (D3).** Three settings come from the environment: a password hash (bcrypt or argon2id; never the plain password), a base32 TOTP secret, and a session signing key (base64, at least 32 random bytes). No tables. Startup fails if any is missing or malformed, the same way it fails on a bad database path.

**Login check.** A login succeeds only if both the password matches its hash and the TOTP code is valid. TOTP follows RFC 6238: 30-second steps, six digits, SHA-1 (what 1Password and every authenticator use). One step either side is accepted for clock drift. A code whose time step was already used is refused, tracked in memory (a single instance, D6). Comparisons are constant time. Time comes from an injected clock so it can be tested.

**Session.** A stateless signed cookie: it says "admin" and its expiry, signed with the session key (HMAC-SHA256). Lifetime seven days. Flags: `HttpOnly`, `Secure`, `SameSite=Strict`, path `/`. Logout clears the cookie on that browser only; changing the session key ends every session. The cookie carries nothing identifying (D4).

**Guard.** HTTP middleware that lets a request through only with a valid, unexpired session cookie, and for writes also checks that `Origin` matches the site. Unauthenticated gets 401; a cross-origin write gets 403. Writes are denied by default (Q1): the router sends every non-GET request under `/api/` through the guard, except an explicit allowlist that starts with `POST /api/admin/login` and later gains F05's review posting. A route nobody listed fails closed.

**Endpoints.** `POST /api/admin/login` (JSON: password, code; sets the cookie, 204), `POST /api/admin/logout` (clears it, 204), `GET /api/admin/me` (200 with `{ "admin": true }` when the cookie is valid, otherwise `{ "admin": false }`, never 401, so the frontend can ask freely). Errors use the `{ "error": ... }` JSON shape the frontend's `ApiError` reads, written by one shared server helper (added in 01) that the guard and the endpoints both use.

**Rate limiting.** Login attempts are limited in memory, per client address, with a global ceiling too. A refused attempt gets 429. Every failure (wrong password, wrong code, reused code) returns the same 401 message. The limiter keeps client addresses only in memory and never logs them (D4).

**Setup command.** A separate binary from the web server. It prompts for the password without echoing it, then prints the hash, a fresh random TOTP secret, a fresh random session signing key, and an `otpauth://` QR code in the terminal for 1Password to scan. Output goes to the terminal only; nothing is written to disk.

**Frontend.** A `/admin/login` page with password and one-time-code fields, labelled and marked up so 1Password recognises both. An app-wide admin state, loaded from `/api/admin/me` at startup and updated on login and logout. When the admin is logged in, the header shows admin links and a logout button. `/admin/*` pages redirect to the login page otherwise. This is cosmetic: the server's guard is what enforces access. Shared request and response types live in the api-contract package (D1).

## Testing Decisions

- Follows D7: integration tests first, around 30% coverage, minimal UI tests.
- **Seam 1: HTTP.** Real requests through the real router with `httptest`. They prove: the right password and code give a cookie with the agreed flags; a wrong password, wrong code or reused code gives the same 401; `/api/admin/me` reflects the cookie; logout clears it; a guarded write without a cookie gets 401, with a cookie from another origin 403; too many failed logins get 429; startup fails on missing or malformed settings.
- **Seam 2: functions with an injected clock**, for the credential check (03) and the session cookie (04): codes in the drift window pass and outside it fail, a reused code fails, an expired or tampered cookie fails. No sleeping in tests.
- **No frontend tests.** The web app has no test runner. Task 10 is a manual check in a real browser with 1Password.
- **Command:** `make test` (runs `go -C server test ./...`). The frontend is checked by `yarn typecheck`.
- **Prior art:** `server/internal/store` (temp-directory integration tests) and `server/cmd/server` (startup failure test from F01).

## Assumptions and Open Questions

- Assumption: the password is hashed with bcrypt or argon2id, decided in task 01. The setup command produces the hash.
- Assumption: CORS stays as it is. Development goes through Vite's proxy and production is one origin (D6), so the browser never sends a cross-origin cookie.
- Assumption: the login rate limit is about 5 failed attempts per address per 15 minutes, plus a global ceiling. Exact numbers are set in task 06.
- Assumption: losing access to 1Password is handled by rerunning the setup command and replacing the secrets in the environment. There is no in-app recovery.
- Assumption: until F09 sets up HTTPS, local development runs over plain HTTP, so the `Secure` flag is dropped only when the server runs in development mode. Production always sets it.

> [!question]- Q1: Should writes be denied by default? (resolved)
> Option A (opt in): each feature wraps its own write routes in the guard. Option B (deny by default): the router refuses every non-GET request under `/api/` without an admin session, except an explicit allowlist (login, and F05's review posting).
> **Answer (2026-12-22): B.** Enforced in one place, fails closed. F03, F06 and F08 add write routes without touching the guard; F05 adds its review route to the allowlist.

> [!question]- Q2: How does the dev server get its environment? (resolved)
> Found in the 01 review: the installed air (v1.61.1) ignores `env_files` in `.air.toml`, so `server/.env` is never loaded and `make dev-server` now refuses to start without the three admin settings in the shell. Options: A, upgrade air to a release that supports `env_files`; B, have the Makefile load `.env` (`set -a; . ./.env`) before starting air. Either way, the single-quote advice in `.env.example` holds. Recommendation: A, it keeps `.air.toml` as the one place. Needed before 10.
> **Answer (2026-12-23): B.** `make dev` and `make dev-server` source `server/.env` with bash before starting air; `env_files` removed from `.air.toml`. Values with `$` must be single-quoted.

## Out of Scope

- Any account besides the admin, player profiles, sign-up, and password reset by email (D3).
- Changing the password or TOTP secret from the website; that goes through the setup command and the environment.
- Server-side session storage and per-session revocation.
- HTTPS itself (F09). This feature only sets the cookie flags that rely on it.
- Guarding specific features' routes. Deny by default (Q1) covers F03, F06 and F08 automatically; F05 adds its review route to the allowlist.
- Review posting and its rate limiting (F05).

## Further Notes

Feature F02 of [[bgg_prices/project-rollcall|Project RollCall]]. Builds on [[bgg_prices/database-foundation/prd-database-foundation|F01 Database foundation]], whose PRD recorded that F02 keeps credentials in the environment with a signed cookie and has no tables.

### Review log

- 2026-12-22: 01 Config and dependencies, Heavy. 0 critical, 2 important, 6 minor, 7 nits. Fixed I1, I2, M1, M2, M3, M5, M6, N1; deferred M4 (Q2) and N5 (F09); accepted the rest. 15 mutants, 11 caught; the 2 that mattered are caught after fixes. Report: `reviews/01-config-review-1.md`. Uncommitted.

## Change Log

- 2026-12-22: Created. Settings: grill=quick, own=more, stop=prd, level=familiar.
- 2026-12-22: Grill (quick): password plus TOTP from a setup command; F02 includes a minimal frontend; stateless signed cookie, 7 days; own=more (03, 04, 05 and the manual check are yours); HTTP tests first, two clock-injected function tests, one manual 1Password check.
- 2026-12-22: Split approved, with 02 Admin setup command flipped to the user. Q1 (deny writes by default) still open.
- 2026-12-22: Q1 resolved: B, deny writes by default with an allowlist. Guard decision, task 05 notes and Out of Scope updated.
- 2026-12-22: Approved by the user: 07 now depends on 05 and wires the guard in front of /api/; 01 adds the shared JSON error helper; the setup command (02) also generates SESSION_SECRET (base64, at least 32 bytes).
- 2026-12-22: 01 done after a Heavy review; fixes applied. Q2 (dev server environment) opened from the review.
- 2026-12-22: Stage 1 scaffolded: 02 stub and 8 red tests.
- 2026-12-23: Q2 resolved: B, the Makefile loads `server/.env`. Walkthroughs 02 and 10 updated.
