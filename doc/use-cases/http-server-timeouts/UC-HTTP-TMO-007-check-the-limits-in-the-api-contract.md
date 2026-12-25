# UC-HTTP-TMO-007 — Check the connection limits in the API contract

**Primary actor:** Operator, or a developer writing a client for the API
**Supporting systems:** `API_SPECIFICATION.md`, PriceFollower server
**Trigger:** The operator or developer wants to know how long the server lets a request or response take, or why a connection was closed.
**Origin:** Issue #411.
**Covers:** FR-HTTP-TMO-009, FR-HTTP-TMO-007

## Preconditions

- `API_SPECIFICATION.md` is available.

## Main flow

1. The reader opens the conventions of `API_SPECIFICATION.md`.
2. They find the request read limit (15 s), the response write limit (60 s) and the header size limit with its value (FR-HTTP-TMO-009).
3. They find that a request with oversized headers is refused with `431 Request Header Fields Too Large`.
4. They find that a request cut off by a time limit has no effect and its connection is closed.
5. They adapt their client: it sends its body within 15 s and reads its response within 60 s.

## Alternatives and errors

- **Development mode:** the same limits apply to the server started in development mode; the contract states no difference (FR-HTTP-TMO-007).
- **Connection closed without a response:** the reader knows from the contract that the request was not carried out when the body was not received within 15 s, and that a response cut off by the write limit may belong to an operation already carried out.

## Postconditions

- The reader knows the limits; nothing in the application changed.
