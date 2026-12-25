# Test cases for issue #329

Documentation-only change (no use cases, see `no-use-cases.md`). The cases are Go unit tests that read the documentation files from the repository root (for example `internal/docs/status_test.go`, resolving the root relative to the test file). No UI flow exists, so no integration or end-to-end case applies.

| ID | Covers | Level |
|---|---|---|
| TC-001 | FR-GOAL-CHOICE-020 | unit |
| TC-002 | FR-GOAL-CHOICE-021 | unit |
| TC-003 | FR-GOAL-CHOICE-022 | unit |
| TC-004 | FR-GOAL-CHOICE-022 | unit |

## TC-001 Index row status cell
- Covers: FR-GOAL-CHOICE-020
- Level: unit
- Given: `doc/FUNCTIONAL_SPECIFICATIONS.md`.
- When: the test finds the table row whose first cell is the Purchase goal choice subject and splits it into cells.
- Then: the status cell equals the literal `implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014); FR-GOAL-CHOICE-017–019 implemented (issue #373, maintenance, no behaviour change); FR-GOAL-CHOICE-020–022 implemented (issue #329, maintenance, no behaviour change)`. It contains neither `specified` (outside `implemented`... checked as the substring `specified (`) nor `Store.PurchaseGoals`. Exactly one such row exists.
- Corner cases: en dashes (–) not hyphens; no trailing spaces; no duplicate row.

## TC-002 Specification status line
- Covers: FR-GOAL-CHOICE-021
- Level: unit
- Given: `doc/specifications/purchase-goal-choice/functional.md`.
- When: the test reads the first lines.
- Then: the `Status:` line equals the literal `Status: implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014); FR-GOAL-CHOICE-017–019 implemented (issue #373, maintenance); FR-GOAL-CHOICE-020–022 implemented (issue #329, maintenance)`.
- Corner cases: exactly one Status line; en dashes.

## TC-003 Index row keeps its other cells
- Covers: FR-GOAL-CHOICE-022
- Level: unit
- Given: the Purchase goal choice row.
- When: the test reads the Subject and Functional specification cells.
- Then: the Subject cell is `Purchase goal choice` and the specification cell links to `specifications/purchase-goal-choice/functional.md`, as before the change. Other rows still saying `specified (issue #NNN)` are untouched (the count of such rows is unchanged from the base).
- Corner cases: link target resolves to an existing file.

## TC-004 Unchanged items and no application change
- Covers: FR-GOAL-CHOICE-022
- Level: unit
- Given: the repository after the change.
- When: the test checks `tests/leboncoin-purchase-goal.spec.ts`, and the full suite runs (`go vet ./...`, `go test ./...`).
- Then: TC-014 in the spec is still marked `test.fixme`; the Go suite passes. Review of the diff confirms only `doc/` files changed besides the new test, and FR-GOAL-CHOICE-001 to 019 text and the issues #304, #305 and #373 change folders are untouched.
- Corner cases: the `test.fixme` for TC-014 must not be removed or turned into an active test.
