# Technical specification: data directory and database readable by the service user only

Status: ready (issue #272)
Functional specification: [functional.md](functional.md) (FR-DATA-PERM-001..011).
Test cases: [testcases.md](../../changes/2026-11-24-1201-issue-272-store-create-the-data-directory-and-data/testcases.md) (TC-001..TC-014).
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md) unchanged (no endpoint, field or message changes).

## Tiers

- **Backend (Go):** changed, all inside `internal/store/` plus the unchanged callers in `cmd/pricefollower/main.go`.
- **Frontend (React):** not affected: no screen, API or message changes.
- **API contract:** not affected: the start-up error is a process error, not an HTTP response.
- **Documentation:** `deploy/README.md` (server setup section).
- **Components / contract:** one component, no cross-component contract file needed.
- **Refactoring:** none. **Migration:** none (no schema change). The change only calls `chmod` on the data directory and the three database files. Data at risk: none. Rollback: restore the old modes with `chmod`; the previous release works with any mode that the service user can read and write.
- **Manual steps for the owner:** none. No CI, script, dependency or configuration change. Tests do not depend on anything outside the allowed paths.

## Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-DATA-PERM-001 | FR-DATA-PERM-001, -004, -006, -007 | `secureDataDirectory`: a missing data directory is created with mode `0700` (missing parents as before, `0750`), then its mode is set to exactly `0700` with `chmod` when it differs (the umask only removes bits, so `chmod` makes the result umask-independent). | `internal/store/permissions.go`, `internal/store/store.go` |
| TS-DATA-PERM-002 | FR-DATA-PERM-002 | A missing `pricefollower.sqlite` is created empty with `O_CREATE\|O_EXCL`, mode `0600`, then chmod to `0600`. An empty file is a valid new SQLite database. | `internal/store/permissions.go` |
| TS-DATA-PERM-003 | FR-DATA-PERM-005, -006, -007 | `secureDatabaseFiles`: for each of the three database file names that exists (`os.Stat`), set the mode to exactly `0600` when it differs. A missing `-wal` or `-shm` is skipped, not created. Nothing else in the data directory is touched (no walk). Owner and group are never changed. | `internal/store/permissions.go` |
| TS-DATA-PERM-004 | FR-DATA-PERM-003 | After the pragmas and the schema, `secureDatabaseFiles` runs a second time on the open store, so the `-wal` and `-shm` files SQLite has created get `0600` even if SQLite did not copy the main file's mode (SQLite's Unix VFS normally creates them with the main database file's mode). | `internal/store/store.go` |
| TS-DATA-PERM-005 | FR-DATA-PERM-008, -010 | A failed `chmod` returns a `permissionError` naming the path and its current mode as 4-digit octal (`%04o`), wrapping the OS error. `Open` returns it before `sql.Open`, so the database is not opened and no database file is created when the directory fails. The server, development mode and `admin-password` all call `store.Open` first (`main.go` `run`, `resetAdminPassword`) and return its error to `log.Fatal`: exit status 1, nothing listens, no password is printed, the admin account is not touched. | `internal/store/permissions.go`, `cmd/pricefollower/main.go` (unchanged) |
| TS-DATA-PERM-008 | FR-DATA-PERM-008 | `checkModes` runs first in `Open`, before anything is created or changed: for the data directory and each existing database file whose mode differs from the wanted one, a path owned by another account (`Stat_t.Uid` ≠ effective uid, skipped for root) returns a `permissionError` with `EPERM`. A refused start therefore leaves the directory and the files as they were, including when only a database file is foreign. | `internal/store/permissions.go`, `internal/store/store.go` |
| TS-DATA-PERM-006 | FR-DATA-PERM-007, -008 (corner case) | The mode is compared before any `chmod`: an already exact `0700`/`0600` path needs no system call that can fail, so ownership by another account does not matter. | `internal/store/permissions.go` |
| TS-DATA-PERM-007 | FR-DATA-PERM-009, -011 | `deploy/README.md` server setup: replace the first paragraph with the ownership requirement, the modes and the start-up failure (see Documentation). | `deploy/README.md` |

## Backend

### `internal/store/permissions.go` (new)

```go
const (
    dataDirectoryMode os.FileMode = 0o700
    databaseFileMode  os.FileMode = 0o600
    databaseFileName              = "pricefollower.sqlite"
)

// databaseFiles lists the SQLite database files in the data directory.
func databaseFiles(dir string) []string // dir/pricefollower.sqlite, +"-wal", +"-shm"

// secureDataDirectory creates dir as 0700 when missing and sets its mode to 0700.
func secureDataDirectory(dir string) error

// secureDatabaseFiles creates the database file as 0600 when missing (create bool) and
// sets every existing database file to 0600.
func secureDatabaseFiles(dir string, create bool) error

// setMode sets path to want when its permission bits differ.
func setMode(path string, want os.FileMode) error

// checkModes refuses a wrong-mode data path of another account before any change.
func checkModes(dir string) error
```

