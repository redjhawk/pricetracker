# UC-PWD-COST-001 — Set a password that is stored at the current hash cost

**Primary actor:** Administrator creating a user, or operator running the `admin-password` device command
**Supporting systems:** PriceFollower application, login screen
**Trigger:** The actor creates a user or resets the `admin` password.
**Origin:** Issue #269: new password hashes used 100 000 iterations, below the OWASP recommendation of 600 000.
**Covers:** FR-PWD-COST-001

## Preconditions

- The application runs this version.
- Either the administrator is logged in and creates user `alice`, or the operator has shell access to the device and runs `admin-password`.

## Main flow

1. The actor creates user `alice` (or runs `admin-password`, which generates a new password for `admin`).
2. The application hashes the password with PBKDF2-SHA256, a fresh random salt and the current hash cost, 600 000 iterations (FR-PWD-COST-001).
3. The application stores the hash; it records 600 000 iterations.
4. The person who owns the account (`alice`, or the operator for `admin`) logs in with the password; the login succeeds.

## Alternatives and errors

- **Two accounts with the same password:** their stored hashes differ, because each has its own random salt (FR-PWD-COST-001).
- **Wrong password at the first login:** the person sees the generic "Incorrect username or password" error (unchanged behaviour).

## Postconditions

- The account's stored hash records 600 000 iterations.
- The password is valid for logging in.
