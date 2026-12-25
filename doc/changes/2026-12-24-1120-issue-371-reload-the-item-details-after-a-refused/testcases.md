# Test cases for issue #371

All cases are e2e (Playwright in `tests/`, API mocked like the existing specs). The change is frontend-only (`handleAiReviewRefresh` reloads the item after a failed request); the backend refusals already exist and are covered by earlier tests.

| ID | Covers | Level |
| --- | --- | --- |
| TC-001 | FR-AMZ-ITEM-AIR-035, FR-AMZ-ITEM-AIR-036; UC-AMZ-ITEM-AIR-012, UC-AMZ-ITEM-AIR-013 | e2e |
| TC-002 | FR-AMZ-ITEM-AIR-035, FR-AMZ-ITEM-AIR-036; UC-AMZ-ITEM-AIR-012 | e2e |
| TC-003 | FR-AMZ-ITEM-AIR-036, FR-AMZ-ITEM-AIR-019; UC-AMZ-ITEM-AIR-013 | e2e |
| TC-004 | FR-AMZ-ITEM-AIR-036; UC-AMZ-ITEM-AIR-013 | e2e |
| TC-005 | FR-AMZ-ITEM-AIR-036, FR-AMZ-ITEM-AIR-019; UC-AMZ-ITEM-AIR-013 | e2e |

## TC-001 Amazon item stopped after the page loaded
- Covers: FR-AMZ-ITEM-AIR-035, FR-AMZ-ITEM-AIR-036; UC-AMZ-ITEM-AIR-012, UC-AMZ-ITEM-AIR-013
- Given: an Amazon details page loaded with the item active, a current price, a completed earlier review and **Refresh AI review** enabled. The mock answers `POST` of the review with `409 AI_REVIEW_ITEM_STOPPED`; the next `GET` of the item returns `unavailableReason: "stopped"`.
- When: the operator clicks **Refresh AI review**, without navigating.
- Then: the refusal error is shown; the item is fetched again (second GET observed); **Refresh AI review** is no longer in the page; the stopped message (FR-AMZ-ITEM-AIR-032) is shown; the earlier review text is still visible; no progress indicator remains.
- Corner cases: request refused (409); repeated action impossible since the button is gone.

## TC-002 Amazon item without current price after the page loaded
- Covers: FR-AMZ-ITEM-AIR-035, FR-AMZ-ITEM-AIR-036; UC-AMZ-ITEM-AIR-012
- Given: same page as TC-001; the mock answers the POST with `409 AI_REVIEW_NO_CURRENT_PRICE`; the next GET returns `unavailableReason: "no_current_price"` (latest check "price not found").
- When: the operator clicks **Refresh AI review**.
- Then: the button is gone, the no-current-price message (FR-AMZ-ITEM-AIR-033) is shown, not the stopped message, the earlier review remains visible, no progress indicator.

## TC-003 LeBoncoin item, Claude token removed after the page loaded
- Covers: FR-AMZ-ITEM-AIR-036, FR-AMZ-ITEM-AIR-019; UC-AMZ-ITEM-AIR-013
- Given: a LeBoncoin details page loaded with a saved token and **Refresh AI review** enabled; the POST is answered with the no-token error; the next GET returns the item with the token missing state.
- When: the operator clicks **Refresh AI review**.
- Then: the request error is shown, then "Configure a Claude token in Settings" is shown and **Refresh AI review** is disabled, without leaving the page; the rest of the LeBoncoin review/goal display is unchanged.

## TC-004 Request and reload both fail
- Covers: FR-AMZ-ITEM-AIR-036; UC-AMZ-ITEM-AIR-013
- Given: an Amazon details page showing the button enabled; the POST fails (e.g. 500 or 409) and the next GET fails (network abort or 500).
- When: the operator clicks **Refresh AI review**.
- Then: the page keeps its earlier content (item title, price, earlier review, button still present) and shows exactly the request's error, with no second error notification and no crash.
- Corner cases: reload failure silenced.

## TC-005 Up-to-date page, failure that allows retry
- Covers: FR-AMZ-ITEM-AIR-036, FR-AMZ-ITEM-AIR-019; UC-AMZ-ITEM-AIR-013
- Given: an up-to-date details page (either platform); the POST fails with a transient error; the next GET returns the same item state.
- When: the operator clicks **Refresh AI review**, then clicks it again after the mock POST succeeds.
- Then: after the first click the error is shown and the button stays enabled and visible; the second click starts the review as before (pending then completed review shown), proving the existing success path is unchanged.
- Corner cases: repeated action.
