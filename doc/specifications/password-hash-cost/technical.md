# Technical specification: password hash cost and upgrade at login

Status: ready (issue #269)
Functional specification: [functional.md](functional.md) (FR-PWD-COST-001..009).
Use cases: `doc/use-cases/password-hash-cost/` (UC-PWD-COST-001..007).
Test cases: [testcases.md](../../changes/2026-12-24-1411-issue-269-passwords-raise-the-pbkdf2-cost-and-upgr/testcases.md) (TC-001..TC-015).
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), "Log in" (note only; no contract change).
Builds on [login-attempt-limits](../login-attempt-limits/technical.md) (#266, already on the base branch): `hashSlot`, `acquireLoginCheck`, `checkPassword`, `dummyPasswordHash`.

## Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-PWD-COST-001 | FR-PWD-COST-001 | `passwordIterations` defaults to the constant `currentPasswordIterations = 600_000`; `HashPassword` (user creation, `ResetAdminPassword`) writes it. | `internal/service/auth.go` |
| TS-PWD-COST-002 | FR-PWD-COST-002 | No migration, no start-up code touching `users`; stored hashes keep their own count and `checkPassword` already reads it. | none (tests only) |
| TS-PWD-COST-003 | FR-PWD-COST-003, -004, -005, -009 | `checkPassword` computes the replacement hash while it still holds the slot, only after a match with `iterations < passwordIterations`; `Login` stores it after the session and last-login are recorded. A failed or refused login never reaches the store call. | `internal/service/auth.go` |
| TS-PWD-COST-004 | FR-PWD-COST-006 | New `Store.UpgradePasswordHash(ctx, userID, oldHash, newHash) (bool, error)`: `UPDATE users SET password_hash = ? WHERE id = ? AND password_hash = ?`; false when no row matched. | `internal/store/users.go`, `internal/service/auth.go` |
| TS-PWD-COST-005 | FR-PWD-COST-007 | A store error of the upgrade is logged (`log.Printf`, no password or hash in the message) and ignored; the login returns its token. | `internal/service/auth.go` |
| TS-PWD-COST-006 | FR-PWD-COST-008 | The upgraded hash is computed inside the existing `hashSlot` hold of the check: one computation at a time, same bounded wait and `LOGIN_BUSY` rule. `dummyPasswordHash` uses `passwordIterations` (600 000), unchanged code. | `internal/service/auth.go` |

## Backend

### Service (`internal/service/auth.go`)

- Cost: `const currentPasswordIterations = 600_000`; `var passwordIterations = currentPasswordIterations` (tests of the service package still lower the variable; the comment says "about 6 s on ARMv6"). The variable is the "current hash cost" of every rule below, so a test that sets it controls both new hashes and the upgrade rule.
- `parsePasswordHash(stored string) (iterations int, salt, want []byte, ok bool)`: the parsing now inline in `checkPassword` (4 parts, prefix `pbkdf2-sha256`, numeric `iterations >= 1`, valid base64). Malformed → `ok == false`: never matches, never upgraded (FR-PWD-COST-005 corner case, TC-009).
- `newPasswordHash(password string) (string, error)`: random salt, `pbkdf2.Key` with `passwordIterations`, stored text format. It does not take the slot. `HashPassword(ctx, password)` keeps the cancellable `pbkdf2Key` path (user creation, admin reset: unbounded wait, as today) and still writes the same format; both share one format helper so there is a single place that builds the string.
- `checkPassword(ctx, stored, password) (matches bool, upgraded string, err error)`:
  1. `parsePasswordHash`; malformed → `false, "", nil`.
  2. `acquireLoginCheck(ctx)`; `defer <-hashSlot`; call `beforePasswordCheck` (existing hook).
  3. Compute the key; `ctx.Err() != nil` → `false, "", ctx.Err()`; compare in constant time.
  4. When it matches and `iterations < passwordIterations`: call `beforeHashUpgrade(ctx)` when set (test hook, still holding the slot), then `newPasswordHash(password)`, then `ctx.Err() != nil` → `false, "", ctx.Err()` (cancelled during the upgrade computation: the login is cancelled, nothing stored; the check before the upgrade has the same rule). A hash computation error (random source) is not a login failure: `true, "", nil`, no upgrade.
  5. Return `true, upgraded, nil`. The slot is released on return, so nothing waits while the store is written.
  The unknown username uses `dummyPasswordHash()` (600 000): it never matches, so it never upgrades and costs the same check as a current-cost account (FR-PWD-COST-008, TC-015).
- `Login`: same order as today up to the successful check. After `RecordLogin` succeeds and before returning the token:
  ```go
  if upgraded != "" {
      if s.beforeHashUpgradeStore != nil { s.beforeHashUpgradeStore(ctx) } // test hook, slot released
      if _, err := s.store.UpgradePasswordHash(ctx, user.ID, user.PasswordHash, upgraded); err != nil {
          log.Printf("upgrade password hash of user %d: %v", user.ID, err)
      }
  }
  ```
  The block body lives in the helper `storeUpgradedHash(ctx, user, upgraded)`. `user.PasswordHash` is the hash read before the check, so a concurrent replacement (`admin-password`, FR-PWD-COST-006) makes the conditional update match no row and the newer hash stays. The reset ends the admin's sessions; because the upgrade is stored after the session, a reset run between the check and the store (TC-010 hook) also deletes the session created by that login, so the old password gains nothing. The login response is unchanged; the return value of `UpgradePasswordHash` (updated or not) is not needed by the caller.
- Test hooks, for tests only, next to `BeforePasswordCheck`: `Options.BeforeHashUpgrade func(context.Context)` (stored in `Service.beforeHashUpgrade`; called while the login holds the slot, before the replacement hash is computed; TC-013 blocks in it and TC-008 cancels the context in it) and `Options.BeforeHashUpgradeStore func(context.Context)` (stored in `Service.beforeHashUpgradeStore`; called after the slot is released, before the conditional update; TC-010 runs `ResetAdminPassword` in it, which needs the slot, so it cannot run earlier). `internal/service/service.go` holds the fields and the `Options` wiring.

### Store (`internal/store/users.go`)

- `func (s *Store) UpgradePasswordHash(ctx context.Context, userID int64, oldHash, newHash string) (bool, error)`: single `UPDATE users SET password_hash = ? WHERE id = ? AND password_hash = ?`; `RowsAffected() > 0`. One statement, atomic in SQLite, so no explicit transaction. It touches no other column and no session (FR-PWD-COST-009).

### HTTP

`internal/httpapi/auth.go` unchanged: the login handler calls `Service.Login`; response, cookie and errors are the same. `cmd/pricefollower/main.go` unchanged: `admin-password` calls `ResetAdminPassword`, which uses `HashPassword`.

### Persistence, migrations, concurrency, errors

- No schema change, no migration, no start-up step (FR-PWD-COST-002). Rollback of the code is safe: a 600 000-iteration hash is a valid stored hash for the previous version too, because it reads the count from the hash and only its new-hash cost differs.
- Data at risk: the `users.password_hash` of an account at its next login. The conditional update cannot overwrite a newer hash; a failed update leaves the previous valid hash.
- Concurrency: `hashSlot` (size 1) serialises the check and the replacement computation of one login as one hold. Time held per upgrading login is about 2 checks (about 12 s on the device once per account); the 4-waiting bound of #266 stays, so a login waiting behind it is refused busy as before. No lock is held while writing to the store. Two concurrent upgrades of the same account: the second conditional update finds the hash already replaced and does nothing.
- Errors: cancelled context and busy refusal as in #266; upgrade store errors are logged and ignored.
- Compatibility: stored format unchanged; existing hashes verify as before.

## API

No endpoint, field, status code or error changes. `API_SPECIFICATION.md` "Log in" gets one note (done in this stage): since 2026-12-24 (issue #269), a successful login may replace a lower-cost stored hash; the login time grows once per account; request, response and errors are unchanged.

## Frontend

Not affected: no screen, message or request changes (FR-PWD-COST-009). The login button keeps its existing busy state during the longer check.

## Files to change

- `internal/service/auth.go`: cost constant, `parsePasswordHash`, `newPasswordHash`, `checkPassword` signature and upgrade, `Login` store call, hooks use.
- `internal/service/service.go`: `beforeHashUpgrade`, `beforeHashUpgradeStore` fields and `Options.BeforeHashUpgrade`, `Options.BeforeHashUpgradeStore`.
- `internal/store/users.go`: `UpgradePasswordHash`.
- `API_SPECIFICATION.md`: the "Log in" note (done in this stage).
- Callers of `checkPassword` in existing tests (`internal/service/login_attempt_limits_test.go` and others) adapt to the new return values only if they call it directly.

## Tests

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-001, TC-009, TC-011, TC-015 | `internal/service/password_hash_cost_test.go` (TC-011 may sit in `internal/store/password_hash_cost_test.go`) | TC-001 and TC-015 set `passwordIterations = 600_000` for the test and restore it with `t.Cleanup` (the package `init` in `auth_test.go` lowers it to 1000); TC-009 calls `parsePasswordHash`/`checkPassword`; TC-011 calls `Store.UpgradePasswordHash` with a matching and a non-matching old hash |
| TC-004, TC-007, TC-008, TC-012 | `internal/service/password_hash_cost_test.go` | legacy hashes built by an independent PBKDF2 helper in the test (`crypto/pbkdf2` with literal counts); `Service.Login` directly with `newSessionService`; TC-012 makes the update fail with a SQLite trigger `BEFORE UPDATE OF password_hash ... RAISE(ABORT, ...)` dropped afterwards; iteration counts read by parsing the stored string; tests that need "current cost" 600000 set `passwordIterations` as above, others may use a lower current cost to stay fast |
| TC-010, TC-013, TC-014 | `internal/service/password_hash_cost_test.go` | `Options.BeforeHashUpgrade` / `BeforeHashUpgradeStore` hooks; TC-014 reuses the busy rule (hold the slot, fill `maxWaitingLoginChecks`, observe with `WaitingLoginChecks()`) |
| TC-002, TC-003, TC-005, TC-006 | `internal/httpapi/password_hash_cost_test.go` | real handlers through `httptest` (`newSettingsServer`), full cost 600 000 (the `httpapi` package cannot lower the unexported variable, so these tests also prove the default); users API for TC-002; `ResetAdminPassword` for TC-003; direct `UPDATE users SET password_hash` with an independently built legacy hash to seed TC-005/006; items and settings compared through the API |
| TC-004 (start-up part) | `internal/httpapi/password_hash_cost_test.go` | open the database, build the service and router twice, compare stored hashes byte for byte |

No e2e test: no user interface change (see testcases.md).

## Refactoring

- R-1 split `checkPassword` parsing into `parsePasswordHash` and the hash string building into a shared helper. Reason: the check, the upgrade and the malformed rule (TC-009) all need the parsed form, and the format must be built in one place. Scope: `auth.go` only. Risk: low; the existing login tests of #266 cover the check paths.

## Manual follow-ups

- None required for the change itself.
- Awareness: the Go tests of `internal/httpapi` that create the admin password or a user and log in now run PBKDF2 at 600 000 iterations (about 6 times slower per hash than before). If the CI duration becomes a problem, a later change can add an exported test setter for the cost; it is not part of this issue.
