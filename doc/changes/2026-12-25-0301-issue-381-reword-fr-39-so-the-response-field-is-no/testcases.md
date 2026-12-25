# Test cases for #381 (FR-39 index wording)

Documentation-only change. The cases are file-content checks, written as a Node script test (`scripts/*.test.mjs`, level `unit`) that reads `doc/FUNCTIONAL_SPECIFICATIONS.md` and the specification files, plus the existing Go suite as a regression guard.

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-001 | FR-AMZ-BRET-010, UC-AMZ-BRET-007 | unit | Given the reworded index. When the FR-39 row is read. Then its description cell equals, character for character, the text in FR-AMZ-BRET-010 (literal expected string). | Exactly one FR-39 row. Backticks and the `([FR-AMZ-BRET-*](specifications/amazon-browser-retrieval/functional.md))` link are intact. |
| TC-002 | FR-AMZ-BRET-010, UC-AMZ-BRET-007 | unit | Given the FR-39 row. When it is searched. Then it contains `(issue #226), and shows the` and does not contain `(issue #226) and the`. | Old wording is absent everywhere in the row. |
| TC-003 | FR-AMZ-BRET-010 | unit | Given the FR-39 row. When its priority cell is read. Then it is `Must`. | Priority is not shifted into another column. |
| TC-004 | FR-AMZ-BRET-011, UC-AMZ-BRET-007 | unit | Given the base-branch copy of `doc/FUNCTIONAL_SPECIFICATIONS.md` (`git show master:...`) and the working copy. When the lines are compared. Then exactly one line differs and it is the FR-39 row. | Section 5.6b paragraph on Amazon browser retrieval and the Subject specifications table row are byte-identical. Other index rows are identical. |
| TC-005 | FR-AMZ-BRET-012 | unit | Given the specification file. When FR-AMZ-BRET-001 to 009 are compared with the base branch. Then their text is identical. | Only the 010–012 section and the status line are new. |
| TC-006 | FR-AMZ-BRET-012 | unit | Given the change's diff against the base branch. When changed paths are listed. Then outside `doc/` the only path is the added documentation test `internal/httpapi/main_spec_fr39_docs_test.go`, and the installation documentation (`deploy/README.md`, `README.md`) is unchanged. | No production code changes in `cmd/`, `config/`, `internal/`, `src/`, `web/`, `tests/`; the only path outside `doc/` is the added documentation test. |
| TC-007 | FR-AMZ-BRET-012 | integration | Given the repository. When `go vet ./...` and `go test ./...` run. Then both exit 0. | Shows no behaviour change for the operator. |
