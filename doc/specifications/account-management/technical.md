# Technical specification: account management (issue #277)

Status: ready
Functional specification: [functional.md](functional.md) (FR-ACCOUNT-001..024). Builds on [multi-user login](../multi-user-login/technical.md), [login attempt limits](../login-attempt-limits/technical.md), [password hash cost](../password-hash-cost/technical.md) and [application header menu](../app-header-menu/technical.md).
Test cases: [testcases.md](../../changes/2026-12-28-0814-issue-277-account-management-change-password-remov/testcases.md) (TC-001..TC-044).
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), section "Account management" (already updated by this stage; it is the contract for both tiers, there is one component).

## Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-ACCOUNT-001 | FR-ACCOUNT-010, -013, -024 | Column `users.temporary_password` (0/1, default 0), added idempotently; `store.User.TemporaryPassword`; the device command sets it to 0. | `internal/store/users.go` |
| TS-ACCOUNT-002 | FR-ACCOUNT-005, -011, -012 | `validateNewPassword` (rule order and literal messages) and `newTemporaryPassword` (18 random bytes, base64url, 24 characters). | `internal/service/account.go` |
| TS-ACCOUNT-003 | FR-ACCOUNT-003, -004, -005, -006, -007, -009, -021 | `POST /api/v1/auth/password`: session, rules, pair lock, bounded password check, failure counting, one store transaction that replaces the hash, clears the flag and deletes the other sessions. | `internal/service/account.go`, `internal/service/auth.go`, `internal/store/users.go`, `internal/httpapi/auth.go` |
| TS-ACCOUNT-004 | FR-ACCOUNT-008, -009, -010 | `mustChangePassword` in the session and login user objects; middleware answers `403 PASSWORD_CHANGE_REQUIRED` to every non-`/auth/` request of such an account. | `internal/httpapi/auth.go` |
| TS-ACCOUNT-005 | FR-ACCOUNT-011, -012, -018 | `POST /admin/users` without password (generated, shown once) and `POST /admin/users/{username}/reset-password`. | `internal/service/account.go`, `internal/store/users.go`, `internal/httpapi/auth.go` |
| TS-ACCOUNT-006 | FR-ACCOUNT-013 | List row gets `mustChangePassword`; nothing else is added. | `internal/httpapi/auth.go` |
| TS-ACCOUNT-007 | FR-ACCOUNT-014, -015, -021 | `POST /admin/users/{username}/end-sessions` and `POST /auth/logout-all`: delete the user's sessions, cancel the user's renewal. | same |
| TS-ACCOUNT-008 | FR-ACCOUNT-016, -019, -020, -022 | `DELETE /admin/users/{username}`: one store transaction checks the target and the last-user rule, deletes items (cascade), settings rows, sessions and the user. | same |
| TS-ACCOUNT-009 | FR-ACCOUNT-017 | Late writers of a removed user cannot save: foreign keys protect collection and review rows, `ensureSettings` creates no row for an unknown owner, `Add` undoes an insert that raced the removal, the renewal is cancelled. | `internal/store/store.go`, `internal/service/service.go`, `internal/service/account.go` |
| TS-ACCOUNT-010 | FR-ACCOUNT-022 | One `*service.Error` per failure (codes in the contract), mapped by the existing `serviceError`. | `internal/service/account.go` |
| TS-ACCOUNT-011 | FR-ACCOUNT-001, -002, -015 | `AppMenu` entries and order; handlers passed by the app shells. | `src/components/AppMenu.tsx`, `src/App.tsx` |
| TS-ACCOUNT-012 | FR-ACCOUNT-002, -003, -005, -006, -007 | `ChangePasswordModal` and the shared `useChangePassword` hook. | `src/components/ChangePasswordModal.tsx`, `src/components/ChangePasswordFields.tsx`, `src/changePassword.ts`, `src/api/auth.ts` |
| TS-ACCOUNT-013 | FR-ACCOUNT-008, -009 | `ChangePasswordScreen`, shown instead of the whole application while `user.mustChangePassword`. | `src/components/ChangePasswordScreen.tsx`, `src/App.tsx` |
| TS-ACCOUNT-014 | FR-ACCOUNT-011, -012, -013, -014, -016, -019, -020, -022 | `AdminPage`: username-only Add dialog, one-time temporary-password dialog, Temporary password column, row actions, confirmations. | `src/components/AdminPage.tsx`, `src/components/TemporaryPasswordModal.tsx`, `src/api/auth.ts` |
| TS-ACCOUNT-015 | FR-ACCOUNT-023 | Narrow-screen layout of the new dialogs, screen and row actions with the existing responsive classes. | `src/index.css` |
| TS-ACCOUNT-016 | FR-ACCOUNT-024 | No change to login, limits, session duration, logout, modes, username rules, `admin-password`; the existing suite stays green (adapted only where it created users through the removed password field). | none |

