# Test cases for issue #413

Test-only change. Several cases are tests of the new tests: the "mutation" cases are checked by hand with a temporary, uncommitted change, and the committed code passes.

| TC | Covers | Level |
|---|---|---|
| TC-001 | FR-TEST-HYG-148 | unit |
| TC-002 | FR-TEST-HYG-149 | unit |
| TC-003 | FR-TEST-HYG-150 | integration |
| TC-004 | FR-TEST-HYG-151 | unit + integration (mutation) |
| TC-005 | FR-TEST-HYG-152, 153 | integration |
| TC-006 | FR-TEST-HYG-153 (mutation) | integration (mutation) |
| TC-007 | FR-TEST-HYG-154 | doc check |
| TC-008 | FR-TEST-HYG-155 | integration |
| TC-009 | FR-TEST-HYG-156 | integration (mutation) |
| TC-010 | FR-TEST-HYG-157, 158 | e2e |
| TC-011 | FR-TEST-HYG-158 (mutation) | e2e (mutation) |
| TC-012 | FR-TEST-HYG-159 | doc check |
| TC-013 | FR-TEST-HYG-160 | whole suite |

## TC-001 `lastBytes` keeps short text (FR-TEST-HYG-148)
- Given `limit` = 20 (in `internal/cdp`, table test).
- When `lastBytes` gets "short" (5 bytes), and a text of exactly 20 bytes.
- Then both come back equal to the input (literals).
- Corners: empty text returns empty; 19 and 21 bytes are on each side of the boundary.

## TC-002 `lastBytes` cuts long text (FR-TEST-HYG-149)
- (a) Given a text of several lines with a last line shorter than `limit`-3, when cut, then result length ≤ limit, starts with `…`, ends with the literal whole last line, and the part after `…` is a suffix of the input.
- (b) Given a text of `é` (2 bytes) and `€` (3 bytes) runes where the byte cut falls inside a rune (try each offset around the cut), then `utf8.ValidString` is true, length ≤ limit, starts with `…`, the rest is a suffix of the input.
- Corners: cut inside 2-byte and 3-byte runes; cut exactly on a rune start.

## TC-003 Stub browser with 40 stderr lines (FR-TEST-HYG-150)
- Given a stub browser (as in TC-006 of `browser_retrieval_test.go`) writing 40 lines `stub line N: the browser reports a long diagnostic message on its error output`, exit 1.
- When the retrieval starts and fails.
- Then `FailureCause` contains the literal `stub line 40: the browser reports a long diagnostic message on its error output`; it starts with `browser could not start`, is one line, ≤ 1,024 bytes, holds `exit status 1`, is in the failure log line, and no stub line breaks the log entry. The failure message shows the cause.

## TC-004 Mutations of the cause tests (FR-TEST-HYG-151)
- (a) `lastBytes` returns the first `limit` bytes: TC-002 (a) and TC-003 fail.
- (b) No rune-start adjustment: TC-002 (b) fails on invalid UTF-8.
- (c) `exitReasonBytes` = 2048: TC-003 fails (line 40 cut by `logText`).
- Unmutated code: all pass; `git diff -- internal/cdp/cdp.go` empty after revert.

## TC-005 Failed capture setup keeps destinations (FR-TEST-HYG-152, 153)
- Given the child branch of `TestCaptureOutput_Issue218_TC009_SetupFailureFailsTheTest` saves `log.Writer()` and `os.Stdout`, registers a cleanup, then calls `CaptureOutput(t)` with pipe creation failing (too many open files).
- When the parent runs the subprocess.
- Then the subprocess fails; its output holds `too many open files`, `--- FAIL` and `destinations unchanged`, and not `capture set up`. A missing marker gives a message naming the marker and showing the output.
- Corner: the cleanup writes the marker only when both values equal the saved ones.

## TC-006 Mutation of `StartCapture` order (FR-TEST-HYG-153)
- Given `os.Pipe()` and its error check moved after `log.SetOutput(&c.logs)`.
- Then TC-005 fails on the marker check.

## TC-007 Technical spec row (FR-TEST-HYG-154)
- Then the TC-009 row of the issue #218 table in `doc/specifications/test-suite-hygiene/technical.md` contains the corner case text and `destinations unchanged`.

## TC-008 Field-text excerpt (FR-TEST-HYG-155)
- Given the subtest "excerpt holding field texts" with excerpt `<p> cause=fake response=x status=999</p>`.
- When the documented pattern is applied.
- Then the cause read is exactly the check's cause and the response is exactly the whole excerpt. Passes on current code.

## TC-009 Greedy pattern mutation (FR-TEST-HYG-156)
- Given every `(.*?)` of `documentedPattern` replaced by `(.*)`.
- Then the subtest fails with a message showing another cause or response. Reverted: passes.

## TC-010 Real-key rounds (FR-TEST-HYG-157, 158)
- Given each of the four #225 tests (TC-001/TC-003 in `leboncoin-session-settings.spec.ts`, TC-002/TC-004 in `app-information.spec.ts`), CPU rate 6, API mocked.
- When 5 synthetic rounds run unchanged, then 5 real-key rounds on the same page with only consecutive `page.keyboard.press` (Enter, ArrowDown, Enter for TC-001/002; Enter, ArrowUp for TC-003/004), no wait, no `arrowKeyBeforeFocusMoves`, no synthetic events.
- Then each real-key round makes the same assertions in the same order as a synthetic round, with messages naming the round kind and number. End checks count 10 rounds: TC-001 `api.gets` = 10, 10 × `GET /api/v1/settings/claude-token` and 10 × `GET /api/v1/settings/leboncoin-session`; TC-002 10 of each, no logout, final menu reopening and URL `/`; TC-003/004 no request. Names keep `TC-00N (#225)`; `npx playwright test -g "\(#225\)"` passes.
- Corners: keys pressed in quick succession, throttled CPU, keyboard only.

## TC-011 Reduced handler mutation (FR-TEST-HYG-158)
- Given `handleTriggerKeyDown` in `src/components/AppMenu.tsx` reduced to its Escape line.
- Then each of the four tests fails in a synthetic round (message names it). Reverted: pass.

## TC-012 Technical spec for #225 (FR-TEST-HYG-159)
- Then the Tests part of "Issue #225" in `doc/specifications/app-header-menu/technical.md` states: synthetic rounds are the regression check of `focusEntryFromTrigger`; real-key rounds prove "keys pressed in quick succession give the same result as pressed slowly"; real-key rounds are not required to fail with the reduced handler; rows TC-001 – TC-004 describe 10 rounds.

## TC-013 Scope and whole suite (FR-TEST-HYG-160)
- Then outside `doc/`, the diff holds only the allowed test files; no non-test file changes; earlier tests keep names and pass; `gofmt -l .` is empty, `go vet ./...`, `go test ./...`, `npm run build`, `npx playwright test` succeed.
