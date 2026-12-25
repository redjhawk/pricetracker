# Test cases: issue #412 (purchase goal limit, goal choice clean-up)

Message M = `The purchase goal must have at most 3 lines and 300 characters.` Helper H1 = `Sent to the AI review, e.g. what you will use the item for. At most 3 lines and 300 characters.` Helper H2 = `Changes apply to this item only. At most 3 lines and 300 characters.` `⏎` is a line break. Levels: unit (Go test or frontend unit test next to the code), integration (real SQLite in a temp dir, real handlers via `httptest`), e2e (Playwright in `tests/`, API mocked).

## A. Goal limit: validation rules

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-001 | FR-PURCHASE-GOAL-010, FR-PURCHASE-GOAL-011, FR-PURCHASE-GOAL-007 | unit (service validation function) | Given goals; When validated; Then accepted: 300×`a`; 300×`é`; 300×`😀`; `a⏎b⏎c`; `a⏎b⏎c⏎` (trailing break); 5 spaces+⏎+300×`a`+5 spaces+⏎; 299×`a` with one break in the middle (300 chars, 2 lines); `""`; `"  ⏎ "`. Refused (error text M): 301×`a`; 301×`😀`; `a⏎b⏎c⏎d`; `a⏎⏎b⏎c`; 299×`a` with two breaks (301 chars, 3 lines → refused by characters); `a\r\nb\r\nc\r\nd`; `a\rb\rc\rd`. | Boundary 300/301; code points not bytes; empty line counts as a line; CRLF is one break, two characters: `a\r\nb\r\nc` accepted; 3 lines with 299 chars + 2 CRLF = 301 refused; tabs trimmed. |
| TC-002 | FR-PURCHASE-GOAL-010, FR-PURCHASE-GOAL-011 | unit (frontend validator) | Given the same inputs as TC-001; When the client validator is called; Then it gives the same accept/refuse result for every input (literal expected table). | Same boundaries; client and server agree on emoji, CRLF, trailing whitespace. |

## B. API

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-003 | FR-PURCHASE-GOAL-012, -010, -011, FR-PURCHASE-GOAL-007 | integration | Given an empty database; When `POST /api/v1/items` with a valid LeBoncoin URL and a 301-char goal; Then a validation error response (4xx, same shape as other validation errors) carrying M, `GET /api/v1/items` is still empty, no price check and no AI review started. | Same with a 4-line goal; with an Amazon URL; no goal row is created. |
| TC-004 | FR-PURCHASE-GOAL-012, -010, FR-PURCHASE-GOAL-007, FR-AMZ-ITEM-AIR-004 | integration | When `POST /api/v1/items` with a 300-char goal (LeBoncoin, then Amazon), and with a 3-line goal, and with a goal of 300 chars plus surrounding spaces/line break; Then each item is added and its details show the goal (trimmed, 300 chars). | Whitespace-only goal → item added with empty goal. |
| TC-005 | FR-PURCHASE-GOAL-013, FR-PURCHASE-GOAL-010, FR-PURCHASE-GOAL-011 | integration | Given an item with goal `old`; When `PUT /api/v1/items/{id}/purchase-goal` with a 4-line goal, then with 301 chars; Then error carrying M each time, details still show `old`, no new pending review. | LeBoncoin and Amazon items; exact 300 chars / 3 lines accepted and stored, review starts. |
| TC-006 | FR-PURCHASE-GOAL-013, -010, FR-AMZ-ITEM-AIR-004 | integration | Given an item with goal `old`; When PUT with `""` and with whitespace only; Then success, goal is empty. | Clearing is accepted even if the stored goal is above the limit. |
| TC-007 | FR-PURCHASE-GOAL-014, -013 | integration | Given an item whose stored goal is 500 chars on 5 lines (inserted directly in the database); When details are read, the goal is sent in a requested AI review (fake AI records the input), the server is restarted on the same database file; Then details show the 500 chars, the AI input contains the whole goal, goal unchanged after restart. | Both LeBoncoin and Amazon item. |
| TC-008 | FR-PURCHASE-GOAL-013, -014 | integration | Given the stored over-limit goal of TC-007; When PUT with exactly that goal (also with surrounding whitespace); Then success with no change and no review started. When PUT with a different goal above the limit; Then error M and the stored goal stays. When PUT with a goal within the limit; Then it replaces it and a review starts. | Repeated identical PUT; replacement then re-PUT of the old long goal is refused. |
| TC-009 | FR-PURCHASE-GOAL-014, FR-GOAL-CHOICE-001, -015 | integration | Given an item with a 500-char goal; When `GET /api/v1/purchase-goals`; Then the list contains the full 500-char text. | Not cut. |
| TC-010 | FR-PURCHASE-GOAL-007, FR-PURCHASE-GOAL-010 | integration | Given a 10 kB goal body to POST and PUT; Then both are refused with M (the 1 MiB body cap is no longer the only rule). | Body above 1 MiB keeps its transport error. |

