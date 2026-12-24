# UC-LBC-REN-008 — Renew one's own session in protected mode

**Primary actor:** Operator (logged-in regular user)
**Supporting systems:** Settings modal, server browser
**Trigger:** User A renews the session while user B also uses the application.
**Origin:** Issue #419: in protected mode the captured session belongs to the logged-in user.
**Covers:** FR-LBC-REN-012

## Preconditions

- Protected mode. Users A and B are logged in. A's Settings shows the session warning and "Renew session".

## Main flow

1. A chooses "Renew session" and completes the renewal (UC-LBC-REN-001).
2. The server saves the obtained session as A's session only.
3. B's session, hint and warning are unchanged.
4. B cannot see or act on A's server browser.

## Alternatives and errors

- **Open mode:** the renewal saves the shared session.
- **Both renew at once:** the renewals are independent; neither ends the other.
- **The administrator:** has no Settings and no renewal.

## Postconditions

- Only A's session changed.
