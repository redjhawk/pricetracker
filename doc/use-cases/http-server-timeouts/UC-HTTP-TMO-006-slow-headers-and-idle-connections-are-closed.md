# UC-HTTP-TMO-006 — Slow headers and idle connections are still closed

**Primary actor:** Slow client
**Supporting systems:** PriceFollower server
**Trigger:** A client does not complete its request headers in time, or leaves a kept-alive connection idle.
**Origin:** Issue #411.
**Covers:** FR-HTTP-TMO-006

## Preconditions

- The server is running.

## Main flow

1. The client opens a connection and sends the beginning of a request, but does not complete the headers.
2. The header time limit (5 s) passes.
3. The server closes the connection (FR-HTTP-TMO-006).

## Alternatives and errors

- **Idle kept-alive connection:** the client completes a request, reads the response, and sends nothing more. The server closes the connection after 60 s of idleness (FR-HTTP-TMO-006).
- **Request in progress:** the idle limit does not apply while a request is being read or answered; the request read and response write limits apply then (see [UC-HTTP-TMO-001](UC-HTTP-TMO-001-slow-client-request-is-dropped.md), [UC-HTTP-TMO-003](UC-HTTP-TMO-003-slow-reader-response-is-cut-off.md)).

## Postconditions

- The connection is closed; both limits behave as before this change.
