# Technical specification: HTTP server read and write timeouts

Status: implemented (issue #411); wording of the request read limit aligned with the contract (issue #439, TS-HTTP-TMO-013)
Functional specification: [functional.md](functional.md) (FR-HTTP-TMO-001..014).
Use cases: `doc/use-cases/http-server-timeouts/` (UC-HTTP-TMO-001..007).
Test cases: [testcases.md](../../changes/2026-12-24-1944-issue-411-http-server-add-read-and-write-timeouts/testcases.md) (TC-001..TC-018); issue #439: `doc/changes/2026-12-24-2310-issue-439-411-align-request-read-limit-wording-in/testcases.md` (its TC-001..TC-005, written below as TC-439-001..005 to tell them apart).
Decision: [ADR 0002](../../adr/0002-no-response-beyond-the-write-limit.md).
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), "Conventions", bullet "Connection limits (issue #411)" (written in this stage). No endpoint, field or status of a route changes; the conventions gain the limits and the `431` refusal.

## Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-HTTP-TMO-001 | FR-HTTP-TMO-001, -008 | `http.Server.ReadTimeout = 15 s` (net/http counts it from the start of its read on the connection). The handler chain is wrapped by `abortSlowBodies`, which restarts the 15 s read deadline at the received headers for a request with a body, so the body has 15 s from the received headers and a whole request is bounded by about 20 s (5 s headers + 15 s body), as `API_SPECIFICATION.md` states; its request body wrapper turns a read error that is a deadline timeout into `panic(http.ErrAbortHandler)`, so net/http closes that one connection without any response and the handler never goes on (no insert, no settings save, no login counted). | `internal/httpapi/http_server.go` |
| TS-HTTP-TMO-002 | FR-HTTP-TMO-002, -005 | Once the request is completely received, `abortSlowBodies` clears the connection read deadline (`http.NewResponseController(w).SetReadDeadline(time.Time{})`): at the first `io.EOF` of the body, or before calling the handler when the body is `http.NoBody`. A body-less `GET` is answered although the client keeps sending bytes. See "Why the deadline is cleared". | `internal/httpapi/http_server.go` |
| TS-HTTP-TMO-003 | FR-HTTP-TMO-003, -008 | `http.Server.WriteTimeout = 60 s`: net/http sets the write deadline when the request headers are received, so a blocked response write fails 60 s after the request, the handler's writes return an error and the connection is closed. Nothing else is shared between connections. | `internal/httpapi/http_server.go` |
| TS-HTTP-TMO-004 | FR-HTTP-TMO-004 | `http.Server.MaxHeaderBytes = 32 << 10` (constant `maxHeaderBytes`). net/http counts the request line and the headers, answers `431 Request Header Fields Too Large` itself and closes the connection. net/http reads `MaxHeaderBytes + 4096` bytes before it refuses, so blocks up to 32 KiB are always accepted and blocks above about 36 KiB are refused; the contract states it that way. 32 KiB accepts 16 KiB blocks (and the usual cookie-heavy browser requests) and refuses 1 MiB. | `internal/httpapi/http_server.go` |
| TS-HTTP-TMO-005 | FR-HTTP-TMO-006 | `ReadHeaderTimeout = 5 s` and `IdleTimeout = 60 s` stay, moved to the same constructor. | `internal/httpapi/http_server.go` |
| TS-HTTP-TMO-006 | FR-HTTP-TMO-007 | One constructor `httpapi.NewHTTPServer(addr string, handler http.Handler) *http.Server` builds the server for production and development mode alike; `cmd/pricefollower/main.go` calls it instead of building `http.Server` inline. No mode switch. | `internal/httpapi/http_server.go`, `cmd/pricefollower/main.go` |
| TS-HTTP-TMO-007 | FR-HTTP-TMO-005 | No handler needs more than the write limit (analysis below). The 20 s Claude verification test needs a way to point the Claude client at a stub: `claude.NewClientWithURL(url)` and `service.Options.ClaudeURL` (for tests only, empty = the real API), used like `AmazonBrowserOrigin`. | `internal/claude/client.go`, `internal/service/service.go` |
| TS-HTTP-TMO-008 | FR-HTTP-TMO-009 | The "Connection limits" convention of `API_SPECIFICATION.md` states 15 s, 60 s, 32 KiB, `431` and the no-effect rule; the "Security headers" bullet gets a sentence that library refusals before routing (the `431`) carry no security headers. | `API_SPECIFICATION.md` (done in this stage) |
| TS-HTTP-TMO-009 | FR-HTTP-TMO-010 | The comment of `abortSlowBodies` states: the request body must be read on the goroutine serving the request; `http.ErrAbortHandler` is recovered by net/http only on that goroutine, an abort raised on another goroutine would crash the whole server instead of closing one connection. All current handlers read the body on the handler goroutine (`checkRequest`, `handleData` items, `handleSettings`, `handleLogin`, `handlePurchaseGoal`, the renewal input). | `internal/httpapi/http_server.go` |
| TS-HTTP-TMO-010 | FR-HTTP-TMO-011 | `UC-HTTP-TMO-001` already scopes its postconditions to the main flow (done by the use-case stage; outside the paths of the code stages). The test only verifies it. | none |
| TS-HTTP-TMO-011 | FR-HTTP-TMO-012 | This document describes the long tests as started from goroutines by `runConcurrently` (see "Tests"). | this file |
| TS-HTTP-TMO-012 | FR-HTTP-TMO-013 | TC-005 of the change and the TC-005 row below name no client receive-buffer setting; they explain the loopback buffers. Already so in `testcases.md`. | `testcases.md`, this file |
| TS-HTTP-TMO-013 | FR-HTTP-TMO-014 | Documentation only, no behaviour change. The request read limit is worded the same in four places: 15 s counted from the moment the request headers were received (the body has 15 s after the headers, a whole request about 20 s with the 5 s header limit). `doc/GLOSSARY.md` (entry "Request read limit"), the "Terms" bullet of `functional.md` and step 3 of UC-HTTP-TMO-001 already carry this wording (written by the specification and use-case stages; GLOSSARY and the use case are outside the paths of the code stages). `API_SPECIFICATION.md` already states it and stays as it is. In this file, the comment of the `requestReadLimit` constant in the snippet below no longer says "whole request, headers and body". Four Go checks of the documents are added (see "Tests for issue #439"). | `doc/GLOSSARY.md`, `doc/specifications/http-server-timeouts/functional.md`, `doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-slow-client-request-is-dropped.md` (all done), this file, `internal/httpapi/http_server_docs_test.go` or a new `internal/httpapi/read_limit_wording_docs_test.go` |

