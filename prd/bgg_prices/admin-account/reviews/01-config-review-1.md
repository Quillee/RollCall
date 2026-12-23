---
type: review
prd: admin-account
task: "01"
round: 1
risk: heavy
created: 2026-12-22
---

# Task 01 review 1: config and dependencies

Scope: `server/internal/auth/config.go` + `config_test.go`, `server/internal/httpapi/errors.go` + `errors_test.go`, `server/cmd/server/main.go` + `main_test.go`, `server/go.mod`, `server/go.sum`, `server/.env.example`. I opened other files only to check a contract:
- `server/.air.toml` and the installed `~/go/bin/air` binary, to see whether `env_files` is honoured
- `Makefile`, to see how dev starts the server
- `apps/web/src/api/api.ts` line 25, to check the error shape
- `02.01-admin-setup-command.md` and `05.04-admin-guard.md`, to see what the consumers expect from 01
- `bgg.go` and `health.go` (grep only), for the existing error style

All mutations and probes ran in a scratch copy at `/private/tmp/claude-501/s/009694022120/scratchpad/review01/server`. The worktree was not touched.

Baseline: `go test ./internal/auth/ ./internal/httpapi/ ./cmd/server/` passes, `go vet ./...` is clean, `go mod tidy -diff` shows no diff, and `go mod verify` reports all modules verified.

## Verdict

The behaviour matches the spec where it matters:
- All three settings are required.
- A bad value is reported by name and never by value, and every problem is reported in one error.
- Production is the default, and only the exact string `development` turns development mode on.
- The config loads before the store opens, so a bad config fails fast with no database side effects.
- The tests are honest, and the main_test refactor did not weaken anything.

There are no critical findings. Two important findings are gaps in what the consumers were promised (02), not bugs in the code. The rest are small fail-closed and hardening items.

## Findings

### Critical

None.

### Important

**I1. Contract gap: 02 expects "01's verify function", and none exists.** 02.01 step 3, "Done when", says the hash is checked "with 01's verify function". `auth` exports `HashPassword`, `ValidatePasswordHash`, `DecodeTOTPSecret` and `DecodeSessionKey`, but nothing that compares a password with a hash. 02 would have to call `bcrypt.CompareHashAndPassword` directly, which is the thing 02.01 step 3's "Why" argues against. Task 03 needs the same comparison.
*Disposition: fix.* Add `VerifyPassword(hash, password string) error`, a thin bcrypt wrapper, now. Otherwise, amend 02.01 to say that 03 provides it.

**I2. Contract gap: no terminal QR library was added.** 02.01 says 01 "picks the password hash and the TOTP and terminal-QR libraries, and adds them to `server/go.mod`". Its contract also lists "a terminal QR library that renders a string as a QR code to an `io.Writer`". The only QR code in go.mod is `boombuler/barcode`, an indirect dependency of `pquerna/otp` that renders `image.Image`, not terminal output.
*Disposition: fix or defer.* Either add one (for example `github.com/mdp/qrterminal/v3`), or record in the PRD log that Claude picks it when scaffolding 02. Do not leave the walkthrough pointing at something that does not exist.

### Minor

**M1. `Config` leaks every secret through `encoding/json`.** `json.Marshal(cfg)` prints `PasswordHash` in plain text and `TOTPSecret`/`SessionKey` as base64 (checked with a probe). `Format`, `GoString` and `LogValue` cover fmt and slog, but the package doc's claim "Secrets never appear in errors, logs or formatted output" stops at fmt. Nothing marshals `Config` today, so this is latent.
*Disposition: fix.* It is cheap: add a `MarshalJSON` that returns the redacted form, or tag the fields with `json:"-"`. Add `json.Marshal` to `TestConfigFormattingRedactsSecrets`.

**M2. There is no upper bound on bcrypt cost.** A hash at cost 31 passes `ValidatePasswordHash`, and comparing against it took more than 120 s before I killed the probe. In practice it never returns. Once 07 lands, every login attempt with such a hash pins a core. The operator supplies the hash, so this is self-inflicted, but it is the kind of malformed value the spec says should fail at startup.
*Disposition: fix.* Add `maxBcryptCost` (for example 14) and a test case.

**M3. A malformed bcrypt body passes startup.** `bcrypt.Cost` only parses the `$2x$NN$` prefix and the length. `"$2a$10$" + 53 × "!"` validates, then every compare fails with `illegal base64 data`. This fails closed (login is impossible), but late and confusingly, against "Startup fails if any is missing or malformed". The `$2x$` version also passes. Trailing CR, space or `'` pass too, but bcrypt ignores trailing bytes, so login still works.
*Disposition: fix.* After `Cost`, run `bcrypt.CompareHashAndPassword(hash, nil)` once and accept only `ErrMismatchedHashAndPassword`. That costs one hash at startup, about 250 ms at cost 12. Optionally check the prefix against `$2a$`/`$2b$`/`$2y$`.

