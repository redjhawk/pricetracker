# Follow-ups of #412

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-04 Compute `const tooLong = !isGoalWithinLimit(value.text)` once (or share the limit props) i

Compute `const tooLong = !isGoalWithinLimit(value.text)` once (or share the limit props) in `src/components/PurchaseGoalChoice.tsx` around line 47.

## R1-05 Consider documenting the whitespace set and the 3-line/300-character limits in the technic

Consider documenting the whitespace set and the 3-line/300-character limits in the technical specification, or exposing the limits from the server, to avoid drift (`src/purchaseGoalLimit.ts:9`).
