# Follow-ups of #411

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-03 Documentation tests in `internal/httpapi/http_server_docs_test.go` (TC-015, TC-017) assert

Documentation tests in `internal/httpapi/http_server_docs_test.go` (TC-015, TC-017) assert wording of comments and docs and break on rewording; TC-015 returns early when `http.ErrAbortHandler` is absent. Consider dropping them or replacing with behavioural checks.

## R1-05 In `internal/service/service.go:95` and the claude client, make `NewClientWithURL` the sin

In `internal/service/service.go:95` and the claude client, make `NewClientWithURL` the single constructor with `NewClient` delegating to it, removing duplicated construction.

## R1-06 Order the limit constants in `internal/httpapi/http_server.go:10` as header, read, write,

Order the limit constants in `internal/httpapi/http_server.go:10` as header, read, write, idle and comment each with unit and meaning.

## R2-01 Align request read limit wording in glossary, spec and use case with the contract

AI request: https://github.com/redjhawk/pricetracker/issues/438
Issue: https://github.com/redjhawk/pricetracker/issues/439

**Problem:** `doc/GLOSSARY.md:9` defines the request read limit as 15 s for the whole request (headers and body); `doc/specifications/http-server-timeouts/functional.md:19` and UC-HTTP-TMO-001 step 3 say "counted from the start of the request". The contract (`API_SPECIFICATION.md:22`) and TS-HTTP-TMO-001 say the body is bounded 15 s after the headers (whole request about 20 s with the 5 s header limit).

**Work:** Reword the glossary entry, functional.md line 19 and UC-HTTP-TMO-001 step 3 to match the contract.

**If left as is:** The glossary term for the request read limit contradicts API_SPECIFICATION.md, so future specs and agents using the glossary will describe or test a 15 s whole-request bound that the server does not enforce.
