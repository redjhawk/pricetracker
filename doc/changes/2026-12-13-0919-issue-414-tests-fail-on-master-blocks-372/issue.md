# Issue #414 Tests fail on master (blocks #372)

The whole test suite must pass on `master`, and today it fails. This blocks the agent factory on #372: its developer reported the failures and the factory reproduced them on `master` at af9f8e0.

Fix the code or the tests on `master` so that the whole suite passes (gofmt -l ., go vet ./..., go test ./..., node --test scripts/*.test.mjs, npm run build, npx playwright test), keeping the behaviour that the functional specifications define.

## Output on master

~~~
  ✓  176 [chromium] › tests/responsive-layout.spec.ts:231:5 › 360px › modals (2.6s)
  ✓  177 [chromium] › tests/responsive-layout.spec.ts:262:3 › 700px list on both tabs (916ms)
  ✓  178 [chromium] › tests/responsive-layout.spec.ts:273:3 › QA-F001 700px tables do not scroll inside and keep Status and actions on screen (806ms)
  ✓  179 [chromium] › tests/responsive-layout.spec.ts:291:3 › 700px admin page (690ms)
  ✓  180 [chromium] › tests/responsive-layout.spec.ts:262:3 › 800px list on both tabs (902ms)
  ✓  181 [chromium] › tests/responsive-layout.spec.ts:273:3 › QA-F001 800px tables do not scroll inside and keep Status and actions on screen (790ms)
  ✓  182 [chromium] › tests/responsive-layout.spec.ts:291:3 › 800px admin page (684ms)
  ✓  183 [chromium] › tests/responsive-layout.spec.ts:262:3 › 1000px list on both tabs (941ms)
  ✓  184 [chromium] › tests/responsive-layout.spec.ts:273:3 › QA-F001 1000px tables do not scroll inside and keep Status and actions on screen (801ms)
  ✓  185 [chromium] › tests/responsive-layout.spec.ts:291:3 › 1000px admin page (834ms)
  ✓  186 [chromium] › tests/responsive-layout.spec.ts:300:1 › resize keeps the tab, search text and modal input (898ms)
  ✓  187 [chromium] › tests/responsive-layout.spec.ts:318:1 › desktop keeps the tracked table header row (690ms)
  ✓  188 [chromium] › tests/responsive-layout.spec.ts:343:3 › 320px tracked-items list spans the full width (945ms)
  ✓  189 [chromium] › tests/responsive-layout.spec.ts:343:3 › 360px tracked-items list spans the full width (1.0s)
  ✓  190 [chromium] › tests/responsive-layout.spec.ts:586:1 › TC-001 tracked-item cards run edge to edge (3.4s)
  ✓  191 [chromium] › tests/responsive-layout.spec.ts:605:1 › TC-002 card content stays inset and readable (3.4s)
  ✓  192 [chromium] › tests/responsive-layout.spec.ts:644:1 › TC-003 card layout and full width switch together at 1056px (1.6s)
  ✓  193 [chromium] › tests/responsive-layout.spec.ts:680:1 › TC-004 no-match message inside the full-width list (1.7s)
  ✓  194 [chromium] › tests/responsive-layout.spec.ts:709:1 › TC-005 card values side by side (951ms)
  ✓  195 [chromium] › tests/responsive-layout.spec.ts:750:1 › TC-006 phone card values in reading and focus order (1.5s)
  ✓  196 [chromium] › tests/responsive-layout.spec.ts:823:1 › TC-007 elements above the list use the full width (1.4s)
  ✓  197 [chromium] › tests/responsive-layout.spec.ts:873:3 › TC-008 tracked items empty state uses the full width (899ms)
  ✓  198 [chromium] › tests/responsive-layout.spec.ts:873:3 › TC-008 tracked items loading state uses the full width (850ms)
  ✓  199 [chromium] › tests/responsive-layout.spec.ts:873:3 › TC-008 tracked items error state uses the full width (883ms)
  ✓  200 [chromium] › tests/responsive-layout.spec.ts:889:1 › TC-009 item details use the full width (4.3s)
  ✓  201 [chromium] › tests/responsive-layout.spec.ts:940:1 › TC-009 item details loading state uses the full width (747ms)
  ✓  202 [chromium] › tests/responsive-layout.spec.ts:955:1 › TC-009 item details error state uses the full width (743ms)
  ✓  203 [chromium] › tests/responsive-layout.spec.ts:967:1 › TC-010 administrator users list edge to edge (1.4s)
  ✓  204 [chromium] › tests/responsive-layout.spec.ts:1003:1 › TC-010 administrator long username wraps inside its card at 320px (768ms)
  ✓  205 [chromium] › tests/responsive-layout.spec.ts:1026:1 › TC-011 login page uses the full width (1.1s)
  ✓  206 [chromium] › tests/responsive-layout.spec.ts:1057:1 › TC-012 desktop tracked items layout unchanged (1.5s)
  ✓  207 [chromium] › tests/responsive-layout.spec.ts:1084:1 › TC-012 desktop item details layout unchanged (2.7s)
  ✓  208 [chromium] › tests/responsive-layout.spec.ts:1102:1 › TC-012 desktop administrator page layout unchanged (866ms)
  ✓  209 [chromium] › tests/responsive-layout.spec.ts:1121:1 › TC-012 desktop login page layout unchanged (816ms)
  ✓  210 [chromium] › tests/responsive-layout.spec.ts:1180:1 › TC-013 header and modals unchanged below desktop (5.0s)
  ✓  211 [chromium] › tests/responsive-layout.spec.ts:1205:1 › TC-013 administrator header and Add user modal unchanged below desktop (1.7s)
  ✓  212 [chromium] › tests/responsive-layout.spec.ts:1218:1 › TC-013 Information modal with a long username at 400px (1.3s)
  ✓  213 [chromium] › tests/responsive-layout.spec.ts:1251:1 › TC-014 (#266) login screen shows the locked message (800ms)
  ✓  214 [chromium] › tests/responsive-layout.spec.ts:1285:1 › TC-015 (#266) login screen shows the busy message, then a retry logs in (1.2s)


  1) [chromium] › tests/leboncoin-session-settings.spec.ts:905:1 › QA-SET-F01: focus enters and stays in the dialog while loading, loaded and on error

    Error: expect(locator).toBeFocused() failed

    Locator:  getByRole('button', { name: 'Application menu', exact: true })
    Expected: focused
    Received: inactive
    Timeout:  5000ms

    Call log:
      - Expect "toBeFocused" getByRole('button', { name: 'Application menu', exact: true }) with timeout 5000ms
      - waiting for getByRole('button', { name: 'Application menu', exact: true })
        14 × locator resolved to <button type="button" aria-haspopup="true" aria-expanded="false" aria-labelledby="tooltip-_r_3_" class="app-menu cds--overflow-menu cds--overflow-menu--lg cds--layout--size-lg cds--btn cds--btn--lg cds--layout--size-lg cds--btn--ghost cds--btn--icon-only">…</button>
           - unexpected value "inactive"


      917 |   await expectTabbingStaysInDialog(page);
      918 |   await page.keyboard.press("Escape");
    > 919 |   await expect(menuTrigger(page)).toBeFocused();
          |                                   ^
      920 |   api.getError = true;
      921 |   await menuTrigger(page).press("Enter");
      922 |   await page.keyboard.press("ArrowDown");
        at /tmp/tmp.p2eySStdro/tests/leboncoin-session-settings.spec.ts:919:35

    Error Context: test-results/leboncoin-session-settings-8ff79-loading-loaded-and-on-error-chromium/error-context.md

    attachment #2: trace (application/zip) ─────────────────────────────────────────────────────────
    test-results/leboncoin-session-settings-8ff79-loading-loaded-and-on-error-chromium/trace.zip
    Usage:

        npx playwright show-trace test-results/leboncoin-session-settings-8ff79-loading-loaded-and-on-error-chromium/trace.zip

    ────────────────────────────────────────────────────────────────────────────────────────────────

  1 failed
    [chromium] › tests/leboncoin-session-settings.spec.ts:905:1 › QA-SET-F01: focus enters and stays in the dialog while loading, loaded and on error
  1 skipped
  212 passed (6.1m)
~~~

## Report of the developer of #372

Category: base-branch

## Failing test (not in tests.lock)

`tests/leboncoin-session-settings.spec.ts:905` — "QA-SET-F01: focus enters and stays in the dialog while loading, loaded and on error"

```
Error: expect(locator).toBeFocused() failed
Locator:  getByRole('button', { name: 'Application menu', exact: true })
Expected: focused
Received: inactive
  > 919 |   await expect(menuTrigger(page)).toBeFocused();
```

After Escape closes the Settings modal, focus does not return to the Application menu trigger. It failed in the green gate of attempt 1. In this attempt, `npx playwright test tests/leboncoin-session-settings.spec.ts --repeat-each=3` failed it 2 times out of 3, and every other test in the file passed.

## Why this change cannot cause it

- `git diff --stat master...HEAD` touches only `doc/` files and `internal/amazon/customer_rating_test.go` (7 added lines in a Go unit test case). Nothing under `src/`, `web/`, `tests/` or the Playwright config changes.
- `playwright.config.ts` serves the frontend from `src/` with the Vite dev server (`npm run dev:web`). The code under test is therefore exactly the code on `master`.
- The issue asks for no production change (see `no-tests.md`).

This change's own checks pass: `go test ./internal/amazon/` passes and `gofmt -l .` reports nothing. The requirement status lines (FR-TEST-HYG-144–147) are already marked `implemented` in `doc/specifications/test-suite-hygiene/functional.md` and `doc/FUNCTIONAL_SPECIFICATIONS.md`.

_Opened by the agent factory. When this issue is closed, the supervisor resumes #372._

## Comments by trusted authors

### redjhawk at 2026-12-23T21:47:28Z

The security scan failure was the tool, not this change: govulncheck was built with the system Go 1.24. Fixed on master by #422 (scan pinned to the go.mod toolchain, Go 1.26.12 for the net/http advisories) and #423 (Amazon browser tests on machines with Google Chrome). Resume the merge.