- `checkModes(dir)`: returns `nil` for root (euid 0). Otherwise it stats `dir` first: missing → `nil`; other `Stat` error → `inspect mode of <dir>: %w`; not a directory → `nil` (`secureDataDirectory` reports it); mode ≠ 0700 and owner ≠ `os.Geteuid()` → `&permissionError{..., Err: syscall.EPERM}`; otherwise it calls `checkMode(path, 0o600, skipUnreachable)` for each of `databaseFiles(dir)`, with `skipUnreachable` true when the (own) directory is not 0700: such a directory may lack the owner execute bit, so a file that `os.Stat` cannot inspect for lack of permission (`fs.ErrPermission`) is skipped and `secureDatabaseFiles` handles it after the directory chmod; every file it can inspect is still checked before any change. `checkMode`: `os.Stat` (follows symlinks); missing → `nil`; permission error with `skipUnreachable` → `nil`; other `Stat` error → `inspect mode of <path>: %w`; exact mode → `nil`; owner uid ≠ `os.Geteuid()` → `&permissionError{..., Err: syscall.EPERM}` (same message as a failed `chmod`).

- `secureDataDirectory(dir)`:
  1. `os.Stat(dir)`. Missing (`errors.Is(err, fs.ErrNotExist)`): `os.MkdirAll(filepath.Dir(dir), 0o750)` (parents as before), then `os.Mkdir(dir, 0o700)`; an `ErrExist` from a concurrent start is ignored. Another `Stat` error is returned as `create data directory: %w`.
  2. Not a directory: error `data directory <path> is not a directory`.
  3. `setMode(dir, 0o700)`.
- `setMode(path, want)`: `info, err := os.Stat(path)` (follows a symlink to the real file; a `Stat` error is returned as `inspect mode of <path>: %w`); `info.Mode().Perm() == want` → `nil`; else `os.Chmod(path, want)`; on error return `&permissionError{Path: path, Mode: info.Mode().Perm(), Want: want, Err: err}`. Setuid/setgid/sticky bits are not compared and not changed by the comparison; `os.Chmod(path, want)` clears them, which is intended for these paths.
- `permissionError.Error()`: `cannot set mode <want %04o> on <path> (current mode <%04o>): <os error>` (for example `cannot set mode 0700 on /var/lib/pricefollower (current mode 0770): operation not permitted`). It has `Unwrap`. The text names the path and the current mode in octal (FR-DATA-PERM-010).
- `secureDatabaseFiles(dir, create)`:
  1. When `create` (helper `createDatabaseFile`): `os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)`, close it; `ErrExist` (the file, or a symlink, already exists) is ignored. Error: `create database file: %w`.
  2. For each of `databaseFiles(dir)`: `os.Stat`; `ErrNotExist` → skip; else `setMode(path, 0o600)`. The first error is returned.

### `internal/store/store.go` (`Open`)

Replace `os.MkdirAll(cfg.DataDirectory, 0o750)` with:

```go
if err := checkModes(cfg.DataDirectory); err != nil { return nil, err }
if err := secureDataDirectory(cfg.DataDirectory); err != nil { return nil, err }
if err := secureDatabaseFiles(cfg.DataDirectory, true); err != nil { return nil, err }
db, err := sql.Open("sqlite", filepath.Join(cfg.DataDirectory, databaseFileName))
```

and, after the pragmas and `Ping` (WAL is on by then) and before the schema, `secureDatabaseFiles(cfg.DataDirectory, false)`; on error `return nil, errors.Join(err, db.Close())`. The ordering gives: every check first (nothing changes on a refused start), then directory mode, then files, then SQLite; a failure on the directory happens before any database file exists (TC-008).

- Concurrency: the check-then-chmod steps run once at start-up in a single goroutine. Two processes starting together both converge to the same modes. After start-up the single database connection (`SetMaxOpenConns(1)`) keeps the `-wal` and `-shm` files open for the life of the process; they are created by the first write at the latest, which the second `secureDatabaseFiles` call covers for the pragma-created files. If SQLite recreates them later (the last connection closes on shutdown and removes them), they inherit the mode of the main file, which is `0600`.
- Errors: `permissionError` is returned unchanged from `Open`, and `main.go` prints it with `log.Fatal` (timestamp prefix, stderr). No new HTTP error, no API change.
- Compatibility: existing data, schema and file owners are unchanged; the process only needs to own the paths. An installation whose paths are already exact needs no `chmod`. The previous behaviour of `os.MkdirAll` on an existing data directory with a non-directory path returned an error too; the message changes only.
- Mode `0600`/`0700` always keeps owner read and write, so the service continues to work after the change. `amazon-browser/`, `.config/`, `.cache/` and other entries are never visited.

