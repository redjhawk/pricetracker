# UC-ACCOUNT-005 — Reset a user's password

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, administrator page
**Trigger:** The administrator chooses **Reset password** for a user, for example because the user forgot their password.
**Origin:** Issue #277, owner answers 8, 9 and 11: random temporary password shown once, confirmation first, all sessions of the user end.
**Covers:** FR-ACCOUNT-012, FR-ACCOUNT-013, FR-ACCOUNT-021, FR-ACCOUNT-022

## Preconditions

- The administrator is logged in and `alice` is listed.
- `alice` may be logged in in one or more browsers.

## Main flow

1. The administrator chooses **Reset password** on the row of `alice`.
2. A dialog titled "Reset password" asks "Reset the password of alice? Their current password stops working, all their sessions end, and they must choose a new password at their next login." with **Cancel** and **Reset password** (FR-ACCOUNT-012).
3. The administrator confirms. The button shows progress and cannot be used again meanwhile (FR-ACCOUNT-022).
4. The server generates a new temporary password, replaces the password and ends all login sessions of `alice` at once.
5. A dialog titled "Password reset" shows the temporary password once, as copyable text, with "Give this temporary password to alice. It is shown only once; alice must choose a new password at the next login." and **Done** (FR-ACCOUNT-012).
6. The administrator gives the password to `alice` and chooses **Done**. The list shows "Yes" in the "Temporary password" column of `alice` (FR-ACCOUNT-013).
7. `alice`'s open pages show the login screen at their next action (FR-ACCOUNT-021). Her old password gives "Incorrect username or password."; the temporary password leads to the change-password screen ([UC-ACCOUNT-004](UC-ACCOUNT-004-log-in-with-temporary-password.md)).

## Alternatives and errors

- **Cancel:** nothing changes: the password and the sessions of `alice` stay (FR-ACCOUNT-012).
- **User still has a temporary password:** the reset replaces it with a new one (FR-ACCOUNT-012).
- **Server unreachable or error:** the confirmation dialog stays open with the server's message or "The server could not be reached."; nothing is reported as reset (FR-ACCOUNT-022).
- **User no longer exists** (removed from another browser): "This user no longer exists." is shown and the list is reloaded (FR-ACCOUNT-022).
- **Open mode:** the user list is empty, so **Reset password** is not offered.

## Postconditions

- The old password of `alice` no longer works; she has no login session; her items and settings are unchanged.
- The temporary password is shown nowhere once **Done** is chosen.