## Backend

### Schema and migration (`internal/store/users.go`)

- `CREATE TABLE IF NOT EXISTS users` gets `temporary_password INTEGER NOT NULL DEFAULT 0 CHECK (temporary_password IN (0, 1))` for new databases; `createUserSchema` then calls `ensureColumn(ctx, "users", "temporary_password", <same declaration>)` for databases created before this change. `ensureColumn` already checks `PRAGMA table_info` first, so running it twice changes nothing (TC-012). Existing rows, including `admin`, get `0` from the default: nobody is forced (FR-ACCOUNT-010). No data is copied or rebuilt.
- `User` gains `TemporaryPassword bool`; `userColumns` and `scanUser` read `users.temporary_password`. `CreateUser(ctx, username, passwordHash, now)` keeps its signature and creates a user with flag 0. New `CreateTemporaryUser(ctx, username, passwordHash, now)` creates one with flag 1; both call one private function (inherited open-mode data, duplicate-name mapping, as today).
- `CreateAdminOrResetPassword` also sets `temporary_password = 0` in its `UPDATE` (the administrator is never forced, FR-ACCOUNT-010).
- Rollback: the previous binary lists its columns explicitly and inserts without the new one, so it runs on a migrated database; accounts holding a temporary password are then no longer forced to change it. The column can stay. Nothing in the migration deletes data.

### Store functions (`internal/store/users.go`)

Errors: `ErrUserNotFound`, `ErrLastUser`, `ErrSessionEnded`.

| Function | Behaviour |
| --- | --- |
| `ChangePassword(ctx, userID, currentTokenHash, newHash, now) error` | One transaction: `UPDATE users SET password_hash = ?, temporary_password = 0 WHERE id = ? AND EXISTS (SELECT 1 FROM sessions WHERE token_hash = ? AND user_id = users.id AND expires_at > ?)`; no row updated → `ErrSessionEnded` (the calling login session ended meanwhile, so a concurrent reset or removal wins); then `DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?`. |
| `ResetPassword(ctx, userID, newHash) error` | One transaction: `UPDATE users SET password_hash = ?, temporary_password = 1 WHERE id = ? AND role = 'user'` (no row → `ErrUserNotFound`), then delete all sessions of the user. |
| `DeleteUserSessions(ctx, userID) error` | `DELETE FROM sessions WHERE user_id = ?`; an unknown user or none is not an error (idempotent). |
| `RemoveUser(ctx, userID) (User, error)` | One transaction: read the row `WHERE id = ? AND role = 'user'` (missing → `ErrUserNotFound`); `SELECT COUNT(*) FROM users WHERE role = 'user'` ≤ 1 → `ErrLastUser`; `DELETE FROM items WHERE owner_id = ?` (foreign keys cascade to `price_observations`, `collection_attempts`, `second_hand_offer_checks`, `second_hand_offer_observations`, `ai_reviews`; the purchase goal, Amazon stop and rating data are columns of `items`), `DELETE FROM leboncoin_session WHERE owner_id = ?`, `DELETE FROM claude_token WHERE owner_id = ?`, `DELETE FROM users WHERE id = ?` (cascades to `sessions`). Returns the removed user (stored username spelling). |
| `UserExists(ctx, id) (bool, error)` | `SELECT 1 FROM users WHERE id = ?`. |

`user_id` of `users` is `AUTOINCREMENT`, so the id of a removed user is never given again: a new `Bob` is a new owner with no row anywhere (FR-ACCOUNT-018).

