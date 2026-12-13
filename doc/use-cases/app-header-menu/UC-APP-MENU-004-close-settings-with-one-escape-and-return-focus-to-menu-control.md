# UC-APP-MENU-004 — Close Settings with one Escape and return focus to the header menu control

**Primary actor:** Keyboard user (regular user, or operator in open mode), possibly on a busy or slow device
**Trigger:** The actor opened Settings from the header menu with the keyboard, moved focus around the modal with Tab and Shift+Tab, and presses Escape once.
**Origin:** Issue #414: the full test suite failed on `master`; after Escape closed the Settings modal, focus was not on the menu control in 2 of 3 runs.
**Covers:** FR-APP-MENU-004, FR-APP-MENU-010

## Preconditions

- Any application page is displayed and no modal is open.
- The header menu is closed and its control (**Application menu**) has keyboard focus.
- The menu entries are, in order, **Information**, **Settings**, then **Log out** for a regular user.

## Main flow

1. The actor presses Enter on the menu control; the menu opens.
2. The actor presses ArrowDown to the **Settings** entry and presses Enter; the menu closes and the Settings modal opens, its settings still loading.
3. Focus is inside the modal. The actor presses Tab 5 times and Shift+Tab 6 times; focus stays inside the modal throughout.
4. The settings finish loading. The actor repeats the Tab and Shift+Tab presses of step 3; focus stays inside the modal.
5. The actor ends the moves on any control of the loaded modal (an input, a remove button, Cancel, Save or the close button) and presses Escape once.
6. The modal closes and focus is on the **Application menu** control, which reports the collapsed state. No second Escape is needed.

## Alternatives and errors

- **Settings fail to load:** the actor opens Settings again with Enter, ArrowDown, Enter on the control. The load error shows, focus is inside the modal and stays inside it over the same Tab and Shift+Tab presses. One Escape closes the modal and focus is on the **Application menu** control (FR-APP-MENU-010 b).
- **Escape while settings are still loading:** one Escape closes the modal and focus is on the control, as in step 6.
- **Busy or slow device** (about six times slower): the result is the same as on an idle device, in each of 5 consecutive rounds of steps 1–6, and in each of 10 consecutive runs (FR-APP-MENU-010 c).
- **Keys pressed slowly:** the same result as in steps 3–6.

## Postconditions

- The Settings modal is closed, the **Application menu** control has focus and reports the collapsed state.
- Nothing was saved or changed; the page, its data and the URL are unchanged.
