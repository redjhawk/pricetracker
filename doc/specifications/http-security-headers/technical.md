# Technical specification: content security policy, frame and referrer headers

Status: implemented (issue #270)
Functional specification: [functional.md](functional.md) (FR-HTTP-SEC-001..011).
Use cases: `doc/use-cases/http-security-headers/` (UC-HTTP-SEC-001..006).
Test cases: [testcases.md](../../changes/2026-12-24-1304-issue-270-http-send-content-security-policy-frame/testcases.md) (TC-001..TC-016).
Decision: [ADR 0001](../../adr/0001-image-hosts-in-content-security-policy.md).
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), "Conventions" (bullet "Security headers", already written in this stage).

## Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-HTTP-SEC-001 | FR-HTTP-SEC-001 | `securityHeaders` (the outermost handler around the mux, so every route, the mux's own redirects and 404/405 included) sets the four headers before calling `next`, with constant values. | `internal/httpapi/server.go` |
| TS-HTTP-SEC-002 | FR-HTTP-SEC-002, -003, -004 | One package constant `contentSecurityPolicy` holds the policy string below; no per-request logic. | `internal/httpapi/server.go` |
| TS-HTTP-SEC-003 | FR-HTTP-SEC-005 | `frame-ancestors 'none'` plus `X-Frame-Options: DENY` (for browsers that ignore the CSP directive). No code beyond TS-HTTP-SEC-001. | `internal/httpapi/server.go` |
| TS-HTTP-SEC-004 | FR-HTTP-SEC-006, -008, -009 | The built frontend needs no source beyond `'self'` and the IBM font CDN (analysis below); no frontend change. If the e2e run reports a violation, the developer fixes the source in `src/` and never adds `'unsafe-inline'`, `'unsafe-eval'`, a wildcard or `data:`. | none (verified by e2e) |
| TS-HTTP-SEC-005 | FR-HTTP-SEC-007, -010 | `img-src` lists the application and the three accepted image hosts of ADR 0001; the global `Referrer-Policy: no-referrer` removes `Referer` from image requests and listing links. An Amazon thumbnail on another host is refused by `img-src`; the row renders as for any item without an image. | `internal/httpapi/server.go` |
| TS-HTTP-SEC-006 | FR-HTTP-SEC-011 | The "Security headers" convention of `API_SPECIFICATION.md` states the headers and the exact policy. | `API_SPECIFICATION.md` (done in this stage) |

## The policy

Exact value, one line, directive order as written, `; ` between directives, no trailing semicolon:

```
default-src 'self'; script-src 'self'; style-src 'self'; font-src 'self' https://1.www.s81c.com; img-src 'self' https://img.leboncoin.fr https://m.media-amazon.com https://images-eu.ssl-images-amazon.com; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'
```

Why each source (what the built frontend really needs):

- `script-src 'self'`: Vite emits `index.html` with only `<script type="module" src="/assets/…">` and no inline script; the bundle uses no `eval`. `connect-src` falls back to `default-src 'self'`: every `fetch` goes to `/api/v1/…` on the same origin.
- `style-src 'self'`: Vite emits the CSS as a linked file. React 19 and Carbon set `style` through the CSSOM (`element.style…`), which CSP does not block; the only inline style in `src/` is the `style={{ aspectRatio }}` prop of `SessionRenewal.tsx`, set the same way. `index.html` has no `style` attribute or `<style>` element. No inline `style` text is written to the HTML by the server.
- `font-src 'self' https://1.www.s81c.com`: `@carbon/styles/css/styles.css` (imported by `src/main.tsx`) declares the IBM Plex `@font-face` rules with `url("https://1.www.s81c.com/common/carbon/plex/fonts/…")`; that is where the fonts load from today (FR-HTTP-SEC-004: sources needed "as today"). The CDN is allowed for fonts only, no other directive. A decision to self-host the fonts later (new dependency, `vite.config.ts` or Sass setup) would remove this host from the policy; that is outside this change.
- `img-src`: the application (the renewal frame is `<img src="/api/v1/…/frame?n=…">`, same origin) and the three accepted image hosts (ADR 0001). No `data:` or `blob:`: the frontend creates none (`createObjectURL` is not used) and the built CSS has no `data:` URL.
- `object-src 'none'`: no plug-in content; not required by the issue but implied by `default-src` anyway, so it only makes the intent explicit.
- Nothing is allowed for `frame-src`/`child-src`: they fall back to `default-src 'self'`, and the application embeds no frame.

Other headers: `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`, `X-Content-Type-Options: nosniff` (as today).

## Backend

### HTTP (`internal/httpapi/server.go`)

```go
// contentSecurityPolicy is sent on every response (API_SPECIFICATION.md, "Security headers").
// Its img-src hosts are the thumbnail hosts the collectors accept (ADR 0001); its font-src host is the
// IBM font CDN named by the Carbon styles.
const contentSecurityPolicy = "default-src 'self'; script-src 'self'; …"

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", contentSecurityPolicy)
		header.Set("X-Frame-Options", "DENY")
		header.Set("Referrer-Policy", "no-referrer")
		header.Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}
```

