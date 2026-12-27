# Blocking review findings about the tests (round 1)

## R1-02 [spec] `internal/amazon/browser_interrupted_test.go:305`

FR-TEST-HYG-177: 'the fixture server records ... when it wrote and flushed the download ... Nothing is recorded when the request ended first.' The io.WriteString error inside writeDownload and the error from http.NewResponseController(w).Flush() are both ignored, and wroteAt is set anyway. Suppose the browser closes the request between waitUntil returning true and the write. The write and the flush then fail, but the subtest still logs 'download reached the browser', which is the false signal this log exists to remove. Suggested fix: record wroteAt only when the flush returns nil and r.Context().Err() is nil (or the write succeeded). Otherwise leave it zero so that the 'did not reach' line is logged.

Triage: In browser_interrupted_test.go:304-310, wroteAt is set even when the write or the Flush fails, so the log can say 'download reached the browser' when it did not. That breaks FR-TEST-HYG-177 ('nothing is recorded when the request ended first'). The fix is in a locked test file.

