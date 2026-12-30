# UC-ACCOUNT-008 — Remove a user

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, administrator page
**Trigger:** The administrator chooses **Remove** for a user who no longer needs an account.
**Origin:** Issue #277, owner answer 12: after a confirmation the user can no longer log in, their sessions end and their data is deleted.
**Covers:** FR-ACCOUNT-016, FR-ACCOUNT-021, FR-ACCOUNT-022

## Preconditions

- The administrator is logged in. `alice` and `bob` are listed, so `bob` is not the last regular user.
- `bob` has items with price history and AI reviews, a Claude token and a LeBoncoin session, and may be logged in.

## Main flow

1. The administrator chooses **Remove** on the row of `bob`.
2. A dialog titled "Remove user" asks "Remove bob? They can no longer log in, and their items with their price history and AI reviews, their Claude token and their LeBoncoin session are deleted. This cannot be undone." with **Cancel** and a danger **Remove** button (FR-ACCOUNT-016).
3. The administrator confirms. The button shows progress and cannot be used again meanwhile (FR-ACCOUNT-022).
4. The server ends all login sessions of `bob` and deletes his items (with price observations, purchase goals and AI reviews), Claude token and LeBoncoin session, with no way to restore them.
5. `bob` leaves the list and a success notification says "bob was removed."
6. `bob`'s open pages show the login screen at their next action (FR-ACCOUNT-021). Logging in as `bob` gives "Incorrect username or password."
7. `alice` still sees all her own items and settings.

## Alternatives and errors

- **Cancel:** nothing changes (FR-ACCOUNT-016).
- **Server unreachable or error:** the confirmation dialog stays open with the server's message or "The server could not be reached."; the user stays listed after the server is back (FR-ACCOUNT-022).
- **User already removed in another browser:** "This user no longer exists." is shown and the row disappears (FR-ACCOUNT-022).
- **Last regular user or administrator:** see [UC-ACCOUNT-011](UC-ACCOUNT-011-last-user-and-administrator-cannot-be-removed.md).
- **Work running for the user:** see [UC-ACCOUNT-009](UC-ACCOUNT-009-removal-while-user-work-is-running.md).

## Postconditions

- `bob` has no account, session or data; other users' items and settings are unchanged.
- The username `bob` can be used again ([UC-ACCOUNT-010](UC-ACCOUNT-010-reuse-removed-username.md)).