## Backend

### `internal/httpapi/http_server.go` (new)

```go
const (
	requestReadLimit    = 15 * time.Second // request headers, then the body again from the received headers
	responseWriteLimit  = 60 * time.Second // from the received request headers
	requestHeaderLimit  = 5 * time.Second  // as before
	idleLimit           = 60 * time.Second // as before
	maxHeaderBytes      = 32 << 10         // "Header size limit" of API_SPECIFICATION.md
)

// NewHTTPServer returns the server of PriceFollower for addr (production and development mode alike).
func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr: addr, Handler: abortSlowBodies(handler),
		ReadTimeout: requestReadLimit, ReadHeaderTimeout: requestHeaderLimit,
		WriteTimeout: responseWriteLimit, IdleTimeout: idleLimit, MaxHeaderBytes: maxHeaderBytes,
	}
}
```

- `abortSlowBodies(next http.Handler) http.Handler`, per request:
  1. `rc := http.NewResponseController(w)` on the original `ResponseWriter` (the wrapper is the outermost handler, before `securityHeaders`).
  2. `r.Body == http.NoBody` (or nil): `_ = rc.SetReadDeadline(time.Time{})`, call `next`.
  3. Otherwise set the read deadline to 15 s after the received headers (`rc.SetReadDeadline(time.Now().Add(requestReadLimit))`): net/http counts `ReadTimeout` from the start of its read on the connection, which for a new connection is the accept and may come a few milliseconds before the client starts its request, so a body would be cut just before 15 s from the client's view. The whole request stays bounded by 20 s (5 s headers + 15 s body), the window of FR-HTTP-TMO-001. Then replace `r.Body` with `*lateBody{body, rc}`: `Read` calls the inner body; on `errors.Is(err, os.ErrDeadlineExceeded)` it panics with `http.ErrAbortHandler`; on `io.EOF` (also returned together with the last bytes) it clears the read deadline once; `Close` delegates. Call `next`.
  4. The error of `SetReadDeadline` is ignored (a `ResponseWriter` without deadline support, such as a test recorder, keeps working; handler unit tests call handlers directly and never go through this wrapper).
