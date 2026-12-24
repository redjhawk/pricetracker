# UC-PWD-COST-002 — Log in with an older hash after the upgrade

**Primary actor:** Regular user or administrator whose password was set before this change
**Supporting systems:** PriceFollower application, login screen
**Trigger:** The actor logs in for the first time after the application was upgraded.
**Origin:** Issue #269: stored hashes are strengthened at login, without migration or action by their users.
**Covers:** FR-PWD-COST-002, FR-PWD-COST-003, FR-PWD-COST-009

## Preconditions

- The application is in protected mode.
- The actor's stored hash is a lower-cost hash, recording 100 000 iterations.
- The application was upgraded to this version and restarted.
- The actor is possibly already logged in on another device with an open session.

## Main flow

1. The server starts after the upgrade. It changes no stored hash (FR-PWD-COST-002).
2. The actor opens the login screen and submits the username and the existing password; no password reset or change is asked.
3. The application checks the password against the stored hash, at that hash's own 100 000 iterations (FR-PWD-COST-002).
4. The password is right. The application creates the session and records the last login as before (FR-PWD-COST-003).
5. The application replaces the stored hash with a new hash of the same password, with a fresh random salt and 600 000 iterations (FR-PWD-COST-003).
6. The actor sees the usual screen after login; no new screen or message appears. The login button stayed in its existing busy state a little longer, because the new hash was computed (FR-PWD-COST-009).
7. The actor logs out and logs in again with the same password; the login succeeds and the stored hash is not replaced again (see UC-PWD-COST-003).

## Alternatives and errors

- **Another open session:** a session of the same account opened on another device before the login stays valid; the account's items and settings are unchanged (FR-PWD-COST-009).
- **Administrator:** the same flow applies to `admin`.
- **Account that never logs in again:** its lower-cost hash stays stored and nothing forces an upgrade (FR-PWD-COST-002).
- **Hash that cannot be read:** a malformed stored hash never matches, so the login is refused and nothing is upgraded.
- **Wrong password:** see UC-PWD-COST-004.

## Postconditions

- The stored hash records 600 000 iterations and differs from the old one.
- The password is unchanged for the person; every session of the account is still valid, and no data of the account changed other than its stored hash (FR-PWD-COST-009).
