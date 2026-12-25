# UC-GOAL-CHOICE-009 — Keep the typed goal when the goal list changes while editing

**Primary actor:** Operator (in protected mode, the logged-in user)
**Supporting systems:** PriceFollower application, item details page
**Trigger:** The operator types a goal on the details page while the page reloads the item and its goal list.
**Origin:** Issue #412 (merging #331 and #332, review of issue #304). No behaviour change: the use case records existing behaviour.
**Covers:** FR-GOAL-CHOICE-003, FR-GOAL-CHOICE-021, FR-GOAL-CHOICE-023, FR-GOAL-CHOICE-026

## Preconditions

- The operator owns an item without a goal, and no item has a goal, so the details page shows only the free-text goal field (FR-GOAL-CHOICE-003).

## Main flow

1. The operator types "Office" in the goal field.
2. Meanwhile the page reloads the item, and a goal "Gaming" has been set elsewhere, so existing goals now exist and the drop-down appears.
3. The drop-down shows "New goal", the "Goal text" field still reads "Office" and **Save goal** sends the goal "Office" (FR-GOAL-CHOICE-023).

## Alternatives and errors

- **Item's goal missing from the loaded list:** when the loaded list does not contain the item's own goal, the drop-down still offers it, placed alphabetically among the others (letter case and accents ignored, `œ` read as `oe`), between "No goal" (first) and "New goal" (last). With the list "browsing", "gaming" and the goal "Gaming", the options are "No goal", "browsing", "Gaming", "gaming", "New goal" (FR-GOAL-CHOICE-021).
- **Goal already in the list, or no goal:** the list is offered unchanged (FR-GOAL-CHOICE-021).

## Postconditions

- The typed text is not lost; the options and their order are as before this clean-up (FR-GOAL-CHOICE-026).