- The comment of `abortSlowBodies` holds the sentence of TS-HTTP-TMO-009 (TC-015 reads it).
- Handlers wrap the body again with `http.MaxBytesReader`; the timeout error passes through it unchanged (it is not a `*http.MaxBytesError`), so the panic happens inside our `Read`, on the handler goroutine. `requestHasBody` of `request_checks.go` reads one byte on the same goroutine.
- A handler that stops reading before the end leaves the deadline active: net/http then discards at most 256 KiB of the unread body after the handler under the same deadline, and the connection is closed when it passes (the response, if any, is already sent). No change needed.

### Why the deadline is cleared

net/http starts a background read on the connection when the request body reaches EOF (or at once for a request without a body) to notice a closed client. If the read deadline passes while a handler still runs, that background read fails with a timeout and net/http **cancels the request context**. With `ReadTimeout = 15 s`, saving Settings with a Claude token whose verification takes 20 s would then see its context cancelled at 15 s and answer `502 CLAUDE_UNREACHABLE` instead of `200` (FR-HTTP-TMO-005, TC-008). The request has been completely received at that point, so the request read limit has done its work; clearing the deadline keeps the existing behaviour. The write deadline is separate and untouched. After the response, net/http sets the deadlines of the next request itself.

### Handler durations (check requested by #273)

No handler needs more than the response write limit:

- Settings save: the Claude verification is bounded by `context.WithTimeout(ctx, 20*time.Second)` in `internal/claude/client.go`; the rest is a database transaction.
- Login: waits for at most 4 password checks (`maxWaitingLoginChecks`), each a PBKDF2 hash of well under a second; further logins are refused at once.
- Add item, refresh, AI review, session renewal start, frames and input: start asynchronous work (`workers`, `workerContext`, the renewal manager) and answer at once; collections (up to 90 s) and reviews (150 s) never run on a request goroutine.
- Item list, item details (about 100 items), frontend files: database reads and static content.
- A future endpoint that waits longer is excluded by ADR 0002.

### Concurrency, errors, compatibility

- No shared state: the deadlines belong to one connection; the wrapper holds only per-request values. The abort closes one connection; the other connections, the scheduler and the workers are unaffected (FR-HTTP-TMO-008).
- Errors: a timed-out body produces no response and no log line (net/http does not log `ErrAbortHandler`). The `431` is a plain-text answer of net/http, without the four security headers (documented in `API_SPECIFICATION.md`; the same holds today for a malformed request line).
- Nothing is persisted: no schema, migration, data deletion or irreversible step.
- Compatibility: browsers and the reverse proxy send requests in well under 15 s and read responses at once; the reverse proxy keeps its own limits. The frontend needs no change.
- `cmd/pricefollower/main.go`: replace the inline `&http.Server{...}` by `httpapi.NewHTTPServer(net.JoinHostPort(cfg.Host, fmt.Sprint(cfg.Port)), api.Handler())`; the rest (`Shutdown` with 5 s) stays.

