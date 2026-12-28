# Follow-ups of #459

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-02 Problem:** `src/components/PurchaseGoalChoice.tsx:40-41` reads `typed.current` during rend

**Problem:** `src/components/PurchaseGoalChoice.tsx:40-41` reads `typed.current` during render (`typedAtRender`), against React's ref rules, with two similar names.

**Suggested work:** replace with a version counter bumped in the textarea onChange, or add a comment explaining why the render-time read is safe.

## R1-03 Problem:** nested ternary in `select` (`src/components/PurchaseGoalChoice.tsx:68`).

**Problem:** nested ternary in `select` (`src/components/PurchaseGoalChoice.tsx:68`).

**Suggested work:** extract `replacementText(option)` and use `typedSince?.text ?? replacementText(option)`.

## R1-04 Problem:** `pickAndType` in `tests/leboncoin-purchase-goal.spec.ts:245` drives the DOM by

**Problem:** `pickAndType` in `tests/leboncoin-purchase-goal.spec.ts:245` drives the DOM by hand without explaining why.

**Suggested work:** add a comment saying a real `fill` cannot land in the same task as the click, and reuse the `goalText` locator where possible.

## R1-05 Problem:** `internal/docs/goal_459_docs_test.go` greps spec sources and counts `waitForTim

**Problem:** `internal/docs/goal_459_docs_test.go` greps spec sources and counts `waitForTimeout` with a fixed baseline (3) that breaks on unrelated test changes.

**Suggested work:** consider a lint rule or scope the check to the #459 tests only.
