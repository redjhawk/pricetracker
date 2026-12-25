# UC-GOAL-LIM-004 — A script sends a purchase goal above the limit

**Primary actor:** API client (script or tool used by the operator)
**Supporting systems:** PriceFollower API (`POST /api/v1/items`, `PUT /api/v1/items/{id}/purchase-goal`)
**Trigger:** The client adds an item or changes a goal with a goal text above 3 lines or 300 characters.
**Origin:** Issue #412 (from issue #271): the backend refuses a longer goal with a validation error.
**Covers:** FR-PURCHASE-GOAL-010, FR-PURCHASE-GOAL-011, FR-PURCHASE-GOAL-012, FR-PURCHASE-GOAL-013

## Preconditions

- The client is authenticated as for any API call (UC-API-REQ-003).
- For a change, the item exists, LeBoncoin or Amazon, and belongs to the client's user.

## Main flow

1. The client sends an add request with a valid listing URL and a 301-character goal.
2. The server answers with a validation error carrying "The purchase goal must have at most 3 lines and 300 characters." (FR-PURCHASE-GOAL-012).
3. The item list is unchanged: no item is added, no price check and no AI review start.
4. The client sends the same request with a 300-character goal. The item is added with that goal.

## Alternatives and errors

- **Change request:** a `PUT` with a 4-line goal gets the same error; the item's goal is unchanged and no review starts (FR-PURCHASE-GOAL-013).
- **Counting:** the length is counted on the goal after removing leading and trailing whitespace. Every Unicode code point counts as one character, including spaces, line breaks and accented letters. A carriage return followed by a line feed is one line break and two characters. A trailing line break is removed, so `a⏎b⏎c⏎` is accepted, while an empty line between two lines counts as a line (FR-PURCHASE-GOAL-010, -011).
- **Empty goal:** an empty or whitespace-only goal is accepted and means no goal (FR-PURCHASE-GOAL-010, -013).
- **Over-limit stored goal sent unchanged:** the server answers success with no change (FR-PURCHASE-GOAL-013).

## Postconditions

- A refused request changes nothing: no item, no stored goal, no review.
