# Functional specification: password hash cost and upgrade at login

Status: implemented (issue #269)
Owner: functional specification agent
User decision/reference: GitHub issue #269 ("Passwords: raise the PBKDF2 cost and upgrade stored hashes at login").

## Purpose and scope

Passwords are stored as salted PBKDF2-SHA256 hashes. New hashes use 100 000 iterations, below the current OWASP recommendation of 600 000 for PBKDF2-SHA256. The owner asks that new hashes use 600 000 iterations and that an account whose stored hash has a lower count gets a new hash with the current count at its next successful login, so existing accounts are strengthened without a migration or any action by their users.

Actors: a regular user or the administrator logging in; the administrator creating a user; the operator running the `admin-password` device command.

Included: the cost of new password hashes; the replacement of a lower-cost stored hash after a successful login.

Excluded: the hash algorithm and stored format (still PBKDF2-SHA256, each hash carrying its own iteration count); password rules (12 to 256 characters); the login screen, its messages and the login attempt limits of [login-attempt-limits](../login-attempt-limits/functional.md) (5 failures, 1 minute, maximum number of waiting checks), which stay unchanged; sessions; password changes in the application (a later phase of [multi-user-login](../multi-user-login/functional.md)); any migration run at upgrade or start-up; forcing users to log in or change their password.

Terms:

- **Hash cost:** the PBKDF2 iteration count recorded in a stored password hash. **Current hash cost:** 600 000.
- **Lower-cost hash:** a stored password hash whose hash cost is below the current hash cost, such as every hash created before this change (100 000).
- **Hash upgrade:** replacing a lower-cost hash, after a successful login, with a new hash of the same password at the current hash cost.

## Requirements

| ID | Trigger / precondition | Required behavior | Observable acceptance criteria |
| --- | --- | --- | --- |
| FR-PWD-COST-001 | The administrator creates a user, or the operator runs the `admin-password` device command. | The new password hash is a PBKDF2-SHA256 hash with a fresh random salt and a hash cost of 600 000. | After creating user `alice`, her stored hash records 600 000 iterations; after running `admin-password`, the `admin` stored hash records 600 000 iterations; both passwords log in. |
| FR-PWD-COST-002 | The application is upgraded to this version while accounts have lower-cost hashes. | Nothing is migrated: stored hashes are unchanged by the upgrade and by server start-up, and every account keeps logging in with its existing password. No user has to reset or change a password. | An account whose stored hash records 100 000 iterations is unchanged after the server starts, and logs in with its existing password. |
| FR-PWD-COST-003 | A login succeeds for an account (regular user or administrator) whose stored hash is a lower-cost hash. | The stored hash is replaced by a new hash of the same password, with a fresh random salt and the current hash cost. The login itself succeeds as before (session created, last login recorded). | A user with a 100 000-iteration hash logs in; afterwards the stored hash records 600 000 iterations and differs from the old one; logging out and in again with the same password succeeds; a wrong password is still refused with the generic error. The same holds for `admin`. |
| FR-PWD-COST-004 | A login succeeds for an account whose stored hash cost is equal to or higher than the current hash cost. | The stored hash is not replaced. | A user with a 600 000-iteration hash, and a user with a hash recording more than 600 000 iterations, log in; each stored hash is identical to what it was before the login. |
| FR-PWD-COST-005 | A login does not succeed: wrong password, unknown username, locked pair, busy refusal, or a login cancelled by the client. | No stored hash is changed. | After a wrong password, a locked-pair refusal and a busy refusal for a user with a 100 000-iteration hash, the stored hash is unchanged. |
| FR-PWD-COST-006 | The account's password hash was replaced by another action (for example an `admin-password` reset) after the login checked the password and before the hash upgrade is stored. | The hash upgrade does not overwrite the newer hash: the password set by the other action stays the valid one, and the password checked by the login does not become valid again. | The `admin` account has a 100 000-iteration hash; a login with its old password is checked, then `admin-password` resets it before the upgrade is stored; afterwards only the newly generated password logs in as `admin`. |
| FR-PWD-COST-007 | Storing the new hash of a hash upgrade fails. | The login still succeeds; the previous hash stays stored and valid; the upgrade is attempted again at the account's next successful login. | With the hash update made to fail, a user with a 100 000-iteration hash logs in successfully, the stored hash is unchanged, and a later successful login stores a 600 000-iteration hash. |
| FR-PWD-COST-008 | Any login, including the password check of an unknown username. | Password checks keep running one at a time, and the login attempt limits ([FR-LOGIN-LIM-*](../login-attempt-limits/functional.md)) apply unchanged: the computation of an upgraded hash never runs at the same time as another password check or hash computation. An unknown username is checked at the current hash cost, so it costs the same check as an account with a current-cost hash. | While a hash upgrade is being computed, a concurrent login's password check does not run until it ends; a login whose check is waiting is still refused as busy when the maximum number of checks are waiting. |
| FR-PWD-COST-009 | A hash upgrade happens. | No session ends, no data of the account changes other than its stored hash, and the person observes no new screen or message. | After a hash upgrade during a login, the user's other open session is still valid and their items and settings are unchanged. |

## States and corner cases

- Each password check at the current hash cost takes about 6 times longer than before (about one second at 100 000 iterations on the target device, so about 6 seconds). The first successful login of an account with a lower-cost hash also computes the new hash, so it takes longer once. The login button keeps its existing busy state meanwhile; no new loading state.
- Until an account's next successful login, its lower-cost hash stays stored and is checked at its own hash cost.
- An account that never logs in again keeps its lower-cost hash; nothing forces its upgrade.
- A stored hash that cannot be read (malformed) still never matches and is never upgraded.
- The current hash cost applies to every new hash; lowering it is out of scope.

## Acceptance criteria summary

- New password hashes (user creation, `admin-password`) record 600 000 iterations.
- Existing accounts keep logging in with their passwords after the upgrade, without migration.
- After a successful login with a lower-cost hash, the account's stored hash records 600 000 iterations and the same password keeps working.
- Hashes at or above the current cost, and failed logins, leave the stored hash unchanged.
- An upgrade never restores a password replaced meanwhile, and a failed upgrade never refuses the login.
- Login attempt limits and one-at-a-time password checks are unchanged.
