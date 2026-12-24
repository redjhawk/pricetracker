# UC-HTTP-SEC-004 — Review an item whose stored thumbnail is on another host

**Primary actor:** Operator (in protected mode: a logged-in user)
**Supporting systems:** Browser
**Trigger:** The operator opens the tracked-items page or the details page of an item whose stored thumbnail URL is not on an accepted image host.
**Origin:** Issue #270: `img-src` allows no other host. Such thumbnails exist for items stored before FR-AMZ-THUMB-001 applied (FR-AMZ-THUMB-005).
**Covers:** FR-HTTP-SEC-003, FR-HTTP-SEC-010

## Preconditions

- The application serves the built frontend.
- An Amazon item has the stored thumbnail `http://example.com/old.jpg`.

## Main flow

1. The operator opens the tracked-items page.
2. The browser refuses to load `http://example.com/old.jpg`, because `img-src` allows only the application and the accepted image hosts (FR-HTTP-SEC-003). No request goes to `example.com` (FR-HTTP-SEC-010).
3. The item's row shows its title, prices, status and actions as for any other item.
4. The operator opens the item's details page. The page shows the title, prices, status and actions as for any other item, and again no request goes to `example.com`.

## Alternatives and errors

- **Other schemes:** a stored thumbnail with a `data:`, `blob:` or `http:` address is refused the same way; no wildcard source exists.
- **Later check:** a later check that records a thumbnail on an accepted image host replaces the stored one by the rule of [amazon-thumbnail-urls](../../specifications/amazon-thumbnail-urls/functional.md), and the image then shows (UC-HTTP-SEC-003). The policy changes nothing about which thumbnail a check records.

## Postconditions

- No image is loaded from a host other than the application and the accepted image hosts.
- The rest of the row and of the details page is complete and usable; no new message appears.
