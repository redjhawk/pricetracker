# UC-LBC-REN-006 — A renewal fails

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser, LeBoncoin
**Trigger:** The renewal cannot complete for a reason other than cancellation.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-011

## Preconditions

- The operator chose "Renew session".

## Main flow

1. The renewal fails for one of these causes: the server browser cannot start on the server; LeBoncoin cannot be reached; the server browser stopped unexpectedly or the connection with it was lost; the session could not be saved.
2. The server ends the server browser, saves nothing and keeps the stored session unchanged.
3. The application shows one message naming the cause and the next action: the operator can try again, or paste a session in Settings (for example obtained with the desktop helper).
4. The failure is announced to assistive technology.
5. Reopening Settings shows the previous hint and warning and the "Renew session" action.

## Alternatives and errors

- **Time limit reached:** its own message, see UC-LBC-REN-005.
- **Each cause has its own message;** none claims that the session was renewed.

## Postconditions

- The stored session, its hint and its warning are unchanged.
