# UC-AMZ-BRET-007 — Read the FR-39 summary in the specification index without taking the `response` field for a browser need

**Primary actor:** Reader of the specification index (owner, maintainer or operator)
**Supporting systems:** `doc/FUNCTIONAL_SPECIFICATIONS.md`, installation documentation
**Trigger:** The reader looks up what FR-39 requires of the installation documentation for Amazon browser retrieval.
**Origin:** Issue #381 (review comment R1-03 on #379): the FR-39 row listed the `response` field of the failure log line among the server's browser needs. Issue #449: the last postcondition is aligned with FR-AMZ-BRET-012 (the documentation test is allowed outside `doc/`).
**Covers:** FR-AMZ-BRET-010, FR-AMZ-BRET-011, FR-AMZ-BRET-012, FR-AMZ-BRET-013, FR-AMZ-BRET-014

## Preconditions

- The specification index (`doc/FUNCTIONAL_SPECIFICATIONS.md`) has a functional requirements table with an FR-39 row of priority `Must`.

## Main flow

1. The reader opens the functional requirements table of the specification index and finds the FR-39 row.
2. The row says that the installation documentation lists the server's browser needs, including setting `PRICEFOLLOWER_BROWSER_PATH` to Google Chrome when a Chromium snap is installed (issue #226).
3. The same row then says, as a separate item, that the documentation shows the `response` field of the failure log line (issue #210).
4. The reader understands that the browser needs (FR-AMZ-BRET-006, FR-AMZ-BRET-008) and the documented `response` field (FR-AMZ-BRET-009) are two separate documentation requirements.
5. The reader follows the link `FR-AMZ-BRET-*` to the subject specification for the full requirements.

## Alternatives and errors

- **The reader only needs the browser setup:** steps 1–2 are enough; the `response` field is not part of what the operator must install or set.
- **The reader checks the change:** the FR-39 row is the only changed line of `doc/FUNCTIONAL_SPECIFICATIONS.md`; the other rows, section 5.6b and the Subject specifications table keep their text.

## Postconditions

- The FR-39 row contains `(issue #226), and shows the` and not `(issue #226) and the`; its priority is still `Must`.
- The text of FR-AMZ-BRET-001 to 009 and the installation documentation are unchanged.
- The application's behaviour and log lines are unchanged; outside `doc/`, the change's diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`.
