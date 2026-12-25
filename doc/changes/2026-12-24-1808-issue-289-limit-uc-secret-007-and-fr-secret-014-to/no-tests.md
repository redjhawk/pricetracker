# No red phase for issue #289

Documentation-only change: FR-SECRET-014 and UC-SECRET-007 are reworded to describe behaviour already on master. The tests for that behaviour pass before any change, so they cannot fail in a red phase. Each check was proved able to fail by fault injection; every injected edit was reverted (`git status` shows no production file changed).

## Tests written

`internal/httpapi/limit_wording_test.go` (integration, real test database, Claude faked at the HTTP transport):

- `TestLimitWording_TC001_PaddedSessionOverRawLimitIsRefused`, `TestLimitWording_TC001_SameValueWithoutPaddingIsAccepted`
- `TestLimitWording_TC002_PaddedShortTokenIsVerifiedTrimmed`, `TestLimitWording_TC002_RejectedPaddedTokenGivesVerificationError`
- `TestLimitWording_TC003_TrimmedTokenOver1024IsRefused`, `TestLimitWording_TC003_PaddedTokenAtLimitIsVerified`
- `TestLimitWording_TC004_WhitespaceOnlyInputsOfAnyLengthStayUntouched` (spaces; tabs and line breaks)

TC-002 uses the existing synthetic token `secretU` instead of `sk-new`: `sk-new` is shorter than the hint threshold, so its hint could not be told apart from T's.

## Fault injection

| Case | Injected fault | Result |
|---|---|---|
| TC-001 | `leboncoin.ParseSessionInput` checks `len(strings.TrimSpace(raw))` instead of `len(raw)` | TC001 padded test fails: 200 instead of 400 |
| TC-002, TC-003 corner | `service` validates `input.Value` (untrimmed) instead of the trimmed token | both TC002 tests and `PaddedTokenAtLimitIsVerified` fail: 400 "too long" |
| TC-003 | `validateClaudeToken` limit 1024 changed to 1025 | `TrimmedTokenOver1024IsRefused` fails: 500 instead of 400 |
| TC-004 | session blank check `strings.TrimSpace(input.Value) == ""` changed to `input.Value == ""` | both TC004 subtests fail: 400 "too long" instead of 200 |

After reverting, `go test ./... -count=1` passes and `gofmt -l` reports nothing.
