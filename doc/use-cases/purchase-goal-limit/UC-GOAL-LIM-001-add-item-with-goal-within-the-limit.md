# UC-GOAL-LIM-001 — Add an item with a purchase goal, within the limit

**Primary actor:** Operator (in protected mode, the logged-in user)
**Supporting systems:** PriceFollower application, add-item form
**Trigger:** The operator adds a LeBoncoin or Amazon item and types or pastes a purchase goal.
**Origin:** Issue #412 (from issue #271): a purchase goal has at most 3 lines and 300 characters.
**Covers:** FR-PURCHASE-GOAL-010, FR-PURCHASE-GOAL-011, FR-PURCHASE-GOAL-012, FR-PURCHASE-GOAL-015, FR-PURCHASE-GOAL-016

## Preconditions

- The operator is logged in and the add-item form is open.
- A valid LeBoncoin or Amazon listing URL is entered.

## Main flow

1. The operator looks at the purchase goal field. Its helper text states the limit: "Sent to the AI review, e.g. what you will use the item for. At most 3 lines and 300 characters." (or, under the goal choice drop-down, "Changes apply to this item only. At most 3 lines and 300 characters.") (FR-PURCHASE-GOAL-015).
2. The operator types a goal of 3 lines and fewer than 300 characters.
3. The helper text stays, the field is not marked invalid and **Add item** is available (FR-PURCHASE-GOAL-016).
4. The operator adds the item. The item is added with that goal, as in UC-IM-01 and UC-AMZ-ITEM-AIR-001.

## Alternatives and errors

- **Exactly at the limit:** a goal of exactly 300 characters, or of exactly 3 lines, is accepted. Spaces, line breaks and accented letters count as one character each, and an emoji counts as one (FR-PURCHASE-GOAL-010, -011).
- **Surrounding whitespace:** spaces and line breaks before and after the goal are not counted; a goal of 300 characters with a trailing line break is accepted and saved without it (FR-PURCHASE-GOAL-010, -011).
- **Empty goal:** an empty or whitespace-only goal means no goal and is accepted (FR-PURCHASE-GOAL-010).
- **Too many characters or lines:** the operator pastes 301 characters, or types a fourth line. The field is marked invalid and shows "The purchase goal must have at most 3 lines and 300 characters." instead of the helper text. **Add item** is unavailable, so no request is sent. The text is not cut (FR-PURCHASE-GOAL-016).
- **Shortened again:** the operator deletes one character or the fourth line. The message disappears, the helper text returns and **Add item** is available again (FR-PURCHASE-GOAL-016).
- **Existing goal above the limit selected:** with the goal choice, the operator selects an existing goal saved before the limit that is above it. The field shows its full text marked invalid and **Add item** is unavailable until another option is selected or the text is shortened (FR-PURCHASE-GOAL-016).
- **"No goal" selected:** no text is saved, so the limit does not apply (FR-PURCHASE-GOAL-016).
- **Refused by the server:** the page was loaded before the limit existed and the server refuses the goal. The form shows its "Could not add item" error with the message above, and keeps the URL, the selected option and the goal text (FR-PURCHASE-GOAL-012, -017).

## Postconditions

- Within the limit: the item is added with the goal, and a price check and, with a token, an AI review start as before.
- Above the limit: no item is added, no price check and no AI review start, and no goal is saved.