### Claude test seam

`claude.NewClientWithURL(url string) *Client` (same client, `url` replaced; `NewClient` keeps the real API). `service.Options.ClaudeURL string` ("for tests only: replaces the Claude API URL; empty = the real one"), read by `NewWithOptions` when it builds `claude.NewClient()`. No behaviour change when empty.

## Frontend

Not affected: no screen, message, state or API shape changes (FR: no new interface). No e2e test.

## Tests

Go tests in package `httpapi`, run against the real server over a real loopback listener: `srv := NewHTTPServer("", handler)`, `go srv.Serve(listener)` on `net.Listen("tcp", "127.0.0.1:0")`, raw `net.Dial` clients, a real SQLite database in `t.TempDir()` through `newSettingsServer`-style helpers. `handler` is `server.Handler()` of the application, plus, for TC-005, a test route answering a 64 MiB response.

The long timing cases (15 s to 65 s) are many; `TestHTTPServerLimits_Live` starts them with `runConcurrently(t, cases)`, a helper that calls `t.Run` from one goroutine per case and waits for all of them. It is used instead of parallel subtests because the `GOMAXPROCS` limit on parallel subtests would queue the long waits one behind the other and the run would take the sum of the waits instead of the longest one. Each case uses its own server and database; the whole group ends after about 70 s. The group is skipped with `-short`. Tolerances: the closes must happen inside the windows of the test cases, measured from the moment the client sends the request headers, with 1 s of slack only on the upper bound where the test case allows it.

| Test case | Test file and notes |
| --- | --- |
| TC-001 | `internal/httpapi/http_server_limits_test.go`, `testSlowBodyIsDropped`: valid `POST /api/v1/items` headers with the real `Content-Length`, then one body byte per second; asserts the close in [15 s, 20 s], no response bytes with a success status, 0 rows in the items table. |
| TC-002 | Same file. Slow `PUT /api/v1/settings`; asserts the close in [15 s, 20 s]; a `GET /api/v1/settings` afterwards returns the value saved before. |
| TC-003 | Same file. Protected mode with a user; slow `POST /api/v1/auth/login` with valid credentials; asserts close in [15 s, 20 s], 0 session rows, failed-login counter 0 (service or table read, as `login_attempt_limits_test.go` does). |
| TC-004 | Same file. 1 stored item; `GET /api/v1/items` headers then one junk byte per second; reads the response (`200`, the item in the JSON) and asserts the connection is closed by 20 s after the start (the writes start failing). |
| TC-005 | Same file, `testUnreadResponseIsCutOff`. Route answering 64 MiB; the raw client sends the request and reads nothing, with the default socket buffers. The loopback buffers are much smaller than the 64 MiB response, so the server's writes block until the write deadline; no client buffer setting is made. A second client gets `GET /api/v1/items` `200` at once; the first connection is observed to end between 59 s and 65 s after the request (by draining it after 59 s: it must hold less than the full 64 MiB and then end), and the server answers afterwards. |
| TC-006 | Same file. Request with one 1 MiB header value (written by a goroutine while the main goroutine reads, because the server may close before the client finished writing): status `431`, items table unchanged. |
| TC-007 | Same file. `GET /api/v1/items` with 16 KiB of headers (four 4 KiB values): `200`. |
| TC-008 | Same file. `service.Options{ClaudeURL: stub.URL}` with an `httptest` stub answering after 20 s then `200`: `PUT /api/v1/settings` with a token answers `200` and the token is saved; a stub that never answers (released at test end): `502` `CLAUDE_UNREACHABLE`. Long: inside `runConcurrently`. |
| TC-009 | Same file. Protected mode with `service.Options{BeforePasswordCheck}` holding 3 logins (as `login_attempt_limits_test.go`); the fourth login answers `200` with a session once released; start, a frame and an input of a renewal with the fake driver of `leboncoin_renewal_fake_test.go` answer as before. |
| TC-010 | Same file. `POST /api/v1/items` with a valid JSON body of exactly `maxGoalBodyBytes` (1 MiB, padded field) sent at once: status is the route's existing one, never a closed connection; 100 items inserted through the service; `GET /api/v1/items` returns 100, `GET /api/v1/items/{id}` `200`. |
| TC-011 | Same file (unit, not in the concurrent group). `NewHTTPServer("addr", h)`: `ReadHeaderTimeout` 5 s, `IdleTimeout` 60 s, plus `ReadTimeout` 15 s, `WriteTimeout` 60 s, `MaxHeaderBytes` equal to `maxHeaderBytes`. |
| TC-012 | Same file. Incomplete header block, then silence: closed within about 5 s (before 8 s). One answered request on a keep-alive connection, then idle: closed in [59 s, 65 s]. |
| TC-013 | Same file. The scenarios of TC-001, TC-005 and TC-006 against `config.Config{Development: true}`; the same windows and `431`. |
| TC-014 | `internal/httpapi/http_server_docs_test.go`. Reads `../../API_SPECIFICATION.md`; asserts "15 s", "60 s", the value `maxHeaderBytes` formatted as "32 KiB", `431`, and the sentence that a cut-off request has no effect. |
| TC-015 | Same file. Reads `http_server.go`; when it contains `http.ErrAbortHandler`, the comment of `abortSlowBodies` must contain that the body must be read on the goroutine serving the request and that an abort on another goroutine stops the whole server. |
| TC-016 | Same file. Reads `../../doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-…md` and `UC-HTTP-TMO-002-…md`; asserts the scoped postconditions and that UC-002 keeps "the request is handled and its response sent". |
| TC-017 | Same file. Reads this document; asserts that when it names `runConcurrently` the test file defines `runConcurrently`, and that the parallel-subtest call is not named as the mechanism while the test files do not use it. |
| TC-018 | Same file. Reads this document only (the change folder is transient); asserts the TC-005 row holds "between 59 s and 65 s", names no receive-buffer setting, and mentions the loopback buffers. |

