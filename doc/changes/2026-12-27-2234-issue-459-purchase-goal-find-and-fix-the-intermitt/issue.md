# Issue #459 Purchase goal: find and fix the intermittent failure of e2e test TC-015

**Problem:** The e2e test "TC-015 a stored over-limit goal is shown in full and invalid; No goal or another goal enables Save goal" (`tests/leboncoin-purchase-goal.spec.ts`, issue #412) fails intermittently. It failed once in the `suite` check of PR #458 ([job](https://github.com/redjhawk/pricetracker/actions/runs/52116661996/job/161151739617)), which changes only agent factory files, and passed when the same check was run again. It also passed on PRs #450 and #456. An intermittent failure can block the merge of unrelated pull requests.

**What was seen:** At the end of the test, the stored over-limit goal is selected again after "Office", and "Goal text" is filled at once with `word word`. The field then stayed invalid for the 5 seconds of the assertion:

```
Error: expect(locator).not.toHaveAttribute(expected) failed
Locator:  getByRole('textbox', { name: 'Goal text', exact: true })
Expected: not "true"
Received: "true"
  at expectWithinLimit (tests/leboncoin-purchase-goal.spec.ts:877)
  at tests/leboncoin-purchase-goal.spec.ts:1058
```

The cause is not known. One possibility to check, not confirmed: the selection is applied after the text is typed and puts the stored goal back, either through a late drop-down event (`onStateChange` in `src/components/PurchaseGoalChoice.tsx`) or because the test types before the selection has been applied.

**Requested work:**
- Find the cause, and say in the pull request whether it is in the application or only in the test.
- If the application can replace text typed after choosing a goal, fix it: the typed text must stay. Cover it with a test that fails without the fix.
- If only the test is at fault, make it wait for the state it depends on. Do not add fixed delays or retries, and do not weaken what TC-015 checks.
- Check the other tests of the file that choose a goal and type straight after it for the same problem.

**Acceptance:** TC-015 passes in 50 consecutive runs (`npx playwright test tests/leboncoin-purchase-goal.spec.ts -g "TC-015" --repeat-each=50`), and the purchase goal otherwise behaves as before.


## Comments by trusted authors

