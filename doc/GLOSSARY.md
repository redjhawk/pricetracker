# Glossary

- **LeBoncoin session**: the value of LeBoncoin's `datadome` cookie saved for a user (or the shared one in open mode) and sent by LeBoncoin collection. Avoid: login, credentials, LeBoncoin token, session file.
- **Session renewal**: the operator obtaining a new LeBoncoin session from **Settings › Renew session** through the server browser (issue #419). Avoid: capture (the desktop helper's term), login, refresh, re-authentication.
- **Automatic session renewal**: LeBoncoin replacing the saved `datadome` value on a verified collection response (FR-LBC-COL-014); the operator does nothing. Never call it just "renewal" where the session renewal could be meant.
- **Server browser**: the browser that runs on the PriceFollower server during a session renewal and is displayed inside the application for the operator to use. Avoid: remote browser, embedded browser, headless browser, Amazon browser (the browser used for Amazon checks).
- **Desktop helper**: `scripts/capture-leboncoin-session.mjs`, run on the operator's computer, which prints a `datadome=<value>` line to paste into Settings (FR-LBC-CAP-*). Avoid: capture script, session tool.
