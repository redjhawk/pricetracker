# Red phase notes for issue #371

Tests are written and TC-001–004 fail before the implementation. This file only records TC-005, which guards behaviour already on the base branch (technical specification, "TDD note").

## Location

The technical specification named a new file `tests/ai-review-refused-reload.spec.ts`. The project rules forbid new spec files (only the owner edits `playwright.config.ts` `testMatch`), so the cases are in the listed `tests/leboncoin-ai-review.spec.ts`, titled `issue #371 TC-001` … `TC-005` (the file already holds #305 cases with other TC numbers). `mockAmazonApi` gained `detailsGets`, `reviewReply` and `failDetails`; the existing tests are unchanged and still pass.

## Red run (base branch)

- TC-001, TC-004: fail, no item GET after the refused request.
- TC-002: fail, no-current-price message not shown.
- TC-003: fail, "Configure a Claude token in Settings" not shown.
- TC-005: passes (unchanged success path).

With the designed change applied temporarily to `src/App.tsx` (reload in the `catch`, failure silenced), all five passed. That edit was reverted.

## TC-005 fault injection

Removed `setDetailItem(await getItem(id))` after a successful `requestAiReview` in `handleAiReviewRefresh` (`src/App.tsx`). TC-005 failed: `[aria-live="polite"]` stayed empty instead of "AI review in progress…". The edit was reverted; `src/App.tsx` matches the base branch.
