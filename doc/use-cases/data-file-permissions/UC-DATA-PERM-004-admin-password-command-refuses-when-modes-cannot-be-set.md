# UC-DATA-PERM-004 — `admin-password` command refuses to run when the data modes cannot be set

**Primary actor:** Server operator
**Supporting systems:** File system of the server, terminal
**Trigger:** The operator runs the `admin-password` command and the data directory or a database file cannot be set to its required mode.
**Origin:** Issue #272, owner's answer to question 1 (option a), which applies to the server, development mode and the `admin-password` command.
**Covers:** FR-DATA-PERM-008, FR-DATA-PERM-010

## Preconditions

- Same situation as UC-DATA-PERM-003: for example the data directory belongs to `root:<service group>` at `0770` and the service user can write it only through the group.
- The `admin` account either has a password set earlier or does not exist yet.

## Main flow

1. The operator runs the `admin-password` command as the service user.
2. The application tries to set the data directory to `0700` and the existing database files to `0600`, and fails for one path.
3. The command exits with a non-zero status before opening the database.
4. The command writes to the terminal an error naming the path whose mode could not be set and its current mode in octal (for example `0770`).
5. The command prints no password.
6. The operator fixes the ownership or modes and runs the command again; it then works as before.

## Alternatives and errors

- **Modes already `0700` / `0600`:** the command works as before whoever owns the directory and files.
- **Modes can be set:** the command works as before (UC-DATA-PERM-002 applies).

## Postconditions

- The `admin` account is not created and not changed: a later login as `admin` with the earlier password still works, or the account still does not exist.
- The data directory and database files are left as they were.
