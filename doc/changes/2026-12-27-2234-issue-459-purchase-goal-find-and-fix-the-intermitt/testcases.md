# Test cases — issue #459

Sources: [functional specification](../../specifications/purchase-goal-choice/functional.md) (FR-GOAL-CHOICE-030 to 036), use cases UC-GOAL-CHOICE-010 and UC-GOAL-CHOICE-011.

Levels: e2e = Playwright in `tests/leboncoin-purchase-goal.spec.ts` (API mocked like the existing specs); doc = Node script test `scripts/*.test.mjs` reading the documentation files. Case titles in the e2e file start with the TC ID of this catalogue's e2e cases as `#459 TC-NNN` to avoid clashing with the issue #412 `TC-0NN` titles.

The e2e cases that exercise the application fix (TC-001 to TC-004) are written so they fail without the fix when the cause is in the application; if the cause is test only, they still pass and guard the behaviour. They wait for no fixed delay and use no retry or loop.

| ID | FR | UC | Level |
|----|----|----|-------|
| TC-001 | FR-GOAL-CHOICE-030, 035 | UC-GOAL-CHOICE-010 | e2e |
| TC-002 | FR-GOAL-CHOICE-030 | UC-GOAL-CHOICE-010 | e2e |
| TC-003 | FR-GOAL-CHOICE-030 | UC-GOAL-CHOICE-010 | e2e |
| TC-004 | FR-GOAL-CHOICE-030 | UC-GOAL-CHOICE-010 | e2e |
| TC-005 | FR-GOAL-CHOICE-032, 033, 034 | UC-GOAL-CHOICE-011 | e2e |
| TC-006 | FR-GOAL-CHOICE-032 | UC-GOAL-CHOICE-011 | doc |
| TC-007 | FR-GOAL-CHOICE-031, 036 | UC-GOAL-CHOICE-011 | doc |
| TC-008 | FR-GOAL-CHOICE-035 | UC-GOAL-CHOICE-010 | e2e |

## TC-001 Details page: typing right after re-selecting the over-limit goal stays
- Covers: FR-GOAL-CHOICE-030, FR-GOAL-CHOICE-035; UC-GOAL-CHOICE-010
- Given: details page of an item whose stored goal is over the limit; existing goal "Office" offered.
- When: select "Office", select the stored goal, and fill "Goal text" with `word word` immediately, with no wait between.
- Then: the field value is exactly `word word`; it is not `aria-invalid`; the over-limit message is absent; the helper text is visible; **Save goal** is enabled. Clicking it sends a save request whose goal is `word word`.
- Corner cases: typing straight after selection (the race); the field is checked after the UI is idle, so a late selection effect would show as a reverted or invalid field.

## TC-002 Add-item form: existing goal selected, then typing at once
- Covers: FR-GOAL-CHOICE-030; UC-GOAL-CHOICE-010
- Given: add-item form for a LeBoncoin URL with existing goal "Office".
- When: select "Office", fill "Goal text" with `word word` at once.
- Then: field reads `word word`; **Add item** is enabled; the add request body carries goal `word word` (not "Office").
- Corner cases: pasted text (fill) rather than key-by-key typing.

## TC-003 Selecting the already-selected option, then typing
- Covers: FR-GOAL-CHOICE-030; UC-GOAL-CHOICE-010
- Given: details page with goal "Office" selected.
- When: select "Office" again and fill "Goal text" with `word word` at once.
- Then: field reads `word word`; **Save goal** is enabled and the save request carries `word word`.
- Corner cases: repeated action on the same option.

## TC-004 "New goal" then typing at once
- Covers: FR-GOAL-CHOICE-030; UC-GOAL-CHOICE-010
- Given: add-item form (and details page) with existing goals offered.
- When: select "New goal" and fill "Goal text" with `word word` at once.
- Then: field reads `word word`; not invalid; the add/save action is available and carries `word word`.
- Corner cases: empty field after "New goal" must not be refilled or cleared later; a new selection by the operator afterwards still replaces the text (FR-GOAL-CHOICE-014): selecting "Office" then shows "Office".

## TC-005 TC-015 of issue #412 waits for the selection state and keeps its checks
- Covers: FR-GOAL-CHOICE-032, FR-GOAL-CHOICE-033, FR-GOAL-CHOICE-034; UC-GOAL-CHOICE-011
- Given: the existing TC-015 scenario (stored over-limit goal, "Office" offered).
- When: run `npx playwright test tests/leboncoin-purchase-goal.spec.ts -g "TC-015" --repeat-each=50`.
- Then: 50 passed, no failed or flaky. Assertions in the original order are all present: stored goal shown in full and invalid with **Save goal** disabled; "No goal" hides field and message and enables Save goal; stored goal again disables Save goal; "Office" enables it; stored goal again + `word word` gives field not invalid, message absent, helper text shown, Save goal enabled.
- Corner cases: repeated runs (intermittency); where the test needed a wait, it is on an observable state (for example the selected option shown, or the field value), not a delay.

## TC-006 Test-file hygiene: no delays or retries, other tests covered
- Covers: FR-GOAL-CHOICE-032; UC-GOAL-CHOICE-011
- Given: `tests/leboncoin-purchase-goal.spec.ts`, `playwright.config.ts` and the issue #459 entry of `doc/specifications/purchase-goal-choice/technical.md`.
- When: a Node test reads them.
- Then: none contains `waitForTimeout`, `toPass`, `retries` set above 0, or `repeat` added by this change; the technical entry names TC-014 and TC-016 (and any other select-then-type test) as changed or as already waiting for the state.
- Corner cases: the pre-existing text is not flagged (only new additions).

## TC-007 Cause and status documented
- Covers: FR-GOAL-CHOICE-031, FR-GOAL-CHOICE-036; UC-GOAL-CHOICE-011
- Given: the delivered documentation.
- When: a Node test reads `technical.md`, `functional.md` and `doc/FUNCTIONAL_SPECIFICATIONS.md`.
- Then: `technical.md` has an "issue #459" entry containing "application" or "test only" and a sequence of events; the status line of `functional.md` ends with `; FR-GOAL-CHOICE-030–036 implemented (issue #459)`; the Purchase goal choice row of `FUNCTIONAL_SPECIFICATIONS.md` ends with `; FR-GOAL-CHOICE-030–036 implemented (issue #459: text typed in "Goal text" right after choosing a goal stays; TC-015 made stable)`; the `specified` form is gone.
- Corner cases: the pull request description cannot be checked by a test and is reviewed by hand.

## TC-008 No other behaviour change
- Covers: FR-GOAL-CHOICE-035; UC-GOAL-CHOICE-010
- Given: the full suite.
- When: `go test ./...`, `npm run build` and `npx playwright test` run.
- Then: all pass; in particular the issue #304, #373, #329 and #412 goal tests (selection replaces text per FR-GOAL-CHOICE-014, goal list change keeps typed text per UC-GOAL-CHOICE-009, length limit messages) pass unchanged.
- Corner cases: a new operator selection after typing still replaces the text.
