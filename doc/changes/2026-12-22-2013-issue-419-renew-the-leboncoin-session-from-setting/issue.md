# Issue #419 Renew the LeBoncoin session from Settings with a browser running on the server

## Request

When the saved LeBoncoin session (the `datadome` cookie) stops working, the operator currently has to run the desktop helper `scripts/capture-leboncoin-session.mjs` (or find the cookie by hand) and paste the value into **Settings › LeBonCoin session**. The operator wants to renew the session from the web interface itself.

## Decisions already taken by the operator

- **Mechanism: a browser running on the server.** From Settings, the operator opens a browser that runs on the PriceFollower server and is displayed inside the page. The operator completes any LeBoncoin verification there personally (nothing is solved automatically), and when a usable `datadome` cookie is obtained the server saves it as the operator's LeBoncoin session, with no copy and paste. Because the cookie is obtained from the server's own network, LeBoncoin should accept it better than one captured on a desktop.
- **When it is offered: only on failure.** The link/button to start this appears in Settings only next to the existing warning, i.e. when the latest attempt with the saved session was rejected or failed, or LeBoncoin expired or revoked it.
- **The manual paste stays.** Pasting a value into **LeBonCoin session** keeps working as today, as does the desktop helper.

## Notes

- This is not a LeBoncoin login: the `datadome` cookie proves that a verification challenge was passed. No LeBoncoin credentials are involved.
- In protected mode the captured session belongs to the logged-in user, like the pasted one.
- The page cannot read LeBoncoin's cookie from the browser directly (cross-site), which is why the browser must run on the server.


## Comments by trusted authors

### redjhawk at 2026-12-24T09:41:38Z

Updated ai-dev/issue-419 from master: the conflict with #414 (Escape handler in SettingsModal and the tests appended to leboncoin-session-settings.spec.ts) is resolved by keeping both sides; Escape still closes Settings, which cancels the renewal as TS-LBC-REN-009 says. The Settings and header menu Playwright tests pass (86). Resume the merge.

