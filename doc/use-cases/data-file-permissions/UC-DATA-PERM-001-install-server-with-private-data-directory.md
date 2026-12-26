# UC-DATA-PERM-001 — Install the server with a private data directory

**Primary actor:** Server operator
**Supporting systems:** `deploy/README.md`, file system of the server, SQLite store
**Trigger:** The operator installs PriceFollower for the first time and starts it as the service user.
**Origin:** Issue #272: the data directory was created with mode `0750` and the database files with the default mode, so accounts in the service user's group could read password hashes, Claude tokens and LeBoncoin sessions.
**Covers:** FR-DATA-PERM-001, FR-DATA-PERM-002, FR-DATA-PERM-003, FR-DATA-PERM-009, FR-DATA-PERM-011

## Preconditions

- The operator follows the server setup section of `deploy/README.md`.
- `PRICEFOLLOWER_DATA_DIR` names a path that does not exist yet (its parent directories may not exist either), or an empty directory owned by the service user.
- The service user may have any umask (for example `0002` or `0022`).

## Main flow

1. The operator reads the server setup section of `deploy/README.md`. It states that the service user must own the data directory and database files, that the application creates the data directory with mode `0700` and the database files (`pricefollower.sqlite`, `pricefollower.sqlite-wal`, `pricefollower.sqlite-shm`) with mode `0600`, that it sets these modes on an existing data directory and database at each start, and that other accounts, including the service user's group, cannot read them.
2. The operator starts the server as the service user.
3. The application creates the missing data directory (and its missing parents) and gives the data directory the owner-only mode `0700`, whatever the umask.
4. The application creates `pricefollower.sqlite` with the owner-only mode `0600`, whatever the umask.
5. The operator logs in and adds an item. While the server runs, the application creates `pricefollower.sqlite-wal` and `pricefollower.sqlite-shm`, each with mode `0600`.
6. The operator checks the modes (`stat -c %a`): the data directory shows `700` and every database file present shows `600`.

## Alternatives and errors

- **Development mode and `admin-password` command:** they open the database like the server, so steps 3–4 apply to them as well.
- **Companion files not present yet:** a `-wal` or `-shm` file that does not exist at start is not created for the purpose of setting its mode; it gets `0600` when the application creates it (step 5).
- **Data directory exists but is not owned by the service user:** see UC-DATA-PERM-003.

## Postconditions

- The data directory is `0700` and the database files are `0600`; no other account can read them.
- Other contents later placed in the data directory (such as the Amazon browser profile) keep their own modes.
- Nothing about the application's screens, API or messages changes.
