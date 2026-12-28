# UC-GOAL-CHOICE-010 — Type goal text right after choosing a goal

**Primary actor:** Operator (in protected mode, the logged-in user)
**Supporting systems:** PriceFollower application, item details page, add-item form
**Trigger:** The operator selects an option of the goal choice and starts typing or pasting in "Goal text" at once.
**Origin:** Issue #459 (intermittent failure of e2e test TC-015 of issue #412).
**Covers:** FR-GOAL-CHOICE-030, FR-GOAL-CHOICE-035

## Preconditions

- The operator owns an item whose stored goal is above the length limit, and the existing goal "Office" is offered (details page). For the add-item form: at least one existing goal is offered.
- The operator selects options one after the other, for example "Office", then the stored goal.

## Main flow

1. On the details page, the operator selects "Office", then selects the stored over-limit goal.
2. Without waiting, the operator fills "Goal text" with `word word`.
3. The field reads `word word`. No later effect of the selection puts the stored goal's text back or empties the field (FR-GOAL-CHOICE-030).
4. The field is not marked invalid, the message is absent, the helper text is shown and **Save goal** is available (FR-GOAL-CHOICE-030, FR-PURCHASE-GOAL-015, -016).
5. The operator saves; the item's goal is `word word`.

## Alternatives and errors

- **Add-item form:** the operator selects an existing goal (or "New goal"), then types or pastes `word word` at once. The field keeps the text, **Add item** is available, and the add request carries `word word` (FR-GOAL-CHOICE-030).
- **Option already selected:** the operator selects the option that is already selected and types at once; the text stays (FR-GOAL-CHOICE-030).
- **"New goal":** the operator selects "New goal" and types at once; the text stays (FR-GOAL-CHOICE-030).
- **New selection:** the operator selects another option after typing; the typed text is replaced by that option's content (FR-GOAL-CHOICE-014). Only a new selection by the operator replaces the text.
- **Typed text over the limit:** the validity mark, the message and the unavailable save action follow the typed text, as before (FR-PURCHASE-GOAL-015, -016).

## Postconditions

- The goal added or saved is the text the operator typed.
- Apart from this, the goal choice and the length limit behave as before (FR-GOAL-CHOICE-035).
