# UC-LBC-REN-009 — Leave the page during a renewal

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser
**Trigger:** The view disappears without the operator choosing "Cancel".
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-009, FR-LBC-REN-008

## Preconditions

- A renewal is running and the server browser is displayed.

## Main flow

1. The operator closes the view, leaves the page, closes the browser tab, or logs out.
2. The server detects that nobody views the server browser.
3. Within the bounded time set in the technical design, the server ends the server browser and saves nothing.
4. The operator reopens Settings: the hint, warning and "Renew session" action are as before the renewal.

## Alternatives and errors

- **Session obtained before the view disappeared:** it was already saved (UC-LBC-REN-001, step 7).

## Postconditions

- No server browser of that renewal is left running and no data of it remains on the server.
