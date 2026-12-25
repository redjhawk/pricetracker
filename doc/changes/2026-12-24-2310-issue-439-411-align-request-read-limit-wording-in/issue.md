# Issue #439 [#411] Align request read limit wording in glossary, spec and use case with the contract

**Problem:** `doc/GLOSSARY.md:9` defines the request read limit as 15 s for the whole request (headers and body); `doc/specifications/http-server-timeouts/functional.md:19` and UC-HTTP-TMO-001 step 3 say "counted from the start of the request". The contract (`API_SPECIFICATION.md:22`) and TS-HTTP-TMO-001 say the body is bounded 15 s after the headers (whole request about 20 s with the 5 s header limit).

**Work:** Reword the glossary entry, functional.md line 19 and UC-HTTP-TMO-001 step 3 to match the contract.

**If left as is:** The glossary term for the request read limit contradicts API_SPECIFICATION.md, so future specs and agents using the glossary will describe or test a 15 s whole-request bound that the server does not enforce.

Part of #438. From review finding R2-01 on #437 (`doc/changes/2026-12-24-1944-issue-411-http-server-add-read-and-write-timeouts/followups.md`).

## Comments by trusted authors

