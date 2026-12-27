# Issue #409 Clean up redundant and imprecise Go tests (review follow-ups)

Clean up the Go tests listed below. Every item is a test or test-comment change with no behaviour change in production code. They come from review follow-ups of earlier changes; each section keeps the original issue's text.

Scope: only the test files and test comments named below (plus `doc/specifications/test-suite-hygiene/technical.md` where an item asks for it). No production code changes, except a doc comment where an item says so (#248). Items #237 and #242 are the same point: do it once, as #242 narrows it.

## From #360: Drop the dead `total` counter in TestBrowserCacheLog_TC001 `repeated` subtest

**Problem:** `internal/amazon/browser_cache_log_test.go`, `TestBrowserCacheLog_TC001_PageNotOpened`, subtest `repeated` (around lines 112-131): `total += len(cacheLines(logged))` and `if total != 2 { t.Fatalf(...) }` can never fail, because `assertNeutralCacheLine` already requires exactly one cache line per check.

**Suggested work:** Remove the `total` variable, its increment and the final check. The per-check `assertNeutralCacheLine` already proves one neutral line per failed clearing.

From review comment R1-03 on #357 (`doc/todo/issue-240-r1-03.md`).

## From #323: Drop the duplicate TC-004 stub test of issue #197

**Problem:** `TestBrowserProfile_Issue197_TC004_UndiscardableLockIsAStartFailure` (`internal/amazon/browser_profile_values_test.go:231-265`) is a stub-browser near-copy of `TestBrowserProfile_TC006_LockThatCannotBeDiscardedIsAFailure` (`internal/amazon/browser_profile_test.go:712`). The technical specification (`technical.md:110`) defines TC-004 as the existing `TestBrowserProfile_*` tests run unchanged, with no new test. Its subtest is also weaker than the original: it only asserts a failed check (the stub exits 3), not the price returned by the later check.

**Suggested work:** Remove the test and rely on the existing TC-006/TC-008 of issue #180. If the extra nil-cleanup check is worth keeping, fold it into a comment that points to TC-006 instead of duplicating the scenario.

From review comment R1-02 on #321 (`doc/todo/issue-197-r1-02.md`).

## From #313: Drop the assertions that the exact message comparison already covers in the issue #195 fixture-check test

**Problem:** In `TestBrowserProfile_Issue195_FixtureCheckNeedsTheLockRefusal` (`internal/amazon/browser_profile_test.go`, around line 520), the `strings.HasPrefix(got, "fixture check: ")` check, the loop over `opened`/`missing` and the `strings.HasSuffix(got, "browser output (...)")` check are all implied by the exact `got != want` comparison that follows them. On a regression, the same defect is reported up to four times.

**Suggested work:** Keep only the exact comparison, whose error already shows both strings, and remove the `slices` import if nothing else uses it. Alternatively, keep the three partial checks and drop the exact one.

**Where:** `internal/amazon/browser_profile_test.go`, the failure-message assertions at the end of the `t.Run` body of `TestBrowserProfile_Issue195_FixtureCheckNeedsTheLockRefusal`.

From review comment R1-02 on #311 (`doc/todo/issue-195-r1-02.md`).

## From #317: Simplify the hold-row wait in the issue #195 fixture-check test

**Problem:** In `internal/amazon/browser_profile_test.go` (around lines 538-557, `TestBrowserProfile_Issue195_FixtureCheckNeedsTheLockRefusal`), the hold branch passes a closure to `runBrowserOnProfileUntil` that writes the outer `signalled` (initialised to `true`, which only stands for non-hold rows) through an assignment inside an `if`, then runs a nested `select`. The 15 s signal bound is written twice: `15*time.Second` and the message `within 15 s`.

**Suggested work:**
- Move the hold wait into a small helper next to `waitForOutputSignal`, for example `holdAfterOutputSignal(signal string, bound, hold time.Duration, signalled *bool) func(exited <-chan struct{})`, so the loop body reads as one call per branch.
- Introduce `const signalBound = 15 * time.Second` and use it for both the call and the error message (`fmt.Sprintf`).
- Declare `signalled` inside the hold branch, or comment that non-hold rows have no signal to wait for.

Keep the behaviour of FR-TEST-HYG-048 to FR-TEST-HYG-051 unchanged.

From review comment R1-02 on #316 (`doc/todo/issue-315-r1-02.md`).

## From #263: Remove or sharpen the redundant repeated-name docs test of #226

**Problem:** `TestAmazonBrowserSnapDocs_TC002_RepeatedNameAfterTheListIsAccepted` (`internal/service/amazon_browser_snap_docs_test.go:227`) repeats `chromium` after the lookup list. `specifiedSnapSetup` already does that through `snapParagraph` (which names `chromium` and `chromium-browser`), so `TestAmazonBrowserSnapDocs_TC002_ChecksAcceptTheSpecifiedSection` already covers this case.

**Suggested work:** Either delete the test and add a comment on `ChecksAcceptTheSpecifiedSection` saying it covers names repeated after the list, or change the fixture to test something the specified fixture does not, for example a repeat of `google-chrome-stable` after the list. Run `go test ./internal/service/...` afterwards.

From review comment R1-02 on #262 (`doc/todo/issue-226-r1-02.md`).

## From #261: Use the loop variable consistently in TestBrowserEmptyErrorStatus_Issue185_TC003

**Problem:** `internal/amazon/browser_empty_status_test.go:26` copies `row.status` into `status`, but the subtest closure reads `row.unavailable` directly. Mixing the two forms reads unevenly, and the copy is not needed with Go 1.25 loop semantics.

**Suggested work:** Drop the `status` copy and use `row.status` throughout the subtest, or copy both fields. This does not change behaviour.

From review comment R1-02 on #259 (`doc/todo/issue-185-r1-02.md`).

## From #250: Simplify the cmd/pricefollower presence check in TestServerDoesNotDependOnTestHelper

**Problem:** `TestServerDoesNotDependOnTestHelper` (`internal/amazon/amazontest/server_dependencies_test.go:293-298`) repeats the split/trim loop of `checkServerDependencies` to find `pricefollower.local/cmd/pricefollower` and does not stop at the match.

**Suggested work:** Use `slices.Contains(strings.Fields(listing), "pricefollower.local/cmd/pricefollower")`, or at least `break` after `found = true`.

From review comment R1-04 on #247 (`doc/todo/issue-244-r1-04.md`).

## From #249: Split the `fails` field of the dependency check table tests

**Problem:** In `internal/amazon/amazontest/server_dependencies_test.go` the `fails` field (line 173, and line 81 for TC-002) mixes sentinels (`"dependency"`, `"listing"`) with free text a listing error must contain, and TC-002 and TC-003 use different sentinel sets under the same name. Row TC-003 g only checks for `main.go`.

**Suggested work:** Replace `fails` with an outcome enum (pass / dependency / listing) plus a separate `listErrHolds string`, or name the sentinel constants. Check for `main.go:3` in row g so the assertion is tied to the syntax error.

From review comment R1-03 on #247 (`doc/todo/issue-244-r1-03.md`).

## From #248: Document or cover build-constrained files in the server dependency check

**Problem:** `listServerDependencies` (`internal/amazon/amazontest/server_dependencies.go:17`) runs `go list -deps ./cmd/...`, which only resolves files for the current GOOS/GOARCH and default build tags. A helper import in a build-constrained file (for example `//go:build windows` or `_darwin.go`) used by the server would be missed. No such files exist today.

**Suggested work:** Note the limitation in the doc comment of `listServerDependencies` and in TS-TEST-HYG-011 (`doc/specifications/test-suite-hygiene/technical.md`), or, if release targets differ, also run the listing for each release GOOS/GOARCH (and relevant `-tags`).

From review comment R1-02 on #247 (`doc/todo/issue-244-r1-02.md`).

## From #245: Move the issue #208 scratch-file check out of the amazontest unit tests

**Problem:** `internal/amazon/amazontest/amazontest_test.go:371-375` checks that `../../service/zz_scratch_docs_test.go` is absent (issue #208, FR-TEST-HYG-003). This ties the amazontest package tests to an unrelated file path. The technical specification lists the issue #208 cases as repository checks (`git ls-files 'internal/service/zz_scratch*'` is empty).

**Suggested work:** Remove the assertion from the package test (together with the R1-01 follow-up, the whole TC-006 unit test can go). Keep the check as the repository check in `doc/specifications/test-suite-hygiene/technical.md`, and update the TC-006 row of `doc/changes/2026-11-23-1415-issue-232-make-assertnodownload-fail-on-unreadable/testcases.md` if needed.

From review comment R1-02 on #243 (`doc/todo/issue-232-r1-02.md`).

## From #389: Drop the issue #196 traceability lines from the assertNothingLeft doc comment

**Problem:** `internal/amazon/browser_test.go:113-114` adds `Issue #196 TC-013: it lists the processes with amazontest.BrowserProcesses, and the TestBrowserCollector_ and TestBrowserRetrieval_ tests that call it keep passing.` to the doc comment of `assertNothingLeft`. This is pipeline traceability that repeats the code and will go stale. The TC mapping in `doc/specifications/test-suite-hygiene/technical.md` already records the link.

**Suggested work:** Remove these two lines and keep the original one-line doc comment: `assertNothingLeft checks that no browser process of profile and no extra goroutine survive a check.`

From review comment R1-04 on #386 (`doc/todo/issue-196-r1-04.md`).

## From #342: Fix the issue #253 TC-001 note in the server_dependencies_test.go header comment

**Problem:** In `internal/amazon/amazontest/server_dependencies_test.go:40`, the issue #253 block of the header comment lists TC-001 under 'Cases proved outside this file' as 'by hand, go build ./... on the row f and g fixtures prints that text'. That run did not happen: `doc/changes/2026-11-25-0342-issue-253-check-the-build-failure-message-of-fixtu/no-tests.md` (run 1) says the sandbox refused scratch module folders, so the output was recorded through a temporary `t.Logf` of the `buildModule` error. Its table also says the row f and g subtests in this file prove TC-001.

**Suggested work:** Drop the TC-001 bullet, since the `TC-003 f` and `TC-003 g` subtests of `TestFixtureModulesBuild_Issue251_TC001` now prove it. Or reword it to match no-tests.md, e.g. `- TC-001: the go build ./... output of rows f and g, recorded once through a temporary log of the buildModule error, holds that text.` Comment-only change. Then run `go test -count=1 ./internal/amazon/amazontest/...`.

From review comment R1-01 on #341 (`doc/todo/issue-253-r1-01.md`).

## From #301: Fix the TC list in the issue #182 test file header comment

**Problem:** The header comment in `internal/service/amazon_human_checks_issue182_test.go` (lines 10-11) says "TC-001 to TC-003 are in TestAmazonHumanChecks_TC032_NoDuplicateCheckWhileOneIsRunning" and then says TC-002 is a check recorded in no-tests.md. TC-002 is a mutation check (see the issue #182 `testcases.md` and `no-tests.md`), not part of TC-032.

**Suggested work:** Change the comment to: "TC-001 and TC-003 are in TestAmazonHumanChecks_TC032_NoDuplicateCheckWhileOneIsRunning; TC-002, TC-005 and TC-006 are checks recorded in the change folder's no-tests.md."

From review comment R1-02 on #300 (`doc/todo/issue-182-r1-02.md`).

## From #242: Narrow the TC-004 'while requested' visibility todo (#237) to the open point

**Problem:** `doc/todo/issue-233-r1-02.md` and issue #237 still ask for a variant that releases the answer at `interruptAt`. PR #236 already added it with a `flushedAt` record (`internal/amazon/browser_interrupted_test.go` lines 302-311). The todo also cites 'around line 294', but the 'while requested' branch is now at lines 296-300.

**Suggested work:** Rewrite the todo and #237 so that only the open point remains: in the 'while requested' branch (`browser_interrupted_test.go` lines 296-300), record whether the write at `interruptAt + 100 ms` reached the browser (for example a `wroteAt` under `mu`) and `t.Logf` it after the check. Do not weaken `AssertNoDownload`.

From review comment R3-02 on #236 (`doc/todo/issue-233-r3-02.md`).

## From #237: TC-004 'while requested': report whether the held download reached the browser

**Problem:** In `internal/amazon/browser_interrupted_test.go` (around line 294), the 'while requested' subtests of `TestBrowserInterrupted_TC004_RealCheckInterruptedAroundADownloadWritesNoFile` write the download only at `interruptAt + 100 ms`. After the change the browser usually closes first, `waitUntil` returns false and nothing is written, so `AssertNoDownload` has nothing to find. Nothing shows whether the 'answer cached after the clear' risk of the tech spec was exercised.

**Suggested work:** Record when `writeDownload` completed and flushed (for example a `wroteAt` under `mu`). After the check, `t.Logf` whether the download reached the browser. Consider a variant that releases the answer before the clear (for example right at `interruptAt`), so a run that delivers the body after the interruption is reached at least sometimes. Do not weaken `AssertNoDownload`.

From review comment R1-02 on #236 (`doc/todo/issue-233-r1-02.md`).



## Comments by trusted authors

