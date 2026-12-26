# Follow-ups of #272

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-03 Split `secureDatabaseFiles(dir, create bool)` in `internal/store/permissions.go:60`: call

Split `secureDatabaseFiles(dir, create bool)` in `internal/store/permissions.go:60`: call `createDatabaseFile` from `Open` and keep `secureDatabaseFiles(dir)` for the chmod loop.

## R1-04 Name the `0o750` parent directory mode in `internal/store/permissions.go:41` (e.g. `parent

Name the `0o750` parent directory mode in `internal/store/permissions.go:41` (e.g. `parentDirectoryMode`).

## R1-05 Rename `permissionError.Mode` to `Current` in `internal/store/permissions.go:21`.

Rename `permissionError.Mode` to `Current` in `internal/store/permissions.go:21`.