## Documentation (`deploy/README.md`, "Server setup")

Replace the first paragraph with text containing:

- the service user must **own** the data directory (`PRICEFOLLOWER_DATA_DIR`) and the database files in it, and be able to write them; the directory holds the SQLite database and the browser profile `amazon-browser/`;
- the application creates the data directory with mode `0700` and the database files `pricefollower.sqlite`, `pricefollower.sqlite-wal` and `pricefollower.sqlite-shm` with mode `0600`, and sets these modes on an existing data directory and database at each start-up, so other accounts, including the service user's group, cannot read them (password hashes, Claude token and LeBoncoin session);
- when it cannot set a mode (for example the directory belongs to another account), the server, development mode and `admin-password` refuse to start, with an error naming the path and its current mode. Fix with `chown` to the service user (or `chmod 0700` / `0600` as the owner) and start again;
- other files in the data directory keep their modes.

`README.md` and `API_SPECIFICATION.md` need no change.

## Files to change

| File | Change |
| --- | --- |
| `internal/store/permissions.go` | New: `secureDataDirectory`, `secureDatabaseFiles`, `setMode`, `permissionError`. |
| `internal/store/store.go` | `Open` calls them (before `sql.Open`, and after the pragmas). |
| `deploy/README.md` | Server setup paragraph. |
| `doc/FUNCTIONAL_SPECIFICATIONS.md` | Already references the subject; no further change expected. |

## Tests

Modes are asserted as literal octal values. Tests that change the process umask use `syscall.Umask` (process-wide), restore it with `t.Cleanup`, and do not call `t.Parallel`. A path "owned by another account" needs root to prepare, so those tests skip when the process cannot create it (run as a regular user, a root-owned directory such as `/` or `/usr` cannot be used for writing; they build the situation with `os.Stat` ownership checks and skip when it is unavailable). No manual step is needed: all tests are new and run with `go test ./...`. This is a behaviour change, so the tests stage writes them first and they fail on the current code (the red gate): the current `0750`/default modes do not match.

| TC | Test file | Test |
| --- | --- | --- |
| TC-001, TC-002, TC-004, TC-005, TC-008, TC-009, TC-012 | `internal/store/permissions_test.go` | `TestOpenCreatesDataDirectoryOwnerOnly`, `TestOpenCreatesDatabaseFileOwnerOnly`, `TestOpenTightensExistingDataDirectory`, `TestOpenTightensExistingDatabaseFiles`, `TestOpenRefusesDirectoryItCannotChange`, `TestOpenRefusesFileItCannotChange`, `TestOpenAcceptsOwnerOnlyPathsOfAnotherOwner` |
| TC-003, TC-006, TC-007 | `internal/httpapi/data_file_permissions_test.go` | `TestWalAndSharedMemoryFilesAreOwnerOnly`, `TestUpgradeKeepsDataAndOtherModes`, `TestRepeatedStartsKeepModes` (real handlers through `httptest`, real SQLite in `t.TempDir()`) |
| TC-010, TC-011, TC-013 | `cmd/pricefollower/main_test.go` | `TestServerRefusesToStart`, `TestDevelopmentModeRefusesToStart`, `TestAdminPasswordRefuses`, `TestAdminPasswordTightensModes`. A `TestMain` runs `main()` when the environment variable `PRICEFOLLOWER_TEST_RUN_MAIN=1` is set; the tests re-execute the test binary (`os.Args[0]`) with that variable, `PRICEFOLLOWER_DATA_DIR`, `PORT` (a free port) and, for development mode, `PRICEFOLLOWER_ENV=development`, then check the exit status, stderr and that the port refuses connections. |
| TC-014 | `internal/service/data_file_permissions_docs_test.go` | `TestDeployReadmeDocumentsDataFileModes`: reads the "## Server setup" section of `deploy/README.md` with the helpers of `amazon_browser_retrieval_docs_test.go` and checks the required strings. |

TC-008..TC-011 need the "mode cannot be changed" situation (a `0770` directory owned by another account). A test that cannot build it skips, as the test cases state. The error text is also checked on every run by a unit test of `setMode` in `internal/store/permissions_test.go` (`TestSetModeErrorNamesPathAndMode`) that makes `chmod` fail without a second account: it calls `setMode` on `/proc/self/cmdline` (mode `0444`, `chmod` is refused) and asserts that the error contains the path, `0444` and the wanted `0600`. It skips when `/proc` is absent.

## Risks

- A deployment whose data directory is owned by another account (for example `root`) with group write access for the service user used to work and now fails at start with the explicit error. This is the specified behaviour (owner answer to question 1); the README documents the fix.
- A directory or file symlink in the data directory is followed by `os.Stat` / `os.Chmod`, so the target's mode changes. The data directory is operator-controlled; this is accepted.
