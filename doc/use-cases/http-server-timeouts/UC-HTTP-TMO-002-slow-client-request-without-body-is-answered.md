# UC-HTTP-TMO-002 — A slow client's request without a body is answered

**Primary actor:** Slow client
**Supporting systems:** PriceFollower server
**Trigger:** A client sends the headers of a request to an endpoint that reads no request body, then keeps sending data slowly.
**Origin:** Issue #411.
**Covers:** FR-HTTP-TMO-002

## Preconditions

- The server is running, in open or protected mode.
- The endpoint reads no request body (for example `GET /api/v1/items`).
- In protected mode the client has a valid session.

## Main flow

1. The client sends the request headers of `GET /api/v1/items` within the header time limit (5 s).
2. The client keeps sending bytes slowly on the connection after the headers.
3. The server carries out the request and sends the normal response of the endpoint (FR-HTTP-TMO-002).
4. The client receives the response.
5. The server closes the connection, at the latest 20 s after the request started.

## Alternatives and errors

- **Client does not read the response:** the response write limit applies, see [UC-HTTP-TMO-003](UC-HTTP-TMO-003-slow-reader-response-is-cut-off.md).
- **Not logged in, protected mode:** the endpoint answers `401` as usual; the response is sent and the connection closed in the same way.

## Postconditions

- The request was handled and its response sent.
- The connection does not stay open beyond 20 s after the request started.
