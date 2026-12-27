# Test cases: issue #409, clean up redundant and imprecise Go tests

Source: [test-suite-hygiene functional specification](../../specifications/test-suite-hygiene/functional.md) (FR-TEST-HYG-161 to FR-TEST-HYG-178; FR-TEST-HYG-013 and FR-TEST-HYG-070 are existing requirements touched by the change). There are no use cases and no user flow: the change only touches Go test files and comments. The cases are unit-level Go tests that already exist and must keep passing, plus repository checks (grep, `git ls-files`, `git diff`) recorded in the tests stage's `no-tests.md`. No new test code is needed: the code under test is the test suite itself. No e2e or integration case applies (no UI, no API, no database).

## Coverage

| Requirement | Cases |
|---|---|
| FR-TEST-HYG-013 | TC-009, TC-012, TC-014 |
| FR-TEST-HYG-070 | TC-010, TC-011 |
| FR-TEST-HYG-161 | TC-001 |
| FR-TEST-HYG-162 | TC-002 |
| FR-TEST-HYG-163 | TC-003 |
| FR-TEST-HYG-164 | TC-004 |
| FR-TEST-HYG-165 | TC-004 |
| FR-TEST-HYG-166 | TC-004 |
| FR-TEST-HYG-167 | TC-005 |
| FR-TEST-HYG-168 | TC-006 |
| FR-TEST-HYG-169 | TC-009 |
| FR-TEST-HYG-170 | TC-010 |
| FR-TEST-HYG-171 | TC-011 |
| FR-TEST-HYG-172 | TC-007 |
| FR-TEST-HYG-173 | TC-008 |
| FR-TEST-HYG-174 | TC-012 |
| FR-TEST-HYG-175 | TC-013 |
| FR-TEST-HYG-176 | TC-015 |
| FR-TEST-HYG-177 | TC-016 |
| FR-TEST-HYG-178 | TC-014 |

## Cases

### TC-001 Cache log `repeated` subtest has no dead counter
- Covers: FR-TEST-HYG-161. Level: unit (existing test).
- Given the change applied. When `go test -count=1 -run '^TestBrowserCacheLog_TC001' -v ./internal/amazon/` runs and `grep -n total internal/amazon/browser_cache_log_test.go` is searched in the `repeated` subtest. Then the test passes, `repeated` runs, and the grep finds no `total` and no `cache log lines over two failed clears` there; the two checks still call `assertNavigationFailure`, `assertNeutralCacheLine` (`clearRefusedCause`) and `assertNoOldCacheWording`.
- Corner: both repeated checks (two failed clears) still run.

### TC-002 Issue #197 TC-004 duplicate removed
- Covers: FR-TEST-HYG-162. Level: unit plus repository check.
- Given the change applied. When `git grep -n 'Issue197_TC004'` outside `doc/` runs, and `go test -count=1 -run '^TestBrowserProfile_' -v ./internal/amazon/` runs. Then the grep finds nothing; `browser_profile_values_test.go` holds a comment naming `TestBrowserProfile_TC006_LockThatCannotBeDiscardedIsAFailure` and `TestBrowserProfile_TC008_CheckInProgressKeepsItsProfile`; those two tests and the other `TestBrowserProfile_Issue197_*` tests run and pass; the package compiles (no unused import or helper); `git diff origin/master` of `browser_profile_test.go` does not change TC006/TC008.

### TC-003 Exact message comparison only in the issue #195 fixture check test
- Covers: FR-TEST-HYG-163. Level: unit plus repository check.
- Given the change applied. When `go test -count=1 -run '^TestBrowserProfile_Issue195_FixtureCheckNeedsTheLockRefusal' -v ./internal/amazon/` runs, and the test's source is read. Then every row passes; the source holds `failure %q, want %q` and the no-failure message `the check failed on a refusal without page request: %s`, and holds no `strings.HasPrefix(got, "fixture check: ")`, no `HasSuffix` on the browser output, no loop over `opened`/`missing`; `slices` is imported only if still used (the package compiles, `go vet` passes).
- Corner: a row expecting no failure keeps its own check.

