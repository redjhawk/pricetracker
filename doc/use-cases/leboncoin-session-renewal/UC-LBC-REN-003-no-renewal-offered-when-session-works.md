# UC-LBC-REN-003 — No renewal is offered while the session works

**Primary actor:** Operator
**Supporting systems:** Settings modal
**Trigger:** The operator opens Settings when the saved session shows no failure.
**Origin:** Issue #419: the renewal is offered only on failure.
**Covers:** FR-LBC-REN-001

## Preconditions

- Settings are loaded.
- One of the following holds: no session is saved; a session is saved but not yet used; or the latest session-assisted attempt was accepted.

## Main flow

1. The operator opens Settings.
2. The LeBonCoin session entry shows its hint (or none) and no session warning.
3. No "Renew session" action is shown anywhere in Settings.
4. The operator can still paste a session as before (UC-LBC-REN-012).

## Alternatives and errors

- **A later check is rejected, or LeBoncoin expires or revokes the session:** the warning appears and, with it, the "Renew session" action (UC-LBC-REN-001).
- **A renewed session is rejected later:** the warning and the action appear again.

## Postconditions

- Settings offers the renewal only next to the rejected, failed, expired or revoked warning.
