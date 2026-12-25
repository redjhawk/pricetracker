# UC-LBC-REN-005 — A renewal reaches its time limit

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser
**Trigger:** The operator does not obtain a usable session within the renewal's time limit.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-010, FR-LBC-REN-011

## Preconditions

- A renewal is running. The time limit is set in the technical design and is at least 5 minutes.

## Main flow

1. The view shows the time left while the operator works.
2. The time limit is reached without a usable `datadome` cookie, for example because the verification was left unsolved.
3. The server ends the server browser and saves nothing.
4. The application shows a message that the time limit was reached and that the operator can start a renewal again, or paste a session in Settings (for example obtained with the desktop helper).
5. Settings shows the same hint and warning as before and the "Renew session" action.

## Alternatives and errors

- **Operator acts near the limit:** a session obtained before the limit is saved (UC-LBC-REN-001); only a renewal still without a usable cookie at the limit ends this way.

## Postconditions

- The stored session, its hint and its warning are unchanged. The message does not claim a renewal.
