# Blocking review findings about the tests (round 1)

## R1-03 [spec] `tests/leboncoin-session-settings.spec.ts:1435`

TC-023 lists the corner case "Leaving the page sends cancel" (FR-LBC-REN-009: "leaves the page, closes the browser tab"; TS-LBC-REN-006: "the page cancels with fetch(keepalive) on pagehide"). The TC-023 e2e tests cover only the Cancel button and closing the Settings modal, which use the unmount path. No test dispatches pagehide or navigates away during a running renewal, so a broken or removed pagehide listener in SessionRenewal.tsx would not be detected. Suggested fix: add a case that starts a running renewal, then navigates the page away (page.goto to another route, or dispatches a pagehide event) and expects api.renewal.cancels to reach 1.

Triage: TC-023 lists 'Leaving the page sends cancel', but no e2e test navigates away or dispatches pagehide during a running renewal, so the pagehide keepalive cancel is unproven.

