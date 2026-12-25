# Blocking review findings (round 1)

## R1-01 [standards] `src/purchaseGoalChoice.ts:38`

AGENTS.md: refactoring must stay in its own commit/PR, and the factory rule says to keep the change to what the issue asks. The hunk replaces the server-mirroring compareGoals/baseLetters sort with an Intl.Collator-based comesAfter/withGoal insertion. This has nothing to do with the goal limit and changes behaviour (collation now depends on ICU, and the old code mirrored the Go compareGoals on purpose). Revert it, or split it into its own change.

Triage: The diff replaces the server-mirroring compareGoals/baseLetters sort with an Intl.Collator insertion in withGoal, an unrelated behaviour change (ICU collation differs from the Go order, e.g. ß/æ handling) mixed into the goal-limit change.

## R1-02 [standards] `src/purchaseGoalChoice.ts:59`

Same scope rule: the usePurchaseGoals rewrite (shared load(setFailedOnError) with a boolean flag parameter, reload via load(false)) is an unrelated refactor of the hook. The boolean flag parameter is also a readability smell. Revert it or move it to a separate change.

Triage: The usePurchaseGoals rewrite into load(setFailedOnError) is a refactor unrelated to the goal limit; AGENTS.md requires refactoring in its own change.

## R1-03 [standards] `src/components/AddItemModal.tsx:30`

`submitting ||` in the submit() guard is not needed for the limit. Only the `overLimit` guard belongs to this change; the double-submit guard is an unrelated behaviour change.

Triage: The added `submitting ||` guard in submit() is a double-submit behaviour change the issue does not ask for; only the overLimit guard belongs here.

