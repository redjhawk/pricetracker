# Test cases for issue #288

Documentation-only change. FR-SECRET-015 describes behaviour that already exists, so its cases pin it down and must pass without production code changes. FR-SECRET-016 and FR-SECRET-017 are proven by tests that read the documents.

Use cases: UC-SECRET-007, UC-SECRET-008.

| TC | Covers | Level |
|---|---|---|
| TC-001 | FR-SECRET-015, UC-SECRET-008 | integration |
| TC-002 | FR-SECRET-015, UC-SECRET-008 | integration |
| TC-003 | FR-SECRET-015, FR-SECRET-014, UC-SECRET-008, UC-SECRET-007 | integration |
| TC-004 | FR-SECRET-015, FR-SECRET-014, UC-SECRET-007 | integration |
| TC-005 | FR-SECRET-016 | unit |
| TC-006 | FR-SECRET-017 | unit |
| TC-007 | FR-SECRET-016, FR-SECRET-017 | unit |

## TC-001 Claude token padded with long whitespace is accepted
- Covers: FR-SECRET-015; UC-SECRET-008
- Level: integration (real SQLite, real handlers via `httptest`, Claude verification stubbed to accept)
- Given: no Claude token saved.
- When: `PUT /api/v1/settings` with `claudeToken.value` = 2000 spaces + a valid 100-character token + 2000 spaces.
- Then: status 200; no `400` "too long"; the stub received exactly the 100-character token (no whitespace); a following `GET` reports the token as saved.
- Corner cases: leading and trailing whitespace of tabs and line breaks give the same result.

## TC-002 Trimmed token over 1024 characters is rejected
- Covers: FR-SECRET-015; UC-SECRET-008
- Level: integration
- Given: a saved Claude token T.
- When: saving a value of 5 spaces + 1025 `a` + 5 spaces; then a value of 1024 `a` (with the Claude stub accepting).
- Then: the first answers `400` with the "too long" error, Claude is not called and T is unchanged; the second is accepted (boundary 1024).
- Corner cases: boundary 1024 and 1025.

## TC-003 Whitespace-only Claude value of any length is untouched
- Covers: FR-SECRET-015, FR-SECRET-014; UC-SECRET-008, UC-SECRET-007
- Level: integration
- Given: a saved Claude token T and a revision r.
- When: saving `claudeToken.value` = 5000 spaces.
- Then: status 200; Claude is not called; T and its hint are unchanged on `GET`.
- Corner cases: tabs and line breaks only; empty-token case (nothing saved) stays unsaved.

## TC-004 LeBoncoin 8192 limit stays on the raw input
- Covers: FR-SECRET-015, FR-SECRET-014; UC-SECRET-007
- Level: integration
- Given: a saved session S.
- When: saving the session input as 9000 spaces; then as 9000 spaces + a valid session text.
- Then: the first answers `200` and S is unchanged; the second answers `400 INVALID_SESSION` "too long" (limit applies to the input as pasted) and S is unchanged.

## TC-005 API contract states the trimmed-value rule
- Covers: FR-SECRET-016
- Level: unit (Go test reading `API_SPECIFICATION.md`)
- Given: the "Save settings" section of `API_SPECIFICATION.md`.
- When: the `claudeToken.value` description is read.
- Then: it contains "the 1024-character limit applies to the trimmed value" and "never makes it too long"; the whole file does not contain "applies only to a value that is not whitespace only".

## TC-006 Technical specification states the two rules separately
- Covers: FR-SECRET-017
- Level: unit (Go test reading `doc/specifications/settings-secret-masking/technical.md`)
- Given: the "Long whitespace-only input (issue #286)" section.
- When: its API paragraph is read.
- Then: it does not contain "the 8192 / 1024-character limits apply only to input that is not whitespace only"; it contains an 8192 rule for input that is not whitespace only and a 1024 rule that applies to the trimmed value, with "never makes the token too long".

## TC-007 No other limit wording regresses
- Covers: FR-SECRET-016, FR-SECRET-017
- Level: unit
- Given: both documents.
- When: searched for "1024".
- Then: every remaining mention of the Claude limit in the two documents is still present (1024 and the "trimmed" wording appear in each), and the LeBoncoin 8192 wording in `API_SPECIFICATION.md` is unchanged.
