# Follow-ups of #370

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-02 Problem:** `itemDetailsExpected` in `internal/httpapi/main_spec_amazon_review_docs_test.go

**Problem:** `itemDetailsExpected` in `internal/httpapi/main_spec_amazon_review_docs_test.go:20` pins a whole paragraph; TC-002 compares with `!=`.

**Suggested work:** assert the 5.6a link is present and 'will too' / 'once issue #305' are absent instead.

## R1-03 Problem:** TC-005 (`internal/httpapi/main_spec_amazon_review_docs_test.go:122`) pins all n

**Problem:** TC-005 (`internal/httpapi/main_spec_amazon_review_docs_test.go:122`) pins all non-goal bullets verbatim.

**Suggested work:** keep only the check that no bullet mentions Amazon AI reviews or issue #305.

## R1-04 Drop stale-status assertion in TC-009 of Amazon review docs test

AI request: https://github.com/redjhawk/pricetracker/issues/443
Issue: https://github.com/redjhawk/pricetracker/issues/444

**Problem:** `internal/httpapi/main_spec_amazon_review_docs_test.go:183` (TC-009) requires the row to keep saying 'FR-CLT-SET-014 specified (issue #305)'.

**Suggested work:** remove the assertion or reduce it to a check that does not freeze the row's status.

**If left as is:** When another issue implements FR-CLT-SET-014 and updates the Claude token settings status row correctly, TC-009 fails and blocks that change.

## R1-05 Problem:** TC-010/TC-011 in `internal/httpapi/main_spec_amazon_review_docs_test.go:205` ar

**Problem:** TC-010/TC-011 in `internal/httpapi/main_spec_amazon_review_docs_test.go:205` are named for properties they do not check (e.g. APIContractUnchanged).

**Suggested work:** rename them to what they assert, or drop them.

## R1-06 Problem:** `githubSlug` (`internal/httpapi/main_spec_amazon_review_docs_test.go:29`) compi

**Problem:** `githubSlug` (`internal/httpapi/main_spec_amazon_review_docs_test.go:29`) compiles its regexp per call; single-use constants at lines 12-21.

**Suggested work:** hoist the regexp to a package var and inline single-use constants.

## R2-01 TC-011 in `testcases.md:17` and TC-370-011 in `technical.md` say 'no new test'. Reword the

TC-011 in `testcases.md:17` and TC-370-011 in `technical.md` say 'no new test'. Reword them to mention the added `internal/httpapi/main_spec_amazon_review_docs_test.go`.
