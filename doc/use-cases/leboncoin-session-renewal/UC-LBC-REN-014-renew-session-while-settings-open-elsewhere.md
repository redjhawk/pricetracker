# UC-LBC-REN-014 — Save in a Settings modal opened before a renewal

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser
**Trigger:** A renewal saves a session while another Settings modal, opened earlier, is still open.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-007

## Preconditions

- The operator has a Settings modal open in one tab, showing the session hint as of opening.
- A renewal started from another tab or device succeeds.

## Main flow

1. The renewal saves the new session (UC-LBC-REN-001).
2. In the older modal, the operator replaces or removes the session and saves.
3. The older modal shows the "session changed" warning (FR-LBC-SET-017), as for any change since opening.
4. The operator follows it as in UC-SECRET-005; the value saved last is kept.

## Alternatives and errors

- **The older modal saves only the Claude token:** the renewed session and the token are both kept; the renewal never changed the token.

## Postconditions

- The stored session is the value saved last; the Claude token is as the operator last saved it.
