# UC-ACCOUNT-013 — See which users still have a temporary password

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, administrator page
**Trigger:** The administrator opens the administrator page.
**Origin:** Issue #277, owner answer 21: the list gets one more column, whether the user still has a temporary password to change.
**Covers:** FR-ACCOUNT-013, FR-ACCOUNT-022, FR-ACCOUNT-020

## Preconditions

- The administrator is logged in and the application is in protected mode.
- `alice` was added and has not yet chosen her own password; `bob` has.

## Main flow

1. The administrator opens the administrator page. The list shows regular users only, with the columns "Username", "Last login" and "Temporary password" (FR-ACCOUNT-013).
2. The row of `alice` shows "Yes" and the row of `bob` shows "No".
3. Each row offers **Reset password**, **End sessions** and **Remove**.
4. `alice` chooses her own password ([UC-ACCOUNT-004](UC-ACCOUNT-004-log-in-with-temporary-password.md)); after the list is reloaded, her row shows "No".

## Alternatives and errors

- **No users yet, loading and load error:** the existing empty ("No users yet. …"), loading and load-error states are unchanged (FR-ACCOUNT-022).
- **Open mode:** the list is empty, so no row action is offered.
- **Administrator account:** `admin` is never listed (FR-ACCOUNT-020).
- **No other column:** no creation date, item count, session count or email is shown (FR-ACCOUNT-013).

## Postconditions

- Nothing changed; the administrator knows whom to remind of a pending password change.
