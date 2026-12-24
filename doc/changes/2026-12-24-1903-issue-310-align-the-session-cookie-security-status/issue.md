# Issue #310 Align the session cookie security status in the functional specifications index

**Problem:** In `doc/FUNCTIONAL_SPECIFICATIONS.md` (line 346), the "Session cookie security" index row says `FR-COOKIE-007–009 specified (issue #293, …)`. But `doc/specifications/session-cookie-security/functional.md:3` and `technical.md:3` mark them implemented. The row also repeats the whole change description, so it is much longer than the other rows.

**Suggested work:** Set the status cell to `FR-COOKIE-001–006 implemented (issue #268); FR-COOKIE-007–009 implemented (issue #293, maintenance, no behaviour change)` and leave the details to `functional.md`. Documentation only, no code change.

From review comment R1-01 on #309 (`doc/todo/issue-293-r1-01.md`).

## Comments by trusted authors

