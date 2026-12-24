# Follow-ups of #371

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Consider a shared `reloadDetails(id)` helper in `src/App.tsx` (~line 285) used by both the

Consider a shared `reloadDetails(id)` helper in `src/App.tsx` (~line 285) used by both the success and refusal paths.

## R1-02 Align test title naming in `tests/leboncoin-ai-review.spec.ts` (~line 501), e.g. a dedicat

Align test title naming in `tests/leboncoin-ai-review.spec.ts` (~line 501), e.g. a dedicated describe block for issue #371 cases.

## R1-03 In `tests/leboncoin-ai-review.spec.ts` (~line 530), prefer waiting on observable UI state

In `tests/leboncoin-ai-review.spec.ts` (~line 530), prefer waiting on observable UI state over `api.detailsGets` counts where one exists.
