# UC-HTTP-SEC-006 — Check the security headers of a response

**Primary actor:** Operator, or a security reviewer working for the operator
**Supporting systems:** HTTP client or browser developer tools, reverse proxy (production), PriceFollower application
**Trigger:** The operator wants to confirm which security headers the application sends, or reads the API contract.
**Origin:** Issue #270.
**Covers:** FR-HTTP-SEC-001, FR-HTTP-SEC-002, FR-HTTP-SEC-003, FR-HTTP-SEC-004, FR-HTTP-SEC-011

## Preconditions

- The application is running, in open or protected mode.
- The operator has an HTTP client or the browser developer tools.

## Main flow

1. The operator reads `API_SPECIFICATION.md`. Its conventions state the security headers sent on every response and the directives of the content security policy (FR-HTTP-SEC-011).
2. The operator requests `GET /`, `GET /items/{id}`, a frontend script or style file, and `GET /api/v1/items`.
3. Each response carries `Content-Security-Policy`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` and `X-Content-Type-Options: nosniff` (FR-HTTP-SEC-001).
4. The content security policy holds `default-src 'self'`, `frame-ancestors 'none'`, `base-uri 'self'` and `form-action 'self'` (FR-HTTP-SEC-002).
5. Its `img-src` lists `'self'`, `https://img.leboncoin.fr`, `https://m.media-amazon.com` and `https://images-eu.ssl-images-amazon.com`, and nothing else (FR-HTTP-SEC-003).
6. The policy contains no `*` source, and scripts are allowed from the application itself only (FR-HTTP-SEC-004).

## Alternatives and errors

- **Error response:** an unknown path (`404 ROUTE_NOT_FOUND`), an unauthenticated API call in protected mode (`401`) and other error responses carry the same four headers (FR-HTTP-SEC-001).
- **Logged in or not, any method, any status:** the values are identical; they do not depend on the request.
- **Through the reverse proxy:** the application's headers are unchanged; `Strict-Transport-Security` is set by the reverse proxy and the application does not send it.
- **Development mode:** the application's API responses carry the headers; the pages served by the frontend development server do not.

## Postconditions

- The operator knows the headers sent; nothing in the application changed.
