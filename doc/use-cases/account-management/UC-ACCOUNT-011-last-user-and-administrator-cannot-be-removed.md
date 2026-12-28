# UC-ACCOUNT-011 — The last user and the administrator cannot be removed

**Primary actor:** Administrator (or a script calling the API as the administrator)
**Supporting systems:** PriceFollower application, administrator page
**Trigger:** The administrator tries to remove the only regular user, or any request asks to remove `admin`.
**Origin:** Issue #277, owner answers 12 and 13: `admin` cannot be removed; the last regular user cannot be removed until another is created.
**Covers:** FR-ACCOUNT-019, FR-ACCOUNT-020, FR-ACCOUNT-016

## Preconditions

- The administrator is logged in and the application is in protected mode.
- Only `alice` exists as regular user.

## Main flow

1. The administrator chooses **Remove** on the row of `alice` and confirms.
2. The application refuses with "alice is the last user and cannot be removed. Add another user first." (FR-ACCOUNT-019).
3. Nothing is deleted, no login session ends and the application stays in protected mode; `alice` is still listed and logs in with the same password.
4. The administrator adds `bob` ([UC-ACCOUNT-003](UC-ACCOUNT-003-add-user-and-give-temporary-password.md)) and removes `alice` ([UC-ACCOUNT-008](UC-ACCOUNT-008-remove-a-user.md)); this time it succeeds.

## Alternatives and errors

- **The administrator:** `admin` is never in the user list, and the server refuses any request to remove it; `admin` still logs in afterwards (FR-ACCOUNT-020).
- **Two administrator browsers remove the last two users at once:** the removals cannot both succeed; at least one regular user always remains, and the other removal is refused as above (FR-ACCOUNT-019).

## Postconditions

- At least one regular user and the `admin` account exist.
