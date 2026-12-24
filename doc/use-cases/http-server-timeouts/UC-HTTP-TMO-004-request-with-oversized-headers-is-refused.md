# UC-HTTP-TMO-004 — A request with oversized headers is refused

**Primary actor:** Client (browser, script or malicious client)
**Supporting systems:** PriceFollower server
**Trigger:** A client sends a request whose header block is larger than the header size limit.
**Origin:** Issues #273 and #411.
**Covers:** FR-HTTP-TMO-004, FR-HTTP-TMO-007, FR-HTTP-TMO-008

## Preconditions

- The server is running, in open or protected mode, in production or in development mode.

## Main flow

1. The client sends a request, for example `GET /api/v1/items`, with a 1 MiB header block.
2. The server refuses the request with `431 Request Header Fields Too Large` (FR-HTTP-TMO-004).
3. The request is not carried out.
4. Other clients' requests are answered normally (FR-HTTP-TMO-008).

## Alternatives and errors

- **Large but accepted headers:** a `GET /api/v1/items` request carrying 16 KiB of headers is answered as usual (FR-HTTP-TMO-004); the limit is between 16 KiB and 1 MiB.
- **Development mode:** the server started in development mode refuses the same requests (FR-HTTP-TMO-007).
- **Refusal on any route:** the limit does not depend on the path, method or user; a frontend file request and an API request are refused in the same way.

## Postconditions

- The oversized request had no effect.
- The server is still running and other clients are unaffected.
