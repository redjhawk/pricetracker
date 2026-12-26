# UC-DATA-PERM-003 — Server refuses to start when the data modes cannot be set

**Primary actor:** Server operator
**Supporting systems:** `deploy/README.md`, file system of the server, server log
**Trigger:** The operator starts the server or development mode and the data directory or a database file cannot be set to its required mode.
**Origin:** Issue #272, owner's answer to question 1 (option a): the program does not start and its error names the path and its current mode.
**Covers:** FR-DATA-PERM-008, FR-DATA-PERM-010, FR-DATA-PERM-011

## Preconditions

- The data directory or a database file exists with a mode other than `0700` / `0600` and the service user cannot change it. Examples: the data directory belongs to `root:<service group>` at `0770` and the service user can write it only through the group; `pricefollower.sqlite` belongs to another account at `0644` in an owner-only directory; the file system is read-only.

## Main flow

1. The operator starts the server (or development mode) as the service user.
2. The application tries to set the data directory to `0700` and the existing database files to `0600`, and fails for one path.
3. The application exits with a non-zero status before opening the database.
4. The application writes an error to its log naming the path whose mode could not be set and its current mode in octal (for example the data directory path and `0770`, or the database file path and `0644`).
5. The operator sees that nothing answers on the server's port: no page and no API request is served.
6. The operator reads the error, and the server setup section of `deploy/README.md`, which says that the service user must own the data directory and database files and that otherwise the start fails with an error naming the path and its mode.
7. The operator fixes the ownership (for example with `chown`) and starts the server again; the modes are set as in UC-DATA-PERM-002 and the server starts.

## Alternatives and errors

- **Modes already `0700` / `0600`:** no change is needed, so the failure does not occur, whoever owns the directory and files (FR-DATA-PERM-007).
- **`admin-password` command:** see UC-DATA-PERM-004.

## Postconditions

- The data directory and database files are left as they were; no data is changed.
- The server is not running until the operator fixes the ownership or modes.