**M4. The installed air ignores `env_files`.** `~/go/bin/air` is v1.61.1. Neither `strings` nor `go version -m` shows any `env_files` tag or dotenv dependency, so `.air.toml`'s `env_files = [".env"]` has no effect and `make dev-server` does not load `.env`. There is also no `server/.env` today. This predates 01, but 01 adds three more required variables, so dev startup will now fail unless they come from the shell.

The quoting advice in `.env.example` itself is correct. I checked it against `joho/godotenv` v1.5.1, which newer air releases use:
- `'$2a$12$abc'` gives `$2a$12$abc`.
- Unquoted and double-quoted values are both mangled to `a$abc`.
- `set -a; . .env` in sh keeps single-quoted values intact and mangles unquoted ones to `a2`.

*Disposition: defer.* Note it for 02 step 7 and 10. Either bump air to a release with `env_files`, or document `set -a; . ./.env` in the Makefile.

**M5. The %d (and other non-string verb) protection is untested.** Removing `Format` (mutant 7) survives, because `String` and `GoString` already cover the tested verbs (`%v %+v %#v %s %x`). By my reading of fmt's `handleMethods`, `String` is not consulted for `%d`. Without `Format`, `%d` would print the `[]byte` fields as decimals, so `Format` does matter, but no test pins it. I did not run this; I reasoned it from fmt's source.
*Disposition: fix.* Add `%d` and `%q` to the verb list in `TestConfigFormattingRedactsSecrets`, plus `fmt.Sprintf("%d", cfg.SessionKey)` to `leaks`.

**M6. Nothing pins the config-before-store ordering.** Moving `LoadConfig` after `store.Open` (mutant 15) survives. The current order is right: a bad config should not create the database or run migrations first. The spec does not require this order, though, so it can regress silently.
*Disposition: fix (cheap).* In `TestRunStopsWhenAdminSettingsAreMissing`, assert that the `DB_PATH` file does not exist after `run()` returns.

### Nits

**N1. The comment on `testPasswordHash` is false.** `main_test.go` says the hash is "bcrypt("password") at cost 10". `CompareHashAndPassword` with "password" returns mismatch. The tests only need a well-formed cost-10 hash, so nothing breaks.
*Disposition: fix* the comment ("a well-formed cost-10 bcrypt hash").

**N2. `setRequiredEnv` sets `APP_ENV=development`.** No startup test needs this, and it means `run()` is never exercised on the production default.
*Disposition: accept or drop the line.* The unit tests cover the default.

**N3. `LogValue` is untested** (mutant 8 survives), and nothing uses slog yet.
*Disposition: accept.* Add a slog case when slog is first used.

**N4. `LoadConfig` returning a partial `cfg` on error survives** (mutant 9). Callers discard it, so this is effectively an equivalent mutant.
*Disposition: accept.*

**N5. `writeError` does not set `X-Content-Type-Options: nosniff`.** This is a defence-in-depth header for JSON error bodies that may later echo request data.
*Disposition: defer* to whoever adds security headers (F09).

**N6. `writeError` is unexported in `httpapi`.** That is fine for 05 (the guard goes in `httpapi/guard.go`) and for 07. It is noted only so nobody puts the guard in `auth`.
*Disposition: accept.*

**N7. Startup failure styles are mixed.** `main.go` still uses `log.Fatal` for the BGG variables but returns an error for the admin config. This predates 01, and it forces every `run()` test to set the BGG variables or kill the test binary.
*Disposition: defer* (out of scope).

### Checked and fine

- Missing, malformed and hostile inputs:
  - An empty value gives "not set".
  - Base32 with surrounding whitespace, or `=` in the middle, is rejected.
  - Lowercase base32 and unpadded base32 are accepted; 1Password emits both.
  - Base64 in all four standard/URL × padded/raw forms is accepted.
  - The length floors are 16 bytes (TOTP) and 32 bytes (session key).
  - The decoder errors are replaced with fixed strings, so the values never reach `errors.Join` output. Probed: `"ADMIN_PASSWORD_HASH: not set\nADMIN_TOTP_SECRET: not valid base32\nSESSION_SECRET: not valid base64"`.
  - The bcrypt.Cost error is discarded too.
  - `main` wraps the error with `%w` and does not add the values.
  - The startup log line prints only `development=`.
