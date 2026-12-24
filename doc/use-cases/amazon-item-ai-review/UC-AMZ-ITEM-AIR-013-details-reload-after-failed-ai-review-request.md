# UC-AMZ-ITEM-AIR-013 — See the item's current state after a failed AI review request

**Primary actor:** Operator (in protected mode, the item's owner)
**Supporting systems:** PriceFollower application, SQLite store
**Trigger:** A **Refresh AI review** request fails or is refused, for any reason, on the details page of an Amazon or LeBoncoin item.
**Origin:** Issue #371.
**Covers:** FR-AMZ-ITEM-AIR-036, FR-AMZ-ITEM-AIR-019

## Preconditions

- The operator opened the details page of an Amazon or LeBoncoin item that showed **Refresh AI review**, enabled.
- Since the page loaded, the item's state changed so that the request is refused or fails. For example, the Claude token was removed in Settings from another tab or device (the page still shows the button enabled).

## Main flow

1. The operator chooses **Refresh AI review**.
2. The request fails or is refused; no review is stored.
3. The page shows the error of the request, as for any failed request.
4. The page reloads the item's details.
5. The details page shows the item's current state: AI review section, price, status and buttons. In the example, the "Configure a Claude token in Settings" message is shown and the button is disabled.

## Alternatives and errors

- **Reloading the details fails** (for example the network drops): the page keeps what it showed before and still shows the request's error, with no further error.
- **The page was up to date:** the reload shows the same state; the error stays visible and the button is available to retry when the failure allows it (UC-AMZ-ITEM-AIR-004).
- **Amazon item stopped or without a current price:** UC-AMZ-ITEM-AIR-012 describes the resulting messages.

## Postconditions

- The operator sees the item's current state without navigating away.
- No review is stored for the failed request; the review history is unchanged. LeBoncoin reviews, goals and triggers are otherwise unchanged (FR-AMZ-ITEM-AIR-019).
