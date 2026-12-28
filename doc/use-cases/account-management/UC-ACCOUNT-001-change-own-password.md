# UC-ACCOUNT-001 — Change my own password

**Primary actor:** User (regular account) or administrator
**Supporting systems:** PriceFollower application, header menu, **Change password** dialog
**Trigger:** The actor selects **Change password** in the header menu.
**Origin:** Issue #277, owner answers 3–6: users and the administrator change their own password; other sessions end, the current one stays.
**Covers:** FR-ACCOUNT-001, FR-ACCOUNT-002, FR-ACCOUNT-003, FR-ACCOUNT-004, FR-ACCOUNT-005, FR-ACCOUNT-007, FR-ACCOUNT-021

## Preconditions

- The application is in protected mode and the actor is logged in, for example as `alice`, in browsers A and B.
- The actor knows the current password.

## Main flow

1. In browser A, the actor opens the header menu. It lists **Information**, **Settings**, **Change password**, **Log out everywhere**, **Log out**, in this order (the administrator's menu lists **Information**, **Change password**, **Log out**) (FR-ACCOUNT-001).
2. The actor selects **Change password**. The menu closes and a dialog opens with the empty fields "Current password", "New password" (helper text "At least 12 characters") and "Confirm new password", and the buttons **Cancel** and **Change password** (FR-ACCOUNT-002).
3. The actor types the current password and the same new password, valid and different from the current one, in both new-password fields, and submits.
4. While the request runs, the button reads "Changing password…" and the fields and buttons cannot be used (FR-ACCOUNT-007).
5. The application replaces the password. The dialog closes and a success notification says "Password changed. Your other sessions have ended." Browser A stays logged in on the same page (FR-ACCOUNT-003).
6. At its next action, browser B shows the login screen (FR-ACCOUNT-004, FR-ACCOUNT-021).
7. Logging in with the old password gives "Incorrect username or password."; logging in with the new one succeeds.

## Alternatives and errors

- **Cancel, Escape or close button:** the dialog closes, nothing changes and the current password still logs in (FR-ACCOUNT-002).
- **New password too short or too long:** "The password must have at least 12 characters." or "The password must have at most 256 characters." appears on the new-password field; nothing changes (FR-ACCOUNT-005).
- **New password equal to the current password:** "The new password must be different from the current password." appears; nothing changes (FR-ACCOUNT-005).
- **Two new passwords differ:** "The new passwords do not match." appears on the confirmation field; nothing changes (FR-ACCOUNT-005).
- **Refusals by these rules:** they are checked before the current password, run no password check and are not counted toward the login attempt limits; five of them in a row followed by a login with the right password succeed (FR-ACCOUNT-005).
- **Server unreachable or server error:** an error notification "Could not change password" shows the server's message or "The server could not be reached."; the dialog stays open and the password is unchanged (FR-ACCOUNT-007).
- **Login session already ended:** the login screen is shown (FR-ACCOUNT-007, FR-ACCOUNT-021).
- **Administrator:** the same flow applies, and the administrator's other sessions end too (FR-ACCOUNT-004).
- **Open mode without login:** the menu has no **Change password** entry (FR-ACCOUNT-001).
- **Wrong current password:** see [UC-ACCOUNT-002](UC-ACCOUNT-002-wrong-current-password-counts-toward-limits.md).

## Postconditions

- The account has the new password; the old one no longer works.
- Only the session that made the change is still logged in; items, settings, last login and other accounts are unchanged.