- The constant holds the exact string of "The policy" (the developer writes the literal; no string building from host lists, so that the test literal and the code literal can be compared by eye).
- Headers are set before `next`, so `http.Error`, `http.NotFound`, `http.ServeContent`, `writeJSON`, `writeError`, the `api-request-checks` refusals (`403`, `415`) and the mux's own answers all carry them. No handler deletes or overwrites them: a search for `Header().Del` and for these header names finds none (`writeJSON` and the frontend handler set `X-Content-Type-Options` to the same value again, harmless; leave them).
- The renewal frame endpoint (`image/png` or `image/jpeg` answer, "no frame yet" and error answers) goes through the same wrapper (FR-HTTP-SEC-009).
- Development mode: the wrapper is the same, so API answers carry the headers; the Vite dev server's pages do not (out of scope).
- Validation, persistence, migrations, concurrency: none. A constant and four `Set` calls on the per-request header map; no shared state.

### Compatibility

No endpoint, body, status or cookie changes. Browsers that ignore a header keep today's behaviour. Clients that are not browsers are unaffected. Existing tests assert `X-Content-Type-Options` only; they stay valid.

## API

Contract updated in this stage: `API_SPECIFICATION.md`, "Conventions", bullet "Security headers (issue #270)" (headers on every response, exact policy, host list, no `Strict-Transport-Security`, no CORS header). Endpoints and bodies unchanged.

## Frontend

Not affected in design: no component, state, style or message changes (FR: no new screen, message or setting). The e2e tests prove that the built application works under the policy. If one reports a violation the developer corrects the offending source in `src/` (for example replacing an inline `style` attribute written as HTML) and records it here; the policy is never widened with `'unsafe-*'`, a wildcard or `data:`/`blob:`.

## Tests

Go tests: new file `internal/httpapi/http_security_headers_test.go` (package `httpapi`), names `TestHTTPSecurityHeaders_TC0NN_…`, using the existing `newSettingsServer`-style helpers, `httptest` against `server.Handler()` and the renewal test double of `leboncoin_renewal_fake_test.go`. Expected header values are literals in the test, never `contentSecurityPolicy`.

| Test case | Test file and notes |
| --- | --- |
| TC-001 | `internal/httpapi/http_security_headers_test.go`. Open mode: `GET /`, `GET /items/1`, `GET /assets/…` (a file name read from the embedded `web.Files` when a build is embedded, otherwise a request to a path the fallback serves; the test does not need a build: without `web/static/dist` the frontend answer is `404 "Frontend build is not embedded"`, which carries the headers too), `GET /api/v1/items`, `GET /api/v1/nope`, plus `POST`, `OPTIONS`, `PATCH` to an API path. Asserts the four headers on each. |
| TC-002 | Same file. Protected mode (regular user created through the service): `GET /api/v1/items` without session (401), the login page, a login with wrong credentials, a login as user and as administrator, items and admin API logged in, a user calling the admin API (403), invalid JSON (400). |
| TC-003 | Same file. Renewal with the fake browser: frame endpoint with a frame, before the first frame, for an unknown renewal id (error) and without session (protected mode). |
| TC-004 | Same file. Collects the `Content-Security-Policy` values of several paths, methods, statuses and both modes, asserts all are byte-identical, and equal to the exact literal of "The policy" above (the single place where the test pins the whole string). |
| TC-005, TC-006, TC-007 | Same file. Parse the header of one response (split on `;`, trim, split on spaces) into a map; assert per the test cases. Because the expected sets are literals in the test, a collector or Carbon host change shows as a red test. |
| TC-009 | Same file. Reads `API_SPECIFICATION.md` from the repository root (path `../../API_SPECIFICATION.md` from the package), takes the "Security headers" bullet of "Conventions" and asserts it names the four headers, the four directives and the three image hosts. |

Playwright (`npx playwright test`). New spec files are not run until `playwright.config.ts` lists them in `testMatch`, which the code stages cannot edit; the e2e cases therefore go into the existing, listed `tests/platform-tabs.spec.ts`, in a `test.describe("issue #270 security headers")` block with titles `TC-0NN (#270) …`. That file's `mockApi` helper is reused for item data; the block adds these helpers:

- `startBuiltApp()`: a Node `http` server on port 0 in `test.beforeAll` that serves the files of `dist/` (the output of `npm run build`, which the gate runs before Playwright; the helper throws "run npm run build" when `dist/index.html` is missing), falls back to `index.html` for unknown paths, and adds the four headers with the literal values of "The policy" (copied into the spec; the Go test TC-004 pins the same literal). It stops in `afterAll`. The Vite dev server of `playwright.config.ts` is not used for these cases because it serves unbuilt code and no headers.
- `startOtherSite(frameUrl)`: a second Node server on another port serving a page with an `iframe`, an `object` and an `embed` pointing to the built app.
- `recordViolations(page)`: `page.addInitScript` registering a `securitypolicyviolation` listener that pushes `violatedDirective` and `blockedURI` into `window.__violations`; also collects console errors that contain "Content Security Policy".
- API answers for the built app: `page.route("**/api/v1/**")` (the same mocks as the existing `mockApi`, which already routes by path pattern).
- IBM font CDN: `page.route("https://1.www.s81c.com/**")` fulfils with a woff2 file read from `node_modules/@ibm/plex-sans/fonts/complete/woff2/` so that the test needs no network (TC-012).
- Image hosts: `page.route` for `https://img.leboncoin.fr/**`, `https://m.media-amazon.com/**`, `https://images-eu.ssl-images-amazon.com/**` fulfils with a 1×1 PNG and records `request.headers()`.

