# Issue #270 HTTP: send Content-Security-Policy, frame and referrer security headers

**Problem:** `securityHeaders` (`internal/httpapi/server.go`) only sends `X-Content-Type-Options`. The application can be shown inside a frame of another site and has no content security policy.

**Suggested work:** Send on every response:
- `Content-Security-Policy` with `default-src 'self'`, `frame-ancestors 'none'`, `base-uri 'self'`, `form-action 'self'`, and `img-src` limited to the application and the image hosts of the tracked platforms (`https://img.leboncoin.fr` and the Amazon image hosts the collector stores). Allow only what the built frontend (Vite, Carbon) really needs for scripts, styles and fonts.
- `X-Frame-Options: DENY`.
- `Referrer-Policy: no-referrer`.

The e2e tests must show that the pages, item thumbnails and Carbon styles still load with the policy. `Strict-Transport-Security` is set at the reverse proxy, not here.


## Comments by trusted authors

