# UC-HTTP-SEC-005 — Renew the LeBoncoin session with the content security policy in place

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser, LeBoncoin
**Trigger:** The operator starts a session renewal from Settings (UC-LBC-REN-001) while the server sends the content security policy.
**Origin:** Issue #270: the server browser view must keep working under the policy.
**Covers:** FR-HTTP-SEC-001, FR-HTTP-SEC-009

## Preconditions

- The application serves the built frontend.
- The operator is logged in (protected mode) or the application is in open mode.
- A LeBoncoin session is saved and Settings shows a warning with "Renew session".

## Main flow

1. The operator chooses "Renew session". The renewal starts as in UC-LBC-REN-001.
2. The server browser view shows the LeBoncoin page as an image that the application receives from its own server. Each response carries the security headers (FR-HTTP-SEC-001).
3. The operator clicks, drags, holds and types in the view. The page image updates and responds to each action (FR-HTTP-SEC-009).
4. The browser reports no content security policy violation while the view is displayed.
5. The renewal ends as in UC-LBC-REN-001, UC-LBC-REN-004, UC-LBC-REN-005 or UC-LBC-REN-006.

## Alternatives and errors

- **Keyboard and phone input:** typing and touch input reach the server browser as before (UC-LBC-REN-011).
- **Another tab or device started the renewal:** the view shows the running renewal as before (UC-LBC-REN-007).

## Postconditions

- The renewal behaves as it did before the policy: no blocked resource, no new message, no change to what the renewal saves.
