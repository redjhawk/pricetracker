# UC-HTTP-SEC-002 — Use the application's pages with the content security policy

**Primary actor:** Operator (in protected mode: a logged-in user or the administrator)
**Supporting systems:** Browser, PriceFollower application serving the built frontend
**Trigger:** The operator opens the application in a browser.
**Origin:** Issue #270: the policy must not break the pages, the Carbon styles or the fonts.
**Covers:** FR-HTTP-SEC-001, FR-HTTP-SEC-004, FR-HTTP-SEC-006, FR-HTTP-SEC-008

## Preconditions

- The application serves the built frontend, in open or protected mode.
- In protected mode, the operator has an account.

## Main flow

1. The operator opens the application's address. The page and its script, style and font files are each answered with the content security policy (FR-HTTP-SEC-001, FR-HTTP-SEC-004).
2. The browser loads the scripts, styles and fonts from the application itself and applies the policy.
3. The tracked-items page shows both platform tabs with the Carbon appearance (buttons, tabs, tables) and the IBM Plex font as before (FR-HTTP-SEC-008).
4. The operator opens an Amazon item's details page and a LeBoncoin item's details page, including the AI review section and the purchase goal. Each shows its usual content.
5. The operator opens the add-item modal, the delete modal, the header menu, the Settings modal and the Information modal. Each works and looks as before (FR-HTTP-SEC-006).
6. In protected mode, the operator opens the login page, and the administrator opens the administrator page. Each works as before.
7. The browser reports no content security policy violation in its console for any of these pages and modals (FR-HTTP-SEC-006, FR-HTTP-SEC-008).

## Alternatives and errors

- **Open a listing from the application:** the open-listing action opens the Amazon or LeBoncoin page in a new tab as before (UC-TI-04). Because of `Referrer-Policy: no-referrer`, the listing site receives no `Referer` header.
- **Unknown path or API error:** an error response (for example `404 ROUTE_NOT_FOUND` or `401`) carries the same headers and shows the application's usual error handling (FR-HTTP-SEC-001).
- **Script from another source:** a script that is not served by the application (inline script, script from another site) is not run by the browser, because scripts are allowed from the application itself only (FR-HTTP-SEC-004). The application loads no such script.

## Postconditions

- Every page and modal shows the same content as before the policy.
- No script, style or font is blocked, and no new message, screen or setting appears.
