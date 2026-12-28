# UC-ACCOUNT-003 — Add a user and give them the temporary password

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, administrator page, **Add user** dialog
**Trigger:** The administrator chooses **Add user**.
**Origin:** Issue #277, owner answer 10: the administrator enters only the username; the server generates the temporary password and shows it once.
**Covers:** FR-ACCOUNT-011, FR-ACCOUNT-013, FR-ACCOUNT-022

## Preconditions

- The administrator is logged in and the administrator page is shown.
- No user named `alice` exists (username rules as before).

## Main flow

1. The administrator chooses **Add user**. The dialog has only the "Username" field; there is no password field (FR-ACCOUNT-011).
2. The administrator types `alice` and confirms. The button shows progress and cannot be used again meanwhile (FR-ACCOUNT-022).
3. The server creates the account and generates a temporary password of at least 12 characters.
4. A dialog titled "User added" shows `alice` and the temporary password as text that can be copied, with "Give this temporary password to alice. It is shown only once; alice must choose a new password at the first login." and a **Done** button (FR-ACCOUNT-011).
5. The administrator copies the password, gives it to `alice` outside the application, and chooses **Done**.
6. The user list shows `alice` with "Yes" in the "Temporary password" column (FR-ACCOUNT-013). Neither the list nor any page shows the temporary password again.

## Alternatives and errors

- **Username refused by the existing rules:** the existing message is shown in the dialog; no account is created.
- **First user added:** protected mode starts and the new user receives the existing items and settings, as before (FR-ACCOUNT-011).
- **Second user added in a row:** it gets a different temporary password.
- **Server unreachable or error:** an error notification shows the server's message or "The server could not be reached."; nothing is reported as added (FR-ACCOUNT-022).
- **Username of a removed user:** see [UC-ACCOUNT-010](UC-ACCOUNT-010-reuse-removed-username.md).

## Postconditions

- `alice` exists with a temporary password and must choose their own at their first login ([UC-ACCOUNT-004](UC-ACCOUNT-004-log-in-with-temporary-password.md)).
- The temporary password is held by no page once **Done** is chosen.
