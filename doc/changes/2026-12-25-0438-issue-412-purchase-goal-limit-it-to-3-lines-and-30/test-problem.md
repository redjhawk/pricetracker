# Test problem: existing test still sends a goal above the limit

Test: `TestAmazonItemAIReview_TC005_AddSavesGoalAndStartsNoReview` in `internal/httpapi/amazon_item_ai_review_test.go` (lines 210-230).

The test adds Amazon item `B01234567A` with a goal of 250 paragraphs joined by `"\n\n"` (about 10 000 characters, about 500 lines) and expects `201 Created` and the full goal stored.

Issue #412 forbids this: FR-PURCHASE-GOAL-010/-012 and API_SPECIFICATION.md "Purchase goal limit (issue #412)" say `POST /api/v1/items` with a goal above 3 lines or 300 characters gets `400 INVALID_PURCHASE_GOAL`, for Amazon and LeBoncoin items. The technical specification (`doc/specifications/leboncoin-purchase-goal/technical.md`, "Tests") asks the tests stage to update existing tests that send long goals; this one was not updated.

Failure with the implementation:

```text
--- FAIL: TestAmazonItemAIReview_TC005_AddSavesGoalAndStartsNoReview (0.19s)
    amazon_item_ai_review_test.go:224: add B01234567A: 400 {"error":{"code":"INVALID_PURCHASE_GOAL","message":"The purchase goal must have at most 3 lines and 300 characters."}}
```

Suggested fix: use a goal within the limit that still checks trimming, e.g. 3 lines `"A gift for my nephew, who loves music."` joined by `"\n"`, sent as `"  " + goal + " \n"`, and expect `goal`. Optionally add an over-limit case expecting `400 INVALID_PURCHASE_GOAL` (already covered by `internal/httpapi/purchase_goal_limit_test.go`).

Every other Go test of this change passes (`internal/service`, `internal/httpapi` limit tests, TC-019, TC-024, TC-025). `npm run build` passes.
