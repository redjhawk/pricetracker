# Questions for issue #277: account management

The issue leaves the functional rules to the owner. Today (phase 1 of [multi-user login](../../specifications/multi-user-login/delivery-plan.md)) the administrator creates a user by typing a username and a password; nobody changes a password in the application; the device command `pricefollower admin-password` only resets `admin`; sessions last 30 days or until **Log out** on that browser; users have no email address. The full [multi-user login specification](../../specifications/multi-user-login/functional.md) already proposed rules for phase 2 (FR-AUTH-010–012, FR-ADMIN-004–007, D-9, D-12, D-14), but the delivery plan says later phases are re-confirmed with you first. Where such a rule exists, it is listed as option (a) so you can confirm it.

## Scope

1. **Functions in this issue.** Which of these does this issue deliver? (a) all four candidates: change own password, remove a user, reset a user's password, end all sessions of a user; (b) a subset (say which); (c) also renaming a user (FR-ADMIN-006, planned for phase 2).
2. **Email in this issue.** Is the mail server and email-based account flows part of this issue? (a) yes, delivered together with the functions of question 1; (b) no: deliver the functions without email now, and email in a later issue (then questions 16–20 can wait).

## Change own password

3. **Who can change their own password in the application?** (a) regular users and the administrator (D-9, D-12); (b) regular users only (the administrator keeps using the device command); (c) other.
4. **Where and how.** (a) a **Change password** entry in the header menu opening a form with the current password and the new password entered twice (FR-AUTH-012); (b) the same without retyping the new password; (c) other.
5. **Rules for the new password.** Besides the existing 12-character minimum: (a) it must differ from the current password (FR-AUTH-011); (b) no other rule; (c) other rules (say which).
6. **Sessions after a change.** When a user changes their password: (a) all their other sessions end, the current one stays logged in; (b) all sessions end, including the current one (log in again); (c) no session ends.
7. **Wrong current password.** (a) refused with an error and counted toward the login attempt limits (5 failures, 1 minute, FR-LOGIN-LIM-*); (b) refused with an error, not counted; (c) other.

## Administrator: reset a user's password

8. **How the administrator resets a password.** (a) the administrator types a new temporary password (FR-ADMIN-004); (b) the server generates a random password shown once to the administrator; (c) the user receives a reset link by email, so the administrator never knows the password (needs question 2 (a)); (d) other.
9. **Forced change after a reset.** When the user next logs in after a reset: (a) only a change-password screen is shown until they set their own password (FR-AUTH-010); (b) no forced change.
10. **Forced change for new users.** Should a user created by the administrator also have to choose their own password at first login? (a) yes (FR-AUTH-010); (b) no, keep today's creation unchanged; (c) replaced by an email invitation (question 16).
11. **Sessions after a reset.** (a) all the user's sessions end immediately (D-14); (b) no session ends.

## Administrator: remove a user

12. **What removal does.** (a) after a confirmation, the user can no longer log in, their sessions end, and their items (with price history and AI reviews), Claude token and LeBoncoin session are deleted (FR-ADMIN-005, D-2, D-14); (b) other (say what is kept). And may a removed username be used again for a new user: yes or no?
13. **Removing the last regular user.** Open mode starts whenever no regular user exists, so removing the last user would make the application usable without login again. (a) allowed: the application returns to open mode; (b) refused while it is the last regular user; (c) allowed, but the application stays protected (only the administrator can log in until a user is created).

## End all sessions

14. **Who ends sessions and whose.** (a) the administrator ends all sessions of a chosen user from the user list; (b) a user ends all their own sessions ("log out everywhere") from the header menu; (c) both (a) and (b). For (b): does the user's current session also end, yes or no?
15. **Session list.** (a) only an "end all sessions" action; (b) also a list of a user's open sessions (for example login date and last use) with the option to end one.

## Email (only if question 2 is (a))

16. **Flows that use email.** Which of these? (a) invitation: the administrator creates a user with a username and an email address, the user receives a link to choose their own password, and the administrator never knows it; (b) "Forgot password" on the login screen sends a reset link; (c) an administrator's reset (question 8) sends a reset link; (d) a notice when a password was changed; (e) other.
17. **Email addresses.** Who enters a user's email address: (a) the administrator, at creation or later; (b) the user, in the application; (c) both. Is it required or optional, must it be unique, and does `admin` have one?
18. **Mail server configuration.** Where is the mail server configured: (a) in the server configuration on the device (like the other deployment settings), applied at start; (b) by the administrator in the application; (c) other. Which settings: host, port, connection security (STARTTLS, TLS or none), username, password, sender address; anything else? Should the administrator be able to send a test email?
19. **Links.** How long is an invitation link valid, and a reset link (for example 7 days and 1 hour)? Single use? Does a new link cancel the previous one?
20. **Without a configured mail server.** (a) the email flows are not offered and the flows without email stay available; (b) the application refuses to start; (c) other.

## Administrator user list

21. **Columns and actions.** Besides username, last login and the new actions, should the list show more (for example email, must-change-password, creation date, number of items, number of open sessions)? Say which, or none.
