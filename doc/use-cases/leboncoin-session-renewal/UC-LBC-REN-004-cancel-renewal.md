# UC-LBC-REN-004 — Cancel a renewal

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser
**Trigger:** The operator no longer wants to renew the session.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-009

## Preconditions

- A renewal is running and the server browser is displayed.

## Main flow

1. The operator chooses "Cancel".
2. The server ends the server browser and saves nothing.
3. Settings shows the same hint and warning as before, and the "Renew session" action again.

## Alternatives and errors

- **The view disappears without "Cancel":** the operator closes the view, leaves the page, closes the browser tab, or logs out. The server browser ends within the bounded time set in the technical design, nothing is saved, and no server browser of that renewal is left running afterwards (UC-LBC-REN-009).

## Postconditions

- The stored session, its hint and its warning are unchanged.
- No data of the server browser remains on the server.
