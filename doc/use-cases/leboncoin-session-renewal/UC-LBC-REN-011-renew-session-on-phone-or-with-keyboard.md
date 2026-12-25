# UC-LBC-REN-011 — Renew the session on a phone or with keyboard and assistive technology

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser, screen reader
**Trigger:** The operator renews from a phone (360 px reference, 320 px minimum) or without a mouse.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-014, FR-LBC-REN-003

## Preconditions

- Settings shows the session warning and "Renew session".

## Main flow

1. The operator reaches "Renew session" by keyboard or touch. Its accessible name names the LeBoncoin session.
2. The operator starts the renewal. The progress is stated in text and announced to assistive technology.
3. On a phone, the operator reaches every part of the LeBoncoin page inside the view and taps, drags and types in it. The application page does not scroll horizontally.
4. The operator completes the verification (UC-LBC-REN-001).
5. The success is stated in text and announced.

## Alternatives and errors

- **Cancel:** "Cancel" is reachable by keyboard and its accessible name names the LeBoncoin session (UC-LBC-REN-004).
- **Failure:** each failure message is stated in text and announced (UC-LBC-REN-006).
- **LeBoncoin's own verification is not accessible:** outside the application's control; the operator can cancel and paste a session (UC-LBC-REN-012).

## Postconditions

- Same as UC-LBC-REN-001, with no horizontal scrolling of the application page at 360 px and 320 px.
