# Blocking review findings (round 1)

## R1-01 [spec] `API_SPECIFICATION.md:24`

FR-HTTP-TMO-009 asks the contract to state "the header size limit with its value". The contract says: "Header size limit: 32 KiB (32768 bytes, request line included). A request whose header block is larger is refused with `431`". That is not what the server does. net/http reads up to `MaxHeaderBytes + 4096` bytes before it refuses (`initialReadLimitSize` in net/http/server.go, the "bufio slop"). So a header block between 32 KiB and about 36 KiB is accepted, even though the contract says it is refused. FR-HTTP-TMO-004 still holds: 16 KiB is accepted, 1 MiB is refused, and the limit is below 1 MiB. Only the stated value is wrong. No test covers this range: TC-006 sends 1 MiB and TC-007 sends 16 KiB. Suggested fix: change the contract to say that header blocks above about 36 KiB (32 KiB plus the library's 4 KiB read margin) are refused and blocks up to 32 KiB are always accepted, or drop the exact-byte claim. The comment on `maxHeaderBytes` in `internal/httpapi/http_server.go` should give the same meaning.

Triage: FR-HTTP-TMO-009 requires the contract to state the header limit with its value; net/http accepts up to MaxHeaderBytes+4096 bytes, so the stated '32 KiB ... refused with 431' is false for 32-36 KiB. Contract text and the maxHeaderBytes comment must describe the real limit (keep the 'Header size limit: 32 KiB' phrase TC-014 checks).

## R1-02 [spec] `API_SPECIFICATION.md:22`

The contract says: "Request read limit: 15 s, counted from the start of the request. A request ... whose body is not completely received within 15 s is dropped". The glossary and the terms of FR-HTTP-TMO-001 also count from the start of the request. The implementation does not. `abortSlowBodies` in `internal/httpapi/http_server.go` sets a new 15 s read deadline when the headers arrive (technical.md TS-HTTP-TMO-001, step 3). A client that takes 4 s to send its headers can therefore send its body until about 19 s and the request is carried out, while the contract says it is dropped after 15 s. The acceptance window of FR-HTTP-TMO-001 (a close between 15 s and 20 s) is still met, so the behaviour is acceptable. The contract text, which API clients rely on, is not precise. Suggested fix: write that the body must be completely received within 15 s of the received request headers, so a whole request is bounded by 20 s (5 s for headers plus 15 s for the body). The glossary entry should match.

Triage: abortSlowBodies resets a 15 s deadline when headers arrive, so the contract's 'counted from the start of the request' is inaccurate for clients; the contract and glossary must say the body is bounded 15 s after the headers (whole request about 20 s), keeping the 'Request read limit: 15 s' phrase.

