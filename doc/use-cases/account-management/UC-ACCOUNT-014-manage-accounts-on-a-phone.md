# UC-ACCOUNT-014 — Manage accounts on a phone

**Primary actor:** User or administrator on a phone
**Supporting systems:** PriceFollower application, [responsive layout](../../specifications/responsive-layout/functional.md)
**Trigger:** The actor uses the account dialogs, screens and row actions on a narrow screen.
**Origin:** Issue #277: the new dialogs and actions follow the responsive layout.
**Covers:** FR-ACCOUNT-023

## Preconditions

- The viewport is 360 px wide (and the check is repeated at the minimum width of 320 px).
- A user is logged in; the administrator page has at least one user.

## Main flow

1. The user opens **Change password**. The dialog, its three fields, helper text and buttons are fully visible and usable ([UC-ACCOUNT-001](UC-ACCOUNT-001-change-own-password.md)).
2. A user with a temporary password sees the change-password screen fully visible and usable ([UC-ACCOUNT-004](UC-ACCOUNT-004-log-in-with-temporary-password.md)).
3. The administrator opens the administrator page. Each user card shows the Temporary password value and the three actions **Reset password**, **End sessions** and **Remove**, all visible and usable.
4. The administrator opens the add-user, reset, removal and temporary-password dialogs; each is fully visible and usable, and the temporary password can be read and copied.
5. The page does not scroll horizontally at any step.

## Alternatives and errors

- **Long username or long temporary password:** it wraps or stays inside its container; it does not widen the page.

## Postconditions

- Every account function is reachable at 360 px and 320 px without horizontal page scrolling.
