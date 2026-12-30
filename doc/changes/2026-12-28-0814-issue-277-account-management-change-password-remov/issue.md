# Issue #277 Account management: change password, remove users and end sessions

**Problem:** Accounts cannot be managed after they are created: a user cannot change their password, the administrator cannot remove a user or reset a user's password, and sessions (30 days) cannot be ended except by logging out on the same browser. The administrator also chooses each user's password and therefore knows it.

**Direction (to be completed by the owner):**
- The owner intends to add the configuration of a mail server, so that account flows can use email (for example password reset or invitation links).
- Candidate functions: change own password, remove a user, reset a user's password, end all sessions of a user.

The functional rules are not decided yet: ask the owner for them in the specification stage, and do not assume any.



## Comments by trusted authors

### redjhawk at 2026-12-28T08:32:48Z

Answers to the functional questions, decided by the owner:

1. (a) All four functions: change own password, remove a user, reset a user's password, end all sessions of a user. Renaming a user is not included.
2. (b) No email in this issue. Email and the mail server go in a later issue.
3. (a) Regular users and the administrator.
4. (a) A **Change password** entry in the header menu, with the current password and the new password entered twice.
5. (a) At least 12 characters, as today, and different from the current password.
6. (a) All other sessions of the account end; the current one stays logged in.
7. (a) Refused with an error and counted toward the login attempt limits.
8. (b) The server generates a random temporary password and shows it once to the administrator. The reset asks for confirmation first.
9. (a) Yes: at the next login only the change-password screen is shown until the user sets their own password.
10. (a) Yes, and creating a user works like a reset: the administrator enters only the username, and the server generates the temporary password and shows it once. Users that already exist are not forced to change their password.
11. (a) All the user's sessions end immediately.
12. (a) After a confirmation, the user can no longer log in, their sessions end, and their items (with price history and AI reviews), Claude token and LeBoncoin session are deleted. A removed username can be used again: yes, for a new, empty account. The `admin` account cannot be removed.
13. (b) Refused while it is the last regular user; another user must be created first.
14. (c) Both: the administrator ends all sessions of a chosen user from the user list, and a user ends all their own sessions from the header menu. For (b): yes, the user's current session also ends.
15. (a) Only an "end all sessions" action, no session list.
16–20. Not applicable: no email in this issue.


### redjhawk at 2026-12-28T08:33:56Z

Answer to question 21, missing from the previous comment: the list gets one more column, whether the user still has a temporary password to change. No creation date, item count, session count or email.

### redjhawk at 2026-12-30T21:47:30Z

@claude The security finding (gosec G202 in `ensureSettings`) is fixed on the branch in 20c4d52: the two statements are now literal SQL, with no change in behaviour. `project_security_scan` and all Go tests pass locally. Resume at `merge`.

