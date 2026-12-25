# UC-HTTP-SEC-003 — See item thumbnails from the accepted image hosts

**Primary actor:** Operator (in protected mode: a logged-in user)
**Supporting systems:** Browser, `https://img.leboncoin.fr`, `https://m.media-amazon.com`, `https://images-eu.ssl-images-amazon.com`
**Trigger:** The operator opens the tracked-items page or an item's details page, where tracked items have thumbnails.
**Origin:** Issue #270: `img-src` is limited to the application and the accepted image hosts, and the images must still show.
**Covers:** FR-HTTP-SEC-003, FR-HTTP-SEC-007

## Preconditions

- The application serves the built frontend.
- A LeBoncoin item has a thumbnail at `https://img.leboncoin.fr/…`.
- An Amazon item has a thumbnail at `https://m.media-amazon.com/…` (or `https://images-eu.ssl-images-amazon.com/…`).

## Main flow

1. The operator opens the tracked-items page. The pages answer with a content security policy whose `img-src` lists `'self'` and the three accepted image hosts, and nothing else (FR-HTTP-SEC-003).
2. The browser requests each thumbnail from its host. The requests carry no `Referer` header, because of `Referrer-Policy: no-referrer` (FR-HTTP-SEC-007).
3. The LeBoncoin item's row and the Amazon item's row each show their thumbnail.
4. The operator opens the details page of each item. The thumbnail shows there as well (FR-HTTP-SEC-007).
5. The browser reports no content security policy violation.

## Alternatives and errors

- **Item without a thumbnail:** the row and the details page show the usual placeholder; nothing is requested.
- **Image host does not answer or the image is missing:** the browser shows what it showed before the policy for a failed image; the policy adds no message.
- **Thumbnail on another host:** see UC-HTTP-SEC-004.

## Postconditions

- Thumbnails of the accepted image hosts show in the list and on the details pages as before.
- The image hosts learned nothing about the application's address from the requests.
