# Follow-ups of #411

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-03 Documentation tests in `internal/httpapi/http_server_docs_test.go` (TC-015, TC-017) assert

Documentation tests in `internal/httpapi/http_server_docs_test.go` (TC-015, TC-017) assert wording of comments and docs and break on rewording; TC-015 returns early when `http.ErrAbortHandler` is absent. Consider dropping them or replacing with behavioural checks.

## R1-05 In `internal/service/service.go:95` and the claude client, make `NewClientWithURL` the sin

In `internal/service/service.go:95` and the claude client, make `NewClientWithURL` the single constructor with `NewClient` delegating to it, removing duplicated construction.

## R1-06 Order the limit constants in `internal/httpapi/http_server.go:10` as header, read, write,

Order the limit constants in `internal/httpapi/http_server.go:10` as header, read, write, idle and comment each with unit and meaning.
