# UC-PWD-COST-004 — A login that does not succeed leaves the stored hash unchanged

**Primary actor:** Regular user or administrator whose stored hash is a lower-cost hash
**Supporting systems:** PriceFollower application, login screen
**Trigger:** A login for the account is refused or cancelled.
**Origin:** Issue #269: only a successful login may upgrade a hash.
**Covers:** FR-PWD-COST-005

## Preconditions

- The application is in protected mode.
- The account's stored hash records 100 000 iterations.

## Main flow

1. Someone submits the account's username with a wrong password.
2. The application checks the password and refuses the login with the generic "Incorrect username or password" error.
3. The stored hash is unchanged (FR-PWD-COST-005).

## Alternatives and errors

- **Locked pair:** after 5 consecutive failures from one client address, a further login for the pair is refused as locked, even with the right password. The stored hash is unchanged (FR-PWD-COST-005).
- **Busy refusal:** the maximum number of password checks are waiting and the login is refused as busy. The stored hash is unchanged (FR-PWD-COST-005).
- **Unknown username:** the login is refused; no account's hash changes (FR-PWD-COST-005).
- **Login cancelled by the client:** the actor closes the page or the connection drops before the login ends. The stored hash is unchanged (FR-PWD-COST-005).
- **Right password afterwards:** a later successful login follows UC-PWD-COST-002.

## Postconditions

- The stored hash still records 100 000 iterations and is identical to what it was before.