## C. Frontend limit (e2e, API mocked)

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-011 | FR-PURCHASE-GOAL-015, FR-GOAL-CHOICE-026 | e2e | Given the add-item form with no existing goals (free-text field); Then the goal field's helper text is exactly H1. Given existing goals (drop-down), the "Goal text" field helper reads exactly H2. | Both modes of the add-item form. |
| TC-012 | FR-PURCHASE-GOAL-015, -016 | e2e | Given LeBoncoin and Amazon details pages (with and without existing goals); Then the goal field shows H1 (free text) or H2 (drop-down) while within the limit. | Both item kinds. |
| TC-013 | FR-PURCHASE-GOAL-016, -010 | e2e | Given the add-item form with a valid URL; When 301 chars are pasted; Then the field is invalid and shows M instead of the helper, all 301 chars are kept, **Add item** is disabled and clicking sends no `POST`. When one character is deleted; Then M disappears, H1 returns, **Add item** is enabled and sends `POST` with the 300 chars. | Fourth line typed with the keyboard (Enter ×3) → invalid; removing it → valid; Enter key in the form does not submit while invalid; 300 chars + trailing line break is valid; emoji count as one. |
| TC-014 | FR-PURCHASE-GOAL-016, -013, FR-GOAL-CHOICE-010 | e2e | Given a details page with goal `old`; When the text becomes 4 lines; Then field invalid with M, text kept, **Save goal** disabled, no `PUT`. When shortened to 3 lines; Then M gone and **Save goal** enabled; click sends the `PUT` with the goal. | LeBoncoin and Amazon; identical to stored goal keeps **Save goal** disabled; with drop-down, "New goal" selected text and an existing goal option edited. |
| TC-015 | FR-PURCHASE-GOAL-016, -014, FR-GOAL-CHOICE-015 | e2e | Given an item with a stored 500-char/5-line goal; Then the details field shows it in full, invalid with M, **Save goal** disabled. When "No goal" is selected; Then **Save goal** enabled. Reloading the stored state and selecting another within-limit goal also enables it. Shortening the text enables it. | "No goal" selected: limit does not apply and no message. |
| TC-016 | FR-PURCHASE-GOAL-016, -014, FR-GOAL-CHOICE-001 | e2e | Given the add-item form with the existing goals including a 500-char one; When it is selected; Then the full text is shown, invalid with M, **Add item** disabled; selecting another option or shortening enables it. | "No goal" option enables it. |
| TC-017 | FR-PURCHASE-GOAL-017, -012 | e2e | Given the add-item form with a goal within the limit and the mocked `POST` answering the validation error with M; When **Add item** is clicked; Then the "Could not add item" error shows M, URL, selected option and goal text are kept. | Free-text and drop-down modes. |
| TC-018 | FR-PURCHASE-GOAL-017, -013 | e2e | Given a details page and the mocked `PUT` answering the validation error with M; When **Save goal** is clicked; Then "Could not save purchase goal" shows M, selection and text are kept, stored goal unchanged on screen. | LeBoncoin and Amazon. |

## D. Goal choice clean-up (issues #328, #330, #331, #332)

