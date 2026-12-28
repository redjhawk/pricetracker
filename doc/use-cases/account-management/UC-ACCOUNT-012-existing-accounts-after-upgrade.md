# UC-ACCOUNT-012 — Existing accounts keep working after the upgrade

**Primary actor:** Operator, then existing user and administrator
**Supporting systems:** PriceFollower server, `pricefollower admin-password` command
**Trigger:** The operator installs the version that delivers account management on an installation with existing accounts.
**Origin:** Issue #277, owner answer 10: users that already exist are not forced to change their password.
**Covers:** FR-ACCOUNT-010, FR-ACCOUNT-024, FR-ACCOUNT-013

## Preconditions

- The installation has the administrator and regular users created before this change, in protected mode.

## Main flow

1. The operator upgrades and starts the server.
2. An existing user logs in with their current password and sees their items, not the change-password screen (FR-ACCOUNT-010).
3. The operator runs `pricefollower admin-password`; it prints a generated password for `admin`, ends the administrator's login sessions and does not force a change (FR-ACCOUNT-010).
4. The administrator logs in with that password, sees the user list, and finds "No" in the "Temporary password" column of the existing users (FR-ACCOUNT-013).

## Alternatives and errors

- **Login, attempt limits, 30-day sessions, Log out, open and protected modes, username rules, Information and Settings:** they behave as before; the first user added in open mode still inherits the existing items and settings (FR-ACCOUNT-024).
- **Test suite:** `gofmt -l .` prints nothing, and `go vet ./...`, `go test ./...`, `node --test scripts/*.test.mjs`, `npm run build` and `npx playwright test` succeed (FR-ACCOUNT-024).

## Postconditions

- No existing account has a temporary password.
