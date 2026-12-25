# Issue #444 [#370] Drop stale-status assertion in TC-009 of Amazon review docs test

**Problem:** `internal/httpapi/main_spec_amazon_review_docs_test.go:183` (TC-009) requires the row to keep saying 'FR-CLT-SET-014 specified (issue #305)'.

**Suggested work:** remove the assertion or reduce it to a check that does not freeze the row's status.

**If left as is:** When another issue implements FR-CLT-SET-014 and updates the Claude token settings status row correctly, TC-009 fails and blocks that change.

Part of #443. From review finding R1-04 on #442 (`doc/changes/2026-12-25-0100-issue-370-mark-amazon-item-ai-review-305-as-implem/followups.md`).

## Comments by trusted authors

### redjhawk at 2026-12-25T19:12:33Z

The failing checks came from master, not from this change: the race job timed out on full-cost password hashing and a test helper had a data race. Fixed by #451; the pull request branch is updated from master and its checks are running again. Resume the merge.

