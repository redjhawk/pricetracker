# Issue #413 Add the missing regression tests for the browser failure cause, output capture, failure log and arrow keys

Regression tests that later changes could break without any test failing. Test-only change: no production behaviour changes. Each section keeps the original issue's text.

## From #213: Add regression tests for keeping the browser's last stderr line in the failure cause

**Problem:** `lastBytes` and `exitReasonBytes` (`internal/amazon/cdp.go:113-134`) keep the newest stderr line of a browser that cannot start (FR-AMZ-BRET-005), but no test checks this. The TC-006 subtest 'browser writing several lines' (`internal/amazon/browser_retrieval_test.go:604-615`) only checks that `stub line` appears, so it would also pass if the end were cut again by a later change to `exitReasonBytes` or `logText` (`internal/amazon/browser.go`).

**Suggested work:** In a new test file (for example `internal/amazon/cdp_exit_reason_test.go`):
1. Unit test `lastBytes`: short text comes back unchanged; long text keeps its last line; the result is at most `limit` bytes, starts with `…`, and is valid UTF-8 when the cut falls inside a multi-byte rune.
2. A stub-browser run like the TC-006 one that writes 40 long stderr lines and requires `stub line 40` (the last line) in `FailureCause`.

From review comment R3-01 on #206 (`doc/todo/issue-204-r3-01.md`).

## From #394: Assert that a failed capture setup leaves log and stdout unchanged

**Problem:** `StartCapture` (`internal/amazon/amazontest/capture.go:28`) creates the pipe before redirecting the logger, so a failed setup leaves both destinations unchanged. That is one of the deliberate differences from `master` (`doc/specifications/test-suite-hygiene/technical.md`, issue #218 design). `TestCaptureOutput_Issue218_TC009_SetupFailureFailsTheTest` (`internal/amazon/amazontest/capture_test.go:446`) checks only the failure and the `too many open files` text. It would still pass if `os.Pipe()` moved back after `log.SetOutput`.

**Suggested work:** In the child branch, save `log.Writer()` and `os.Stdout` before `CaptureOutput(t)`. Register a `t.Cleanup` that prints a marker such as `destinations unchanged` when both still equal the saved values. Have the parent require that marker. Add the corner case to TC-009 in the test-suite-hygiene specifications.

From review comment R1-03 on #391 (`doc/todo/issue-218-r1-03.md`).

## From #380: Make the TC-004 field-text excerpt subtest catch a greedy documented pattern

**Problem:** In `internal/service/amazon_failure_log_test.go:111`, the subtest "excerpt holding field texts" uses the excerpt `<p>cause=fake status=999</p>`. It has no ` cause=` or ` response=` with a space before it, so a greedy `(.*)` in place of the lazy `(.*?)` in `documentedPattern` (`internal/service/amazon_failure_log_docs_test.go:121`) gives the same captures. The subtest cannot fail for a pattern that would misread a real page.

**Suggested work:** Use an excerpt that holds the space-separated field texts the pattern splits on, for example `<p> cause=fake response=x status=999</p>`, so that a greedy or misordered pattern captures a wrong cause or response. Optionally note this in the TC-004 corner case of the issue #210 test cases.

From review comment R1-02 on #379 (`doc/todo/issue-210-r1-02.md`).

## From #398: Add real-key throttled rounds to the #225 arrow-key e2e tests

**Problem:** TC-001 – TC-004 (#225) never press a real ArrowDown/ArrowUp under CPU throttling. Each round sends a real Enter, then a synthetic, untrusted `keydown` from the trigger's `blur` handler (`arrowKeyBeforeFocusMoves`). TC-001/TC-002 then send a real Enter. So nothing tests the user-visible path that FR-APP-MENU-009 (a)/(b) describes: real keys pressed at once on a slow device, handled by Carbon, plus any interaction between the trigger branch and Carbon when the real key lands on the first entry. The older Enter, ArrowDown, Enter steps (tests/leboncoin-session-settings.spec.ts lines 164, 432, 623) are unthrottled.

**Suggested work:** In each throttled test, keep the 5 synthetic rounds as the regression check for `focusEntryFromTrigger`. Add 5 more rounds that use only `page.keyboard.press` (no `arrowKeyBeforeFocusMoves`) and make the same assertions. Then state in `doc/specifications/app-header-menu/technical.md` (Issue #225, Tests) which rounds prove the regression check and which prove the corner case "keys pressed in quick succession give the same result as pressed slowly".

**Files:** `tests/leboncoin-session-settings.spec.ts` TC-001 (line 1132) and TC-003 (line 1156); `tests/app-information.spec.ts` TC-002 (line 299) and TC-004 (line 328); `doc/specifications/app-header-menu/technical.md` (TS-APP-MENU-007 Tests).

From review comment R2-01 on #396 (`doc/todo/issue-225-r2-01.md`).



## Comments by trusted authors

