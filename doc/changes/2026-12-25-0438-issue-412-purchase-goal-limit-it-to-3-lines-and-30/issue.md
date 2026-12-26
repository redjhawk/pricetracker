# Issue #412 Purchase goal: limit it to 3 lines and 300 characters, and clean up its code and tests

Limit the purchase goal to 3 lines and 300 characters (issue #271), and clean up the purchase goal code and tests that the review of issue #304 left (each section keeps the original issue's text).

## From #271: Purchase goal: limit it to 3 lines and 300 characters

**Problem:** A LeBoncoin item's purchase goal has no length rule: only the request body cap of 1 MB applies (`maxGoalBodyBytes` in `internal/httpapi/purchase_goal.go`), and the whole goal is sent to Claude in every AI review of the item.

**Requested behaviour:** A purchase goal has at most 3 lines and at most 300 characters. This applies when adding an item (`POST /api/v1/items`) and when changing the goal (`PUT /api/v1/items/{id}/purchase-goal`).
- The backend refuses a longer goal with a validation error; update `API_SPECIFICATION.md`.
- The Add item and purchase goal fields show the limit and do not let the user save a longer goal.
- Goals already saved that are longer stay as they are until the user edits them.


## From #332: Remove the hand-copied goal comparator from the client

**Problem:** `baseLetters` and the three-step comparator are duplicated in `internal/service/purchase_goal.go:14-35` and `src/purchaseGoalChoice.ts:33-58`.

**Suggested work:** Make `withGoal` (`src/purchaseGoalChoice.ts:61`) append without sorting, or use `localeCompare` with `sensitivity: "base"`; update the `withGoal` / TS-GOAL-CHOICE-006 text in `doc/specifications/purchase-goal-choice/technical.md` (line 85).

From review comment R2-04 on #327 (`doc/todo/issue-304-r2-04.md`).

## From #330: Add accent-aware order test for existing purchase goals

**Problem:** `compareGoals` (`internal/service/purchase_goal.go:28`, client mirror `src/purchaseGoalChoice.ts:53` used by `withGoal`) has no accent test; a regression to byte order would pass.

**Suggested work:** Add a TC-001 corner case and a Go integration test in `internal/service/purchase_goal_choice_test.go`: goals "zoom", "écran", "dessin", "ecran", "Œuvre", "ordinateur" are listed as "dessin", "ecran", "écran", "ordinateur", "Œuvre", "zoom". Add a `withGoal` unit test with the same inputs.

From review comment R2-02 on #327 (`doc/todo/issue-304-r2-02.md`).

## From #331: E2e test: goal typed in free-text mode survives the drop-down appearing

**Problem:** No test covers `src/components/PurchaseGoalChoice.tsx:50` (typing under "No goal" in free-text mode becomes "New goal").

**Suggested work:** In `tests/purchase-goal-choice.spec.ts`, mock an item without a goal and an empty `GET /api/v1/purchase-goals`, type "Office", make the polled `GET /api/v1/items/:id` return a goal set elsewhere, then assert the drop-down shows "New goal", the field still reads "Office", and Save goal sends `purchaseGoal: "Office"`.

From review comment R2-03 on #327 (`doc/todo/issue-304-r2-03.md`).

## From #328: Deduplicate purchase goal list loading in usePurchaseGoals

**Problem:** `usePurchaseGoals` in `src/purchaseGoalChoice.ts` (effect at lines 52-61 and `reload` at lines 63-69) repeats the `listPurchaseGoals().then(...)` call and the `latest.current === request` stale-answer check.

**Suggested work:** Extract one internal `load(setFailedOnError: boolean)` helper and use it in both the effect and `reload`, so the stale-answer rule lives in a single place. Keep the current behaviour: a failed initial load sets `failed`, and a failed reload keeps the current state.

From review comment R1-03 on #327 (`doc/todo/issue-304-r1-03.md`).



## Comments by trusted authors

### redjhawk at 2026-12-25T19:12:34Z

The failing checks came from master, not from this change: the race job timed out on full-cost password hashing and a test helper had a data race. Fixed by #451; the pull request branch is updated from master and its checks are running again. Resume the merge.

### redjhawk at 2026-12-26T23:05:31Z

Conflicts with master resolved on ai-dev/issue-412 (dba2aa4): the goal choice requirements of this issue are now FR-GOAL-CHOICE-023 to 029 and TS-GOAL-CHOICE-016 to 021. Resume at the merge stage.

