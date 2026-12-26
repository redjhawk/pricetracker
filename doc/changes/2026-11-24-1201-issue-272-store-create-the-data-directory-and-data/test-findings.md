# Blocking review findings about the tests (round 4)

## R4-02 [standards] `internal/store/permissions.go:63`

The R3-01 fix (own directory not at 0700 containing a foreign-owned database file must be refused before any chmod, FR-DATA-PERM-008) has no test in internal/store/permissions_test.go: the existing tests cover a foreign directory (line 181) and foreign files in an already-0700 directory (line 211), not this path, nor the skipped-EACCES branch. A regression of the fix would pass the suite; add a test case for it (the tests stage owns test files).

Triage: permissions_test.go covers a foreign directory (TC008, line 180) and foreign files in a 0700 directory (TC009, line 210), but no test covers an own directory not at 0700 holding a foreign-owned database file, the R3-01 fix path of FR-DATA-PERM-008; a regression would pass.

