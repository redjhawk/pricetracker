# Issue #413: why the red phase cannot fail

Test-only change: the behaviour under test is already on `master`, so the new tests pass before any implementation. Each check was proved able to fail by a temporary fault injection, run, then reverted; `git status` shows no production file changed.

## Tests written

- `internal/cdp/cdp_exit_reason_test.go` (new): TC-001 `TestLastBytes_TC001_KeepsTextWithinTheLimit` (empty, 5, 19, 20 bytes unchanged), `TestLastBytes_TC001_CutsTextJustOverTheLimit` (21 bytes); TC-002 (a) `TestLastBytes_TC002_LongTextKeepsItsLastLine`, (b) `TestLastBytes_TC002_CutInsideARuneGivesValidUTF8` (é/€ text, 4 prefix lengths × limits 6–14: cuts inside 2- and 3-byte runes and on rune starts).
- `internal/amazon/cdp_exit_reason_test.go` (new): TC-003 `TestBrowserRetrieval_Issue413_TC003_FailureCauseKeepsTheLastOfFortyStderrLines`.
- `internal/amazon/amazontest/capture_test.go`: TC-005 marker `destinations unchanged` in `TestCaptureOutput_Issue218_TC009_SetupFailureFailsTheTest`.
- `internal/service/amazon_failure_log_test.go`: TC-008 excerpt `<p> cause=fake response=x status=999</p>` in subtest "excerpt holding field texts".
- `tests/leboncoin-session-settings.spec.ts` TC-001/TC-003 (#225), `tests/app-information.spec.ts` TC-002/TC-004 (#225): TC-010, 5 real-key rounds after the 5 synthetic ones, assertion messages name `synthetic round N` / `real-key round N`, end counts 10 (TC-002 also asserts no logout request). Test timeout raised to 150 s. Names unchanged.

## Fault injections (all reverted)

| TC | Injection | Result |
|---|---|---|
| TC-004 (a) | `lastBytes` returns `text[:limit]` (`internal/cdp/cdp.go`) | TC-001 cut, TC-002 (a), TC-002 (b), TC-003 fail (cause ends at "stub line 24") |
| TC-004 (b) | no rune-start adjustment | TC-002 (b) fails: `"…\xa9€"` not valid UTF-8 |
| TC-004 (c) | `exitReasonBytes = 2048` | TC-003 fails: cause cut at line 27 by `logText` |
| TC-006 | `os.Pipe()` moved after `log.SetOutput` in `StartCapture` | TC-005 fails: output lacks marker `destinations unchanged` |
| TC-009 | every `(.*?)` in `documentedPattern` → `(.*)` | TC-008 fails: read cause `fake`, response `x status=999</p>` |
| TC-011 | `handleTriggerKeyDown` reduced to its Escape line (`src/components/AppMenu.tsx`) | all four #225 tests fail in `synthetic round 1` |

Unmutated: `go test ./...` passes, `gofmt -l` empty, `go vet` clean, `npx playwright test -g "\(#225\)"` passes (5 tests).

## Left to the developer stage

TC-007 and TC-012 are documentation checks (`doc/specifications/test-suite-hygiene/technical.md` TC-009 row; `doc/specifications/app-header-menu/technical.md` Issue #225 Tests), not automated tests. TC-013 is the whole-suite run.
