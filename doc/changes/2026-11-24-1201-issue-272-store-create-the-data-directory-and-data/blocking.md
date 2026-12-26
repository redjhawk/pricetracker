# Blocking review findings (round 1)

## R1-01 [spec] `internal/store/permissions.go:60`

FR-DATA-PERM-008: when a mode cannot be set, "The data directory and database files are left as they were." `Open` changes the paths one at a time and stops at the first failure, so earlier changes stay in place. Two cases: (1) a data directory at 0750 owned by the service user, with `pricefollower.sqlite` (or its `-wal`/`-shm`) owned by another account at 0644. `secureDataDirectory` chmods the directory to 0700, then `secureDatabaseFiles` fails, and the start is refused with the directory already changed. (2) The directory is fine, `pricefollower.sqlite` is missing and a foreign `-wal`/`-shm` exists. `createDatabaseFile` creates a new empty `pricefollower.sqlite`, then the chmod of the companion file fails, and a database file now exists that did not before. Suggested fix: check every path first (stat the directory and each existing database file, and confirm each wrong-mode path is owned by the effective uid, or otherwise pre-validate), and only then create or chmod. Alternatively, run the database-file checks before chmodding the directory and before `createDatabaseFile`. No test covers a refused start that follows a successful change.

Triage: Confirmed in internal/store/permissions.go: secureDataDirectory chmods the directory (line 55) and createDatabaseFile creates the file (line 62) before the database-file chmods can fail, so a refused start leaves changes, violating FR-DATA-PERM-008 ('left as they were').

