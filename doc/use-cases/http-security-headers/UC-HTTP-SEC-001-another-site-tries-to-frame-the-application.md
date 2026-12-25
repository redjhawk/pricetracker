# UC-HTTP-SEC-001 — A page of another site tries to show the application in a frame

**Primary actor:** Page of another site loaded in the visitor's browser
**Supporting systems:** Browser, PriceFollower application
**Trigger:** While the visitor has the other site open, its page contains a frame (`iframe`, `frame`, `object` or `embed`) whose address is a page of the application.
**Origin:** Issue #270: nothing prevented another site from showing the application inside a frame.
**Covers:** FR-HTTP-SEC-001, FR-HTTP-SEC-002, FR-HTTP-SEC-005

## Preconditions

- The application is reachable at its own address (for example `prices.example`), in open or protected mode.
- The visitor's browser has a page of another site open (for example `https://evil.example`).

## Main flow

1. The other site's page contains a frame whose address is `https://prices.example/` (the tracked-items page).
2. The browser requests the page and the application answers it with the security headers: `Content-Security-Policy` with `frame-ancestors 'none'`, and `X-Frame-Options: DENY` (FR-HTTP-SEC-001, FR-HTTP-SEC-002).
3. The browser sees that the page may not be framed and refuses to show it in the frame (FR-HTTP-SEC-005).
4. The frame stays empty or shows the browser's own "refused to connect" message. No application content appears in it.

## Alternatives and errors

- **Other pages and files:** the frame points to `/items/{id}`, the login page, the administrator page, a script file or an API address; each is refused the same way, because every response carries the same headers (FR-HTTP-SEC-001).
- **Protected mode, visitor logged in:** the browser may send the session cookie with the request; the frame still shows no application content (FR-HTTP-SEC-005).
- **Error response:** the frame points to an unknown path and gets `404`; the error response carries the headers too and is not shown in the frame (FR-HTTP-SEC-001).
- **Framing by the application's own page:** a page of the application framing another page of the application is refused as well; the application uses no frame of itself (the server browser view is an image).

## Postconditions

- Nothing of the application is shown inside the frame of the other site.
- The application's data and screens are as before.
