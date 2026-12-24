# UC-PWD-COST-003 — Log in with a hash at or above the current cost

**Primary actor:** Regular user or administrator whose stored hash is already at the current cost
**Supporting systems:** PriceFollower application, login screen
**Trigger:** The actor logs in with the right password.
**Origin:** Issue #269: only lower-cost hashes are replaced at login.
**Covers:** FR-PWD-COST-004

## Preconditions

- The application is in protected mode.
- The actor's stored hash records 600 000 iterations (for example after UC-PWD-COST-001 or UC-PWD-COST-002).

## Main flow

1. The actor submits the username and the right password.
2. The application checks the password against the stored hash at its own cost.
3. The login succeeds. The stored hash is not replaced (FR-PWD-COST-004).

## Alternatives and errors

- **Higher cost:** the stored hash records more than 600 000 iterations (for example set by a later version). The login succeeds and the stored hash is identical to what it was before the login (FR-PWD-COST-004).

## Postconditions

- The stored hash is identical to what it was before the login.
