# Red phase for issue #288

The change is documentation only (technical specification, TS-SECRET-020–022). The tests are written; part of them cannot fail before the developer stage:

- TC-005–TC-007 (`internal/service/claude_limit_docs_test.go`) fail now, on assertions, until `API_SPECIFICATION.md` and `doc/specifications/settings-secret-masking/technical.md` are reworded. TC-007's `SessionLimitWordingIsUnchanged` part is a regression guard and passes now.
- TC-001–TC-004 (`internal/httpapi/claude_limit_test.go`) pin down behaviour that is already on the base branch, so they pass now. Each check was proven by a temporary edit of `internal/service/settings.go`, run with `go test ./internal/httpapi/ -run TestClaudeLimit...`, then reverted (`git status` shows no production file changed):

| Test case | Fault injected | Failure observed |
|---|---|---|
| TC-001 | `validateClaudeToken(input.Value)` (limit checked on the untrimmed value) | all three `PaddedTokenIsAcceptedAndStoredTrimmed` subtests: status 400 "too long", want 200 |
| TC-002 (1025) | limit `len(token) > 1025` | `TrimmedTokenOver1024IsTooLong`: status 500 (store CHECK), want 400 |
| TC-002 (1024) | limit `len(token) > 1023` | `TokenOf1024IsAccepted`: status 400 "too long", want 200 |
| TC-003 | whitespace-only shortcut tested on `input.Value == ""` instead of the trimmed token | `WhitespaceOnlyTokenOfAnyLengthIsUntouched` (both) and `NoTokenSavedStaysUnsaved`: status 500, want 200 |
| TC-004 (as pasted) | `ParseSessionInput(strings.TrimSpace(input.Value))` | `SessionLimitAppliesToTheInputAsPasted`: status 200, want 400 |
| TC-004 (blank) | session whitespace-only shortcut tested on `input.Value == ""` | `BlankSessionInputIsUntouched`: status 400 "too long", want 200 |
