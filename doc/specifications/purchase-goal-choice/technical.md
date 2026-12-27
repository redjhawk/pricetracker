# Technical specification: choose an existing purchase goal

Status: ready; TS-GOAL-CHOICE-010–012 implemented (issue #373, maintenance: no behaviour change); TS-GOAL-CHOICE-013–015 implemented (issue #329, maintenance: no behaviour change); TS-GOAL-CHOICE-016–021 implemented (issue #412, maintenance: no behaviour change); TS-GOAL-CHOICE-022–027 implemented (issue #459)
Functional specification: [functional.md](functional.md) (ready, FR-GOAL-CHOICE-001–036)
Test cases: issue #304 [testcases.md](../../changes/2026-11-24-0833-issue-304-ai-purchase-goal-let-the-user-to-choose/testcases.md) (TC-001–TC-014); issue #373 [testcases.md](../../changes/2026-11-27-2251-issue-373-fix-stale-doc-comment-on-store-purchaseg/testcases.md) (TC-001–TC-003); issue #329 [testcases.md](../../changes/2026-12-25-0005-issue-329-mark-purchase-goal-choice-as-implemented/testcases.md) (TC-001–TC-004); issue #412 [testcases.md](../../changes/2026-12-25-0438-issue-412-purchase-goal-limit-it-to-3-lines-and-30/testcases.md) (TC-019–TC-026)
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), section "LeBoncoin purchase goal (2026-10-04)" → "List the existing purchase goals (issue #304)"
Extends: [LeBoncoin purchase goal technical specification](../leboncoin-purchase-goal/technical.md)

## Summary

The list of existing goals is not stored: the server derives it at each request from the requester's items (LeBoncoin and Amazon) (`GET /api/v1/purchase-goals`). Choosing a goal is purely client-side: the chosen or edited text is sent through the unchanged `POST /api/v1/items` and `PUT /api/v1/items/{id}/purchase-goal`. Copy semantics (FR-GOAL-CHOICE-007) and list maintenance (FR-GOAL-CHOICE-008) follow from this without new writes, tables or migrations.

## Requirement mapping

