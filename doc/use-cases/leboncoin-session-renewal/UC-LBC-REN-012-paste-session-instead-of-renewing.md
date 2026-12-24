# UC-LBC-REN-012 — Paste a session instead of renewing

**Primary actor:** Operator
**Supporting systems:** Settings modal, desktop helper
**Trigger:** The operator prefers to paste a session, or the renewal did not work.
**Origin:** Issue #419: the manual paste stays.
**Covers:** FR-LBC-REN-013

## Preconditions

- Settings is open, with or without a session warning and "Renew session".

## Main flow

1. The operator obtains a `datadome` value, for example with the desktop helper, or by hand.
2. The operator pastes it into **Settings › LeBonCoin session** and saves.
3. Validation, saving and the effect of the new session are as in FR-LBC-SET-005–007 and FR-SECRET-005.

## Alternatives and errors

- **Remove session:** works as in FR-SECRET-006 with or without a warning shown.
- **Invalid value:** rejected as before.
- **Collection:** keeps sending only the saved `datadome` value and never uses the server browser.

## Postconditions

- The pasted session replaces the stored one, as before this change.
