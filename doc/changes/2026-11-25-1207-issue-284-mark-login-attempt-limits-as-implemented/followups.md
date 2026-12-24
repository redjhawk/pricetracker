# Follow-ups of #284

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Problem:** the status cell of the login attempt limits row in `doc/FUNCTIONAL_SPECIFICATIO

**Problem:** the status cell of the login attempt limits row in `doc/FUNCTIONAL_SPECIFICATIONS.md` (around line 357) describes the edit itself ("this row says that ... are implemented") instead of the state.

**Suggested work:** shorten it to a plain status, e.g. "implemented (issue #266); FR-LOGIN-LIM-012–014 implemented (issue #284)".
