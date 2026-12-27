# No red phase: issue #409

## Why the red phase cannot fail

The code under test is the test suite itself. Every item of the issue changes a Go test file or a test comment. Test files are locked after this stage, so this stage made all ten test-file changes. No production behaviour changes, so the suite passes before and after the implementation. What the implementation stage still has to do is outside test files and has no automated test:

- the doc comment of `listServerDependencies` in `internal/amazon/amazontest/server_dependencies.go` (comment lines only), and
- the TS-TEST-HYG-011 row of `doc/specifications/test-suite-hygiene/technical.md` (FR-TEST-HYG-172, TC-007).

## Test files changed

- `internal/amazon/browser_cache_log_test.go`: dead `total` counter removed from `repeated` (TC-001).
- `internal/amazon/browser_profile_values_test.go`: `TestBrowserProfile_Issue197_TC004_UndiscardableLockIsAStartFailure` removed; the comment points to the issue #180 tests TC006 and TC008 (TC-002).
- `internal/amazon/browser_profile_test.go`: only the exact `failure %q, want %q` comparison is left; the `slices` import is removed; new `signalBound` constant and `holdAfterOutputSignal` helper next to `waitForOutputSignal`; the missing-signal message is built with `fmt.Sprintf` (TC-003, TC-004).
- `internal/service/amazon_browser_snap_docs_test.go`: `RepeatedNameAfterTheListIsAccepted` removed; the comment on `ChecksAcceptTheSpecifiedSection` now says it covers names repeated after the list (TC-005).
- `internal/amazon/browser_empty_status_test.go`: the code uses `row.status` directly (TC-006).
- `internal/amazon/amazontest/amazontest_test.go`: `TestAssertNoDownload_TC006_ChangeLeavesApplicationUntouched` and its unused imports (`errors`, `io/fs`) removed (TC-008).
- `internal/amazon/amazontest/server_dependencies_test.go`: `slices.Contains` presence check (TC-009); `checkOutcome` type with `passes`, `dependencyFailure` and `listingFailure`; `fixtureCase.listErrHolds` (TC-010); row g expects `main.go:3` (TC-011); TC-001 bullets of #244 and #253 fixed, "fails text" comments renamed (TC-008, TC-013).
- `internal/amazon/browser_test.go`: one-line `assertNothingLeft` doc comment (TC-012).
- `internal/service/amazon_human_checks_issue182_test.go`: header TC list fixed (TC-015).
- `internal/amazon/browser_interrupted_test.go`: `wroteAt` is recorded under `mu` after the "while requested" write and flush, and logged once after the check (TC-016).

## Evidence per test case

- TC-001, TC-002, TC-003, TC-004, TC-006, TC-012, TC-016: `go test -count=1 ./internal/amazon/...` passed (`ok pricefollower.local/internal/amazon`). The issue #195 hold rows passed, so the 2 s hold and the stub-exit check still run.
- TC-016: `go test -count=5 -race -run ^TestBrowserInterrupted_TC004 -v ./internal/amazon/` passed on all 5 runs with no race. Each "while requested" subtest logged exactly one line (`download did not reach the browser: ...` in these runs). The "offered at the interruption" subtests logged none.
- TC-016 (review R1-02): `writeDownload` now returns the write or flush error, and `wroteAt` is recorded only when it returns nil and the request context is still live. Rerun of `go test -count=1 -race -run ^TestBrowserInterrupted_TC004 -v ./internal/amazon/` passed; each "while requested" subtest logged one "did not reach" line.
- TC-005, TC-015: `go test -count=1 ./internal/service/...` passed.
- TC-008, TC-009, TC-010, TC-011, TC-013: `go test -count=1 ./internal/amazon/amazontest/...` passed. In the first full run, `TestBrowserProcesses_Issue196_TC004_ListsTheProfileProcesses` (code this change does not touch) failed once, when a forked `sh` was briefly listed twice. A rerun passed.
- TC-010/TC-011 fault injection: I set row g's `listErrHolds` to `main.go:9` for one run. Both `TestListServerDependencies_TC003_FixtureModules/TC-003_g` and `TestFixtureModulesBuild_Issue251_TC001/TC-003_g` failed with `does not hold "main.go:9"`; the actual error is `cmd/app/main.go:3:8: string literal not terminated`. Then I put back `main.go:3`.
- TC-014: `gofmt -l .` prints nothing, and `go vet ./internal/...` passes. The diff outside `doc/` holds only the ten test files so far. The implementation adds the comment of `server_dependencies.go`.
- TC-007: a repository check for the implementation and verification stages (see above).
- TC-009 corner (gate still fails on a non-test helper import), TC-002/TC-003/TC-008 greps: repository checks for the verification stage.
