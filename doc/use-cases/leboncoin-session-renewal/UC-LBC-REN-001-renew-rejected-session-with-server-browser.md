# UC-LBC-REN-001 — Renew a rejected session with the server browser

**Primary actor:** Operator
**Supporting systems:** Settings modal, server browser, LeBoncoin
**Trigger:** Settings shows the warning that the saved LeBoncoin session was rejected, failed, expired or revoked, and the operator wants a working session.
**Origin:** Issue #419.
**Covers:** FR-LBC-REN-001, FR-LBC-REN-002, FR-LBC-REN-003, FR-LBC-REN-004, FR-LBC-REN-005, FR-LBC-REN-006, FR-LBC-REN-007, FR-LBC-REN-008

## Preconditions

- The operator is logged in (protected mode) or the application is in open mode.
- A LeBoncoin session is saved and Settings shows the warning of FR-LBC-SET-014 or FR-LBC-SET-015.

## Main flow

1. The operator opens Settings. Next to the warning, the LeBonCoin session entry shows "Renew session" and a short text saying that it opens LeBoncoin in a browser running on the server, where the operator completes any verification, and that the new session is saved automatically.
2. The operator chooses "Renew session".
3. The application starts a server browser on the server and shows a progress indicator. No new tab or window opens.
4. The server browser shows a LeBoncoin France page or LeBoncoin's verification page inside the application, with the instructions, the time left and "Cancel".
5. The operator completes the verification by clicking, holding, dragging or typing in the displayed page. The view shows the page responding to each action.
6. LeBoncoin displays its normal content and gives the server browser a `datadome` cookie.
7. The server saves that cookie's value as the operator's LeBoncoin session, ends the server browser, and keeps no other cookie, page content, history or browser data.
8. The view is replaced by a "LeBoncoin session renewed" confirmation.
9. The operator reopens Settings: the entry shows the hint of the new session, with no warning and no "Renew session" action. The Claude token entry is unchanged.
10. The next scheduled or manual LeBoncoin check sends the new value. The renewal itself started no price check.

## Alternatives and errors

- **Link leading outside LeBoncoin (FR-LBC-REN-005):** at step 5, the operator follows a link, redirect or new window to another site. It is not opened and the view stays on LeBoncoin. The view has no address entry. A file offered for download is refused and never saved on the server.
- **No operator action (FR-LBC-REN-004):** a displayed verification stays unsolved; the application never solves, clicks, fills or submits it, and shows no username or password field. The renewal ends at the time limit (UC-LBC-REN-005).
- **Token typed in the Claude entry before starting (FR-LBC-REN-002):** it is not saved by the renewal.
- **Challenge still displayed (FR-LBC-REN-006):** a `datadome` cookie present while a verification challenge or block page is shown does not count and nothing is saved.
- **Navigation inside LeBoncoin:** any LeBoncoin page showing normal content with a `datadome` cookie ends the renewal with success.
- **Warning disappears meanwhile:** the renewal continues and saves on success.
- **Stored session changed during the renewal:** the renewal still saves its value on success; the value saved last is kept.
- **Cancellation, time limit and failures:** see UC-LBC-REN-004, UC-LBC-REN-005, UC-LBC-REN-006.

## Postconditions

- The operator's LeBoncoin session is the value obtained in the server browser, without warning.
- No data of the server browser is kept other than the saved session; no response or log line contains its value.
- A later renewal starts with no cookie or data of an earlier one.
