# UC-GOAL-CHOICE-011 — Run the purchase goal e2e tests with a stable result

**Primary actor:** Maintainer (developer or reviewer merging pull requests)
**Supporting systems:** Playwright e2e suite (`tests/leboncoin-purchase-goal.spec.ts`), the `suite` check of pull requests, technical specification of the purchase goal choice
**Trigger:** The `suite` check of a pull request runs the e2e tests, among them TC-015.
**Origin:** Issue #459: TC-015 failed once in the `suite` check of PR #458, which changes only agent factory files, and passed when run again.
**Covers:** FR-GOAL-CHOICE-031, FR-GOAL-CHOICE-032, FR-GOAL-CHOICE-033, FR-GOAL-CHOICE-034, FR-GOAL-CHOICE-036

## Preconditions

- The change for issue #459 is merged.

## Main flow

1. The maintainer opens a pull request that does not touch the purchase goal.
2. The `suite` check runs the e2e tests, including TC-015 (FR-GOAL-CHOICE-034).
3. TC-015 passes without a re-run, so the pull request is not blocked by it.
4. To confirm, the maintainer runs `npx playwright test tests/leboncoin-purchase-goal.spec.ts -g "TC-015" --repeat-each=50`: 50 passed, no failed or flaky test (FR-GOAL-CHOICE-034).
5. To understand the earlier failure, the maintainer reads the issue #459 entry in `doc/specifications/purchase-goal-choice/technical.md`. It names the cause and says "application" or "test only", with the sequence of events (FR-GOAL-CHOICE-031).
6. The maintainer reads the tests of `tests/leboncoin-purchase-goal.spec.ts` that select an option and then type (TC-014, TC-015, TC-016 and others). Each enters the text only once the observable state of the selection is reached, or the entry names it as already waiting for it. None uses a fixed delay or a retry (FR-GOAL-CHOICE-032).
7. TC-015 still checks, in the same order, everything it checked before (FR-GOAL-CHOICE-033).

## Alternatives and errors

- **Cause in the application:** the same entry says "application", the application is fixed and a test that fails without the fix covers it (FR-GOAL-CHOICE-030, UC-GOAL-CHOICE-010).
- **Cause in the test only:** the entry says "test only"; the application is unchanged, and the test waits for the state it depends on (FR-GOAL-CHOICE-032).
- **A run of the 50 fails:** the change is not accepted until 50 consecutive runs pass (FR-GOAL-CHOICE-034).
- **Status check:** the status line of `doc/specifications/purchase-goal-choice/functional.md` and the Purchase goal choice row of `doc/FUNCTIONAL_SPECIFICATIONS.md` end with the `implemented (issue #459 ...)` text (FR-GOAL-CHOICE-036).

## Postconditions

- TC-015 is stable and keeps all its assertions; the cause of the failure is documented; the other tests that type right after a selection wait for the state they depend on.
