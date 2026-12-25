# UC-HTTP-TMO-001 — A slow client's request with a body is dropped

**Primary actor:** Slow or malicious client
**Supporting systems:** PriceFollower server
**Trigger:** A client sends the headers of a request to an endpoint that reads a request body, then sends the body very slowly or stops sending it.
**Origin:** Issues #273, #335 and #411.
**Covers:** FR-HTTP-TMO-001, FR-HTTP-TMO-007, FR-HTTP-TMO-008, FR-HTTP-TMO-011, FR-HTTP-TMO-014

## Preconditions

- The server is running, in open or protected mode, in production or in development mode.
- The client reaches the server directly or through the reverse proxy.
- The endpoint reads a request body (for example `POST /api/v1/items`, `PUT /api/v1/settings`, `POST /api/v1/auth/login`).

## Main flow

1. The client opens a connection and sends the request headers within the header time limit (5 s), for example a `POST /api/v1/items` with a valid body announced.
2. The client sends the body one byte per second.
3. The request read limit (15 s, counted from the moment the request headers were received) passes before the body is completely received.
4. The server does not carry out the request and sends the client no success response.
5. The server closes the connection, between 15 s and 20 s after the request started (FR-HTTP-TMO-001).
6. Meanwhile, another client's `GET /api/v1/items` is answered normally, and the server keeps running (FR-HTTP-TMO-008).

## Alternatives and errors

- **Settings save:** the settings stay unchanged and no Claude token verification result is stored.
- **Login:** no session is created and the attempt is not counted as a failed login (FR-LOGIN-LIM-*).
- **Endpoint without a request body** (for example `GET /api/v1/items`): the request is handled and its response sent; see [UC-HTTP-TMO-002](UC-HTTP-TMO-002-slow-client-request-without-body-is-answered.md).
- **Development mode:** the server started in development mode behaves the same (FR-HTTP-TMO-007).
- **Body received in time on a normal connection:** the request is handled as before (see [UC-HTTP-TMO-005](UC-HTTP-TMO-005-existing-operations-keep-working.md)).

## Postconditions

- For an endpoint that reads a request body: the connection is closed, the request was not handled and no data changed (FR-HTTP-TMO-011).
- For an endpoint without a request body (alternative above): the request was handled and its response sent.
- The server is still running and other clients are unaffected.