### TC-004 Hold wait helper and signal bound
- Covers: FR-TEST-HYG-164, FR-TEST-HYG-165, FR-TEST-HYG-166. Level: unit plus repository check.
- Given the change applied. When the same test as TC-003 runs with `-v`, and `browser_profile_test.go` is read. Then all rows keep their names and pass, including the hold rows (2 s after the signal) and the non-hold rows (15 s from the stub's start); the message `the stub exited before the end of the wait` is unchanged; a helper sits next to `waitForOutputSignal` and the hold branch is one `runBrowserOnProfileUntil` call with no nested `select` and no assignment in an `if` condition; one named constant (`signalBound`) is used for the call and, through `fmt.Sprintf`, for `the stub did not signal its output within 15 s`; no `15*time.Second` literal in the hold branch, no string literal holding `within 15 s`; `signalled` is declared in the hold branch or commented as having no signal on non-hold rows. After the run no stub process group is left (`ps` shows no stub).
- Corner: stub exits before the 2 s end (still reported); signal never arrives (message built from the constant).

### TC-005 Redundant repeated-name docs test removed
- Covers: FR-TEST-HYG-167. Level: unit plus repository check.
- Given the change applied. When `git grep -n RepeatedNameAfterTheListIsAccepted` outside `doc/` runs and `go test -count=1 ./internal/service/...` runs. Then the grep finds nothing; the comment of `TestAmazonBrowserSnapDocs_TC002_ChecksAcceptTheSpecifiedSection` states that the snap paragraph repeats `chromium` and `chromium-browser` after the list, so names repeated after the list are covered; the other `TestAmazonBrowserSnapDocs_*` tests run and pass.

### TC-006 Loop variable in the issue #185 status test
- Covers: FR-TEST-HYG-168. Level: unit plus repository check.
- Given the change applied. When `go test -count=1 -run '^TestBrowserEmptyErrorStatus_Issue185_TC003' -v ./internal/amazon/` runs. Then the subtests `HTTP 404`, `HTTP 410`, `HTTP 503`, `HTTP 429` run and pass, and `browser_empty_status_test.go` holds no `status := row.status`.

### TC-007 Build-constraint limitation documented
- Covers: FR-TEST-HYG-172. Level: repository check.
- Given the change applied. When the doc comment of `listServerDependencies` and the TS-TEST-HYG-011 row of `technical.md` are read, and `git diff origin/master -- internal/amazon/amazontest/server_dependencies.go` is run. Then both texts name GOOS/GOARCH, build tags and build-constrained files (`//go:build windows`, `_darwin.go`), and the diff holds only comment lines.

### TC-008 Issue #208 scratch check out of the amazontest unit tests
- Covers: FR-TEST-HYG-173. Level: unit plus repository check.
- Given the change applied. When `git grep -n zz_scratch -- internal/amazon/amazontest`, `git ls-files 'internal/service/zz_scratch*'` and `go test -count=1 ./internal/amazon/amazontest/...` run. Then the first finds nothing, the second is empty, the tests pass (compiles with no unused import), `TestAssertNoDownload_TC006_ChangeLeavesApplicationUntouched` no longer exists, and the issue #244 TC-001 bullet in the `server_dependencies_test.go` header no longer says it keeps the issue #208 check.

### TC-009 Presence check with `slices.Contains`
- Covers: FR-TEST-HYG-169, FR-TEST-HYG-013. Level: unit (existing test).
- Given the change applied. When `go test -count=1 -run '^TestServerDoesNotDependOnTestHelper$' -v ./internal/amazon/amazontest/` runs. Then it passes with no skip; the source uses `slices.Contains(strings.Fields(listing), "pricefollower.local/cmd/pricefollower")`, no `found` variable, and the failure message text is unchanged.
- Corner: the gate still fails for a temporary non-test import of `amazontest` in a server dependency, naming `pricefollower.local/internal/amazon/amazontest` (FR-TEST-HYG-013, checked by hand and recorded in `no-tests.md`).

### TC-010 Outcome type replaces `fails`
- Covers: FR-TEST-HYG-170, FR-TEST-HYG-070. Level: unit plus repository check.
- Given the change applied. When `go test -count=1 -run 'TestCheckServerDependencies_TC002|TestListServerDependencies_TC003|TestFixtureModulesBuild_Issue251_TC001' -v ./internal/amazon/amazontest/` runs. Then every subtest keeps its name and passes; the file has no field `fails`; both tables use one named outcome type with exactly three constants (pass, dependency, listing); no `"dependency"` / `"listing"` string sentinel remains; `fixtureCase` has a separate text field set only on listing-failure rows; TC-002 listing rows still check `toolError`. Rows f and g in `TestFixtureModulesBuild_Issue251_TC001` pass only on a build error holding their expected text.
- Corner: a temporary wrong expected text on row f or g makes that subtest fail with a message naming the text (FR-TEST-HYG-070).

### TC-011 Row g expects `main.go:3`
- Covers: FR-TEST-HYG-171, FR-TEST-HYG-070. Level: unit (existing tests).
- Given the change applied. When the tests of TC-010 run. Then row g's expected text is `main.go:3` in both tests and row f's is `pricefollower.local/internal/nope`; both pass; no comment in the file mentions a `fails` field or "fails text".

### TC-012 `assertNothingLeft` doc comment
- Covers: FR-TEST-HYG-174, FR-TEST-HYG-013. Level: repository check.
- Given the change applied. When `git grep -n 'Issue #196 TC-013' -- internal/amazon/browser_test.go` runs and the comment is read. Then the grep finds nothing and the doc comment is the single line `// assertNothingLeft checks that no browser process of profile and no extra goroutine survive a check.`; `go test ./internal/amazon/...` still passes.

### TC-013 Issue #253 TC-001 note
- Covers: FR-TEST-HYG-175. Level: repository check.
- Given the change applied. When `server_dependencies_test.go` is read. Then the bullet `TC-001: by hand, go build ./...` is gone, no comment says TC-001 of #253 was checked by hand, and the block's opening sentence still says rows f and g of `TestFixtureModulesBuild_Issue251_TC001` pass only on a build failure holding their expected text.

### TC-014 No behaviour change, scope and gates
- Covers: FR-TEST-HYG-178, FR-TEST-HYG-013. Level: repository check plus full Go suite.
- Given the change applied. When `git diff --name-only origin/master` outside `doc/` is listed, and `gofmt -l .`, `go vet ./...`, `go test ./...`, `go test -count=1 ./internal/amazon/amazontest/...` run. Then only the ten test files and `server_dependencies.go` (comment lines only) differ; `gofmt -l .` prints nothing; vet and tests succeed; only the tests removed by FR-TEST-HYG-162, 167 and 173 are missing.

### TC-015 Issue #182 header comment
- Covers: FR-TEST-HYG-176. Level: repository check.
- Given the change applied. When the header of `internal/service/amazon_human_checks_issue182_test.go` is read. Then it holds `TC-001 and TC-003 are in TestAmazonHumanChecks_TC032_NoDuplicateCheckWhileOneIsRunning` and `TC-002, TC-005 and TC-006 are checks recorded in the change folder's no-tests.md` (line wrapping aside), no `TC-001 to TC-003`, and the first sentence is unchanged.

### TC-016 "While requested" download visibility
- Covers: FR-TEST-HYG-177. Level: unit (existing test, run several times).
- Given the change applied. When `go test -count=1 -run '^TestBrowserInterrupted_TC004' -v ./internal/amazon/` runs, repeated at least 5 times (`-count=5`). Then it passes every time, and each of the two "while requested" subtests logs exactly one line holding `download reached the browser` (with time and offset from the interruption) or `download did not reach the browser`; the three "download offered at the interruption" subtests log no such line; `AssertNoDownload` and `AssertDownloadsFolder` calls are unchanged.
- Corner: request ended before the write (nothing recorded, "did not reach" line); the write completed (time recorded under the mutex, "reached" line); the line never fails the test; `go test -race` reports no race on the recorded time.
