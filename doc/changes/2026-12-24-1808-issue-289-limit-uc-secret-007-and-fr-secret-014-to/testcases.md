# Test cases for issue #289

Documentation-only change: FR-SECRET-014 and UC-SECRET-007 state that the LeBoncoin limit (8192) applies to the input as pasted and the Claude limit (1024) applies after trimming. The cases prove the stated behaviour through the public API; they need no production change.

| Requirement / use case | Cases |
|---|---|
| FR-SECRET-014 | TC-001, TC-002, TC-003, TC-004 |
| UC-SECRET-007 | TC-001, TC-002, TC-003, TC-004 |

## TC-001 LeBoncoin input over 8192 with surrounding spaces is refused
- Level: integration
- Covers: FR-SECRET-014, FR-LBC-SET-006; UC-SECRET-007 (alternative "LeBoncoin input too long and not whitespace only")
- Given: a real database holding saved session S, and a LeBoncoin input of 4100 spaces, a valid session value, 4100 spaces (raw length over 8192).
- When: `PUT /api/v1/settings` with that input and S's revision.
- Then: `400 INVALID_SESSION` with a "too long" message; reading settings back shows S unchanged with the same revision.
- Corner: the valid value alone would be accepted; refusal comes from the raw length.

## TC-002 Claude input of 2000 spaces plus a short token is not refused
- Level: integration
- Covers: FR-SECRET-014, FR-CLT-SET-004, FR-CLT-SET-011; UC-SECRET-007 (alternative "Claude input with surrounding whitespace")
- Given: saved token T, a fake Claude verifier that accepts the token `sk-new`.
- When: `PUT /api/v1/settings` with the Claude input made of 2000 spaces followed by `sk-new`.
- Then: the response is success (no "too long" error); the verifier was called once with `sk-new` (trimmed); reading settings back shows the token hint of `sk-new` instead of T's.
- Corner: variant where the verifier rejects the token: the error is the verification error, not "too long", and T is unchanged.

## TC-003 Claude trimmed token over 1024 is refused
- Level: integration
- Covers: FR-SECRET-014, FR-CLT-SET-004; UC-SECRET-007
- Given: saved token T.
- When: save with 10 spaces followed by a 1025-character token.
- Then: a "too long" error is returned, the verifier is not called, T is unchanged.
- Corner: boundary: 2000 spaces followed by a 1024-character token is not refused as too long (verifier called once).

## TC-004 Whitespace-only inputs of any length stay untouched
- Level: integration
- Covers: FR-SECRET-014, FR-SECRET-004; UC-SECRET-007 (main flow, long whitespace-only Claude input)
- Given: saved session S and token T.
- When: save with 9000 spaces for LeBoncoin and 2000 spaces for Claude (with tabs and line breaks in a second run).
- Then: success, no error, S and T hints and revisions unchanged, no verifier call.
- Corner: regression guard for the behaviour that the wording change must not alter.
