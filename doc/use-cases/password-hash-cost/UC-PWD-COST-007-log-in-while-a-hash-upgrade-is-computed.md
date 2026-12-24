# UC-PWD-COST-007 — Log in while another login's hash upgrade is computed

**Primary actor:** Regular user or administrator logging in
**Supporting systems:** PriceFollower application, login screen
**Trigger:** The actor logs in while the application computes the hash upgrade of another login, or while many logins are waiting.
**Origin:** Issue #269: each password check is about 6 times slower, so the login limits of issue #266 must still protect the device.
**Covers:** FR-PWD-COST-008

## Preconditions

- The application is in protected mode.
- Another login with a lower-cost hash has succeeded and its new hash is being computed.

## Main flow

1. The actor submits a username and a password.
2. The application takes the actor's password check after the running computation ends; it never runs at the same time as another password check or hash computation (FR-PWD-COST-008).
3. The login button stays in its existing busy state; no new loading state appears.
4. The check ends and the login succeeds or is refused as before; the login attempt limits apply unchanged (FR-PWD-COST-008; see UC-LOGIN-LIM-001).

## Alternatives and errors

- **Too many checks waiting:** when the maximum number of checks are waiting, the actor's login is refused as busy (FR-PWD-COST-008; see UC-LOGIN-LIM-003).
- **Unknown username:** the application checks the password at the current hash cost, so the check costs the same as for an account with a current-cost hash (FR-PWD-COST-008).

## Postconditions

- Only one password check or hash computation ran at a time.
- The login attempt limits behaved as before this change.
