# UC-GOAL-LIM-003 — Keep a purchase goal saved before the limit until it is edited

**Primary actor:** Operator (in protected mode, the logged-in user)
**Supporting systems:** PriceFollower application, details page, AI review
**Trigger:** The operator opens an item whose goal was saved before issue #412 and is above the limit.
**Origin:** Issue #412 (from issue #271): goals already saved that are longer stay as they are until the user edits them.
**Covers:** FR-PURCHASE-GOAL-013, FR-PURCHASE-GOAL-014, FR-PURCHASE-GOAL-016, FR-GOAL-CHOICE-001, FR-GOAL-CHOICE-015

## Preconditions

- The operator owns an item whose stored goal has 500 characters and 5 lines, saved before the limit.
- A Claude token is saved.

## Main flow

1. The operator opens the item's details page.
2. The goal field shows the stored goal in full, marked invalid with "The purchase goal must have at most 3 lines and 300 characters." **Save goal** is unavailable (FR-PURCHASE-GOAL-014, -016).
3. A requested AI review receives the whole goal. After a server restart the goal is unchanged (FR-PURCHASE-GOAL-014).
4. The operator shortens the text to within the limit, or selects "No goal" or another goal within the limit. The message disappears and **Save goal** is available (FR-PURCHASE-GOAL-016).
5. The operator saves. The stored goal is replaced and a new AI review starts (FR-PURCHASE-GOAL-014).

## Alternatives and errors

- **Leave it alone:** the operator does nothing. The goal stays in full, is not cut or removed, and keeps being sent in full in every AI review of the item (FR-PURCHASE-GOAL-014).
- **Offered among existing goals:** the long goal is still offered in full in the goal choice drop-down, in full text in the field. Selecting it in the add-item form shows it marked invalid and **Add item** is unavailable until another option is selected or the text is shortened (FR-PURCHASE-GOAL-014, -016, FR-GOAL-CHOICE-001, -015).
- **Same goal sent again:** a script sends the stored over-limit goal for the item unchanged; the server answers success with no change and starts no review (FR-PURCHASE-GOAL-013).
- **Another over-limit goal sent:** a different goal above the limit is refused and the stored goal stays (FR-PURCHASE-GOAL-013).

## Postconditions

- The over-limit goal is unchanged unless the operator saved another goal within the limit, or cleared it.
