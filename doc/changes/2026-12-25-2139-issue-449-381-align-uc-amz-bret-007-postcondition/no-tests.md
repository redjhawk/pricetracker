# No red phase for #449

The change is documentation only, and the specification stages already made it: the UC-AMZ-BRET-007 postcondition now has the new wording. The technical specification lists no production change. So the new tests pass before any implementation, and the red phase cannot fail.

Tests written: `internal/httpapi/uc_amz_bret_007_docs_test.go`, using the helpers `readDoc`, `oneLine` and `mainSpec` that the existing documentation tests already have.

## Proof that each check can fail

This stage cannot edit `doc/use-cases/` (write permission refused), so no fault was injected by hand. The base-branch file (`git show master:doc/use-cases/amazon-browser-retrieval/UC-AMZ-BRET-007-read-fr-39-summary-in-specification-index.md`) is the reference fault: it is the same file with the old last postcondition, ``- The application's behaviour and log lines are unchanged; the change's diff outside `doc/` is empty.``

- TC-001 (`NewPostconditionAppearsOnce`, `NewPostconditionIsLast`): on the base file, no line equals the new literal (count 0, want 1), and the last postcondition is the old line. Both fail.
- TC-002 (`OldWordingAbsent`): the base file contains ``the change's diff outside `doc/` is empty``. Fails.
- TC-003 (`PostconditionsAreThreeWithFirstTwoUnchanged`): the third bullet differs from the expected literal. Fails. Adding or removing a bullet also makes it fail.
- TC-004 (`PreconditionsUnchanged`, `MainFlowUnchanged`, `AlternativesUnchanged`): these compare each section, line by line, with literals copied from the base file. Changing any character, step number or bullet makes them fail. They guard against regressions and pass on both versions.
- TC-005 (`RequirementsOneLineEach`, `RequirementsKeepKeyPhrases`): `oneLine` fails when an ID starts 0 lines or more than 1 line, and the phrase checks fail when a phrase is removed. They guard against regressions.
- TC-006 (`FR39RowUnchanged`): fails if the #381 phrase is missing, if the old phrase is back, or if the priority is not `Must`. It guards against regressions.
- TC-007 (`NamedDocumentationTestExists`): fails if `internal/httpapi/main_spec_fr39_docs_test.go` is missing.
- TC-008: `go vet ./...` and `go test ./...` both exit 0 (run in this stage). The factory's diff gates and the review check that no production, `README.md` or `deploy/README.md` file differs from the base branch.
