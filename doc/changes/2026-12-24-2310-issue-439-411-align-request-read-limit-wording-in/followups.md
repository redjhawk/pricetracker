# Follow-ups of #439

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Add `t.Helper()` to glossaryReadLimit, functionalReadLimit and useCaseStep3 in `internal/h

Add `t.Helper()` to glossaryReadLimit, functionalReadLimit and useCaseStep3 in `internal/httpapi/read_limit_wording_docs_test.go` (~line 47).

## R1-02 In `internal/httpapi/read_limit_wording_docs_test.go` (~line 65), state in the file commen

In `internal/httpapi/read_limit_wording_docs_test.go` (~line 65), state in the file comment that these are deliberate doc-lint tests coupled to the agreed wording, or relax them to the stable facts (15 s, header-relative, 20 s bound).

## R1-03 Comment the TC004 regexes in `internal/httpapi/read_limit_wording_docs_test.go` (~line 78)

Comment the TC004 regexes in `internal/httpapi/read_limit_wording_docs_test.go` (~line 78) with the wrong sentences they catch.
