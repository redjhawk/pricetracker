# Locked test problem

## `tests/leboncoin-purchase-goal.spec.ts:1283` "#459 TC-002 add form: pasting right after choosing an existing goal keeps the pasted text"

The test fails in `pickAndType` before it clicks anything:

```
Error: expect(received).toBe(expected)
Expected: true
Received: false
  at pickAndType (tests/leboncoin-purchase-goal.spec.ts:255:17)
  at tests/leboncoin-purchase-goal.spec.ts:1289:5
```

Cause: `pickAndType` looks up the "Goal text" textarea before the click and returns `false` when it is missing ("The field must already be shown", line 240). The test calls it right after `openAddForm`. The add form starts on "No goal", and under "No goal" the form shows no "Goal text" field (specified behaviour of issue #304, unchanged by #459, and true on the base branch). So the field never exists at that point, and no implementation that keeps the specified behaviour can make this test pass.

The fixed code does keep pasted text: the TC-002 typing test at line 1269 passes. It first chooses "Gaming" with `choose`, which shows the field, and then calls `pickAndType`, which sets the whole value in one input event, as a paste does.

Suggested fix: select an option first so the field is shown (for example `await choose(page, addChoice(dialog), "Gaming")` before `pickAndType(page, addChoice(dialog), "Office", "pasted goal text")`), as the line 1269 test does. Or drop this test and note in the line 1269 test that `pickAndType` covers the paste case, since it sets the whole value in one input event.

## State of this run

- `src/components/PurchaseGoalChoice.tsx` holds the fix from bd6c199, as `technical.md` describes it (TS-GOAL-CHOICE-022). It also has the readability change from the R1-03 follow-up (`replacementText` helper, `typedSince?.text ?? replacementText(option)`), and the `technical.md` Frontend bullet is updated to match.
- `npm run build` passes. `npx playwright test tests/leboncoin-purchase-goal.spec.ts`: 96 passed, 1 skipped, 1 failed (the test above).
