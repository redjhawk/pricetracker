# UC-ACCOUNT-006 — End all login sessions of a user

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, administrator page
**Trigger:** The administrator chooses **End sessions** for a user, for example after a lost phone or a shared computer.
**Origin:** Issue #277, owner answers 14 and 15: the administrator ends all sessions of a chosen user from the user list; no session list.
**Covers:** FR-ACCOUNT-014, FR-ACCOUNT-021, FR-ACCOUNT-022

## Preconditions

- The administrator is logged in and `alice` is listed.
- `alice` is logged in in browsers A and B.

## Main flow

1. The administrator chooses **End sessions** on the row of `alice`. There is no confirmation; the button shows progress and cannot be used again meanwhile (FR-ACCOUNT-014, FR-ACCOUNT-022).
2. All login sessions of `alice` end at once.
3. A success notification says "All sessions of alice have ended."
4. At their next action, browsers A and B show the login screen (FR-ACCOUNT-021).
5. `alice` logs in again with the same password and finds her items and settings.

## Alternatives and errors

- **User without a login session:** the same notification is shown (FR-ACCOUNT-014).
- **User still has a temporary password:** it stays valid and the state does not change.
- **Server unreachable or error:** an error notification shows the server's message or "The server could not be reached."; nothing is reported as done (FR-ACCOUNT-022).
- **User no longer exists:** "This user no longer exists." is shown and the list is reloaded (FR-ACCOUNT-022).

## Postconditions

- `alice` has no login session; her password, temporary-password state, items and settings are unchanged.
