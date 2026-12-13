# Test cases — issue #414

Levels: e2e = Playwright in `tests/` with mocked API. Focus is checked with the same wait as the other focus checks of the spec file (no longer timeout).

| ID | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-001 | FR-APP-MENU-010 a, d; UC-APP-MENU-004 | e2e | Given a page with the **Application menu** control focused and the settings request held. When Enter, ArrowDown, Enter open Settings, Tab ×5 and Shift+Tab ×6 are pressed, Then the modal is visible and the focused element is inside it after each press. | Loading state; keyboard only |
| TC-002 | FR-APP-MENU-010 a; UC-APP-MENU-004 | e2e | Given TC-001 state, When the settings request is released and the same Tab/Shift+Tab presses are made, Then focus stays inside the modal after each press. | Loaded state |
| TC-003 | FR-APP-MENU-010 a, d; FR-APP-MENU-004; UC-APP-MENU-004 | e2e | Given the loaded modal, When one Escape is pressed, Then the modal is gone, **Application menu** has focus and `aria-expanded="false"`. | One Escape only, no second one |
| TC-004 | FR-APP-MENU-010 d; UC-APP-MENU-004 | e2e | Given the loaded modal, for each control (an input, a remove button, Cancel, Save, the close button) When focus is put there by Tab/Shift+Tab and Escape is pressed once, Then the modal is closed and the menu control has focus. | Every control type |
| TC-005 | FR-APP-MENU-010 b; UC-APP-MENU-004 | e2e | Given the settings request fails, When Enter, ArrowDown, Enter open Settings, Then the load error text shows, focus stays inside the modal over 5 Tab and 6 Shift+Tab, and one Escape closes it with focus on the menu control. | Load error |
| TC-006 | FR-APP-MENU-010; UC-APP-MENU-004 | e2e | Given Settings is loading, When one Escape is pressed, Then the modal closes and the menu control has focus. | Escape while loading |
| TC-007 | FR-APP-MENU-010 c; UC-APP-MENU-004 | e2e | Given CPU throttling of 6× (CDP), When sequence TC-001–TC-003 runs in 5 consecutive rounds, Then every round ends with the modal closed and focus on the menu control. | Busy or slow device; repeated rounds |
| TC-008 | FR-APP-MENU-010 c; FR-APP-MENU-011 | e2e | Given the spec file containing QA-SET-F01, When it is run 10 consecutive times, Then all 10 runs pass. | Flakiness |
| TC-009 | FR-APP-MENU-010; UC-APP-MENU-004 | e2e | Given the same keys sent without delay between presses and with delays, When the sequence ends with Escape, Then the outcome is identical: closed modal, menu control focused. | Fast vs slow keys |
| TC-010 | FR-APP-MENU-011 | e2e | Given QA-SET-F01, When it reaches the focus check after Escape, Then it asserts the **Application menu** control is focused using the default expect timeout, not a longer one than the file's other focus checks. | No lengthened wait |
| TC-011 | FR-APP-MENU-011 | e2e | Given the full suite, When `npx playwright test` runs, Then the exit code is 0, including the header-menu specs for arrow and Escape keys (FR-APP-MENU-007, -009), the Information modal (FR-APP-INFO-*) and Settings focus containment/saving (FR-LBC-SET-*, FR-SECRET-*). | No regression |
| TC-012 | FR-APP-MENU-011 | integration | Given the repository, When `gofmt -l .`, `go vet ./...`, `go test ./...`, `node --test scripts/*.test.mjs` and `npm run build` run, Then gofmt prints nothing and every command exits 0. | Whole suite |
