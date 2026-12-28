# Follow-ups of #272

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-03 Split `secureDatabaseFiles(dir, create bool)` in `internal/store/permissions.go:60`: call

Split `secureDatabaseFiles(dir, create bool)` in `internal/store/permissions.go:60`: call `createDatabaseFile` from `Open` and keep `secureDatabaseFiles(dir)` for the chmod loop.

## R1-04 Name the `0o750` parent directory mode in `internal/store/permissions.go:41` (e.g. `parent

Name the `0o750` parent directory mode in `internal/store/permissions.go:41` (e.g. `parentDirectoryMode`).

## R1-05 Rename `permissionError.Mode` to `Current` in `internal/store/permissions.go:21`.

Rename `permissionError.Mode` to `Current` in `internal/store/permissions.go:21`.

## R2-02 In `internal/store/permissions.go:69`, document that the uid comparison in checkMode predi

In `internal/store/permissions.go:69`, document that the uid comparison in checkMode predicts what os.Chmod would refuse, or share one `ownedByAnotherAccount` helper between checkMode and checkModes.

## R2-03 In `cmd/pricefollower/main_test.go:147`, replace the /etc/hostname dependency of TestAdmin

In `cmd/pricefollower/main_test.go:147`, replace the /etc/hostname dependency of TestAdminPasswordRefusedKeepsExistingAdmin_TC011 with a setup the test controls, or fail in CI when the precondition is missing.

## R3-02 Share one inspection helper between the directory and file checks in `internal/store/permi

Share one inspection helper between the directory and file checks in `internal/store/permissions.go` (`checkModes` lines 45-63 and `checkMode` line 74).

## R4-01 Rename `skipUnreachable` to something like `dirNeedsChmod` in `internal/store/permissions.

Rename `skipUnreachable` to something like `dirNeedsChmod` in `internal/store/permissions.go:58`, or let `checkMode` (line 73) return the EACCES error and let the caller decide, to remove the bool flag parameter.

## R5-01 Rename the loop-scoped `info` in `internal/store/permissions.go:64` to `fileInfo` so it do

Rename the loop-scoped `info` in `internal/store/permissions.go:64` to `fileInfo` so it does not shadow the directory's `info`.
