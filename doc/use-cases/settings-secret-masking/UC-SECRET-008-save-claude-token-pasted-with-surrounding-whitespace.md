# UC-SECRET-008 — Save a Claude token pasted with surrounding whitespace

**Primary actor:** Operator
**Supporting systems:** PriceFollower application, Settings modal, Claude (token verification)
**Trigger:** The operator pastes a Claude token into Settings together with whitespace before or after it (spaces, tabs, line breaks), for example a copy that includes blank lines, and saves.
**Origin:** Issue #288: the 1024-character limit applies to the token without its surrounding whitespace, so that whitespace never makes the token too long. Behaviour already implemented; the use case records it.
**Covers:** FR-SECRET-015, FR-SECRET-005, FR-SECRET-014, FR-CLT-SET-004, FR-CLT-SET-011

## Preconditions

- The operator has a Claude token T saved or none saved.
- Settings is open and loaded, the Claude input empty (UC-SECRET-001).

## Main flow

1. The operator pastes into the Claude input 2000 spaces followed by a valid new token U of at most 1024 characters, and leaves the LeBoncoin input empty.
2. The operator selects Save; Save shows progress while U is verified.
3. Whitespace around U is removed first and the 1024-character limit is applied to U only (FR-SECRET-015): no "too long" message is shown.
4. Claude accepts U; it replaces T (if any) and the rejection warning of T is cleared (FR-SECRET-005, FR-CLT-SET-011).
5. The modal closes and the typed input is discarded.
6. The operator reopens Settings: the Claude input is empty and the hint shows U's last 4 characters.

## Alternatives and errors

- **Trailing or mixed whitespace:** whitespace after the token, or before and after it, is handled the same way as in the main flow (FR-SECRET-015).
- **Token longer than the limit:** the token, without surrounding whitespace, has 1025 characters or more; the save is refused with a "too long" message on the Claude entry, nothing is saved and the input is kept (FR-SECRET-015, FR-CLT-SET-004).
- **Whitespace-only input of any length:** the Claude entry is untouched and no "too long" message is shown, as in UC-SECRET-007 (FR-SECRET-014).
- **Whitespace inside the token:** the save is refused with a message on the entry (FR-CLT-SET-004).
- **Token refused or Claude unreachable:** nothing is saved, the modal stays open with the input and a message on the Claude entry (FR-CLT-SET-011).
- **LeBoncoin session pasted with surrounding whitespace:** not part of this use case; the session's 8192-character limit applies to the input as pasted (FR-SECRET-015, FR-LBC-SET-006).
- **Cancel:** the typed input is discarded; T stays as it was.

## Postconditions

- The Claude token is U without the surrounding whitespace; AI reviews started afterwards use it.
- The LeBoncoin session and its state are unchanged.