`ensureSettings(ctx, ownerID)` (all settings reads and writes call it first) inserts the owner's two empty rows only when `ownerID = 0` or the user exists: `INSERT OR IGNORE INTO t (owner_id, revision) SELECT ?, 0 WHERE ? = 0 OR EXISTS (SELECT 1 FROM users WHERE id = ?)`. For a removed owner no row appears, the following read returns `sql.ErrNoRows`, and every settings write (`SaveSettings`, `ReplaceLeboncoinSession`, `FinishLeboncoinSessionAttempt`, token marks) fails without storing anything. Existing tests that use a settings owner without a `users` row must create the user first (the tests stage adapts them; most use owner `0` or real users).

### Concurrency and running work (FR-ACCOUNT-017)

`store` runs on one SQLite connection (`SetMaxOpenConns(1)`), so each transaction above is atomic and transactions are serialized. Consequences:

- Two removals that would each leave one user: the second sees count 1 and gets `ErrLastUser` (TC-021 concurrent case).
- A price check: `RecordCollection` inserts into `price_observations` or `collection_attempts` first; after the removal the item row is gone and the foreign key refuses the insert, so nothing is saved (the error is only logged). `collectReserved` already stops when `Listing` finds no row.
- An AI review: `StartAIReview` is refused by the foreign key; `FinishAIReview`, `MarkClaudeTokenRejected` and `ClearClaudeTokenRejected` are `UPDATE`s that match no row. The review's Claude call may finish; its result is dropped.
- A LeBoncoin renewal: `RemoveUser`'s caller runs `s.renewals.CancelOwner(id)`. A renewal already saving ends in `save_failed`, because `ReplaceLeboncoinSession` finds no row (above).
- An `Add` request that read its session just before the removal: `Service.Add` calls `store.UserExists(owner)` right after `store.Insert` when `owner != 0`; when the user is gone it calls `store.Delete(owner, id)` and answers `401 AUTH_REQUIRED`. Either the removal commits after the insert (and deletes the item) or before it (and the check removes it). `store.Insert` keeps its signature and behaviour, because existing tests insert items for owner ids without a user row.
- Remaining in-memory entries (`inFlight`, `reviewing`) are keyed by item id and are released by the goroutines that hold them.

### Service (`internal/service/account.go`, new; `auth.go`)

- `Login` is refactored (R-1): the lock test becomes `s.lockedError(key, now) *Error` and the success reset `s.clearFailures(key)`, used by `Login` and `ChangePassword`. No behaviour change.
- `validateNewPassword(current, next, confirmation string) *Error` (TC-027), rune counts as today (`utf8.RuneCountInString`), first match wins: `< 12` `PASSWORD_TOO_SHORT`; `> 256` `PASSWORD_TOO_LONG`; `next == current` `PASSWORD_UNCHANGED` ("The new password must be different from the current password."); `next != confirmation` `PASSWORD_MISMATCH` ("The new passwords do not match."), all `400`. The existing length messages are reused (`CreateUser` and the new code share one helper for the two length rules).
- `newTemporaryPassword() (string, error)` (TC-026): `randomText(18)`, 24 characters of `A-Z a-z 0-9 - _`.
- `ChangePassword(ctx, client, token, current, next, confirmation string) error`:
  1. `SessionUser(token)`; none → `401 AUTH_REQUIRED` "Log in to continue.".
  2. `validateNewPassword`; error returned, nothing counted.
  3. `key := loginKey{client, strings.ToLower(user.Username)}`; `lockedError` → `429 LOGIN_LOCKED`.
  4. `matches, _, err := s.checkPassword(ctx, user.PasswordHash, current)`; `err` (busy, cancelled) returned uncounted. The upgrade hash of `checkPassword` is ignored.
  5. No match → `recordLoginFailure(key, s.now())`, `403 CURRENT_PASSWORD_INCORRECT`.
  6. Match → `clearFailures(key)`; `HashPassword(ctx, next)` (600 000 iterations, one at a time, as for `CreateUser`); `store.ChangePassword(ctx, user.ID, tokenHash(token), hash, now)`; `ErrSessionEnded` → `401 AUTH_REQUIRED`.
  Failed changes and failed logins share `loginFailures`, so they add up (FR-ACCOUNT-006). The user row is read once at step 1; a hash upgrade or a second change between steps 1 and 6 is harmless because `ChangePassword` does not compare the old hash.
