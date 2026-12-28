# UC-ACCOUNT-004 — Log in with a temporary password and choose my own

**Primary actor:** User (added or reset by the administrator)
**Supporting systems:** PriceFollower application, login screen, change-password screen
**Trigger:** The user logs in with the temporary password received from the administrator.
**Origin:** Issue #277, owner answers 9 and 10: at the next login only the change-password screen is shown until the user sets their own password.
**Covers:** FR-ACCOUNT-008, FR-ACCOUNT-009, FR-ACCOUNT-005, FR-ACCOUNT-006, FR-ACCOUNT-007, FR-ACCOUNT-004

## Preconditions

- `alice` was added ([UC-ACCOUNT-003](UC-ACCOUNT-003-add-user-and-give-temporary-password.md)) or had her password reset ([UC-ACCOUNT-005](UC-ACCOUNT-005-reset-user-password.md)) and has the temporary password.

## Main flow

1. `alice` logs in with her username and the temporary password.
2. Only the change-password screen is shown: heading "Choose your password", the text "You logged in with a temporary password. Choose your own password to continue.", the fields "Current password", "New password" and "Confirm new password", a **Change password** button and a **Log out** button. There is no header menu (FR-ACCOUNT-008).
3. `alice` opens an item-details address or reloads the page; the same screen is shown again. Requests for items, settings or other user data with this login session are refused (FR-ACCOUNT-008).
4. `alice` types the temporary password as the current password and a valid new password twice, and submits. The button reads "Changing password…" meanwhile (FR-ACCOUNT-007).
5. The tracked-items page is shown. The account no longer has a temporary password and its other login sessions have ended (FR-ACCOUNT-009, FR-ACCOUNT-004).
6. At her next login with the new password, `alice` goes straight to the tracked-items page.

## Alternatives and errors

- **Log out:** the session ends and the login screen is shown (FR-ACCOUNT-008).
- **New password equal to the temporary password:** "The new password must be different from the current password." appears (FR-ACCOUNT-009).
- **Other rule refusals:** the messages and the exemption from the attempt limits of FR-ACCOUNT-005 apply.
- **Wrong current password:** "The current password is incorrect." is shown and counted toward the login attempt limits as in [UC-ACCOUNT-002](UC-ACCOUNT-002-wrong-current-password-counts-toward-limits.md) (FR-ACCOUNT-006).
- **Failure to reach the server:** an error notification is shown and the screen stays (FR-ACCOUNT-007).
- **Password reset meanwhile:** at her next action `alice` is logged out and must log in with the newer temporary password.
- **Temporary password lasts:** it counts toward the login attempt limits like any password, and its login session lasts 30 days.

## Postconditions

- `alice` has a password only she knows and no temporary password; the "Temporary password" column shows "No" once the list is reloaded.