Red gate: TC-001 to TC-014 and TC-018 refer to `NewHTTPServer`, `maxHeaderBytes` and `Options.ClaudeURL`, which do not exist on `master`, so the package does not compile and the gate is red until the implementation. TC-014 to TC-018 check documents already written by the specification stages and this stage (they would pass on their own); the tests stage proves them by fault injection (remove the sentence, restore the old text) and records it in `no-tests.md`. No Playwright test.

### Tests for issue #439

The change is wording only; the server code does not change. The test cases of the change name a Node script test, but `scripts/` is outside the paths the code stages may edit, so the checks are Go tests in package `httpapi`, in the same style as TC-014 to TC-018 above (they reuse `readDoc`, `section` and `tableRow` and read the documents with relative paths such as `../../doc/GLOSSARY.md`). The tests go in a new file `internal/httpapi/read_limit_wording_docs_test.go`. Reading the old text of the glossary entry, the "Terms" bullet and step 3 makes each of them fail, so they are real tests of the documents; the tests stage proves them by fault injection (restore "counted from the start of the request") and records it in `no-tests.md`. No manual step for the TDD red gate is needed: the documents are already reworded, the tests only lock the wording.

| Test case (issue #439) | Test file and notes |
| --- | --- |
| TC-439-001 | `internal/httpapi/read_limit_wording_docs_test.go`, `TestReadLimitWording_TC001_GlossaryEntry`: takes the line of `doc/GLOSSARY.md` starting `- **Request read limit**`; asserts there is exactly one, it holds "15 s" and "counted from the moment the request headers were received", the "5 s header time limit" and does not hold "counted from the start of the request". |
| TC-439-002 | Same file, `..._TC002_FunctionalTerm`: takes the "Request read limit" bullet under "Terms" of `functional.md` (not the FR-HTTP-TMO-014 row, which quotes the old phrase); asserts the same phrases as TC-439-001. |
| TC-439-003 | Same file, `..._TC003_UseCaseStep3`: reads `doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-*.md`, takes the line starting `3.`; asserts it holds "15 s" and "counted from the moment the request headers were received" and not "counted from the start of the request". |
| TC-439-004 | Same file, `..._TC004_NoWholeRequestBound`: for the three texts above, lower-cased, asserts none matches `15 s[^.;]*whole request` or `whole request[^.;]*(bounded|limited)[^.;]*15 s` (the allowed sentence says "about 20 s"); and that the `API_SPECIFICATION.md` line with the request read limit holds "15 s" and "20 s" (the contract the wording follows). |
| TC-439-005 | No new test: the existing `testSlowBodyIsDropped` of `TestHTTPServerLimits_Live` in `internal/httpapi/http_server_limits_test.go` (TC-001 above) runs unchanged and keeps the behaviour the wording describes. |

## Files to change

- `internal/httpapi/http_server.go` (new): constants, `NewHTTPServer`, `abortSlowBodies`, `lateBody`.
- `cmd/pricefollower/main.go`: use `httpapi.NewHTTPServer` (the `time` import stays, `Shutdown` uses it).
- `internal/claude/client.go`: `NewClientWithURL`.
- `internal/service/service.go`: `Options.ClaudeURL`, used in `NewWithOptions`.
- `API_SPECIFICATION.md`: done in this stage.
- Tests stage: `internal/httpapi/http_server_limits_test.go` (new), `internal/httpapi/http_server_docs_test.go` (new).
- Development stage, after the gates pass: status lines of `functional.md` and this file.
- Issue #439: tests stage adds `internal/httpapi/read_limit_wording_docs_test.go` (new). The documents (`doc/GLOSSARY.md`, `functional.md`, UC-HTTP-TMO-001) are already reworded; no production code, `API_SPECIFICATION.md` or other file changes.
- Not changed: `src/`, `web/`, `internal/store`, schema, `playwright.config.ts`, `vite.config.ts`, `package.json`, CI, `deploy/`.

## Refactoring

None beyond moving the `http.Server` construction from `main.go` into `NewHTTPServer`, which the tests need to build the real server (reason); scope: one struct literal; risk: none, values of the two existing limits unchanged (TC-011, TC-012).

## Risks and rollback

- Risk: a handler that outlives the write limit gets a cut response while its operation completes. None exists today (analysis above); ADR 0002 keeps it so. Rollback: remove `WriteTimeout`.
- Risk: the abort panic reaches a goroutine other than the handler's. Prevented by the comment and by the fact that every handler reads on its own goroutine; a violation shows as a crash on a slow client in the live tests. Rollback: drop `abortSlowBodies` and keep `ReadTimeout` (a timed-out body then answers `400 INVALID_JSON` instead of closing).
- Risk: the cleared read deadline lets a client keep a connection after sending a complete request with a body-less verb while it sends junk; bounded by the response end and then by the header (5 s) and idle (60 s) limits of the next read (TC-004).
- Risk: loaded reverse proxies or very slow mobile uploads of a 1 MiB body exceed 15 s; the owner chose 15 s.
- No schema migration, data deletion or irreversible step; the change is a revert away.

## Manual follow-ups

None required. Issue #439: no schema, migration, data or interface change (documentation wording and Go document checks only); not affected tiers: frontend (`src/`, `web/`, e2e), store, API routes. The change touches no CI, script, dependency, `playwright.config.ts` or `vite.config.ts`. Optional for the owner: check that the reverse proxy's upstream read and send timeouts are at least 60 s so it does not cut Settings saves of 20 s earlier (nothing in this repository configures it).
