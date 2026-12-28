# UC-ACCOUNT-002 — A wrong current password counts toward the login attempt limits

**Primary actor:** Person using a logged-in session (user, administrator, or someone using an unattended logged-in browser)
**Supporting systems:** PriceFollower application, **Change password** dialog, [login attempt limits](../../specifications/login-attempt-limits/functional.md)
**Trigger:** The actor submits the **Change password** dialog with a wrong current password.
**Origin:** Issue #277, owner answer 7: refused with an error and counted toward the login attempt limits.
**Covers:** FR-ACCOUNT-006, FR-ACCOUNT-007

## Preconditions

- `alice` is logged in from client address A. The pair A/`alice` has no active lock.

## Main flow

1. The actor opens **Change password** and submits a wrong current password with a valid new password typed twice.
2. The application refuses the change. "The current password is incorrect." appears on the current-password field; the password and the login sessions are unchanged (FR-ACCOUNT-006).
3. The failure is counted for the pair A/`alice`, together with failed logins of the same pair.
4. After 5 consecutive failures of the pair (changes and logins together), the pair is locked for 1 minute.
5. A further attempt within the minute, a change or a login, even with the right password, is refused at once, without a password check, with "Too many failed attempts. Wait one minute and try again." (FR-ACCOUNT-006).
6. After the minute, a change with the correct current password succeeds and restarts the pair's count of failures.

## Alternatives and errors

- **Mixed failures:** 3 failed changes then 2 failed logins from A lock A/`alice`; from another client address `alice` logs in normally (FR-ACCOUNT-006).
- **Success before the lock:** after 4 failed changes and 1 successful change, 4 more failed logins followed by the right password log in (FR-ACCOUNT-006).
- **Too many password checks waiting:** the change is refused at once with "Too many login attempts are being checked. Try again in a moment." and is not counted (FR-ACCOUNT-006).
- **Rule refusals are not failures:** a new password that is too short, equal to the current one or mistyped is refused before any password check and is not counted (see [UC-ACCOUNT-001](UC-ACCOUNT-001-change-own-password.md)).
- **Server unreachable:** the error of FR-ACCOUNT-007 is shown and nothing is counted.

## Postconditions

- Only the pair A/`alice` is affected; no other pair's count changed.
- The password and all login sessions of `alice` are unchanged.