- `AddUser(ctx, username) (store.User, string, error)`: username pattern check as today (`INVALID_USERNAME`), `newTemporaryPassword`, `HashPassword`, `store.CreateTemporaryUser`; `ErrUsernameTaken` → `409 USERNAME_TAKEN`. Returns the user and the clear temporary password, which is kept nowhere else. `Service.CreateUser(ctx, username, password)` stays unchanged (chosen, non-temporary password); no HTTP route calls it any more, it remains for tests and tooling and its comment says so.
- `ResetUserPassword(ctx, username) (store.User, string, error)`: `targetUser` (below), generate, hash, `store.ResetPassword`, `s.renewals.CancelOwner(id)`, return user with `TemporaryPassword = true`.
- `EndUserSessions(ctx, username) error`: `targetUser`, `store.DeleteUserSessions`, `CancelOwner`.
- `RemoveUser(ctx, username) error`: `targetUser`, `store.RemoveUser(ctx, id)` (`ErrLastUser` → `409 LAST_USER` with message `"<stored username> is the last user and cannot be removed. Add another user first."`; `ErrUserNotFound` → `404`), then `CancelOwner(id)`.
- `targetUser(ctx, username) (store.User, error)`: a name outside `usernamePattern` or `sql.ErrNoRows` → `404 USER_NOT_FOUND` "This user no longer exists."; role `admin` → `403 ADMIN_ACCOUNT` "The administrator account cannot be changed here."; a store `ErrUserNotFound` from the later operation (removed in between) is mapped to the same `404`.
- `LogoutEverywhere(ctx, token string) error`: `SessionUser`; none → `401`; role `admin` → `403 FORBIDDEN` "You do not have access to this page."; `store.DeleteUserSessions(user.ID)`; `CancelOwner`.
- `Service.Add` (service.go): the `UserExists` check after `Insert` (above).
- Hashing of a temporary password uses the same one-at-a-time slot as `CreateUser`, so a burst of adds or resets queues instead of saturating the CPU; no new limit is added (administrator only).

### HTTP (`internal/httpapi/auth.go`)

- `userJSON` gains `MustChangePassword bool` (`mustChangePassword`); `adminUserJSON` gains the same field. Session and login responses use it.
- `handleAPI`: after `SessionUser`, `if loggedIn && user.TemporaryPassword` → `403 PASSWORD_CHANGE_REQUIRED` "Choose your own password to continue." for everything outside `/api/v1/auth/` (placed before the admin and data branches). `/api/v1/auth/*` stays reachable, which keeps session, logout, logout-all and password working.
- `handleAuth` adds:
  - `/api/v1/auth/password`, `POST` only: body `{currentPassword, newPassword, newPasswordConfirmation}` read by a new `decodeJSONBody(w, r, body, limit)` (same rules as `decodeCredentials`, which becomes a wrapper with 4096 bytes; this route uses 8192 because three 256-character passwords can exceed 4096 bytes once escaped). Calls `Service.ChangePassword(ctx, clientAddress(r), sessionToken(r), ...)`; success `204`.
  - `/api/v1/auth/logout-all`, `POST` only: `Service.LogoutEverywhere`, then `setSessionCookie(w, r, "", -1)` and `204`. The cookie is cleared only on success.
- `handleAdmin` routes by path: `/api/v1/admin/users` (`GET`, `POST`, `Allow: GET, POST`) and `/api/v1/admin/users/{username}` (`DELETE`), `/api/v1/admin/users/{username}/reset-password` (`POST`), `/api/v1/admin/users/{username}/end-sessions` (`POST`); `{username}` is one non-empty path segment, URL-decoded by `net/http`. Other methods: `405` with `Allow`; other paths: `404 ROUTE_NOT_FOUND`. The `POST /admin/users` body is `struct{ Username string }`; an extra `password` key is ignored. Add and reset answer `{user, temporaryPassword}` (`201` and `200`).
- Cache and origin rules are unchanged: `Cache-Control: no-store` already covers every API answer, so a temporary password is never cached; the same-origin and content-type checks (`checkRequest`) apply to the new routes as to all non-`GET` routes (the new body-less routes need no `Content-Type`).
- The temporary password is never logged: no request body is logged and no handler prints it.

