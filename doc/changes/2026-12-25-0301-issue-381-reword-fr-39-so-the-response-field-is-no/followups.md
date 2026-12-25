# Follow-ups of #381

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-02 Rename `TestMainSpecFR39_TC003_PriorityIsMustInThirdCell` in `internal/httpapi/main_spec_f

Rename `TestMainSpecFR39_TC003_PriorityIsMustInThirdCell` in `internal/httpapi/main_spec_fr39_docs_test.go:78` to what it asserts (description cell has no `|`), or assert the priority cell directly.

## R1-03 Drop `TestMainSpecFR39_TC001_CellKeepsBackticksAndLink` in `internal/httpapi/main_spec_fr3

Drop `TestMainSpecFR39_TC001_CellKeepsBackticksAndLink` in `internal/httpapi/main_spec_fr39_docs_test.go:49`, which duplicates the exact-match test.

## R2-01 Align UC-AMZ-BRET-007 postcondition with FR-AMZ-BRET-012

AI request: https://github.com/redjhawk/pricetracker/issues/448
Issue: https://github.com/redjhawk/pricetracker/issues/449

**Problem:** `doc/use-cases/amazon-browser-retrieval/UC-AMZ-BRET-007-read-fr-39-summary-in-specification-index.md:30` says "the change's diff outside `doc/` is empty", but FR-AMZ-BRET-012 and TC-006 allow the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`.

**Work:** reword the postcondition to match FR-AMZ-BRET-012, e.g. "outside `doc/`, the change's diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`".

**If left as is:** The use case contradicts FR-AMZ-BRET-012, so later stages that check changes against UC-AMZ-BRET-007 will report a postcondition failure that is not real.
