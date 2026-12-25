# Test cases for issue #444

Tests-only change, no user flow and no use case (`no-use-cases.md`): no e2e case applies. The cases test the Go documentation test `internal/httpapi/main_spec_amazon_review_docs_test.go` (the old TC-009 of issue #370). The existing assertions keep their IDs; numbering below is local to #444.

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-001 | FR-AMZ-ITEM-AIR-043 | unit | Given the test file source. When searched for the literal `FR-CLT-SET-014 specified (issue #305)`. Then there is no match, and no assertion in the file requires any status text for the Claude token settings row. | Also no assertion on `FR-CLT-SET-014 implemented`. |
| TC-002 | FR-AMZ-ITEM-AIR-043, FR-AMZ-ITEM-AIR-042 | unit | Given the current `doc/FUNCTIONAL_SPECIFICATIONS.md` (Claude row says `FR-CLT-SET-014 specified (issue #305)`). When the docs test runs. Then all checks of FR-AMZ-ITEM-AIR-037 to 042 pass. | Current text. |
| TC-003 | FR-AMZ-ITEM-AIR-043 | unit | Given a temporary copy of the main specification where the Claude token settings row has `FR-CLT-SET-014 implemented (issue #305)` instead. When the docs checks run on that copy. Then all checks of FR-AMZ-ITEM-AIR-037 to 042 still pass. | Proves the status is not frozen; the Amazon row keeps the FR-AMZ-ITEM-AIR-041 ending. |
| TC-004 | FR-AMZ-ITEM-AIR-043, FR-AMZ-ITEM-AIR-041 | unit | Given the main specification. When the "Amazon item AI review and purchase goal" row is read. Then it still starts with `implemented (issue #305);` and ends with `; FR-AMZ-ITEM-AIR-037–042 implemented (issue #370, documentation, no behaviour change)`. | Other checks unchanged. |
| TC-005 | FR-AMZ-ITEM-AIR-043, FR-AMZ-ITEM-AIR-042 | integration | Given the repository. When `go vet ./...` and `go test ./...` run. Then both pass, and `git diff` against master lists no production code under `cmd/`, `config/`, `internal/` other than the test file, and no change in `doc/FUNCTIONAL_SPECIFICATIONS.md`. | No application behaviour change. |
