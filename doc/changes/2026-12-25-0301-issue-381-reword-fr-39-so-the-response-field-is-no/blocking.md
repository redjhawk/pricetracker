# Blocking review findings (round 1)

## R1-01 [spec] `internal/httpapi/main_spec_fr39_docs_test.go:1`

FR-AMZ-BRET-012 says: "the change's diff outside `doc/` is empty". TC-006 says: "none is outside `doc/` ... Empty diff for `cmd/`, `internal/`, `src/`, `web/`, `tests/`". UC-AMZ-BRET-007 postcondition: "the change's diff outside `doc/` is empty". This PR adds `internal/httpapi/main_spec_fr39_docs_test.go`, so the check written in the functional requirement and the test case fails on this diff. The technical specification allows the file ("No file in ... `internal/` (except the new test file) ... changes"), but it cannot override the functional check. The new test is a reasonable way to pin the wording, and the issue text is implemented correctly: the FR-39 row now reads exactly as suggested, and it is the only changed line of `doc/FUNCTIONAL_SPECIFICATIONS.md`. Suggested fix: make the specifications agree with the diff. Reword FR-AMZ-BRET-012, TC-006 and the UC-AMZ-BRET-007 postcondition to "outside `doc/`, the diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`; no production code, `deploy/README.md` or `README.md` changes". The alternative is to drop the Go test, which would leave TC-001 – TC-005 without an automated check.

Triage: FR-AMZ-BRET-012, TC-006 and the UC-AMZ-BRET-007 postcondition require an empty diff outside doc/, yet the PR adds internal/httpapi/main_spec_fr39_docs_test.go, so the change fails its own stated check. The developer can align the specification texts (doc/specifications) with the diff, keeping the test.

