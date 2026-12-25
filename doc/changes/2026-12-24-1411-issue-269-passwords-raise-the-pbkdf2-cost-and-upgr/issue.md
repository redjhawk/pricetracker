# Issue #269 Passwords: raise the PBKDF2 cost and upgrade stored hashes at login

**Problem:** New password hashes use PBKDF2-SHA256 with 100 000 iterations (`passwordIterations` in `internal/service/auth.go`). The current OWASP recommendation for PBKDF2-SHA256 is 600 000.

**Suggested work:**
- Raise `passwordIterations` to 600 000. Stored hashes carry their own count, so no migration is needed.
- After a successful login with a hash that has a lower count, store a new hash with the current count.

Depends on #266: each password check becomes about 6 times slower, so the login limits of that issue should be in place first.


## Comments by trusted authors

