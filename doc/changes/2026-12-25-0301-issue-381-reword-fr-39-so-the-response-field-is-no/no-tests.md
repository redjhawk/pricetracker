# No red phase for #381

## Why the red phase cannot fail

Documentation-only change. The functional specification stage already wrote the new FR-39 wording in `doc/FUNCTIONAL_SPECIFICATIONS.md` on this branch, and the technical specification adds no production change. The new tests therefore pass from the start.

## Tests written

`internal/httpapi/main_spec_fr39_docs_test.go` (package `httpapi`, reuses `readDoc`, `oneLine`, `mainSpec`):

- TC-001: `TestMainSpecFR39_TC001_DescriptionCellIsFRAMZBRET010Text`, `TestMainSpecFR39_TC001_CellKeepsBackticksAndLink`
- TC-002: `TestMainSpecFR39_TC002_RowHasNewWordingNotOld`, `TestMainSpecFR39_TC002_OldWordingAbsentFromIndex`
- TC-003: `TestMainSpecFR39_TC003_PriorityIsMustInThirdCell`
- TC-004: `TestMainSpecFR39_TC004_OtherAmazonBrowserLinesUntouched`
- TC-005: `TestMainSpecFR39_TC005_BRETRequirementsUnchanged`
- TC-006: `TestMainSpecFR39_TC006_InstallationDocumentationKeepsBrowserNeeds`
- TC-007: the whole suite (comment in the test file)

## Fault injection

Temporary edit of the FR-39 row: restored the former `(issue #226) and the` wording and inserted an extra empty cell before `| Must |`. Result of `go test ./internal/httpapi/ -run TestMainSpecFR39`:

- TC-001 exact-text test: FAIL (cell differs from the FR-AMZ-BRET-010 text).
- TC-002 both tests: FAIL (row and whole index contain `(issue #226) and the`).
- TC-003: FAIL (`FR-39 description cell holds a column separator`). The first version checked for ` | ` and missed the shifted cell; it now checks for `|`, and the rerun failed as expected.

The edit was reverted; `git diff` shows no change to `doc/FUNCTIONAL_SPECIFICATIONS.md` or any production file.

## Limits (review checks)

- TC-004: the tests do not read the base branch (no `git` in tests, CI checkouts may lack `master`). The test pins the 5.6b paragraph and the Subject specifications row (one line each, link kept, no FR-39 phrase `and shows the \`response\` field`). "Only one line differs" is checked by the review: `git diff master -- doc/FUNCTIONAL_SPECIFICATIONS.md` must be the FR-39 line only.
- TC-005: text identity of FR-AMZ-BRET-001 to 009 with the base branch is a review check; the test pins one row each, numeric order and key words.
- TC-006: that no path outside `doc/` (besides this test file) changes is checked by the diff gates and review; the test pins the installation documentation's browser setting and `response=…`.
- TC-007: `go vet ./...` and `go test ./...` both exit 0 (run in this stage).
