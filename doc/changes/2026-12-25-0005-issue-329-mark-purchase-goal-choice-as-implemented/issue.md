# Issue #329 Mark purchase goal choice as implemented in the functional specifications index

**Problem:** The feature index row for "Purchase goal choice" in `doc/FUNCTIONAL_SPECIFICATIONS.md` (line 346) still says `specified (issue #304)`, while the feature is implemented. FR-GOAL-CHOICE-011, the read-only goal on shared items, is pending sharing (TC-014).

**Suggested work:** Change the status to `implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014)`, matching the other implemented rows.

From review comment R1-04 on #327 (`doc/todo/issue-304-r1-04.md`).

## Comments by trusted authors

### redjhawk at 2026-12-25T19:12:31Z

The failing checks came from master, not from this change: the race job timed out on full-cost password hashing and a test helper had a data race. Fixed by #451; the pull request branch is updated from master and its checks are running again. Resume the merge.

