# Follow-ups of #449

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 TC-007 in `internal/httpapi/uc_amz_bret_007_docs_test.go:156` hard-codes the file name. Ex

TC-007 in `internal/httpapi/uc_amz_bret_007_docs_test.go:156` hard-codes the file name. Extract the backtick `_test.go` token from `ucBRET007LastPost`, check the `internal/httpapi/` prefix, and check `info.Mode().IsRegular()`, as TS-AMZ-BRET-011 describes.

## R1-02 `internal/httpapi/uc_amz_bret_007_docs_test.go:145` duplicates the FR-39 row checks of `ma

`internal/httpapi/uc_amz_bret_007_docs_test.go:145` duplicates the FR-39 row checks of `main_spec_fr39_docs_test.go`; reuse its phrase constants or drop the duplicate.
