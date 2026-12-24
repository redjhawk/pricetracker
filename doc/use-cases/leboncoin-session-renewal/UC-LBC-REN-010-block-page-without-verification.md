# UC-LBC-REN-010 — LeBoncoin shows a block page without a verification

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser, LeBoncoin
**Trigger:** LeBoncoin blocks the server browser and offers nothing to complete.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-006, FR-LBC-REN-004, FR-LBC-REN-010

## Preconditions

- A renewal is running.

## Main flow

1. The server browser shows a LeBoncoin block page with no verification to complete. A `datadome` cookie may be present.
2. The application saves nothing and acts on nothing by itself.
3. The operator chooses "Cancel" (UC-LBC-REN-004), or lets the time limit end the renewal (UC-LBC-REN-005).
4. The operator pastes a session obtained otherwise, for example with the desktop helper (UC-LBC-REN-012).

## Alternatives and errors

- **The operator navigates to a LeBoncoin page showing normal content:** the renewal succeeds (UC-LBC-REN-001).

## Postconditions

- The stored session, its hint and its warning are unchanged.
