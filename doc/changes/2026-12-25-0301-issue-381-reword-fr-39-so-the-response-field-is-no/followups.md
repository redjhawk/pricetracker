# Follow-ups of #381

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-02 Rename `TestMainSpecFR39_TC003_PriorityIsMustInThirdCell` in `internal/httpapi/main_spec_f

Rename `TestMainSpecFR39_TC003_PriorityIsMustInThirdCell` in `internal/httpapi/main_spec_fr39_docs_test.go:78` to what it asserts (description cell has no `|`), or assert the priority cell directly.

## R1-03 Drop `TestMainSpecFR39_TC001_CellKeepsBackticksAndLink` in `internal/httpapi/main_spec_fr3

Drop `TestMainSpecFR39_TC001_CellKeepsBackticksAndLink` in `internal/httpapi/main_spec_fr39_docs_test.go:49`, which duplicates the exact-match test.
