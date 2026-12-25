# Fault injection for issue #370 tests

Tests: `internal/httpapi/main_spec_amazon_review_docs_test.go`.

- TC-001 to TC-007 fail on the base branch on assertions (old heading, paragraph, FR-43 row, non-goal bullet, old anchor, section 15 row): real red.
- TC-008, TC-009, TC-010, TC-011 check text already on the base branch, so they pass before the change. TC-008 and TC-009 were proven by temporary edits, then reverted (no doc file differs from the base branch):
  - TC-008: `Status: implemented (issue #305);` changed to `specified` in `functional.md` → `TestMainSpecAmazonReview_TC008_FunctionalStatusLine` failed ("status line does not contain \"implemented (issue #305)\"").
  - TC-009: `FR-CLT-SET-014 specified (issue #305)` changed to `implemented` in the main spec → `TestMainSpecAmazonReview_TC009_ClaudeTokenRowUnchanged` failed.
- TC-010 (diff) and TC-011 (existing suites) are guard tests on unchanged sections of `technical.md` and `API_SPECIFICATION.md`; the diff and the full suites are checked by the development stage and the pipeline.
