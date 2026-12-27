# Blocking review findings about the tests (round 1)

## R1-01 [spec] `tests/leboncoin-purchase-goal.spec.ts:1283`

TC-002 corner case 'pasted text (fill) rather than key-by-key typing' and FR-GOAL-CHOICE-030 ('text they then type or paste ... stays, however soon after the selection they start'). This test clicks the option and then calls `goalText(dialog).fill(...)` as two separate Playwright actions, so the late downshift selection callback has already run before the fill lands (the technical specification says the window is a few milliseconds and that a deterministic test must click and fire the input in the same task). It would pass without the fix in `PurchaseGoalChoice.tsx`, so it does not prove the paste corner case. Suggested fix: use `pickAndType` here too (it already sets the whole value in one input event, which is what a paste does), or drop this test and note in the TC-002 test that `pickAndType` covers the paste case.

Triage: tests/leboncoin-purchase-goal.spec.ts:1287-1289 clicks the option and fills in separate Playwright actions, so the late selection callback has already run; the test passes without the fix and does not prove the paste corner case of TC-002 / FR-GOAL-CHOICE-030.

