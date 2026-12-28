# UC-ACCOUNT-010 — Use the username of a removed user again

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, administrator page
**Trigger:** The administrator adds a user whose username is the one of a removed user, in any letter case.
**Origin:** Issue #277, owner answer 12: a removed username can be used again, for a new, empty account.
**Covers:** FR-ACCOUNT-018, FR-ACCOUNT-011

## Preconditions

- The administrator is logged in. `bob` was removed ([UC-ACCOUNT-008](UC-ACCOUNT-008-remove-a-user.md)); at least one other user exists.

## Main flow

1. The administrator chooses **Add user** and enters `Bob`.
2. The account is created as in [UC-ACCOUNT-003](UC-ACCOUNT-003-add-user-and-give-temporary-password.md), with a temporary password (FR-ACCOUNT-018).
3. A person logging in as `bob` with the old password of the removed `bob` gets "Incorrect username or password."
4. The new user logs in with the temporary password, chooses a new password ([UC-ACCOUNT-004](UC-ACCOUNT-004-log-in-with-temporary-password.md)) and sees no item and empty Settings.

## Alternatives and errors

- **Username still used by an existing user:** the existing username rules refuse it.

## Postconditions

- The new account has no items, no Claude token, no LeBoncoin session and nothing of the removed user.
