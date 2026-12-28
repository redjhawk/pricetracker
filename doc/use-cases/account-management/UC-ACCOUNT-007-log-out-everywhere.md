# UC-ACCOUNT-007 — Log out everywhere

**Primary actor:** User (regular account)
**Supporting systems:** PriceFollower application, header menu
**Trigger:** The user selects **Log out everywhere** in the header menu, for example after logging in on a computer they no longer have.
**Origin:** Issue #277, owner answer 14: a user ends all their own sessions from the header menu, the current session included.
**Covers:** FR-ACCOUNT-015, FR-ACCOUNT-001, FR-ACCOUNT-021

## Preconditions

- The application is in protected mode.
- `alice` is logged in in browsers A and B.

## Main flow

1. In browser A, `alice` opens the header menu and selects **Log out everywhere** (FR-ACCOUNT-001).
2. All login sessions of `alice` end, the current one included. There is no confirmation (FR-ACCOUNT-015).
3. Browser A shows the login screen.
4. At its next action, browser B shows the login screen (FR-ACCOUNT-021).
5. `alice` logs in again with her password.

## Alternatives and errors

- **Plain Log out:** it ends only the current session, as before; browser B stays logged in.
- **Administrator:** the menu has no **Log out everywhere**; the administrator uses **Log out** (FR-ACCOUNT-001).
- **Session already ended elsewhere:** the login screen is shown (FR-ACCOUNT-021).

## Postconditions

- `alice` has no login session; her password, items and settings are unchanged.
