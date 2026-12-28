# UC-DATA-PERM-002 — Upgrade an existing installation with a readable data directory

**Primary actor:** Server operator
**Supporting systems:** File system of the server, SQLite store
**Trigger:** The operator starts a release containing this change on an installation created by an earlier release.
**Origin:** Issue #272: existing installations keep a data directory at `0750` (or similar) and database files at `0644` or `0664`.
**Covers:** FR-DATA-PERM-004, FR-DATA-PERM-005, FR-DATA-PERM-006, FR-DATA-PERM-007

## Preconditions

- The data directory and database files already exist and are owned by the service user.
- The data directory has a mode other than `0700` (for example `0750`, `0755`, `0770`).
- Some or all of `pricefollower.sqlite`, `pricefollower.sqlite-wal` and `pricefollower.sqlite-shm` exist with a mode other than `0600` (for example `0644`, `0664`).
- The data directory may contain other entries such as `amazon-browser/`.

## Main flow

1. The operator starts the server (or development mode, or runs the `admin-password` command) as the service user.
2. Before opening the database, the application sets the data directory's mode to `0700`.
3. The application sets the mode of each existing database file to `0600`.
4. The application opens the database and starts as before.
5. The operator logs in as before and sees the same items, prices, users and settings (Claude token, LeBoncoin session).
6. The operator checks with `stat`: the data directory shows `700` and every database file shows `600`; owner and group of the directory and files are unchanged; `amazon-browser/` and other entries have the same mode as before the start.

## Alternatives and errors

- **Already owner-only:** when the data directory is already `0700` and the database files `0600`, starting changes nothing; two consecutive starts both leave `700` and `600` and the application works (FR-DATA-PERM-007).
- **More restrictive modes** (for example a directory at `0500` or a file at `0400`): they are set to exactly `0700` / `0600`, so the application can read and write them.
- **A mode cannot be set:** see UC-DATA-PERM-003.

## Postconditions

- The data directory is `0700` and the database files are `0600`.
- Data, owner, group and the modes of other data directory contents are unchanged.