### Device command

`pricefollower admin-password` is unchanged (FR-ACCOUNT-010); it keeps calling `ResetAdminPassword`, which now also stores flag 0 (TC-013).

## Frontend

All components follow the Carbon and frontend-architecture skills: Carbon components only, no hard-coded colours or spacing (tokens and existing classes), labelled inputs, API calls only in `src/api/`, shared logic in a hook, components kept small.

### API client (`src/api/auth.ts`)

`SessionUser` gains `mustChangePassword?: boolean` (optional so older mocks keep working; read as `Boolean(...)`); `UserSummary` gains the same. New functions: `changePassword(current, next, confirmation): Promise<void>`, `logoutEverywhere(): Promise<void>`, `createUser(username): Promise<{ user: UserSummary; temporaryPassword: string }>` (the password argument is removed), `resetUserPassword(username)` (same return), `endUserSessions(username): Promise<void>`, `removeUser(username): Promise<void>`. Usernames in paths go through `encodeURIComponent`. `src/api/client.ts` gains `failureMessage(error)`: the message of an `ApiError`, otherwise "The server could not be reached." (a network failure rejects `fetch` with a browser-specific `TypeError`); the new flows use it for their other-failure messages. `request` is unchanged: a `401 AUTH_REQUIRED` already dispatches `authRequiredEvent`, which reloads the session and shows the login screen (FR-ACCOUNT-021). The change-password failure `403 CURRENT_PASSWORD_INCORRECT` does not use that code.

### Header menu (TS-ACCOUNT-011)

`AppMenu` props: `onChangePassword?` and `onLogoutEverywhere?` join the existing optional ones. Entries are rendered in this order when their handler is given: Information, Settings, Change password, Log out everywhere, Log out. `TrackerApp` gets `onChangePassword` and `onLogoutEverywhere` only when a user is logged in (`username !== null`), so open mode keeps Information and Settings (FR-ACCOUNT-001). `AdminApp` passes Information, Change password and Log out (no Log out everywhere). The trigger, keyboard handling and focus return are unchanged (FR-APP-MENU-*); the arrow-key logic is generic over the entries.

`App` handles **Log out everywhere** like **Log out**, except that on failure it stays on the page and shows an error notice ("Could not end sessions" with the message) instead of navigating; on success it calls `window.location.assign("/")`. No confirmation (FR-ACCOUNT-015).

### Change password (TS-ACCOUNT-012)

