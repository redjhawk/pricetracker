# Issue #411 HTTP server: add read and write timeouts

Add read and write timeouts to the HTTP server, as issue #273 asked, together with the review follow-ups of its first attempt (PR #306, closed without merging). Each section keeps the original issue's text.

The first attempt's code (`internal/httpapi/http_server.go`, `abortLateBodies`) is not on `master`: the follow-ups below describe that attempt and apply to the new implementation where they still fit.

## From #273: HTTP server: add read and write timeouts

**Problem:** The HTTP server in `cmd/pricefollower/main.go` sets only `ReadHeaderTimeout` and `IdleTimeout`. A client that sends its body or reads the response very slowly keeps its connection open without limit.

**Suggested work:** Set `ReadTimeout` (15 s), `WriteTimeout` (60 s: saving Settings waits up to 20 s for the Claude token verification) and `MaxHeaderBytes`. Check that no handler needs longer than the write timeout.


## From #336: Document that abortLateBodies bodies must be read on the handler goroutine

**Problem:** `lateBody.Read` in `internal/httpapi/http_server.go:54` panics with `http.ErrAbortHandler`, which net/http recovers only on the goroutine serving the request. A future handler that reads `r.Body` from another goroutine (an `io.Copy` into a pipe, a proxied request body written by `http.Transport`) would crash the process on a slow client instead of closing one connection.

**Suggested work:** Add to the `abortLateBodies` comment (`internal/httpapi/http_server.go:38-39`) that the request body must be read on the handler's goroutine.

From review comment R2-03 on #306 (`doc/todo/issue-273-r2-03.md`).

## From #335: UC-HTTP-TMO-001: scope postconditions to body-reading endpoints

**Problem:** The Postconditions of `doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-slow-client-request-is-dropped.md` (lines 34-35) say without qualification that the request was not handled and no data changed, while the 'Endpoint without a request body' alternative (line 26) has the request handled and its response sent.

**Suggested work:** Scope the postconditions to the main flow, e.g. 'For an endpoint that reads a request body: the connection is closed, the request was not handled and no data changed.'

From review comment R2-02 on #306 (`doc/todo/issue-273-r2-02.md`).

## From #308: Technical spec: describe runConcurrently instead of t.Parallel

**Problem:** `doc/specifications/http-server-timeouts/technical.md:135` says each long subtest of `TestHTTPServerLimits_Live` calls `t.Parallel()`. The test uses `runConcurrently` (`internal/httpapi/http_server_limits_test.go:142-154`), which calls `t.Run` from goroutines so that the GOMAXPROCS limit of `t.Parallel` does not queue the long waits.

**Suggested work:** Change the sentence to describe `runConcurrently` and why it is used.

From review comment R1-04 on #306 (`doc/todo/issue-273-r1-04.md`).

## From #307: Align TC-005 and technical.md with the slow-reader test

**Problem:** TC-005 (`doc/changes/2026-11-24-0712-issue-273-http-server-add-read-and-write-timeouts/testcases.md:90`) and `doc/specifications/http-server-timeouts/technical.md:143` say the raw client sets a 4 KiB receive buffer (`SetReadBuffer(4096)`). `testUnreadResponseIsCutOff` in `internal/httpapi/http_server_limits_test.go` (comment at lines 263-265) deliberately does not, because of TCP zero-window probes. The test also accepts a first failed write from 59 s, while TC-005's Then says 60-65 s.

**Suggested work:** Remove the 4 KiB receive-buffer clause from TC-005 and from the TC-005 row of technical.md, explaining that the loopback buffers are much smaller than the 256 MiB response. Put the [59 s, 65 s] tolerance in TC-005's Then line.

From review comment R1-03 on #306 (`doc/todo/issue-273-r1-03.md`).



## Comments by trusted authors

