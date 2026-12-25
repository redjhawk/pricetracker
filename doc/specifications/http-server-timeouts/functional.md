# Functional specification: HTTP server read and write timeouts

Status: implemented (issue #411); wording of the request read limit aligned with the contract (issue #439, FR-HTTP-TMO-014)
Owner: functional specification agent
User decision/reference: GitHub issue #411 ("HTTP server: add read and write timeouts"), which carries issue #273 and the review follow-ups #307, #308, #335 and #336 of its first attempt (PR #306, closed without merging).

## Purpose and scope

The PriceFollower server limits only the time a client may take to send its request headers (5 s) and to stay idle between requests (60 s). A client that sends its request body very slowly, or reads the response very slowly or not at all, keeps its connection and the server's resources without limit, and the size of the request headers is limited only by the default of the server library (1 MiB). The user asks for a time limit on reading the request (15 s after its headers were received), a time limit on sending the response (60 s, as saving Settings waits up to 20 s for the Claude token verification) and a smaller header size limit, without breaking any existing operation.

Actors: any HTTP client of the PriceFollower server: the operator's browser (and in protected mode every logged-in user and the administrator), the reverse proxy, and a slow or malicious client.

Included: every request served by the PriceFollower server (frontend pages and files, API routes, session renewal frames), in open and protected mode, in production and in development mode; the documents of this change named by FR-HTTP-TMO-010 to 014.

Excluded: the 5 s header time limit and the 60 s idle limit, kept as today; the request body size limits of each route (`413 REQUEST_TOO_LARGE`), unchanged; the frontend development server of development mode; the reverse proxy's own limits; outgoing requests of the server (Amazon, LeBoncoin, Claude), whose time limits are unchanged; any new screen, message or setting.

Terms (see the [glossary](../../GLOSSARY.md)):

- **Request read limit:** 15 s, counted from the moment the request headers were received, within which the server must have received the rest of the request (its body); the headers themselves must arrive within the 5 s header time limit, so a whole request is bounded by about 20 s.
- **Response write limit:** 60 s, the time within which the server must have sent a whole response, counted from the moment the request headers were received.
- **Header size limit:** the largest request header block the server accepts.

## Requirements

| ID | Trigger / precondition | Required behavior | Observable acceptance criteria |
| --- | --- | --- | --- |
| FR-HTTP-TMO-001 | A client sends the headers of a request to an endpoint that reads a request body (for example `POST /api/v1/items`, `PUT /api/v1/settings`, `POST /api/v1/auth/login`) in time, but its body is not completely received within the request read limit. | The request is not carried out: no data changes, the client receives no success response, and the server closes the connection. | A client that sends a valid add-item body one byte per second has its connection closed by the server between 15 s and 20 s after starting the request; no item is added. The same holds for a Settings save (settings unchanged) and a login (no session created, the attempt not counted as a failed login). |
| FR-HTTP-TMO-002 | A client sends the headers of a request to an endpoint that reads no request body (for example `GET /api/v1/items`) in time, then keeps sending data slowly. | The request is carried out and its response is sent; the server may then close the connection. | The client receives the normal response of the endpoint; the connection does not stay open beyond 20 s after the request started. |
| FR-HTTP-TMO-003 | A client sends its request in time but does not read the response, or reads it so slowly that it is not completely sent within the response write limit. | The server stops sending the response and closes the connection. | A client that stops reading a response too large to fit in the connection buffers sees the server stop sending and close the connection between 59 s and 65 s after the request was received, never before 59 s. |
| FR-HTTP-TMO-004 | A request whose header block is larger than the header size limit. | The request is refused with `431 Request Header Fields Too Large` and not carried out. The header size limit is smaller than 1 MiB and accepts header blocks of at least 16 KiB. | A request carrying a 1 MiB header is answered `431` and has no effect; a request to `GET /api/v1/items` carrying 16 KiB of headers is answered as usual. |
| FR-HTTP-TMO-005 | A client that sends its request and reads its response at normal speed uses any existing page or operation. | Every existing operation works as before: no response of the server needs longer than the response write limit, and no request body allowed by a route's size limit needs longer than the request read limit on a normal connection. | Saving Settings with a Claude token whose verification takes 20 s gives the same result as before (`200`, or `502 CLAUDE_UNREACHABLE` when Claude does not answer within 20 s); a login that waits while 3 other password checks are waiting (the most that still waits, FR-LOGIN-LIM-*), a session renewal start, its frames and input, adding an item with a 1 MiB body, and the tracked-items and details pages with about 100 items all succeed as before. |
| FR-HTTP-TMO-006 | The request header time limit (5 s) and the idle limit (60 s). | Both are kept as today. | A client that does not complete its request headers within 5 s has its connection closed; an idle kept-alive connection is closed after 60 s. |
| FR-HTTP-TMO-007 | The limits are reached in development mode. | The PriceFollower server applies the same limits in development mode as in production. | FR-HTTP-TMO-001, 003 and 004 hold against the server started in development mode. |
| FR-HTTP-TMO-008 | A limit is reached by one client. | Only that client's connection is affected: the server keeps running and other clients' requests are served normally. | While one client is cut off by FR-HTTP-TMO-001 or 003, another client's `GET /api/v1/items` is answered normally, and the server is still running afterwards. |
| FR-HTTP-TMO-009 | The API contract. | `API_SPECIFICATION.md` states the request read limit, the response write limit, the header size limit with its value, the `431` refusal, and that a request cut off by a time limit has no effect. | The conventions of `API_SPECIFICATION.md` describe FR-HTTP-TMO-001 to 004. |
| FR-HTTP-TMO-010 | Follow-up #336: the implementation ends the handling of a request when its body arrives after the request read limit by aborting the handler. | The source comment of that mechanism states that the request body must be read on the goroutine serving the request, because an abort raised on another goroutine would stop the whole server instead of closing one connection. | The comment of the mechanism holds that statement. When the implementation uses no such abort, this requirement does not apply. |
| FR-HTTP-TMO-011 | Follow-up #335: the use case of a slow request body. | Its postconditions are scoped to the main flow, an endpoint that reads a request body: "the connection is closed, the request was not handled and no data changed"; its alternative for an endpoint without a request body keeps "the request is handled and its response sent". | The use case's postconditions do not state without qualification that no request was handled. |
| FR-HTTP-TMO-012 | Follow-up #308: the technical specification describes how the long timing tests run. | It describes the mechanism the tests actually use; when they start subtests from goroutines (for example a `runConcurrently` helper) rather than with `t.Parallel()`, it says so and why (the `GOMAXPROCS` limit of `t.Parallel` would queue the long waits). | The technical specification names no mechanism the tests do not use. |
| FR-HTTP-TMO-013 | Follow-up #307: the test case and the technical specification row of the slow reader (FR-HTTP-TMO-003). | They state no client receive buffer setting that the test does not make; when the test keeps the default buffers, they explain that the loopback connection buffers are much smaller than the response, so the server's writes block. The test case's expected result gives the [59 s, 65 s] tolerance of FR-HTTP-TMO-003. | The test case and the technical row match the test; the test case's Then line holds "between 59 s and 65 s". |
| FR-HTTP-TMO-014 | Issue #439 (review finding R2-01 on #437): the documents that define the request read limit. | The glossary entry, the term of this specification and step 3 of UC-HTTP-TMO-001 state, as `API_SPECIFICATION.md` does, that the 15 s request read limit is counted from the moment the request headers were received, and none of them states that it is counted from the start of the request or that it bounds the whole request (headers and body) to 15 s. The behaviour of the server is unchanged. | Each of the three documents says "counted from the moment the request headers were received" (or the same meaning) for the request read limit; none holds "counted from the start of the request". |

## States and corner cases

- The limits do not depend on the path, method, mode or user; they are the same for API routes, frontend files and session renewal frames.
- A request cut off by the request read limit is not a failed login (FR-LOGIN-LIM-*), not a collection and not a Settings change.
- A request cut off by the response write limit may already have been carried out (the response is cut, not the operation); the client sees an incomplete response or a closed connection.
- Long work stays asynchronous as today (collections, AI reviews, session renewal) and is followed by polling; no endpoint keeps a response open beyond the response write limit (see [ADR 0002](../../adr/0002-no-response-beyond-the-write-limit.md)).
- No new loading, empty or error state; the interface shows no new message.

## Acceptance criteria summary

- A request body not received within 15 s is not carried out and its connection is closed; an endpoint without a body still answers (FR-HTTP-TMO-001, 002).
- A response not sent within 60 s is cut off between 59 s and 65 s (FR-HTTP-TMO-003).
- Oversized headers are refused with `431`; the header size limit is between 16 KiB and 1 MiB (FR-HTTP-TMO-004).
- Every existing operation, including a 20 s Claude token verification, works as before; the 5 s header and 60 s idle limits are kept; development mode applies the same limits; one cut-off client affects no other (FR-HTTP-TMO-005 to 008).
- `API_SPECIFICATION.md` documents the limits (FR-HTTP-TMO-009).
- The follow-ups of PR #306 are applied to the new code and documents where they fit (FR-HTTP-TMO-010 to 013).
- The glossary, this specification and UC-HTTP-TMO-001 count the request read limit from the received request headers, as the contract does (FR-HTTP-TMO-014).

## Open questions

None. The issue gives the two time limits; the exact header size limit is a technical choice bounded by FR-HTTP-TMO-004.
