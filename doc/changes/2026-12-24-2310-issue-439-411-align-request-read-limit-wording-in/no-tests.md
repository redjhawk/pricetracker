# No red phase: issue #439

The change only rewords documents. The specification and use-case stages already wrote the new wording, and the server code stays the same, so the new tests pass before any implementation. The technical specification says this is expected.

Tests written: `internal/httpapi/read_limit_wording_docs_test.go` (Go, not a script test, because `scripts/` is outside the paths the code stages may edit; see technical.md "Tests for issue #439").

| TC | Test | Proof it can fail |
|---|---|---|
| TC-001 | `TestReadLimitWording_TC001_GlossaryEntry` | The test applies the same `checkCountedFromHeaders` check as TC-002, which failed under fault injection. `doc/GLOSSARY.md` could not be edited in this stage (permission refused), so it was not injected. The old glossary text ("counted from the start of the request", "whole request (headers and body)") lacks the required phrase and contains the forbidden one, so the test would fail on it. |
| TC-002 | `TestReadLimitWording_TC002_FunctionalTerm` | Fault injection: the "Request read limit" term in `functional.md` was set back to "15 s, the time within which the server must have received a whole request, counted from the start of the request." Result: FAIL, because the text was missing "counted from the moment the request headers were received" and "5 s header time limit" and still contained "counted from the start of the request". The edit was reverted, and `git status` shows no change to that file. |
| TC-003 | `TestReadLimitWording_TC003_UseCaseStep3` | Same check as TC-002. The use case could not be edited in this stage (permission refused). The old step 3 ("15 s, counted from the start of the request") fails both conditions. |
| TC-004 | `TestReadLimitWording_TC004_NoWholeRequestBound` | The same fault injection on `functional.md` gave FAIL: "functional.md bounds the whole request to 15 s". The test also checks that the `API_SPECIFICATION.md` read-limit bullet still contains "15 s" and "20 s". |
| TC-005 | existing `testSlowBodyIsDropped` in `TestHTTPServerLimits_Live` (`http_server_limits_test.go`) | Not changed. It runs in the full `go test ./...` and keeps the behaviour that the wording describes. |

After the revert, `go test -short ./internal/httpapi/` passes and `gofmt -l` reports nothing.
