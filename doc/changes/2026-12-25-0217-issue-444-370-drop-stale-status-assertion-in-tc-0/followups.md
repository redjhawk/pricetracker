# Follow-ups of #444

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Problem:** `TestMainSpecAmazonReview_TC012_NoClaudeRowStatusCheck` (`internal/httpapi/main

**Problem:** `TestMainSpecAmazonReview_TC012_NoClaudeRowStatusCheck` (`internal/httpapi/main_spec_amazon_review_docs_test.go:253`) reads the test file's own source and greps for phrases; the `"FR-CLT-SET-014 " + "implemented"` split exists only to dodge it.

**Suggested work:** drop TC012 and rely on TC013's behavioural check.

## R1-02 Problem:** `internal/httpapi/main_spec_amazon_review_docs_test.go:276` uses the subtest na

**Problem:** `internal/httpapi/main_spec_amazon_review_docs_test.go:276` uses the subtest name as control flow.

**Suggested work:** add a table field (e.g. `needsClaudeSpecified bool`) or only build the modified case when the phrase is present.