| Technical ID | Functional IDs | Technical solution |
| --- | --- | --- |
| TS-GOAL-CHOICE-001 | FR-GOAL-CHOICE-005, -006, -008, -009, -011 | Store `PurchaseGoals(ctx, ownerID)` selects the distinct non-empty goals of the owner's tracked items (both platforms since issue #305) (exact match, `BINARY` collation). Service `PurchaseGoals(ctx)` uses `ownerFrom(ctx)` and sorts alphabetically: base letters (case and accents ignored), then `strings.ToLower` comparison, then exact byte order. Derived at each call, so additions, deletions and goal changes are reflected at once and a goal disappears with its last item. |
| TS-GOAL-CHOICE-002 | FR-GOAL-CHOICE-001, -003, -013 | `GET /api/v1/purchase-goals` → `200 {"purchaseGoals": [...]}` (`[]` when none), behind the existing access checks of `handleAPI`; other methods `405` with `Allow: GET`; storage error `500 INTERNAL_ERROR`. |
| TS-GOAL-CHOICE-003 | FR-GOAL-CHOICE-001, -008, -012, -013 | Frontend `listPurchaseGoals()` in `src/api/items.ts` and hook `usePurchaseGoals(active)` with states `loading` / `ready` / `failed`; fetched each time the add-item form opens and when the details goal entry mounts or after a successful save. |
| TS-GOAL-CHOICE-004 | FR-GOAL-CHOICE-001, -002, -004, -006, -014, -015, -016 | Presentational `PurchaseGoalChoice` component: Carbon `Dropdown` ("No goal", goals in server order, "New goal") plus a `TextArea` for the goal text; selection rules of FR-GOAL-CHOICE-014; four-word labels (`goalLabel`). |
| TS-GOAL-CHOICE-005 | FR-GOAL-CHOICE-001, -002, -003, -009, -012, -013, -014 | `AddItemModal` uses `usePurchaseGoals(open)` and `PurchaseGoalChoice`; sends `goalToSave(...)` as `purchaseGoal` for every URL. |
| TS-GOAL-CHOICE-006 | FR-GOAL-CHOICE-003, -010, -013, -014, -015 | Details `PurchaseGoal` uses `PurchaseGoalChoice`, merges the item's own goal into the list, enables **Save goal** only when the goal to save differs from the stored one, reloads the goals after a successful save. |
| TS-GOAL-CHOICE-007 | FR-GOAL-CHOICE-007, -015 | No backend change: each item keeps its own `purchase_goal` column value; the existing `SetPurchaseGoal` writes one item and starts a review only for it. Selecting an existing goal copies its text into the request. |
| TS-GOAL-CHOICE-008 | FR-GOAL-CHOICE-011 | Shared items do not exist yet (FR-SHARE-004 not implemented): every item returned by the API is owned by the requester (`ownedListing`). The goal choice is rendered only in the owner's editable goal entry; when sharing adds its read-only marker to the item response, `ItemDetail` must render the goal as read-only text instead of `PurchaseGoal`. The list itself never contains other users' goals (TS-GOAL-CHOICE-001). |
| TS-GOAL-CHOICE-009 | FR-GOAL-CHOICE-004, -016 | Accessibility and narrow screens: visible labels (`titleText`, `labelText`), downshift keyboard model of the Carbon `Dropdown`, `autoAlign` floating menu, Carbon's one-line option labels, existing `role="status"` success notification. |
| TS-GOAL-CHOICE-010 | FR-GOAL-CHOICE-017 | The one-line doc comment directly above `func (s *Store) PurchaseGoals` in `internal/store/store.go` is rewritten to name the owner's tracked items (LeBoncoin and Amazon) (issue #373). |
| TS-GOAL-CHOICE-011 | FR-GOAL-CHOICE-018 | Signature, SQL query (no platform filter) and body of `Store.PurchaseGoals` unchanged (issue #373). |
| TS-GOAL-CHOICE-012 | FR-GOAL-CHOICE-019 | No other file outside `doc/` changes; no test file is added (proved by repository checks and the existing suites, issue #373). |
| TS-GOAL-CHOICE-013 | FR-GOAL-CHOICE-020 | The status cell of the Purchase goal choice row in `doc/FUNCTIONAL_SPECIFICATIONS.md` is replaced by the literal text of FR-GOAL-CHOICE-020 (issue #329). |
| TS-GOAL-CHOICE-014 | FR-GOAL-CHOICE-021 | The `Status:` line of `functional.md` is replaced by the literal text of FR-GOAL-CHOICE-021 (issue #329). |
| TS-GOAL-CHOICE-015 | FR-GOAL-CHOICE-022 | Nothing else changes: other cells and rows, FR-GOAL-CHOICE-001–019, the change records, `doc/todo/` and the TC-014 `test.fixme` stay as they are (issue #329). |

## API

Defined in `API_SPECIFICATION.md` ("List the existing purchase goals (issue #304)"):

- `GET /api/v1/purchase-goals` → `200 { "purchaseGoals": string[] }`, ordered and merged by the server; `[]`, never `null`.
- Order (review R1-02): alphabetical, in three steps. First by the base letters: the text in Unicode lower case, with the Latin letters with diacritics mapped to their base letters (`à á â ã ä å` → `a`, `ç` → `c`, `ð` → `d`, `è é ê ë` → `e`, `ì í î ï` → `i`, `ñ` → `n`, `ò ó ô õ ö ø` → `o`, `ù ú û ü` → `u`, `ý ÿ` → `y`) and the ligatures expanded (`æ` → `ae`, `œ` → `oe`, `ß` → `ss`), compared in byte order. Then by the lower-case text. Then by the exact text (byte order). So `"écran"` comes between `"dessin"` and `"zoom"`, `"ecran"` before `"écran"`, and `"Gaming"` before `"gaming"`. For ASCII texts this is the previous order.
- Errors: `401 AUTH_REQUIRED` (protected mode, no session), `403 FORBIDDEN` (admin), `405 METHOD_NOT_ALLOWED` (`Allow: GET`), `500 INTERNAL_ERROR`.
- `POST /api/v1/items` and `PUT /api/v1/items/{id}/purchase-goal`: unchanged.
- Compatibility: additive endpoint; existing clients unaffected. A path outside `/api/v1/items/` is used so it cannot collide with item ids in the `/api/v1/items/{id}` routes.

## Backend

### Store (`internal/store/store.go`)

```go
// PurchaseGoals returns the distinct non-empty purchase goals of the owner's tracked items (LeBoncoin and Amazon), unordered.
func (s *Store) PurchaseGoals(ctx context.Context, ownerID int64) ([]string, error)
```

SQL: `SELECT DISTINCT purchase_goal FROM items WHERE owner_id = ? AND tracked = 1 AND purchase_goal <> ''`. The column has the default `BINARY` collation, so `DISTINCT` merges only identical texts (case, spacing and line breaks kept). Rows are scanned into a slice initialised as `[]string{}`. No schema change, no migration, no index (one owner has few items; the query is a scan of `items` like `List`).

### Service (`internal/service/purchase_goal.go`)

```go
// PurchaseGoals returns the requester's existing purchase goals in display order.
func (s *Service) PurchaseGoals(ctx context.Context) ([]string, error)
```

- Calls `s.store.PurchaseGoals(ctx, ownerFrom(ctx))`. Owner 0 in open mode holds all items (FR-MODE-001/-002), as for `List`.
- Drops entries for which `strings.TrimSpace` is empty (defence for rows written outside the service; the service already stores trimmed goals).
- Sorts with `slices.SortFunc(goals, compareGoals)`, the order of `API_SPECIFICATION.md`: compare the lower-case texts with Latin diacritics mapped to their base letters and ligatures expanded (`baseLetters`, a `strings.Replacer`); on equality compare `strings.ToLower(a)` with `strings.ToLower(b)`; then `a` with `b` (`strings.Compare`). Gives "browsing", "écran", "Gaming", "gaming", … deterministically, with accented first letters among their base letters (FR-GOAL-CHOICE-006 for French goals). The mapping covers the Latin-1 letters and `œ`; `golang.org/x/text/collate` would cover all scripts but adds a dependency, which this change avoids.
- Read only; no transaction, lock or interaction with reviews. Concurrent goal changes are seen by the next request.
- Unchanged: `Add` (trims and stores the goal for both platforms since issue #305, so an Amazon add with a goal joins the list), `SetPurchaseGoal` (one item, review only for that item, unchanged text → no write, no review), `Remove` (owner-checked; a refused removal leaves the list as is).

### HTTP (`internal/httpapi/purchase_goal.go`, `internal/httpapi/server.go`)

- `handleData` routes `path == "/api/v1/purchase-goals"` to new `handlePurchaseGoals(w, r)` before the item routes; it therefore runs after `handleAPI`'s login, mode and admin checks.
- `handlePurchaseGoals`: method other than GET → `Allow: GET` + `405 METHOD_NOT_ALLOWED`; service error → `serverError` (`500`); success → `writeJSON(w, 200, map[string]any{"purchaseGoals": goals})`.

## Frontend

### API module (`src/api/items.ts`)

```ts
export async function listPurchaseGoals(): Promise<string[]>  // GET /api/v1/purchase-goals → response.purchaseGoals
```

### Goal choice helpers (`src/purchaseGoalChoice.ts`, new)

```ts
export type GoalOption = { kind: "none" } | { kind: "existing"; goal: string } | { kind: "new" };
export interface GoalChoice { option: GoalOption; text: string }
export type GoalsState = { status: "loading" } | { status: "ready"; goals: string[] } | { status: "failed" };
```

- `goalLabel(goal)`: `goal.trim().split(/\s+/)`; more than four words → first four joined by one space + `"…"`; otherwise the words joined by one space (one line, FR-GOAL-CHOICE-016).
- `choiceFor(goal)`: `""` → `{ option: none, text: "" }`; otherwise `{ option: existing goal, text: goal }`.
- `goalToSave(goals, choice)`: `loading` → `""`; free-text mode (`failed`, or `ready` with an empty list) → `choice.text`; choice mode → `""` for "No goal", otherwise `choice.text`. The server trims.
- `withGoal(goals, goal)`: returns `goals` unchanged when `goal` is empty or already in the list; otherwise a new array (the input is not mutated) with `goal` inserted just before the first server goal that comes after it (FR-GOAL-CHOICE-024), or last when none does. The server order is kept; the client does not sort and holds no base-letter table. "Comes after" uses one module-level `Intl.Collator("en", { sensitivity: "base" })` (case and accents ignored, `œ` read as `oe`), and on equality the exact text compared by UTF-16 code units. Used by the details page so the item's own goal is always an option even if the list is stale (issue #412 replaces the former copy of the server comparator).
- `usePurchaseGoals(active: boolean): { state: GoalsState; reload(): void }`: when `active` becomes true, sets `loading` and calls `listPurchaseGoals()`; success → `ready`, any error (HTTP or network) → `failed`. Answers arriving after `active` became false or after a newer request are ignored (request counter in a ref). `reload()` refetches without going back to `loading`; on failure it keeps the previous state. Both share one internal `load(setFailedOnError: boolean)` (issue #412, FR-GOAL-CHOICE-027).

### `PurchaseGoalChoice` component (`src/components/PurchaseGoalChoice.tsx`, new, presentational)

Props: `id`, `label`, `helperText`, `goals: GoalsState`, `value: GoalChoice`, `onChange(value: GoalChoice)`, `disabled`.

- `loading`: `InlineLoading` "Loading your purchase goals…" (no field; FR-GOAL-CHOICE-012).
- Free-text mode (`failed`, or `ready` with no goal): the current `TextArea` exactly as today: `id={id}`, `labelText={label}`, `helperText`, `rows={3}`, value `value.text`; typing changes `text`, and an option "No goal" becomes "New goal" (`goalToSave` is the same in free-text mode), so if polling makes the list non-empty while the user types, the choice mode shows "New goal" with the typed text instead of hiding it under "No goal" and saving `""` (FR-GOAL-CHOICE-003, -013, -014). Existing ids and labels are kept, so existing e2e tests keep passing.
- Choice mode (`ready` with at least one goal):
  - Carbon `Dropdown` `id={`${id}-choice`}`, `titleText={label}`, `helperText`, `label="No goal"`, `autoAlign`, `items` = memoised option objects `[none, ...goals.map(existing), new]` (stable references; `selectedItem` is the option object matching `value.option`), `itemToString`: "No goal" / `goalLabel(goal)` / "New goal". Two goals with the same label remain separate objects in server order.
  - Selection (`onChange`): existing goal → `{ option, text: goal }` (full text); "New goal" → `{ option, text: "" }`; "No goal" → `{ option, text: "" }`. Re-selecting the already selected option does not fire `onChange` in downshift; it is detected with `downshiftProps.onStateChange` (selection types `ItemClick`, `ToggleButtonKeyDownEnter`, `ToggleButtonKeyDownSpaceButton` with no `selectedItem` in the changes and the menu closing) and re-applies the same rule, so "Gaming" → edit → "Gaming" restores "Gaming" (TC-008). `downshift` (9.4, installed through `@carbon/react`) is not a direct dependency and must not be added to `package.json`: compare `type` with the values in local constants. Downshift uses strings in development builds (`"__item_click__"`, `"__togglebutton_keydown_enter__"`, `"__togglebutton_keydown_space_button__"`) and numbers in production builds (`14`, `7`, `8` for `useSelect` in 9.4), so both are listed. A keyboard re-selection also requires `highlightedIndex` in the changes, so Enter with no highlighted option does not reset the text.
  - When the option is not "No goal": `TextArea` `id={id}`, `labelText="Goal text"`, `helperText="Changes apply to this item only."`, `rows={3}`, value `value.text`; typing changes `text` and keeps the option (the drop-down still shows the selected goal, FR-GOAL-CHOICE-015).
  - `disabled` disables both controls.

### Add-item form (`src/components/AddItemModal.tsx`)

- `const goals = usePurchaseGoals(open)`; state `choice: GoalChoice`, initially and after close/success `{ option: none, text: "" }`. The list is fetched again at every opening (FR-GOAL-CHOICE-008).
- Renders `PurchaseGoalChoice` with `id="add-item-purchase-goal"`, `label="Purchase goal (optional)"`, the current helper text, `disabled={submitting}`.
- Submit sends `onAdded(url.trim(), goalToSave(goals.state, choice))` for any URL (Amazon included, FR-GOAL-CHOICE-009; stored since issue #305). While loading the add action stays enabled and sends `""`. On failure the dialog, selection and text stay.
- `App.tsx` `handleAdd` is unchanged.

### Details page (`src/components/PurchaseGoal.tsx`, `src/components/ItemDetail.tsx`)

- `ItemDetail` renders `<PurchaseGoal key={item.id} …>` so state and the goals request reset per item. Shown for LeBoncoin and Amazon items (issue #305).
- `PurchaseGoal` keeps its props (`itemId`, `goal`, `onSaved`) and the existing `dirty` pattern: `choice` is re-synced to `choiceFor(goal)` while not dirty (polling may update `goal`); selecting or typing sets `dirty`.
- `const goals = usePurchaseGoals(true)`; the state passed to `PurchaseGoalChoice` is `goals.state` with `withGoal(goals, goal)` applied when `ready`. So the details page shows the choice once any goal exists, including right after the first goal is saved on a page that showed only the free-text field (TC-009).
- `PurchaseGoalChoice` with `id="purchase-goal"`, `label="Purchase goal"`, the current helper text, `disabled={saving}`.
- While `loading`: only the loading indicator (no **Save goal**). Otherwise **Save goal** as today, disabled when `saving || goalToSave(...).trim() === goal`.
- Save: `savePurchaseGoal(itemId, goalToSave(...))`. Success: as today (`dirty` false, success notification, `onSaved()`), plus `goals.reload()`. Failure: error notification; selection and text kept.

### Read-only shared items

No change now (TS-GOAL-CHOICE-008). TC-014 cannot be exercised until FR-SHARE-004 exists.

### Styles (`src/index.css`)

Carbon defaults suffice for width: the `Dropdown` is full width, its option labels are single-line with ellipsis, and four-word labels keep them short. One rule, `.purchase-goal-choice` (grid, `gap: var(--cds-spacing-05)`, `min-width: 0`), spaces the drop-down and the "Goal text" field in both places; no hard-coded sizes or colours.

### UI states

| State | Add-item form | Details page |
| --- | --- | --- |
| Goals loading | Loading indicator; **Add item** enabled, no goal sent | Loading indicator; no **Save goal** |
| Goals failed | Free-text "Purchase goal (optional)" | Free-text "Purchase goal" + **Save goal** |
| No goal exists | Same as failed | Same as failed |
| Goals available | Drop-down (+ "Goal text" unless "No goal") | Drop-down with the item's goal selected (+ "Goal text") + **Save goal** |
| Saving / adding | Controls disabled, existing progress indicator | Controls disabled, existing progress indicator |
| Save error | — | Error notification; selection and text kept |

## Tests

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-001 | `internal/service/purchase_goal_choice_test.go` (new) | `PurchaseGoals` with `WithPrincipal`; Amazon row with a goal inserted through `database.Insert` or SQL, listed like a LeBoncoin one. |
| TC-002 | `internal/httpapi/purchase_goal_choice_test.go` (new) | `newSettingsServer`; protected and open mode; `[]` checked on the raw body. |
| TC-003 | `internal/service/purchase_goal_choice_test.go` | Uses `Add`, `Remove`, `SetPurchaseGoal`. |
| TC-004 | `internal/service/purchase_goal_choice_test.go` | `newReviewService(t, true)` and the fake reviewer. |
| TC-005 | `internal/httpapi/purchase_goal_choice_test.go` | Open mode, existing listing fetch double. |
| TC-006 – TC-013 | `tests/leboncoin-purchase-goal.spec.ts` (extended) | New mock helper serving `/api/v1/purchase-goals`; existing tests in the file unchanged. |
| TC-014 | `tests/leboncoin-purchase-goal.spec.ts` | `test.fixme` naming TC-014 and the reason (sharing not implemented, TS-GOAL-CHOICE-008). |

The test cases name a new `tests/purchase-goal-choice.spec.ts` added to `testMatch`. `playwright.config.ts` is outside the paths the test and development stages may change, so the e2e tests go into `tests/leboncoin-purchase-goal.spec.ts`, which `testMatch` already lists. No manual follow-up is needed. Moving them to their own file later would need an owner change to `testMatch`.

Accessible names used by the e2e tests: drop-down `combobox` named "Purchase goal (optional)" (add form) or "Purchase goal" (details); options "No goal", goal labels, "New goal"; goal text `textbox` "Goal text" in choice mode and "Purchase goal (optional)" / "Purchase goal" in free-text mode; button "Save goal".

## Files to change

- Backend: `internal/store/store.go`, `internal/service/purchase_goal.go`, `internal/httpapi/purchase_goal.go`, `internal/httpapi/server.go`.
- Frontend: `src/api/items.ts`, `src/purchaseGoalChoice.ts` (new), `src/components/PurchaseGoalChoice.tsx` (new), `src/components/AddItemModal.tsx`, `src/components/PurchaseGoal.tsx`, `src/components/ItemDetail.tsx`, `src/index.css` (only if needed).
- Tests: as in "Tests".
- Documentation: this file; `API_SPECIFICATION.md` (done in this stage).

## Refactoring

The add-form `TextArea` moves into `PurchaseGoalChoice` (free-text mode) so that both places share one goal entry. Reason: FR-GOAL-CHOICE-003/-010 require the same choice in both places. Scope: `AddItemModal.tsx`, `PurchaseGoal.tsx`. Risk: low; ids, labels and helper texts of the free-text field stay the same, and the existing e2e tests (which abort the new request and so get the free-text field) guard it. No other refactoring.

## Risks

- Carbon `Dropdown` inside the `Modal`: without `autoAlign` the menu could be clipped by the modal body; `autoAlign` floats it.
- Re-selection detection relies on downshift state-change types; covered by TC-008.
- Existing e2e specs that abort unknown routes see a failed goals request and must still pass (free-text fallback).

## Verification

`go vet ./...`, `go test ./...`, `npm run build`, `npx playwright test`.

## Issue #373: fix the stale `Store.PurchaseGoals` doc comment

Maintenance only: one source comment line is rewritten; no behaviour changes.

### Backend (`internal/store/store.go`)

On `master`, the line directly above `func (s *Store) PurchaseGoals` reads `// PurchaseGoals returns the distinct non-empty purchase goals of the owner's LeBoncoin items, unordered.` Since issue #305 the query has no platform filter, so Amazon goals are listed too. Replace that single line, in place, with:

```go
// PurchaseGoals returns the distinct non-empty purchase goals of the owner's tracked items (LeBoncoin and Amazon), unordered.
func (s *Store) PurchaseGoals(ctx context.Context, ownerID int64) ([]string, error) {
```

- The comment stays directly above the declaration (no blank line between) and the blank line above it is kept. No code line changes, so `git diff --numstat` is `1 1` and `gofmt -l internal/store` stays empty.
- Validation, persistence, migrations, concurrency: not affected (no code change).
- The Store snippet in "Backend" above already shows the new comment text (updated in this stage).

### API

Not affected: no endpoint, request, response or error changes; `API_SPECIFICATION.md` is unchanged.

### Frontend

Not affected: no frontend file changes.

### Files to change

- `internal/store/store.go` (development stage): the comment line above.
- `doc/specifications/purchase-goal-choice/functional.md`, this file and the `doc/FUNCTIONAL_SPECIFICATIONS.md` row (development stage): FR-GOAL-CHOICE-017–019 and TS-GOAL-CHOICE-010–012 marked implemented.
- Not changed: `doc/todo/issue-304-r3-01.md` and the issue #304 and #305 change folders (FR-GOAL-CHOICE-019).

### Tests

FR-GOAL-CHOICE-019 allows no change outside `doc/` other than `store.go`, so no test file is added or changed, and the change (a comment) cannot make a test go red. The **tests stage** writes `<change folder>/no-tests.md` giving that reason and where each TC is proved (table below); the red gate is then skipped. The **development stage** rewrites the line, runs the checks below and the gates, and restores any other file outside `doc/` that differs from `master`.

| Test case | Proved by |
| --- | --- |
| TC-001 | `go doc ./internal/store Store.PurchaseGoals` shows the new sentence; `grep -c "owner's tracked items (LeBoncoin and Amazon), unordered." internal/store/store.go` is `1`; `grep -n "owner's LeBoncoin items" internal/store/store.go` prints nothing; the line after the comment is `func (s *Store) PurchaseGoals(ctx context.Context, ownerID int64) ([]string, error) {` and the line before it is blank. |
| TC-002 | `git diff --name-status master -- . ':!doc'` lists only `M internal/store/store.go`; `git diff --numstat master -- internal/store/store.go` is `1 1`, removing the old line and adding the new one; `git diff --name-only master -- doc/todo doc/changes/2026-11-24-0833-issue-304-ai-purchase-goal-let-the-user-to-choose doc/changes/2026-11-24-0836-issue-305-purchase-goal-and-ai-review-is-also-avai` prints nothing; `gofmt -l internal/store` prints nothing. |
| TC-003 | Existing, unchanged tests `TestPurchaseGoals_*` in `internal/service/purchase_goal_choice_test.go` (including `TestPurchaseGoals_TC003_AmazonAdditionJoinsList`) and `TestPurchaseGoalsEndpoint_*` in `internal/httpapi/purchase_goal_choice_test.go`: `go test -count=1 -run 'TestPurchaseGoals_\|TestPurchaseGoalsEndpoint_' ./internal/service/ ./internal/httpapi/`; then the gates `go vet ./...`, `go test ./...`, `node --test scripts/*.test.mjs`, `npm run build`, `npx playwright test` (including `tests/leboncoin-purchase-goal.spec.ts`). |

### Refactoring

None (the comment fix is the change itself).

### Manual follow-ups

None.

## Issue #329: mark the feature as implemented in the specification index

Maintenance only: two documentation texts are replaced; no behaviour changes (FR-GOAL-CHOICE-020–022, TS-GOAL-CHOICE-013–015).

### Documentation changes (development stage)

- `doc/FUNCTIONAL_SPECIFICATIONS.md`, section 15, row "Purchase goal choice": replace the third cell (the status) with exactly `implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014); FR-GOAL-CHOICE-017–019 implemented (issue #373, maintenance, no behaviour change); FR-GOAL-CHOICE-020–022 implemented (issue #329, maintenance, no behaviour change)`. The first two cells (`Purchase goal choice` and the link `[purchase-goal-choice](specifications/purchase-goal-choice/functional.md)`) and every other line of the file stay byte for byte. Use en dashes (–) in the ranges.
- `doc/specifications/purchase-goal-choice/functional.md`, line 3: replace with exactly `Status: implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014); FR-GOAL-CHOICE-017–019 implemented (issue #373, maintenance); FR-GOAL-CHOICE-020–022 implemented (issue #329, maintenance)`. No other line of that file changes.
- This file: when the change is delivered, the `Status:` line at the top marks TS-GOAL-CHOICE-013–015 as implemented (issue #329).
- Not changed: `tests/leboncoin-purchase-goal.spec.ts` (TC-014 stays `test.fixme`), `doc/todo/`, and the change folders of issues #304, #305 and #373.

### Backend, frontend, API, persistence

Not affected: no Go, TypeScript or CSS file changes; no endpoint, request, response, error, schema, migration or concurrency change. `API_SPECIFICATION.md` is unchanged. Data deletion and hard-to-undo steps: none; the change is reverted by restoring the two texts.

### Tests

The cases are new Go unit tests that read the documentation files (the pattern of `internal/httpapi/read_limit_wording_docs_test.go`). They go in one new file, `internal/docs/status_test.go` (package `docs_test`; a package with only a test file builds under `go vet ./...` and `go test ./...`). The test resolves the repository root with `runtime.Caller(0)` (two directories above the file) and reads files from there. Shared helpers: `readFile(t, rel)`, and `indexRow(t)`, which returns the cells of the single table row of `doc/FUNCTIONAL_SPECIFICATIONS.md` whose first cell is `Purchase goal choice`: split the line on `|`, trim each cell, and fail unless exactly one row matches.

The tests are red on the base branch (the status cell and the status line still say `specified (issue #304)`) and green once the development stage replaces the two texts, so the normal TDD red gate applies. No manual follow-up is needed.

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-001 | `internal/docs/status_test.go` | `TestPurchaseGoalChoiceIndexStatus`: the status cell equals the literal of FR-GOAL-CHOICE-020; contains neither `specified (` nor `Store.PurchaseGoals`; exactly one row. |
| TC-002 | `internal/docs/status_test.go` | `TestPurchaseGoalChoiceStatusLine`: exactly one line starting with `Status:` in `functional.md`, equal to the literal of FR-GOAL-CHOICE-021. |
| TC-003 | `internal/docs/status_test.go` | `TestPurchaseGoalChoiceIndexRowKeepsCells`: Subject cell and the link cell as before; the link target `doc/specifications/purchase-goal-choice/functional.md` exists. The count of rows whose status contains `specified (issue #` is not hard-coded: the test asserts that the other rows named in the index (for example Masked secrets in Settings and Claude token settings) still contain `specified (issue #`. |
| TC-004 | `internal/docs/status_test.go` and the gates | `TestPurchaseGoalChoiceFixmeKept`: `tests/leboncoin-purchase-goal.spec.ts` still contains a line with `test.fixme(` and `TC-014`. `go vet ./...` and `go test ./...` pass. The diff review (only `doc/` files and the new test changed) is done by the reviewer. |

### Files to change

- `doc/FUNCTIONAL_SPECIFICATIONS.md` (the row), `doc/specifications/purchase-goal-choice/functional.md` (line 3), this file (status line) — development stage.
- `internal/docs/status_test.go` (new) — tests stage.

### Refactoring

None.

### Manual follow-ups

None.

## Issue #412: goal choice clean-up (FR-GOAL-CHOICE-023–029)

No behaviour change. The goal length limit that the same issue adds is specified in [LeBoncoin purchase goal technical](../leboncoin-purchase-goal/technical.md) (TS-PURCHASE-GOAL-011–018). Test cases: [issue #412 testcases.md](../../changes/2026-12-25-0438-issue-412-purchase-goal-limit-it-to-3-lines-and-30/testcases.md) (TC-019–TC-026).

### Requirement mapping

| Technical ID | Functional IDs | Technical solution |
| --- | --- | --- |
| TS-GOAL-CHOICE-016 | FR-GOAL-CHOICE-023, -024 | `src/purchaseGoalChoice.ts`: delete `baseLetters`, `compareText` and `compareGoals`. `withGoal` becomes the insertion described under "Goal choice helpers" (`Intl.Collator("en", { sensitivity: "base" })` plus exact-text tie-break, one pass over the server list, no sort). The server (`internal/service/purchase_goal.go`) is not touched. |
| TS-GOAL-CHOICE-017 | FR-GOAL-CHOICE-025 | Go test of `Service.PurchaseGoals` with the six goals; expected `dessin, ecran, écran, Œuvre, ordinateur, zoom` (documented order, `œ` = `oe`). Also through `GET /api/v1/purchase-goals`. No production change. |
| TS-GOAL-CHOICE-018 | FR-GOAL-CHOICE-026 | e2e test only: no production change. The behaviour already exists (`PurchaseGoalChoice.tsx`, free-text `onChange` turns "No goal" into "New goal"). |
| TS-GOAL-CHOICE-019 | FR-GOAL-CHOICE-027 | `usePurchaseGoals`: one `useCallback` helper `load(setFailedOnError: boolean)` holding the only `listPurchaseGoals()` call and the only `latest.current === request` check; the effect calls `load(true)` after `setState({ status: "loading" })`, `reload` calls `load(false)`. Both take `const request = ++latest.current` inside `load`. The effect cleanup `latest.current++` is kept (answers after `active` turns false or after unmount are ignored). A failed `load(false)` does nothing; a failed `load(true)` sets `failed`. |
| TS-GOAL-CHOICE-020 | FR-GOAL-CHOICE-028 | Text of this file: `withGoal` and `usePurchaseGoals` bullets above are already rewritten in this stage; the old wording about a client copy of the server comparator is gone. |
| TS-GOAL-CHOICE-021 | FR-GOAL-CHOICE-029 | Existing suites unchanged and green. |

### Interfaces

- `withGoal(goals: string[], goal: string): string[]` keeps its signature and call site (`PurchaseGoal.tsx`).
- `usePurchaseGoals(active)` keeps its signature and return value.
- API, persistence, concurrency (apart from the stale-answer rule above), migrations: not affected. Backend: not affected.
- Compatibility: the order of the extra option can differ from the server order only for the item's own goal when the list is stale and the text uses letters outside the collator's equivalences (for example `ð`, which the server maps to `d`). Such an option is then placed by the browser collation; it is still one option, and the next reload shows the server order. Accepted: the issue asks to remove the copy.

### Files to change

- `src/purchaseGoalChoice.ts` only (production). Tests: see below.

### Tests

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-019 | `internal/service/purchase_goal_choice_test.go` (extended), `internal/httpapi/purchase_goal_choice_test.go` (extended) | Literal expected list; also fails with a byte-order sort. |
| TC-020 | `tests/leboncoin-purchase-goal.spec.ts` | Browser-less Playwright tests (`test(...)` without `page`) that import `withGoal` from `../src/purchaseGoalChoice`. The project has no unit-test runner for `src/` and adding one is a dependency change (manual step, not needed). |
| TC-021 | `tests/leboncoin-purchase-goal.spec.ts` | Details page with the stale list. |
| TC-022 | `tests/leboncoin-purchase-goal.spec.ts` | Polled `GET /api/v1/items/:id` mocked to return `Gaming` after typing. |
| TC-023 | `tests/leboncoin-purchase-goal.spec.ts` | The hook is tested through the pages with `context.route` handlers released by the test (promises): failed first load → free text; failed reload after a save keeps the drop-down and shows no loading indicator; successful reload shows the new goal; two saves whose reloads answer in reverse order (the older answer is ignored); the add-item form closed before the answer. No React test library is added. |
| TC-024 | `internal/service/purchase_goal_sources_test.go` (new) | Go test that reads `../../src/purchaseGoalChoice.ts` and counts `listPurchaseGoals(` (1), the `latest.current === request` comparison (1), and checks `baseLetters` / `compareGoals` are absent from every file under `../../src`. |
| TC-025 | `internal/service/purchase_goal_sources_test.go` | Reads `../../doc/specifications/purchase-goal-choice/technical.md`; asserts the absence of the old phrase quoted in FR-GOAL-CHOICE-028 (the test builds it from two string parts, so this file never contains it) and the presence of the FR-GOAL-CHOICE-024 placement wording (`just before the first server goal`). |
| TC-026 | existing suites | No new file. |

### Refactoring

Reason: FR-GOAL-CHOICE-023 and -027 (duplicated comparator, duplicated load and stale check). Scope: `src/purchaseGoalChoice.ts`. Risk: low; behaviour guarded by the existing e2e tests and TC-021, TC-023. No other refactoring.

### Manual follow-ups

None. `tests/purchase-goal-choice.spec.ts`, named by the issue, is not in `testMatch` of `playwright.config.ts` (owner-only file), so the e2e tests go into `tests/leboncoin-purchase-goal.spec.ts`.

## Issue #459: text typed right after choosing a goal (FR-GOAL-CHOICE-030–036)

Test cases: [issue #459 testcases.md](../../changes/2026-12-27-2234-issue-459-purchase-goal-find-and-fix-the-intermitt/testcases.md) (TC-001–TC-008). Tiers: frontend changes (one component); backend, API, persistence, migrations: not affected (no endpoint, field, schema or Go production change; `API_SPECIFICATION.md` unchanged).

### Cause (FR-GOAL-CHOICE-031): application, and the test exposes it

The cause is in the application, in `src/components/PurchaseGoalChoice.tsx`. Found by reading downshift 9.4 (`node_modules/downshift/dist/downshift.umd.js`, `useEnhancedReducer`, lines 2982–3023), which the Carbon `Dropdown` uses:

- A click on an option dispatches a reducer action. The reducer runs and the component renders with the menu closed.
- downshift calls the change handlers (`onSelectedItemChange`, hence our `onChange`, and `onStateChange`) later, in a `useEffect` after that render, and calls them with `lastAction.props`, the props captured when the action was dispatched.
- Our handler `select(option)` then calls `onChange({ option, text: <the goal's text or ""> })`, which replaces the whole text. It does not look at what the operator typed in between.

Sequence that loses the typed text (TC-015, after selecting the stored goal following "Office"):

1. The click renders the menu closed. The test's `choose` helper returns at once, because it waits only for the options to disappear.
2. The test fills "Goal text" with `word word`. The field's `onChange` calls `onChange({ ...value, text: "word word" })` with `value` still holding the previous selection ("Office").
3. downshift's pending effect runs (React flushes pending passive effects before it renders the update from step 2) and calls `select(stored goal)` after the typed update. The last update wins: the option is the stored goal and the text is the stored over-limit goal again, so the field is invalid and **Save goal** disabled for as long as the test waits.

The window is a few milliseconds, which makes the failure intermittent. The same window exists for the keyboard re-selection path (`onStateChange` calling `select(selected)` with the `selected` of the dispatch-time render) and in the add-item form. The test is not wrong to type at once: the operator can do the same. The test is changed as well (below) so that it also no longer depends on timing.

### Requirement mapping

| Technical ID | Functional IDs | Technical solution |
| --- | --- | --- |
| TS-GOAL-CHOICE-022 | FR-GOAL-CHOICE-030, -035 | `PurchaseGoalChoice` ignores the stale part of a late selection: a selection applied after the operator typed keeps the typed text and still sets the option. See "Frontend". |
| TS-GOAL-CHOICE-023 | FR-GOAL-CHOICE-031 | This section ("Cause") and the pull request description say: cause in the application. |
| TS-GOAL-CHOICE-024 | FR-GOAL-CHOICE-032, -033 | The `choose` helper of `tests/leboncoin-purchase-goal.spec.ts` waits for the selected value to show the chosen label before it returns, so every select-then-type test waits for the state the selection produces. TC-015 assertions unchanged. |
| TS-GOAL-CHOICE-025 | FR-GOAL-CHOICE-034 | TC-015 passes 50 times with `--repeat-each=50`; checked by the verification stage, not by a test. |
| TS-GOAL-CHOICE-026 | FR-GOAL-CHOICE-035 | No other file under `src/` changes; existing suites unchanged and green. |
| TS-GOAL-CHOICE-027 | FR-GOAL-CHOICE-036 | The `Status:` line of `functional.md` and the status cell of the Purchase goal choice row of `doc/FUNCTIONAL_SPECIFICATIONS.md` end as FR-GOAL-CHOICE-036 states (the `specified` form is replaced); the `Status:` line of this file lists TS-GOAL-CHOICE-022–027 as implemented (issue #459). |

### Frontend (`src/components/PurchaseGoalChoice.tsx`, only file under `src/`)

Add in the component, in choice mode:

- `const typed = useRef<{ text: string } | null>(null)`: the last text typed in "Goal text", set in the field's `onChange` before it calls `onChange` (`typed.current = { text: event.target.value }`).
- `const typedAtRender = typed.current` read in the render body. Each render therefore holds the typing state that was current when its handlers were created.
- `select(option)` becomes: `const typedSince = typed.current !== typedAtRender ? typed.current : null`, then `onChange({ option, text: typedSince?.text ?? replacementText(option) })`, where `replacementText` returns the goal's full text for an existing goal and `""` otherwise. A selection whose handler was created before the latest typing (a late downshift callback) keeps the typed text and still sets the option, so the drop-down shows what the operator chose. A selection made after the last typing (the handler comes from a render that saw it) behaves as before: it replaces the text (FR-GOAL-CHOICE-014).
- Both callers use the same `select`: `onChange` of the `Dropdown` and the re-selection branch of `onStateChange`. The condition on `changes` and the downshift type constants stay as they are.
- Free-text mode and the loading state are unchanged. No change in `PurchaseGoal.tsx`, `AddItemModal.tsx` or `purchaseGoalChoice.ts`. A new selection after typing still replaces the text, because the dispatch-time render of that click has seen the typing.

Concurrency: the ref is written in an event handler and read in handlers and in the render body, with no async work of our own. If the polling re-syncs `choice` while the operator is not dirty, nothing changes (typing sets `dirty`).

Compatibility: no prop, id, label or text changes; no API or storage change.

### Tests

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-001, TC-002, TC-003, TC-004 | `tests/leboncoin-purchase-goal.spec.ts` | Titles start `#459 TC-00N`. They select with a helper that does not wait for the selected value (a new `pick`, same clicks as `choose` without the final wait) and fill at once, then check the field, the validity mark, the helper text, the button and the request body. |
| TC-005 | `tests/leboncoin-purchase-goal.spec.ts` | TC-015 of issue #412: same assertions in the same order. Verified with `--repeat-each=50`. |
| TC-006, TC-007 | `internal/docs/goal_459_docs_test.go` (new) | Go tests that read the repository files (the pattern of `internal/docs/status_test.go`), instead of the `scripts/*.test.mjs` of the test case catalogue: `scripts/` is outside the paths the code stages may edit. |
| TC-008 | existing suites | `go test ./...`, `npm run build`, `npx playwright test`. |

TC-006 checks `tests/leboncoin-purchase-goal.spec.ts` and `playwright.config.ts` for `waitForTimeout`, `toPass` and `retries` above 0, ignoring the occurrences already on the base branch (the base branch has three `waitForTimeout` calls, at the issue #412 TC-013 test and two others, that this change leaves as is: the test compares the number of occurrences with that number, 3, and expects none of `toPass` and `retries`), and checks this entry for the select-then-type tests below.

`internal/docs/status_test.go` compares the status line and the index cell for equality; the tests stage appends the FR-GOAL-CHOICE-036 suffix to its two expected strings (`wantIndexStatus`, `wantStatusLine`).

The tests of TC-001 to TC-004 show the fix only when the late selection lands after the typing, which depends on timing. The tests stage may make that deterministic, for example by clicking the option and firing the input in the same `page.evaluate` task; no fixed delay and no retry may be used.

### Other tests of the file that select and then type (FR-GOAL-CHOICE-032)

All use `choose`, which now waits for the selected value to read the chosen label, so each waits for the state the selection produces:

- TC-014 "details: over-limit New goal text and edited existing goal disable Save goal": `choose("New goal")` then `fill`, `choose("Office")` then `fill`: waiting added through `choose`.
- TC-015: `choose(storedLongLabel)` then `fill("word word")`: waiting added through `choose`; the added waits do not remove or weaken an assertion.
- TC-016 "an over-limit existing goal chosen in the add form disables Add item": `choose(storedLongLabel)` then `fill("word word")`: waiting added through `choose`.
- Every other test of the file that calls `choose` and then fills "Goal text" (the issue #304 add-form and details tests with "New goal", "Gaming" or "install a light Linux…", for example around lines 394–506, 627 and 729 of the file on the base branch) gets the same wait through `choose`; none of them needs its own change.
- Tests that use the keyboard to select (the re-selection test with `ControlOrMeta+End` and `keyboard.type`) wait for the field or the selected value with an assertion before they type, as on the base branch; the tests stage confirms this when it reads them and adds an assertion on `selectedValue` if one is missing.

`choose` change: after the options disappear, `await expect(selectedValue(combobox)).toHaveText(label)`. For "No goal" and "New goal" the label is the shown text; for goals it is the four-word label already passed. This is an observable state (the drop-down shows the choice once the selection is applied), not a delay.

### Refactoring

None beyond the fix. Reason for staying narrow: the cause is one handler in one component; the downshift callback timing is library behaviour and `downshift` must not become a direct dependency (see "`PurchaseGoalChoice` component").

### Risks

- The guard compares ref identities; a handler created from a render that has seen the typing is never treated as stale, so a legitimate new selection still replaces the text (TC-004 corner case, FR-GOAL-CHOICE-014 tests of issue #304).
- Unknown remaining race: not found; TC-015 over 50 runs is the check (FR-GOAL-CHOICE-034).

### Manual follow-ups

None. The change needs no CI, dependency or configuration change. It adds tests for new behaviour, so the normal TDD red gate applies for TC-006/TC-007 (documentation not yet updated); TC-001–TC-004 guard the behaviour and may pass before the fix when the timing does not hit.

### Files to change

- `src/components/PurchaseGoalChoice.tsx` (production).
- `tests/leboncoin-purchase-goal.spec.ts` (`choose` wait, `pick` helper, new `#459` tests).
- `internal/docs/goal_459_docs_test.go` (new), `internal/docs/status_test.go` (two expected strings).
- `doc/specifications/purchase-goal-choice/functional.md` (status line), `doc/FUNCTIONAL_SPECIFICATIONS.md` (row), this file (status line).
