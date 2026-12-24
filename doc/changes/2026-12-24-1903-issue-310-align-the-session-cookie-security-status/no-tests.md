# No new automated tests: issue #310

The change only edits the status cell of one row in `doc/FUNCTIONAL_SPECIFICATIONS.md` (and the matching specification status lines under `doc/`). No production code, API or behaviour changes, so there is nothing a Go, Node or Playwright test can exercise, and no red phase is possible.

How each case is verified:

- TC-001, TC-002, TC-003: review checks of the diff (row text, exactly one changed line in the index, all changed paths under `doc/`, FR-COOKIE-001–009 text identical to master). They are checked by the verification and review stages with `git diff master`.
- TC-004: the existing suites (`go vet ./...`, `go test ./...`, including the session cookie tests) must keep passing unchanged; they are the regression proof and need no new test.
