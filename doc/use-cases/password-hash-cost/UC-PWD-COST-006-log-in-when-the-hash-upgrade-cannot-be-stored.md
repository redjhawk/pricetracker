# UC-PWD-COST-006 — Log in when the hash upgrade cannot be stored

**Primary actor:** Regular user or administrator whose stored hash is a lower-cost hash
**Supporting systems:** PriceFollower application, database
**Trigger:** The actor logs in with the right password and storing the new hash fails.
**Origin:** Issue #269: a failed upgrade must not lock anyone out.
**Covers:** FR-PWD-COST-007

## Preconditions

- The application is in protected mode.
- The account's stored hash records 100 000 iterations.
- Storing the new hash fails (for example the database is busy or read-only).

## Main flow

1. The actor submits the username and the right password.
2. The application checks the password; it is right, and the session is created (FR-PWD-COST-007).
3. The application computes the new hash and fails to store it.
4. The login still succeeds; the actor sees no error. The previous hash stays stored and valid (FR-PWD-COST-007).
5. At the actor's next successful login, once storing works again, the application stores a hash of 600 000 iterations (FR-PWD-COST-007; see UC-PWD-COST-002).

## Alternatives and errors

- **Failure again at the next login:** the login succeeds again, the previous hash stays and the upgrade is attempted at the following successful login.

## Postconditions

- The actor is logged in.
- The stored hash is unchanged until a later successful login stores the upgrade.
