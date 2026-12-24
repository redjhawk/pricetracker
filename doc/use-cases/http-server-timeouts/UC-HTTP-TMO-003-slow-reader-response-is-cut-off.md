# UC-HTTP-TMO-003 — A client that does not read its response is cut off

**Primary actor:** Slow or malicious client
**Supporting systems:** PriceFollower server
**Trigger:** A client sends its request in time, then does not read the response, or reads it so slowly that it is not completely sent within the response write limit.
**Origin:** Issues #273, #307 and #411.
**Covers:** FR-HTTP-TMO-003, FR-HTTP-TMO-007, FR-HTTP-TMO-008, FR-HTTP-TMO-013

## Preconditions

- The server is running, in open or protected mode, in production or in development mode.
- The response is too large to fit in the connection buffers between the server and the client, so that the server's writes block while the client does not read. On a loopback connection the buffers are much smaller than the response.

## Main flow

1. The client sends a complete request within the request read limit.
2. The server starts sending the response.
3. The client stops reading; the connection buffers fill and the server's writes block.
4. Other clients' requests are answered normally during the wait (FR-HTTP-TMO-008).
5. The response write limit (60 s, counted from the moment the request headers were received) passes before the response is completely sent.
6. The server stops sending and closes the connection, between 59 s and 65 s after the request was received, never before 59 s (FR-HTTP-TMO-003).

## Alternatives and errors

- **Slow but steady reader:** a client that reads so slowly that the whole response is not sent within 60 s is cut off in the same way, even if it reads continuously.
- **Operation already carried out:** the request may already have been carried out; the response is cut, not the operation. The client sees an incomplete response or a closed connection.
- **Development mode:** the server started in development mode behaves the same (FR-HTTP-TMO-007).
- **Client reads at normal speed:** the response is sent completely, as before (see [UC-HTTP-TMO-005](UC-HTTP-TMO-005-existing-operations-keep-working.md)).

## Postconditions

- The connection is closed and the client holds at most a partial response.
- The server is still running and other clients are unaffected.
