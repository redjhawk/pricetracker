# UC-LBC-REN-013 — Follow the operator guide to renew the session

**Primary actor:** Operator
**Supporting systems:** Operator guide, installation documentation, Settings modal
**Trigger:** The operator reads the guide to learn how to renew a session that stopped working.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-015

## Preconditions

- The operator has the operator guide and the installation documentation.

## Main flow

1. The operator reads the guide's renewal steps: when Settings shows a warning, choose "Renew session"; a browser runs on the server; the operator completes any verification personally; only the `datadome` cookie is kept.
2. The guide states that LeBoncoin's acceptance of the session and its lifetime are not guaranteed.
3. The guide still describes pasting a session and the desktop helper as alternatives.
4. The operator reads in the installation documentation what the server needs for the renewal.
5. The operator follows the steps in Settings (UC-LBC-REN-001).

## Alternatives and errors

- **The server lacks what the renewal needs:** the renewal fails with its own message (UC-LBC-REN-006).

## Postconditions

- The operator knows how to renew, paste or capture a session, and what the server must provide.
