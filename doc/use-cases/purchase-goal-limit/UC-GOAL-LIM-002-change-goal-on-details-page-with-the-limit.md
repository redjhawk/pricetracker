# UC-GOAL-LIM-002 — Change an item's purchase goal on its details page, within the limit

**Primary actor:** Operator (in protected mode, the logged-in user)
**Supporting systems:** PriceFollower application, details page of a LeBoncoin or Amazon item, AI review
**Trigger:** The operator edits the purchase goal of one of their items.
**Origin:** Issue #412 (from issue #271): a changed goal has at most 3 lines and 300 characters.
**Covers:** FR-PURCHASE-GOAL-003, FR-PURCHASE-GOAL-010, FR-PURCHASE-GOAL-011, FR-PURCHASE-GOAL-013, FR-PURCHASE-GOAL-015, FR-PURCHASE-GOAL-016, FR-PURCHASE-GOAL-017

## Preconditions

- The operator owns a LeBoncoin or Amazon item with a goal within the limit (or no goal) and opens its details page.
- A Claude token is saved.

## Main flow

1. The goal field shows the limit in its helper text (FR-PURCHASE-GOAL-015).
2. The operator changes the text to a goal of at most 3 lines and 300 characters.
3. **Save goal** is available, as long as the goal differs from the stored one (FR-PURCHASE-GOAL-016, FR-GOAL-CHOICE-010).
4. The operator saves. The new goal replaces the previous one and a new AI review starts with it (FR-PURCHASE-GOAL-003, -004).

## Alternatives and errors

- **Text above the limit:** the operator types a fourth line or goes over 300 characters. The field is marked invalid and shows "The purchase goal must have at most 3 lines and 300 characters.". **Save goal** is unavailable and no request is sent. The text is kept in full so that the operator can shorten it; once within the limit, the message disappears and **Save goal** is available again (FR-PURCHASE-GOAL-016).
- **Clearing the goal:** an empty goal, or "No goal" under the goal choice, is always accepted (FR-PURCHASE-GOAL-010, -013, -016).
- **Refused by the server:** the page was loaded before the limit existed and the server refuses the goal. The page shows its "Could not save purchase goal" error with the message above and keeps the selection and the text. The stored goal is unchanged and no AI review starts (FR-PURCHASE-GOAL-013, -017).
- **Goal choice drop-down:** with existing goals, the same rules apply to the "Goal text" field, whichever option is selected (FR-PURCHASE-GOAL-016).

## Postconditions

- Within the limit: the item has the new goal (or none) and, with a token, a new review.
- Above the limit: the stored goal is unchanged and no review starts.
