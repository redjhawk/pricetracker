# Functional specification: content security policy, frame and referrer headers

Status: implemented (issue #270)
Owner: functional specification agent
User decision/reference: GitHub issue #270 ("HTTP: send Content-Security-Policy, frame and referrer security headers").

## Purpose and scope

The PriceFollower server sends only `X-Content-Type-Options: nosniff` as a security header. A page of another site can therefore show the application inside a frame, and the browser applies no content security policy, so it would load scripts, styles, images or fonts from any site and send the application's address as `Referer` to the image hosts. The user asks that every response of the server carry a content security policy, `X-Frame-Options: DENY` and `Referrer-Policy: no-referrer`, while the pages, the item thumbnails and the Carbon styles keep working.

Actors: the operator (and in protected mode every logged-in user and the administrator) using the application in a browser; a page of another site that tries to frame the application.

Included: the headers of every response sent by the PriceFollower server (frontend pages and their files, API responses, error responses, the server browser frames of a session renewal), in open and protected mode.

Excluded: `Strict-Transport-Security`, which the reverse proxy sets; `X-Content-Type-Options`, kept as today; the pages served by the frontend development server in development mode (the server's API responses in development do carry the headers); CORS headers; the API request checks ([api-request-checks](../api-request-checks/functional.md)); which thumbnail a check records ([amazon-thumbnail-urls](../amazon-thumbnail-urls/functional.md), the LeBoncoin rule); any new screen, message or setting.

Terms:

- **Accepted image host:** `https://img.leboncoin.fr`, `https://m.media-amazon.com` and `https://images-eu.ssl-images-amazon.com`, the only hosts whose image URLs a check records as a thumbnail (see the [glossary](../../GLOSSARY.md)).
- **Content security policy:** the value of the `Content-Security-Policy` response header, which tells the browser from where the page may load scripts, styles, images, fonts and data, and who may frame it.
- **Blocked resource:** a script, style, image, font, data request or frame the browser refuses because of the content security policy, which the browser reports as a policy violation in its console.

## Requirements

| ID | Trigger / precondition | Required behavior | Observable acceptance criteria |
| --- | --- | --- | --- |
| FR-HTTP-SEC-001 | Any response of the PriceFollower server. | The response carries a `Content-Security-Policy` header, an `X-Frame-Options: DENY` header, a `Referrer-Policy: no-referrer` header, and `X-Content-Type-Options: nosniff` as today. | `GET /`, `GET /items/{id}`, a frontend script or style file, `GET /api/v1/items`, an API error (for example `404 ROUTE_NOT_FOUND` or `401`), and a session renewal frame each answer with the four headers, in open and in protected mode, logged in or not. |
| FR-HTTP-SEC-002 | The content security policy (FR-HTTP-SEC-001). | It contains the directives `default-src 'self'`, `frame-ancestors 'none'`, `base-uri 'self'` and `form-action 'self'`. | The header value holds each of the four directives with exactly that source. |
| FR-HTTP-SEC-003 | The content security policy. | Its `img-src` directive allows the application itself and the accepted image hosts, and no other image source (no other host, no wildcard, no `data:`, `blob:` or `http:` source). | The `img-src` directive lists `'self'`, `https://img.leboncoin.fr`, `https://m.media-amazon.com` and `https://images-eu.ssl-images-amazon.com`, and nothing else. |
| FR-HTTP-SEC-004 | The content security policy. | Scripts, styles, fonts and data requests are allowed only from the sources the built application needs to work as today; no source is allowed for scripts beyond the application itself, and no wildcard source is allowed in any directive. | The policy contains no `*` source; the `script-src` directive, or `default-src` when it is absent, allows no source other than `'self'`. With the built application served by the PriceFollower server, FR-HTTP-SEC-006 to 008 hold. |
| FR-HTTP-SEC-005 | A page of another site tries to show any page of the application in a frame. | The browser refuses to show the application in the frame. | A page on another origin containing a frame whose address is the application's tracked-items page shows no application content in that frame. |
| FR-HTTP-SEC-006 | The operator uses the built application served by the PriceFollower server. | Every page and modal works as before and shows no blocked resource: tracked-items page with both tabs, item details (Amazon and LeBoncoin, including the AI review section and the purchase goal), add-item and delete modals, header menu, Settings and Information modals, login page and administrator page. | Opening each of these pages and modals shows the same content as before, and the browser reports no content security policy violation. |
| FR-HTTP-SEC-007 | A tracked item has a thumbnail on an accepted image host. | The thumbnail shows in the tracked-items list and on the item details page as before; the browser sends no `Referer` header with the image request. | A LeBoncoin item with a `https://img.leboncoin.fr/…` thumbnail and an Amazon item with a `https://m.media-amazon.com/…` thumbnail show their images in the list and on their details pages; the image requests carry no `Referer`. |
| FR-HTTP-SEC-008 | The built application is displayed. | The Carbon styles and the IBM Plex fonts are applied as before. | Carbon components (buttons, tabs, tables, modals) have their Carbon appearance, the page text uses the IBM Plex font as before, and no style or font is reported as blocked. |
| FR-HTTP-SEC-009 | A session renewal is running (FR-LBC-REN-002, 003). | The server browser view keeps showing each frame and taking the operator's input as before. | During a renewal the LeBoncoin page image updates and responds to clicks, drags and typing, with no blocked resource reported. |
| FR-HTTP-SEC-010 | A tracked item has a thumbnail stored on another host (stored before FR-AMZ-THUMB-001 applied, see FR-AMZ-THUMB-005). | The browser does not load that image; the rest of the row and of the details page shows as usual. | An Amazon item with the thumbnail `http://example.com/old.jpg` causes no request to `example.com`; its title, prices, status and actions show as for any other item. |
| FR-HTTP-SEC-011 | The API contract. | `API_SPECIFICATION.md` states the security headers sent on every response and the content security policy's directives. | The conventions of `API_SPECIFICATION.md` describe FR-HTTP-SEC-001 to 004. |

## States and corner cases

- The headers do not depend on the request: the same values are sent for every path, method, status, mode and user.
- `frame-ancestors 'none'` and `X-Frame-Options: DENY` also refuse framing by the application's own pages; the application uses no frame of itself (the server browser view is an image, not a frame).
- With `Referrer-Policy: no-referrer`, links that open a listing on Amazon or LeBoncoin send no `Referer` either; the listing opens as before.
- A future platform whose thumbnails come from another host needs that host added to `img-src` (see [ADR 0001](../../adr/0001-image-hosts-in-content-security-policy.md)).
- No new loading, empty or error state; the interface shows no new message.

## Acceptance criteria summary

- Every server response carries `Content-Security-Policy` (with `default-src 'self'`, `frame-ancestors 'none'`, `base-uri 'self'`, `form-action 'self'` and `img-src` limited to the application and the accepted image hosts), `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer` and `X-Content-Type-Options: nosniff` (FR-HTTP-SEC-001 to 004).
- Another site cannot show the application in a frame (FR-HTTP-SEC-005).
- With the policy, the built application's pages, thumbnails, Carbon styles and fonts, and the session renewal view work as before with no blocked resource (FR-HTTP-SEC-006 to 010).
- `API_SPECIFICATION.md` documents the headers (FR-HTTP-SEC-011).

## Open questions

None. The issue names the headers, the required directives and the image hosts; the exact sources allowed for scripts, styles, fonts and data requests are a technical choice bounded by FR-HTTP-SEC-004.