- Production is the default. `APP_ENV` must be exactly `development`. `Development`, `dev`, `production` and an empty value all mean production.
- Cost floor 10 and default cost 12 are sensible, and the 73-byte input is rejected (the x/crypto v0.62 behaviour, tested).
- The `{ "error": ... }` shape matches `api.ts` (`(await res.json()).error`), with `Content-Type: application/json`.
- main_test refactor:
  - The old assertion (`"open store"`, and the server must not start) is kept exactly; it is now passed to `runExpectingError`.
  - The SIGINT fallback is unchanged.
  - The new tests add a check that no value leaks.
  - Nothing was weakened.
- go.mod adds `pquerna/otp` v1.5.0 (direct; used by tests now and by 03 later) and `x/crypto` v0.62.0. It bumps x/sys from 0.49 to 0.51 transitively. tidy and verify are clean.

## Mutation table

15 of 15 run. Scoped `go test -count=1` on the affected packages.

| # | Mutation | Caught? | Test that failed |
|---|----------|---------|------------------|
| 1 | Cost floor 10 → 4 | yes | TestValidatePasswordHash/cost_too_low |
| 2 | Development default flipped (`!= "production"`) | yes | TestLoadConfigAcceptsValidSettings, TestLoadConfigDevelopmentFlag, TestConfigFormattingRedactsSecrets |
| 3 | `APP_ENV` compared case-insensitively | yes | TestLoadConfigDevelopmentFlag |
| 4 | TOTP minimum length check removed | yes | TestDecodeTOTPSecret/too_short |
| 5 | Session key minimum length check removed | yes | TestDecodeSessionKey/too_short, TestLoadConfigReportsEachBadVariableByName/malformed_SESSION_SECRET |
| 6 | TOTP value included in the error (`%q`) | yes | TestLoadConfigReportsEachBadVariableByName/malformed_ADMIN_TOTP_SECRET, TestRunStopsWhenAnAdminSettingIsMalformed |
| 7 | `Format` override deleted | **no** | (none; String/GoString cover the tested verbs, see M5) |
| 8 | `LogValue` deleted | **no** | (none; N3) |
| 9 | Partial `cfg` returned on error | **no** | (none; effectively equivalent, N4) |
| 10 | Variable name dropped from the error | yes | TestLoadConfigReportsEachBadVariableByName (all subtests) |
| 11 | Only the first error returned, not the join | yes | TestLoadConfigReportsAllProblemsAtOnce, TestRunStopsWhenAdminSettingsAreMissing |
| 12 | `ToUpper` dropped (lowercase base32) | yes | TestDecodeTOTPSecret/lowercase |
| 13 | `writeError` Content-Type line dropped | yes | TestWriteErrorWritesTheAPIErrorShape |
| 14 | `main` logs the config error and carries on | yes | TestRunStopsWhenAdminSettingsAreMissing, TestRunStopsWhenAnAdminSettingIsMalformed |
| 15 | `LoadConfig` moved after `store.Open` | **no** | (none; M6) |

Survivors: 7, 8, 9 and 15. Number 9 is effectively equivalent. Numbers 7 and 15 have cheap test fixes (M5, M6).

## Could not verify

- Whether a newer air release honours `env_files`, and which version added it. I only inspected the installed v1.61.1 binary and checked godotenv v1.5.1 behaviour directly.
- How the production deploy sets the environment (Docker `env_file`, a platform UI and so on), and whether its quoting rules differ from godotenv's. Docker Compose `env_file` quoting in particular is untested.
- The `%d` leak without `Format` (M5) is reasoned from fmt's semantics, not run.
- That 1Password accepts a 16-byte secret. 02 will generate its own length, so this only matters for hand-made secrets.

## Time

About 6 minutes of wall-clock time (23:20 to 23:26 EST), within the 25-minute budget. That includes one probe that hung on the cost-31 compare (stopped; that hang is the evidence for M2).

## Second pass (orchestrator, 2026-12-22)

Fixes applied: I1 (`auth.VerifyPassword` added), I2 (QR and terminal libraries go into go.mod in 02, step 6/7 says so), M1 (`MarshalJSON` redacted), M2 (max cost 14), M3 (startup compares once to prove the hash body decodes), M5 (`%d`, `%q`, json, base64 leaks tested), M6 (test asserts no database file after a config failure), N1 (comment fixed). Deferred: M4 (air env_files, raised with the user as PRD Q2), N5 (F09). Accepted: N2, N3, N4, N6, N7.

| # | Mutation | Caught? | Test that failed |
|---|---|---|---|
| 7 | Removed `Format` | yes | `TestConfigFormattingRedactsSecrets` |
| 15 | Load config after the store opens | yes | `TestRunStopsWhenAdminSettingsAreMissing` |
