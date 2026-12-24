# UC-LBC-REN-002 — Renew the session when LeBoncoin shows no verification

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser, LeBoncoin
**Trigger:** The operator starts a renewal and LeBoncoin trusts the server's network.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-002, FR-LBC-REN-006, FR-LBC-REN-007

## Preconditions

- Settings shows the session warning and "Renew session" (UC-LBC-REN-001, steps 1–2).

## Main flow

1. The operator chooses "Renew session".
2. The application shows a progress indicator while the server browser starts.
3. LeBoncoin shows its normal content at once, with no verification, and gives the server browser a `datadome` cookie.
4. Without any operator action or confirmation, the server saves the cookie's value as the operator's LeBoncoin session and ends the server browser.
5. The application shows the "LeBoncoin session renewed" confirmation.

## Alternatives and errors

- **Cookie given but a challenge or block page shown:** nothing is saved (UC-LBC-REN-010).
- **Saving fails:** see UC-LBC-REN-006.

## Postconditions

- The operator's session is renewed, as after UC-LBC-REN-001.
