# UC-PWD-COST-005 — The operator resets the admin password while a login upgrades the hash

**Primary actor:** Operator running the `admin-password` device command
**Supporting systems:** PriceFollower application, login screen
**Trigger:** The operator resets the `admin` password between the password check of a login and the storing of its hash upgrade.
**Origin:** Issue #269: an upgrade must never bring back a password that was replaced.
**Covers:** FR-PWD-COST-006

## Preconditions

- The application is in protected mode.
- The `admin` stored hash records 100 000 iterations.
- Someone holding the old `admin` password logs in as `admin`.

## Main flow

1. The login checks the old password against the stored hash; it is right.
2. Before the hash upgrade is stored, the operator runs `admin-password`. The command stores a new hash, at 600 000 iterations, of a newly generated password (see UC-PWD-COST-001).
3. The login's hash upgrade is ready to be stored, but the stored hash is no longer the one the login checked. The application does not overwrite the newer hash (FR-PWD-COST-006).
4. Afterwards, only the newly generated password logs in as `admin`. The old password, which the login checked, does not become valid again (FR-PWD-COST-006).

## Alternatives and errors

- **Same flow for a regular user:** the account's hash is replaced by another action between the check and the upgrade; the newer hash stays.
- **Nothing replaced meanwhile:** the upgrade is stored (see UC-PWD-COST-002).

## Postconditions

- The stored hash is the one written by `admin-password`.
- The old password is refused with the generic "Incorrect username or password" error.
