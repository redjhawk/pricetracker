# UC-AMZ-ITEM-AIR-012 — Request an AI review from an out-of-date Amazon details page

**Primary actor:** Operator (in protected mode, the item's owner)
**Supporting systems:** PriceFollower application, Amazon, SQLite store
**Trigger:** The operator chooses **Refresh AI review** on an Amazon details page that was loaded while the item could be reviewed, after a check stopped the item or left it without a current price.
**Origin:** Issue #371.
**Covers:** FR-AMZ-ITEM-AIR-035, FR-AMZ-ITEM-AIR-034, FR-AMZ-ITEM-AIR-032, FR-AMZ-ITEM-AIR-033, FR-AMZ-ITEM-AIR-022

## Preconditions

- The operator opened the details page of an Amazon item that was not stopped and had a current price. The page shows **Refresh AI review**, enabled (a Claude token is saved), and the item may have earlier reviews.
- Since the page loaded, a check (for example a scheduled one) stopped the item (FR-AMZ-STOP-003) or ended with "price not found" or "listing unavailable" so that the item has no current price. The page has not been reloaded.

## Main flow

1. The operator chooses **Refresh AI review**.
2. The request is refused with the stopped message (UC-AMZ-ITEM-AIR-006) or the no-current-price message (UC-AMZ-ITEM-AIR-007); no review is started or stored.
3. The page shows the refusal message, and no progress indicator remains.
4. The page reloads the item's details without the operator leaving it.
5. The **AI review** section shows the message that matches the item's state: "Amazon checks are stopped: restart the item with Refresh price to request an AI review." or "No current price: an AI review needs a current Amazon price."
6. **Refresh AI review** is no longer shown. The latest review and its history stay visible.

## Alternatives and errors

- **Item both stopped and without a current price:** only the stopped message is shown after the reload.
- **Reloading the details fails:** the page keeps what it showed before and still shows the refusal message, with no further error (UC-AMZ-ITEM-AIR-013).
- **The item recovered before the click** (a check recorded a price and restarted it): the request is not refused; UC-AMZ-ITEM-AIR-003 applies.
- **Later check records a price:** the button is shown again when the operator next views the item's details; no review starts automatically (FR-AMZ-ITEM-AIR-022).

## Postconditions

- The details page shows the item's current state, without a manual navigation.
- No review is stored, no review failure is recorded and the review history is unchanged.
