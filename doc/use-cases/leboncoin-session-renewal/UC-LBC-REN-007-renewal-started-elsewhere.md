# UC-LBC-REN-007 — Start a renewal from another tab or device

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser
**Trigger:** The operator starts a renewal while an earlier renewal of the same user is still running.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-012

## Preconditions

- The operator has a renewal running in one tab or device.
- Settings in another tab or device shows the "Renew session" action.

## Main flow

1. The operator chooses "Renew session" in the second tab or device.
2. The server ends the earlier server browser; the earlier renewal saves nothing.
3. The earlier view says that a renewal was started elsewhere.
4. The second view shows the progress indicator, then LeBoncoin, as in UC-LBC-REN-001.

## Alternatives and errors

- **Another user starts a renewal:** it is independent and ends nobody's renewal (UC-LBC-REN-008).

## Postconditions

- The user has at most one renewal running.