| TC | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-019 | FR-GOAL-CHOICE-022, -020, -026 | integration (`internal/service/purchase_goal_choice_test.go`) | Given items with goals `zoom`, `écran`, `dessin`, `ecran`, `Œuvre`, `ordinateur`; When the existing goals are listed; Then exactly `dessin`, `ecran`, `écran`, `Œuvre`, `ordinateur`, `zoom` (literal; byte order `dessin, ecran, ordinateur, zoom, écran, Œuvre` would fail). | Same via `GET /api/v1/purchase-goals`; case and accent ties by exact text. Documented as a corner case of the existing-goals order. |
| TC-020 | FR-GOAL-CHOICE-021, -020, -026 | unit (`withGoal`) | Given server list `["dessin","ecran","écran","Œuvre","zoom"]` and goal `ordinateur`; Then `["dessin","ecran","écran","Œuvre","ordinateur","zoom"]`. List `["dessin","ecran","Œuvre","ordinateur","zoom"]` and goal `écran` → `["dessin","ecran","écran","Œuvre","ordinateur","zoom"]`. List `["browsing","gaming"]`, goal `Gaming` → `["browsing","Gaming","gaming"]`. | Goal already in the list, empty goal → list unchanged; goal after all → appended; empty list; the input list is not mutated. |
| TC-021 | FR-GOAL-CHOICE-021, -026 | e2e | Given a details page whose item goal is missing from the loaded list `["browsing","gaming"]` with goal `Gaming`; Then options are "No goal", "browsing", "Gaming", "gaming", "New goal". | "No goal" first and "New goal" last. |
| TC-022 | FR-GOAL-CHOICE-023, -026 | e2e (in a spec run by `playwright.config.ts`, e.g. `tests/leboncoin-purchase-goal.spec.ts`, so that it is not skipped) | Given an item without a goal and `GET /api/v1/purchase-goals` empty (free text); When `Office` is typed and the polled `GET /api/v1/items/:id` then returns goal `Gaming`; Then the drop-down appears showing "New goal", "Goal text" reads `Office`, and **Save goal** sends `PUT` with `purchaseGoal: "Office"`. | Fails if typing keeps "No goal" selected. |
| TC-023 | FR-GOAL-CHOICE-024, -026 | unit (`usePurchaseGoals` hook) | Given a mocked `listPurchaseGoals`; Then: first load fails → `failed` and free-text; reload fails → goals kept and no loading indicator; reload succeeds → new goals without loading indicator; an older request resolving after a newer one is ignored; an answer after unmount is ignored. | Out-of-order answers. |
| TC-024 | FR-GOAL-CHOICE-024, -020, -025 | unit (source check, Node/Go test or script test) | Given the sources; Then `listPurchaseGoals(` appears once in `src/purchaseGoalChoice.ts`, the outdated-answer comparison once, `baseLetters` and `compareGoals` are absent from `src`. | |
| TC-025 | FR-GOAL-CHOICE-025 | unit (documentation check) | Given `doc/specifications/purchase-goal-choice/technical.md`; Then it does not contain `mirror of the server comparator`, and the `withGoal` text describes FR-GOAL-CHOICE-021 placement. | |
| TC-026 | FR-GOAL-CHOICE-026, -020 | e2e + integration | Given the existing suites (`go test ./...`, `npx playwright test` including `tests/leboncoin-purchase-goal.spec.ts`); Then they pass unchanged; existing examples of FR-GOAL-CHOICE-005, -006, -016 keep their options and order. | |

## Coverage

- FR-AMZ-ITEM-AIR-004: TC-004, TC-006, TC-012
- FR-PURCHASE-GOAL-007: TC-001, TC-003, TC-004, TC-010
- FR-PURCHASE-GOAL-010: TC-001, TC-002, TC-003, TC-004, TC-005, TC-006, TC-010, TC-013
- FR-PURCHASE-GOAL-011: TC-001, TC-002, TC-005
- FR-PURCHASE-GOAL-012: TC-003, TC-004, TC-017
- FR-PURCHASE-GOAL-013: TC-005, TC-006, TC-008, TC-014, TC-018
- FR-PURCHASE-GOAL-014: TC-007, TC-008, TC-009, TC-015, TC-016
- FR-PURCHASE-GOAL-015: TC-011, TC-012
- FR-PURCHASE-GOAL-016: TC-012, TC-013, TC-014, TC-015, TC-016
- FR-PURCHASE-GOAL-017: TC-017, TC-018
- FR-GOAL-CHOICE-020: TC-019, TC-020, TC-024, TC-026
- FR-GOAL-CHOICE-021: TC-020, TC-021
- FR-GOAL-CHOICE-022: TC-019
- FR-GOAL-CHOICE-023: TC-022
- FR-GOAL-CHOICE-024: TC-023, TC-024
- FR-GOAL-CHOICE-025: TC-024, TC-025
- FR-GOAL-CHOICE-026: TC-019, TC-020, TC-021, TC-022, TC-023, TC-026

Use cases: UC-GOAL-LIM-001 (TC-011, -013, -016, -017), UC-GOAL-LIM-002 (TC-012, -014, -018), UC-GOAL-LIM-003 (TC-007–009, -015, -016), UC-GOAL-LIM-004 (TC-001, -003, -005, -006), UC-GOAL-CHOICE-009 (TC-020–022), UC-AMZ-ITEM-AIR-001/002 (TC-004, -006, -012).
