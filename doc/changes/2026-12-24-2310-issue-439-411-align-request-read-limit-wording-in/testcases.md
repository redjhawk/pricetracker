# Test cases: issue #439 (request read limit wording)

The change is wording only; server behaviour is unchanged. The cases are checks of the documents by a Node script test (`scripts/*.test.mjs`, level: unit) that reads the files, plus one existing integration case that keeps the behaviour the wording describes.

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-001 | FR-HTTP-TMO-014 | unit (script test) | Given `doc/GLOSSARY.md`, when the request read limit entry is read, then it contains "15 s" and the phrase "counted from the moment the request headers were received" (or the same meaning: after the headers), and does not contain "counted from the start of the request". | Entry exists once; the 5 s header limit stays described separately. |
| TC-002 | FR-HTTP-TMO-014 | unit (script test) | Given `doc/specifications/http-server-timeouts/functional.md`, when the request read limit term is read, then it states the 15 s is counted from the moment the headers were received and does not contain "counted from the start of the request". | The FR-HTTP-TMO-014 row itself quotes the old phrase and is excluded from the check. |
| TC-003 | FR-HTTP-TMO-014, UC-HTTP-TMO-001 | unit (script test) | Given `doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-slow-client-request-is-dropped.md`, when step 3 is read, then it counts the 15 s from the received headers and does not say "counted from the start of the request" or that the whole request is bounded to 15 s. | Other steps and the alternatives are unchanged. |
| TC-004 | FR-HTTP-TMO-014 | unit (script test) | Given the three documents and `API_SPECIFICATION.md` line about the read limit, when all are read, then none of the three states a 15 s bound on the whole request (headers and body), consistent with the contract (body 15 s after headers, about 20 s in total). | Case-insensitive match; wording variants such as "whole request". |
| TC-005 | FR-HTTP-TMO-014 | integration | Given the existing Go integration test TS-HTTP-TMO-001 (real handlers, `httptest`), when it runs unchanged, then a body stalled after received headers is cut after about 15 s. | Proves behaviour is unchanged by this documentation change. |

No end-to-end case: there is no user interface flow.