- `src/changePassword.ts`: hook `useChangePassword(onChanged)`. State: three values, `fieldErrors` (`current`, `next`, `confirmation`), `error` (other failure), `submitting`. `submit()` sends the three values unchanged (no client-side rule: the server is the one source of the rules, so every message comes from the API) and maps the answer: `PASSWORD_TOO_SHORT`, `PASSWORD_TOO_LONG`, `PASSWORD_UNCHANGED` → `next`; `PASSWORD_MISMATCH` → `confirmation`; `CURRENT_PASSWORD_INCORRECT`, `LOGIN_LOCKED`, `LOGIN_BUSY` → `current` (messages come from the API, FR-ACCOUNT-005 and -006); any other error → `error` ("Could not change password", the message or "The server could not be reached."). A `ref` guard blocks a second submit while one runs. Typing in a field clears that field's error. On success it calls `onChanged()`. `reset()` clears everything.
- `ChangePasswordFields`: three Carbon `PasswordInput`s, ids `change-password-current|new|confirmation`, labels "Current password", "New password", "Confirm new password", helper "At least 12 characters" on the new one, `autoComplete` `current-password`, `new-password`, `new-password`, `invalid`/`invalidText` from `fieldErrors`, `disabled` while submitting. After a refusal focus moves to the first invalid field (same pattern as `AdminPage` today).
- `ChangePasswordModal`: Carbon `Modal` `size="sm"`, heading "Change password", primary "Change password" / "Changing password…" (disabled while submitting), secondary "Cancel", `launcherButtonRef` = the menu trigger, `selectorPrimaryFocus` on the first field. The in-progress guard also stops Cancel, the close button and Escape from closing it. Escape closes on the first press whatever control is focused, with the same capture-phase `keydown` listener as `SettingsModal` (issue #414: Carbon's close-button tooltip would otherwise swallow it); the listener is registered only while open and does nothing while submitting. Closing resets the hook, so reopening shows empty fields and no error. The other-failure notification is an `InlineNotification` (`modal-notification`) in the dialog.
- Owner of the success notice: the app shell. On `onChanged` it closes the modal and shows, above the page content, a closable success `InlineNotification` with title "Password changed. Your other sessions have ended." (`TrackerApp` and `AdminApp` each keep `passwordOpen` and `notice` state through a small `usePasswordChange` hook in `App.tsx`; the notice is a small shared `AccountNotice` component in `src/components/`, also used for the error notice of **Log out everywhere** and for the administrator page's notices). The page is not reloaded; the current login session is still valid.

### Forced change screen (TS-ACCOUNT-013)

`App` renders `ChangePasswordScreen` before any other screen when `session.user?.mustChangePassword` is true (also on `/items/...` and `/admin` addresses, after any reload): no header, no menu, no item request. It reuses the login page layout classes (`login-page`, `login-form`): heading "Choose your password", text "You logged in with a temporary password. Choose your own password to continue.", `ChangePasswordFields`, a primary **Change password** button ("Changing password…" while submitting) and a **Log out** button (`kind="tertiary"`, calls the existing `handleLogout`). A `<Form onSubmit>` makes Enter submit. On success it calls `window.location.assign("/")`, so the tracked-items page loads with the new state (FR-ACCOUNT-009). The change-password endpoint keeps working here because `/api/v1/auth/*` is exempt from the temporary-password gate.

### Administrator page (TS-ACCOUNT-014)

- Add dialog: only "Username" (same helper text and errors); no password field, the password state and its error mapping are removed. On success the dialog closes, the list reloads and `TemporaryPasswordModal` opens.
- `TemporaryPasswordModal` (`heading`, `username`, `password`, `message`, `onDone`): Carbon `Modal` with one primary button **Done**; Done, the close button and Escape all close it (no secondary button). It shows "Username" and the username, "Temporary password" and the password in a Carbon `CodeSnippet` with its copy button (text stays selectable and wraps, see CSS), and the sentence of FR-ACCOUNT-011 ("User added") or FR-ACCOUNT-012 ("Password reset") with the username. The password lives only in the state of this dialog's parent; `onDone` clears it, nothing else stores it, it is not put in the URL, local storage or a notification, and the list never receives it.
- Table: columns Username, Last login, Temporary password ("Yes" when `mustChangePassword`, else "No", `data-label="Temporary password"` for the card layout), and a last cell with `<div className="row-actions">` holding three small buttons: **Reset password**, **End sessions** and **Remove** (`kind="danger--ghost"`); the last column's header cell is an empty `TableHeader` with `aria-hidden="true"`, so the list has exactly three named columns. Empty, loading and load-error states are unchanged.
- Confirmations: `confirm` state `{ kind: "reset" | "remove"; username; open } | null` (the last one is kept with `open: false` once closed, so the closing dialog keeps its text), plus `busy` (with a `ref` guard against a double click) and `actionError`. Reset: `Modal` "Reset password" with the sentence of FR-ACCOUNT-012, **Cancel** and **Reset password** ("Resetting…" while busy). Remove: `Modal danger` "Remove user" with the sentence of FR-ACCOUNT-016, **Cancel** and **Remove** ("Removing…" while busy). `selectorPrimaryFocus` is **Cancel** for both. While busy no button of the dialog works and Escape/close are ignored. Failure: the dialog stays open with an error `InlineNotification` ("Could not reset password" / "Could not remove user", the server message or "The server could not be reached."). `USER_NOT_FOUND` shows its message the same way and also reloads the list, so the row disappears (FR-ACCOUNT-022). `LAST_USER` shows its message and the user stays listed (FR-ACCOUNT-019). Success: reset closes the dialog and opens `TemporaryPasswordModal` ("Password reset"); remove closes it, reloads the list and shows the notice "<username> was removed.".
- **End sessions**: no dialog; the clicked button shows `InlineLoading`-style progress ("Ending sessions…") and every row button is disabled while it runs; success notice "All sessions of <username> have ended."; failure notice "Could not end sessions" with the message (`USER_NOT_FOUND` also reloads the list).
- The existing "User added" success notice is replaced by `TemporaryPasswordModal`; the page keeps one notice area (`InlineNotification`, closable) for the success and error notices above.

### CSS (TS-ACCOUNT-015, `src/index.css`)

Only Carbon tokens. The row actions reuse `.row-actions` and the existing card layout (`.responsive-table tbody tr td:has(> .row-actions)`), wrapping the three buttons on narrow screens; `.account-actions` (next to `.row-actions`) lets the three buttons wrap; `.temporary-password` sets `white-space: pre-wrap` and `overflow-wrap: anywhere` on the snippet's `pre` so the 24 characters stay visible at 320 px; the forced screen reuses `.login-page` and `.login-form` and their narrow-screen rules. No horizontal page scroll at 360 px and 320 px.

## API

Defined in [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), section "Account management": changed user objects (`mustChangePassword`), the temporary-password gate, `POST /auth/password`, `POST /auth/logout-all`, the new `POST /admin/users` request and response, `POST /admin/users/{username}/reset-password`, `POST /admin/users/{username}/end-sessions`, `DELETE /admin/users/{username}`, the new error codes and the effect on ended login sessions. Compatibility: additive fields and routes; the one breaking change is the replacement of the add-user request (its `password` field is ignored and the response carries a temporary password), which the only client, the bundled frontend, is updated for in the same change.

## Data at risk, migration, rollback

- Schema: one added column (above), idempotent, no rebuild.
- Data deletion: `DELETE /admin/users/{username}` permanently deletes a user's items, price history, AI reviews, Claude token and LeBoncoin session, by owner request (D-38), after a confirmation in the UI. There is no undo and no soft delete. Before using it on a live device an operator can copy the data directory (`pricefollower.sqlite` with its `-wal` and `-shm` files) while the service is stopped. Because the change deletes data on request, the factory leaves its merge to a human.
- Rollback of the code: see "Schema and migration". Removed data is not restored by a rollback.

## Scope and refactoring

- R-1 (needed): `Login` lock check and failure reset moved into helpers shared with `ChangePassword`. Reason: the same pair counters must be used by both, and duplicating the lock logic risks drift. Scope: `internal/service/auth.go`. Risk: low; the existing login and attempt-limit tests cover it unchanged (TC-025).
- R-2 (needed): `decodeCredentials` becomes a wrapper of `decodeJSONBody` with a limit argument. Reason: the password route needs a larger body limit. Scope: `internal/httpapi/auth.go`. Risk: low.
- Not done, to keep the change small: no new package, no session library, no email, no session list, no change of `Logout`, `Login` or `ResetAdminPassword` behaviour, no extraction of `SettingsModal`'s Escape listener into a shared hook (it is repeated in the new modal; extracting it would touch a spec-covered component outside this feature).

## Files to change

Backend: `internal/store/users.go`, `internal/store/store.go` (`ensureSettings`), `internal/service/account.go` (new), `internal/service/auth.go` (R-1, `CreateAdminOrResetPassword` caller unchanged), `internal/service/service.go` (`Add` check), `internal/httpapi/auth.go`.
Frontend: `src/api/auth.ts`, `src/App.tsx`, `src/changePassword.ts` (new), `src/components/AppMenu.tsx`, `AdminPage.tsx`, `ChangePasswordFields.tsx`, `ChangePasswordModal.tsx`, `ChangePasswordScreen.tsx`, `TemporaryPasswordModal.tsx`, `AccountNotice.tsx` (new), `src/index.css`.
Documentation: `API_SPECIFICATION.md` (done by this stage), `doc/specifications/account-management/functional.md` (Status line, when implemented), `doc/FUNCTIONAL_SPECIFICATIONS.md` (Status cell of the Account management row), `README.md` (the users sentence), `deploy/README.md` ("Administrator account": the administrator now resets passwords, ends sessions and removes users in the application; the device command stays the way to recover `admin`).

## Tests

The e2e tests go into existing specs, because a new spec file needs `playwright.config.ts` (`testMatch`), which this change cannot edit. Test names start with the TC ID and `(#277)`, for example `TC-001 (#277) change password ends the other sessions`. Go tests use the helpers of the neighbouring tests (`newSettingsServer`, `newSessionService`, the `service.now` clock, `Options.BeforePasswordCheck`, `WaitingLoginChecks`, the fake Claude URL and renewal driver).

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-001, TC-002, TC-004, TC-008, TC-010, TC-011, TC-017, TC-023 | `internal/httpapi/account_password_test.go` (new) | Real handlers over `httptest`, real SQLite in a temp directory, users seeded with `Service.CreateUser` (sessions by `POST /auth/login`). TC-023 loops over the five ending causes. |
| TC-003 | `internal/httpapi/account_password_test.go` | Five refused changes, then a login from the same `RemoteAddr`. |
| TC-005, TC-006, TC-007, TC-013, TC-026, TC-027 | `internal/service/account_management_test.go` (new) | Package `service`: `service.now` fake clock for the lock, `hashSlot`/`WaitingLoginChecks` for busy (as in `login_attempt_limits_test.go`), `ResetAdminPassword` for TC-013, the pure functions for TC-026 and TC-027. |
| TC-009, TC-014, TC-015, TC-016, TC-018, TC-020, TC-021, TC-022, TC-024 | `internal/httpapi/account_admin_test.go` (new) | TC-021 concurrent case: two goroutines removing the two last users. TC-024 injects the store error with a closed database or a removed row; no production hook. |
| TC-019 | `internal/httpapi/account_removal_running_test.go` (new) | Held fakes: price check (the file's fake collector), AI review (`Options.ClaudeURL` server that waits), renewal (`Options.RenewalDriver` fake); run with `-race`. |
| TC-012 | `internal/store/account_management_test.go` (new) | Builds the previous `users` table by SQL, inserts rows, opens with `Open` twice. |
| TC-025 | existing Go tests | Unchanged, except tests that created users through `POST /admin/users` with a password: they seed through `Service.CreateUser` instead (the removed field is part of this change). The tests stage lists them. |
| TC-028 – TC-042 | `tests/app-information.spec.ts` | Extend its `mockApi` with the new routes (change password, logout-all, admin routes) and an in-test admin user list. Existing assertions of the logged-in menu entries (`["Information", "Settings", "Log out"]` and the administrator's) become the new lists; the arrow-key tests keep their meaning (Settings stays the second entry, Log out the last). |
| TC-043 | `tests/responsive-layout.spec.ts` | Uses its narrow-screen helpers and `expectNoHorizontalScroll`. |
| TC-044 | all | Command set in the Run context. |

Optional manual follow-up (not needed for the tests): move TC-028 – TC-043 to a dedicated `tests/account-management.spec.ts` and add it to `testMatch` in `playwright.config.ts`, in its own PR.

## Manual follow-ups

- Optional, as above (dedicated e2e spec and `testMatch`).
- `DEPLOYMENT.md` (outside the paths the code stages may edit) says the administrator only creates users and does not change passwords; update its administrator paragraph to match `deploy/README.md` by hand.
- None of the changes above needs CI, `scripts/`, `deploy/` infrastructure, dependency or Vite changes.

## Verification and unresolved questions

- `gofmt -l .`, `go vet ./...`, `go test ./...` (also `go test -race` for TC-019), `node --test scripts/*.test.mjs`, `npm run build`, `npx playwright test`.
- Manual QA on the running system: add a user, log in with the temporary password (forced screen, reload, item address), change it; log in on two browsers and change the password in one; reset, end sessions and remove a user while that user's page is open; remove the last user; both phone widths.
- Unresolved functional questions: none.