| Test case | Test file and notes |
| --- | --- |
| TC-008 | `tests/platform-tabs.spec.ts`. Reads `dist/index.html` and `dist/assets/*.css` from disk: no inline `<script>` body, every `<script src>` and `<link href>` is relative, no `style` attribute or `<style>`; every `url(...)` in the CSS is relative or its origin appears in the policy's `font-src` (the only external origin expected is `https://1.www.s81c.com`); no `data:` URL. Fails when a build introduces an inline script or an external host the policy does not list. |
| TC-010 | Same file. `startOtherSite` with `iframe`, `object`, `embed` variants for `/` and `/items/1`; asserts the frame content has no list text and the browser reported the framing refusal (a console error or the frame's `about:blank`/error document). |
| TC-011 | Same file. Opens every page and modal of FR-HTTP-SEC-006 on the built app in open and protected mode, narrow screen and keyboard opening of the menu included, then asserts `window.__violations` is empty and no policy console error was logged. |
| TC-012 | Same file. Carbon button `background-color` is `rgb(15, 98, 254)`, `body` `font-family` starts with `IBM Plex Sans`, `document.fonts` has a loaded `IBM Plex Sans` face, no violation. |
| TC-013, TC-014 | Same file. Items with the three image hosts; `naturalWidth > 0`, exact `src`, recorded image requests have no `referer` header; the listing link is followed (`context.waitForEvent("page")`), its request has no `referer`. |
| TC-015 | Same file. Amazon item with `http://example.com/old.jpg`: no request reaches `example.com` (a `page.route("http://example.com/**")` that fails the test if hit; the browser refuses first), row and details are fully visible, the `img-src` violation is the only expected one for this case (the test filters it by `blockedURI`). |
| TC-016 | Same file. The built app with mocked renewal endpoints (frame answers a PNG; input endpoint records events): the view `img` changes to the next frame, click, drag and typing reach the input mock, no violation. |

Unit-level detail for the red gate (TDD): TC-001..TC-007 fail on `master` (only `X-Content-Type-Options` is sent) and TC-009 fails (no convention); the e2e cases TC-010 and TC-011/TC-012/TC-013/TC-014/TC-016 pass or fail depending on the headers served by the test's Node server, which the spec controls; TC-010 and TC-015 fail if the test server omits the headers, which the tests stage proves by fault injection (serve without the CSP, then with `img-src *`) and records in `no-tests.md`.

## Files to change

- `internal/httpapi/server.go`: `contentSecurityPolicy` constant and `securityHeaders`.
- `API_SPECIFICATION.md`: done in this stage.
- Tests stage: `internal/httpapi/http_security_headers_test.go` (new), `tests/platform-tabs.spec.ts` (added block).
- Development stage, after the gates pass: status lines of `functional.md` and this file; `doc/FUNCTIONAL_SPECIFICATIONS.md` gets a short note (headers sent on every response) only if the file has a section on server security headers; none is invented.
- Not changed: `src/` (unless an e2e violation proves a source must change), `web/`, `internal/amazon`, `internal/leboncoin`, `playwright.config.ts`, `vite.config.ts`, `package.json`, schema.

## Refactoring

None.

## Risks and rollback

- Risk: a source the analysis missed shows as a blocked resource in a real browser (for example a Carbon component writing a `style` attribute as text). The e2e TC-011/TC-012 catch it on the built application. Rollback: revert the constant to an earlier value or remove `Content-Security-Policy` from `securityHeaders`; no data is involved.
- Risk: the IBM CDN host changes in a Carbon upgrade; the fonts are then blocked (visible in TC-012 only if the test's CDN route matches the new host, so a Carbon upgrade must re-check the `url(` hosts; TC-008 asserts every external CSS URL origin is listed in `font-src`).
- Risk: a new platform or a changed collector host leaves `img-src` out of date (ADR 0001); TC-006 pins the list.
- No schema migration, data deletion or irreversible step.

## Manual follow-ups

- Optional: move the issue #270 e2e block from `tests/platform-tabs.spec.ts` into `tests/http-security-headers.spec.ts` by adding that file to `testMatch` in `playwright.config.ts` (own PR).
- Optional: self-host the IBM Plex fonts (dependency or `vite.config.ts`/Sass `$font-path` change) and then drop `https://1.www.s81c.com` from `font-src` in a later change that updates the policy, `API_SPECIFICATION.md` and TC-006/TC-008 together.
- The reverse proxy keeps setting `Strict-Transport-Security`; nothing to change there.
