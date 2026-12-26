# Issue #449 [#381] Align UC-AMZ-BRET-007 postcondition with FR-AMZ-BRET-012

**Problem:** `doc/use-cases/amazon-browser-retrieval/UC-AMZ-BRET-007-read-fr-39-summary-in-specification-index.md:30` says "the change's diff outside `doc/` is empty", but FR-AMZ-BRET-012 and TC-006 allow the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`.

**Work:** reword the postcondition to match FR-AMZ-BRET-012, e.g. "outside `doc/`, the change's diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`".

**If left as is:** The use case contradicts FR-AMZ-BRET-012, so later stages that check changes against UC-AMZ-BRET-007 will report a postcondition failure that is not real.

Part of #448. From review finding R2-01 on #447 (`doc/changes/2026-12-25-0301-issue-381-reword-fr-39-so-the-response-field-is-no/followups.md`).

## Comments by trusted authors

