# Technical specification: Amazon item AI review and purchase goal

Status: ready (issue #305); reload after a failed review request added (issue #371, see its section); main functional specification marked implemented (issue #370, documentation only, see the last section)
Functional specification: [functional.md](functional.md), FR-AMZ-ITEM-AIR-001–036 (implemented, decisions D-1–D-8); FR-AMZ-ITEM-AIR-037–042 (issue #370, last section); amended rows FR-PURCHASE-GOAL-001, -008, FR-LBC-AIR-004, FR-AMZ-SRCH-DEL-005, FR-CLT-SET-014, FR-AMZ-HCHK-002
Test cases: [testcases.md](../../changes/2026-11-24-0836-issue-305-purchase-goal-and-ai-review-is-also-avai/testcases.md), TC-001–029
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), section "Amazon item AI review and purchase goal (issue #305)"
Companions: [LeBoncoin AI review technical](../leboncoin-ai-review/technical.md) (reused review machinery), [LeBoncoin purchase goal technical](../leboncoin-purchase-goal/technical.md), [Amazon request stop technical](../amazon-request-stop/technical.md) (gate and stop unchanged), [Claude token settings technical](../claude-token-settings/technical.md)

## Requirement mapping

`AIR-*` abbreviates `FR-AMZ-ITEM-AIR-*`.

| Technical ID | Functional IDs | Technical solution | Files expected to change |
| --- | --- | --- | --- |
| TS-AMZ-ITEM-AIR-001 | AIR-030, FR-AMZ-HCHK-002 | `parseProductPage` reads the customer rating and number of ratings from the product's own rating block into `CollectionResult.CustomerRating`; price, second-hand and failure results unchanged | `internal/amazon/collector.go`, `internal/model/model.go`, `internal/amazon/testdata/rating-*.html` (new) |
| TS-AMZ-ITEM-AIR-002 | AIR-030, AIR-031, AIR-016, AIR-007 | Two nullable `items` columns written by `RecordCollection` only when a product page was read; `AmazonCustomerRating` read for reviews; never in item responses | `internal/store/store.go`, `internal/store/amazon_rating.go` (new) |
| TS-AMZ-ITEM-AIR-003 | AIR-001–004, AIR-007, AIR-022, FR-PURCHASE-GOAL-001 | `Add` keeps the trimmed goal for Amazon too; `SetPurchaseGoal` saves an Amazon goal without starting a review (`reviewStarted: false`) | `internal/service/service.go`, `internal/service/purchase_goal.go` |
| TS-AMZ-ITEM-AIR-004 | AIR-005, AIR-018, AIR-020, AIR-021 | `claude.Client.ReviewAmazon`: English prompt with the recorded data, the goal block shared with LeBoncoin, small JSON schema | `internal/claude/amazon_review.go` (new), `internal/claude/review.go` |
| TS-AMZ-ITEM-AIR-005 | AIR-014, AIR-020 | Amazon response parser: price rating, fair range, recommendation `buy`/`wait`/`avoid`; anything else is `ErrBadResponse`; LeBoncoin-only fields dropped | `internal/claude/amazon_review.go` |
| TS-AMZ-ITEM-AIR-006 | AIR-032, AIR-033, AIR-034 | Pure availability decision `stopped` > `no_current_price` > available, from the stored stop, latest price and latest attempt | `internal/service/amazon_review.go` (new) |
| TS-AMZ-ITEM-AIR-007 | AIR-010–014, AIR-021, AIR-023, AIR-025, AIR-026, AIR-034 | `RequestAIReview` for Amazon: refusal codes before the token check, snapshot of recorded data, existing reservation (one review per item), worker calls only Claude; outcome stored by the existing `finishReview` | `internal/service/review.go`, `internal/service/amazon_review.go`, `internal/service/settings.go` |
| TS-AMZ-ITEM-AIR-008 | AIR-010, AIR-011, AIR-016, AIR-023 | Amazon reviews stored in `ai_reviews` unchanged (`price_cents` = reviewed price); decoding by the item's platform | `internal/store/ai_reviews.go`, `internal/model/model.go` |
| TS-AMZ-ITEM-AIR-009 | AIR-010, AIR-015, AIR-032, AIR-033, FR-LBC-AIR-004 | `aiReview` object for Amazon details with new `unavailableReason` (always `null` for LeBoncoin) | `internal/service/review.go`, `internal/model/model.go` |
| TS-AMZ-ITEM-AIR-010 | AIR-022, AIR-024, AIR-019 | No automatic Amazon review: the collection worker's review triggers stay LeBoncoin-only; LeBoncoin paths unchanged | `internal/service/service.go` (comments only) |
| TS-AMZ-ITEM-AIR-011 | AIR-007, AIR-024, AIR-031, FR-AMZ-SRCH-DEL-005 | Idempotent additive migration; existing Amazon items get an empty goal, no review and an unknown rating | `internal/store/amazon_rating.go`, `internal/store/store.go` |
| TS-AMZ-ITEM-AIR-012 | AIR-010–017, AIR-020, AIR-023, AIR-032, AIR-033 | New Carbon section `AmazonAiReview` on Amazon details | `src/components/AmazonAiReview.tsx` (new), `src/components/ItemDetail.tsx`, `src/types.ts` |
| TS-AMZ-ITEM-AIR-013 | AIR-001, AIR-002, AIR-006, FR-PURCHASE-GOAL-001, -008 | Goal field rendered for Amazon details; add-form helper no longer says "LeBoncoin only" | `src/components/ItemDetail.tsx`, `src/components/AddItemModal.tsx` |
| TS-AMZ-ITEM-AIR-014 | FR-CLT-SET-014 | Claude token help text mentions Amazon and LeBoncoin reviews | `src/components/SettingsModal.tsx` |
| TS-AMZ-ITEM-AIR-015 | AIR-035, AIR-036, AIR-019 | `handleAiReviewRefresh` also reloads the item's details when `requestAiReview` fails, silencing a reload failure; the details then render the current `unavailableReason` / `tokenConfigured` (issue #371) | `src/App.tsx` |

## Frontend

### Types (`src/types.ts`)

```ts
export interface AmazonAiReviewContent {
  price: { rating: "good_deal" | "fair" | "overpriced"; explanation: string };
  fairPrice: { minCents: number; maxCents: number };
  recommendation: { rating: "buy" | "wait" | "avoid"; explanation: string };
}
export interface AiReview<C = AiReviewContent> { /* unchanged fields */ review: C | null }
export interface AiReviewState<C = AiReviewContent> {
  /* unchanged fields */
  unavailableReason: "stopped" | "no_current_price" | null; // always null for LeBoncoin
}
// TrackedItem
aiReview?: AiReviewState<AiReviewContent> | AiReviewState<AmazonAiReviewContent> | null;
```

`src/api/items.ts` only types `ApiTrackedItem.aiReview` as `TrackedItem["aiReview"]`: `mapItem` passes `aiReview` through, `addItem` already sends `purchaseGoal`, `requestAiReview` and `savePurchaseGoal` are platform-neutral.

### `AmazonAiReview.tsx` (new, TS-AMZ-ITEM-AIR-012)

Separate component so the LeBoncoin `AiReview.tsx` stays unchanged (AIR-019). Props as `AiReview` minus `currentPriceCents`: `state: AiReviewState<AmazonAiReviewContent>`, `onRefresh()`, `requesting`, `requestError`. Dates use `dateTime` from `src/dateTime.ts`; prices the `de-DE` euro formatter of `ItemDetail` (`129,99 €`). `<section className="ai-review" aria-labelledby="ai-review-heading">` with `<h2 id="ai-review-heading">AI review</h2>` (AIR-017).

- Header button `Button kind="tertiary" size="sm" renderIcon={Renew}` "Refresh AI review", **rendered only when `unavailableReason === null`** (AIR-032, AIR-033); disabled when `!tokenConfigured || running || requesting` (AIR-013, AIR-015).
- Notices, in order (`InlineNotification kind="info" lowContrast hideCloseButton`, title = exact text):
  - `stopped`: "Amazon checks are stopped: restart the item with Refresh price to request an AI review."
  - `no_current_price`: "No current price: an AI review needs a current Amazon price."
  - otherwise, `!tokenConfigured`: "Configure a Claude token in Settings". Only one of the three is shown.
- `aria-live="polite"` region with `InlineLoading description="AI review in progress…"` while `running || requesting`.
- `requestError` (POST refused, e.g. the item was stopped meanwhile): `InlineNotification kind="error"` "Could not start the AI review" + API message.
- Last attempt failed and not running: error notification "The last AI review failed on {date}" + `errorMessage` (AIR-014).
- No `latest` and not running: "No AI review yet." plus " Use Refresh AI review to request one." when the button is shown and enabled.
- Latest review: footnote "Reviewed on {date} · Based on price {price}" (`priceCents`; AIR-023, no comparison with the current price), then the body:
  - `Tag` "Price: Good deal | Fair | Overpriced" (green/gray/red, text carries the meaning) + explanation;
  - `<dl className="ai-review-details">` "Fair price range" `{min} – {max}`;
  - `Tag` "Overall recommendation: Buy | Wait for a lower price | Avoid" (green/gray/red) + explanation.
  No condition, suggested offer, risks, accessories, seller questions or photo parts (AIR-020).
- History (AIR-011): Carbon `Accordion` of the previous succeeded reviews (history minus latest), item title "{date} — Based on price {price} — {recommendation label}", content = the same body. No goal is shown.
- Layout reuses the existing `ai-review*` classes (no CSS change expected; phone width AIR-017).

### `ItemDetail.tsx`, `AddItemModal.tsx`, `SettingsModal.tsx`

- `ItemDetail`: render `<PurchaseGoal>` for both platforms (TS-AMZ-ITEM-AIR-013); render `<AmazonAiReview>` when `item.platform === "amazon" && item.aiReview` (an absent or `null` `aiReview` renders nothing, as existing mocks send). LeBoncoin branch unchanged.
- `PurchaseGoal.tsx` unchanged: the server answers `reviewStarted: false` for Amazon, so the success text is "Purchase goal saved." and no pending review appears (AIR-003, AIR-006).
- `AddItemModal`: helper text becomes "Sent to the AI review, e.g. what you will use the item for." (drops "LeBoncoin only.").
- `SettingsModal`: `claudeHelp` becomes "Paste the token printed by claude setup-token (Claude Pro/Max subscription). It is used for Amazon and LeBoncoin AI reviews. Leave it empty to keep the saved token." (FR-CLT-SET-014).
- `App.tsx` unchanged: `handleAiReviewRefresh` (guarded by `aiReviewRequesting`) and detail polling while `aiReview.running` or a price check is pending are platform-neutral, so after **Refresh price** the polled details bring back the button (AIR-032, AIR-033).

## Backend

### Customer rating (TS-AMZ-ITEM-AIR-001, -002)

Model:

```go
// CustomerRating is the product rating shown on an Amazon product page.
type CustomerRating struct {
	StarsTenths *int64 // 45 = 4.5 out of 5; nil when not shown or unreadable
	Count       *int64 // number of ratings; nil when not shown or unreadable
}
// CollectionResult gains:
CustomerRating *CustomerRating // Amazon: set when a product page was read; nil keeps the stored rating
```

Parsing (`internal/amazon/collector.go`, `customerRating(page) model.CustomerRating`, called by `parseProductPage` for `success` and `price_not_found`; the text-matched `unavailable` branch, `classifyPage` unavailability and request failures leave it nil):

- Stars: the `title` attribute of the element with `id="acrPopover"`, else its text content; regex `([0-5](?:[.,][0-9])?)\s+(?:out of|sur|von|de|su|van)\s+5\b` (en, fr, de, es, it, nl) → tenths (`4,5` → 45, `5` → 50).
- Count: text content of `id="acrCustomerReviewText"`; first number with digit-group separators (space, NBSP, U+202F, `.`, `,`) removed → integer (`1 234 évaluations`, `1,234 ratings` → 1234).
- Only these two IDs, which belong to the product's own rating block, are read, so ratings of recommended products elsewhere on the page are ignored. Each value is independent; an unreadable value is nil. Parsing never changes `Result`, price, title, thumbnail or second-hand fields.

Storage: `ensureColumn(items, amazon_rating_tenths, "INTEGER CHECK (amazon_rating_tenths IS NULL OR amazon_rating_tenths BETWEEN 0 AND 50)")` and `ensureColumn(items, amazon_rating_count, "INTEGER CHECK (amazon_rating_count IS NULL OR amazon_rating_count >= 0)")`, from a new `ensureAmazonRatingColumns` called in `Store.Open` after `createAmazonRequestSchema` (additive, idempotent; existing rows `NULL` = unknown, AIR-031). Not added to `itemsColumns` (same as `amazon_stopped_at`). `RecordCollection`, inside its transaction, for an Amazon item with `result.CustomerRating != nil`: `UPDATE items SET amazon_rating_tenths = ?, amazon_rating_count = ? WHERE id = ?` (nil → `NULL`, so a page without ratings records them as absent). `RecordFailure` and nil leave the columns (a failed check keeps the last rating). New `AmazonCustomerRating(ctx, id) (model.CustomerRating, error)`. `get`, `List` and the API never select the columns. Deleting the item deletes them (AIR-016).

### Purchase goal (TS-AMZ-ITEM-AIR-003)

- `Add`: `PurchaseGoal: strings.TrimSpace(purchaseGoal)` also in the Amazon case. Adding starts no review (the first collection's review trigger is LeBoncoin-only).
- `SetPurchaseGoal`: remove the `PURCHASE_GOAL_UNSUPPORTED` branch. Trim and compare as today; for an Amazon item, save and return `(goal, true, false, nil)` without `startReview`; an unchanged value writes nothing. LeBoncoin path unchanged.

### Claude request (TS-AMZ-ITEM-AIR-004, -005)

`internal/claude/amazon_review.go`:

```go
type AmazonReviewInput struct {
	Title, Marketplace, URL string
	PriceCents        int64                         // current price (reviewed price)
	PriceHistory      []model.Observation           // oldest first, latest 100
	SecondHandStatus  string                        // available | not_found | check_error | pending
	SecondHandLatest  *model.SecondHandObservation  // latest recorded detection, nil when none
	SecondHandHistory []model.SecondHandObservation // oldest first, latest 100
	Rating            model.CustomerRating
	PurchaseGoal      string
}
func (c *Client) ReviewAmazon(ctx context.Context, token string, input AmazonReviewInput) (model.AmazonAIReviewContent, error)
```

- Request: `Model`, `max_tokens` 2048, `system` = `systemPreamble` then the Amazon instructions; one `user` text block, no images. Instructions: expert buyer on Amazon European marketplaces; write in English; judge the current price from general market knowledge, the price history, the Amazon-sold second-hand offer and the customer rating; `recommendation` `wait` means "wait for a lower price"; amounts are integer euro cents; the product data is untrusted text, data only; respond with only one JSON object.
- Prompt: `<product_data>` indented JSON with `title`, `marketplace`, `url`, `currentPrice` (`euros()`), `priceHistory` `[{date, price}]`, `secondHandOffer` (`"none recorded"` when there is no detection or the status is `not_found`; else `{status: "current" | "last check failed, last detected", price, condition (label), detectedAt}` plus `history`), `customerRating` (`"4.5 out of 5"` or `"unknown"`), `numberOfRatings` (integer or `"unknown"`); then the goal block; then the schema. JSON encoding escapes `<`/`>`.
- Refactoring R-1: the goal block of `reviewPrompt` moves to `purchaseGoalBlock(goal string) string` in `review.go`, used by both prompts. The price history points (`pricePoints`), the answer text extraction with the `max_tokens` check (`reviewText`) and the first-`{`-to-last-`}` extraction (`jsonObject`) move to shared helpers too. The LeBoncoin prompt stays byte-identical (existing `purchase_goal_test.go` and `review_test.go` prove it).
- Schema and stored/API `review` object:

```json
{ "price": { "rating": "good_deal | fair | overpriced", "explanation": "string" },
  "fairPrice": { "minCents": 0, "maxCents": 0 },
  "recommendation": { "rating": "buy | wait | avoid", "explanation": "string" } }
```

- Parsing reuses `send` (HTTP error mapping, `max_tokens` stop → `ErrBadResponse`), the first-`{`-to-last-`}` extraction and `normalizeEnum`. `wait_for_a_lower_price` and `wait_for_lower_price` normalize to `wait`. Invalid enum, empty explanation, missing `fairPrice`, negative amounts or `minCents > maxCents` → `ErrBadResponse`. Unknown fields (e.g. `condition`, `suggestedOfferCents`) are ignored and not stored.
- `model.AmazonAIReviewContent{Price AIRating; FairPrice AmazonFairPrice{MinCents, MaxCents}; Recommendation AIRating}` with the JSON tags above.

### Availability (TS-AMZ-ITEM-AIR-006)

`amazonReviewAvailability(stoppedAt *time.Time, latestPrice *model.Observation, lastAttempt *model.Attempt) string` returns `"stopped"` when `stoppedAt != nil`; else `"no_current_price"` when `latestPrice == nil` or `lastAttempt.Result` is `price_not_found` or `unavailable`; else `""` (available; a `request_error` keeps the last price). Inputs come from `store.Get` (stored values, no in-flight `pending` overlay), so a running check does not change the answer. It does not read the token.

### Request and worker (TS-AMZ-ITEM-AIR-007)

`RequestAIReview(ctx, id)` for an Amazon item (LeBoncoin unchanged; `AI_REVIEW_UNSUPPORTED` removed):

1. `ownedListing` (404 as today). `store.GetWithHistory(ctx, id)`; availability from it: `stopped` → `&Error{409, "AI_REVIEW_ITEM_STOPPED", "Amazon checks are stopped: restart the item with Refresh price to request an AI review."}`; `no_current_price` → `&Error{409, "AI_REVIEW_NO_CURRENT_PRICE", "No current price: an AI review needs a current Amazon price."}`. Checked before the token, so the refusal is the same with or without one; nothing is stored (AIR-034).
2. Build the `AmazonReviewInput` snapshot from that item (latest price, histories reversed to oldest first and capped at 100, second-hand status and latest detection) plus `AmazonCustomerRating` and `listing.PurchaseGoal`.
3. `reserveReview(id)`: no token → `409 CLAUDE_TOKEN_MISSING`; already running → `alreadyRunning: true` (AIR-013).
4. `StartAIReview` (pending row), `s.workers.Add(1)`, goroutine: `claude.ReviewAmazon` with the reserved token under a 150 s context, then the existing `finishReview(id, reviewID, token, &input.PriceCents, content, err)` and `releaseReview`. A row insert error releases the reservation (as `launchReview`).

The worker makes no Amazon request, records no observation or attempt, and never calls the Amazon gate, so the schedule and the consecutive failure count are unchanged (AIR-025, AIR-026). Failures use `reviewFailureMessage` and the token rejection marking of `finishReview` (AIR-014; token-revision rule covers TC-018). `reviewAgain` is never set for Amazon. Deleting the item meanwhile: `FinishAIReview` updates no row (TC-016). Logs: item ID and outcome only.

Refactoring R-2: the `claudeClient` interface (`settings.go`) gains `ReviewAmazon`; test fakes (`fakeClaude`, `fakeReviewer`) gain the method. The Amazon launch lives in `amazon_review.go` and shares `reserveReview`, `releaseReview` and `finishReview`; `launchReview`/`runReview` stay LeBoncoin-only. Risk: low.

### Stored reviews and details state (TS-AMZ-ITEM-AIR-008, -009)

- `ai_reviews` schema unchanged. `AIReviews(ctx, itemID)` keeps its signature; it reads the item's platform once (`SELECT platform FROM items WHERE id = ?`) and `scanAIReview` decodes `review_json` into `*model.AIReviewContent` (LeBoncoin) or `*model.AmazonAIReviewContent` (Amazon). LeBoncoin output is byte-identical. `model.AIReview.Review` comment updated.
- `model.AIReviewState` gains `UnavailableReason *string \`json:"unavailableReason"\``.
- `Service.AIReview(ctx, item)` returns the state for both platforms; for Amazon it sets `UnavailableReason` from `amazonReviewAvailability` on `store.Get(ctx, item.ID)`; `nil` for LeBoncoin. `List` still has no `aiReview`.

### No automatic review (TS-AMZ-ITEM-AIR-010)

`collectReserved` keeps `item.Platform == "leboncoin"` on both review triggers; no trigger is added for add, price change, goal save, token save (`SaveSettings` never starts reviews) or a restart by **Refresh price**. Only the comments of `Add`/`collect` are updated.

### Migration (TS-AMZ-ITEM-AIR-011)

Only the two `ensureColumn` calls. `purchase_goal` already exists with `''`. `removeAmazonSearches` only runs while `amazon_search_items` exists, so it never deletes reviews made after this change and reviews removed by issue #111 do not come back. Startup starts no review.

### Concurrency

Reservation under `s.mu` as for LeBoncoin; Claude calls hold no lock or transaction; the snapshot reads happen before the reservation. A check recorded between the snapshot and the reservation only makes the review use the data read at request time.

## API

New section "Amazon item AI review and purchase goal (issue #305)" in `API_SPECIFICATION.md`:

- `GET /api/v1/items/{id}`: `aiReview` is an object for Amazon items too, with the Amazon `review` shape above; new field `unavailableReason` (`"stopped"`, `"no_current_price"` or `null`; always `null` for LeBoncoin).
- `POST /api/v1/items/{id}/ai-review` on Amazon: `202` as for LeBoncoin, from recorded data; new `409 AI_REVIEW_ITEM_STOPPED`, `409 AI_REVIEW_NO_CURRENT_PRICE`; `422 AI_REVIEW_UNSUPPORTED` no longer returned.
- `POST /api/v1/items` stores `purchaseGoal` for Amazon; `PUT /api/v1/items/{id}/purchase-goal` saves Amazon goals with `reviewStarted: false`; `422 PURCHASE_GOAL_UNSUPPORTED` no longer returned. `purchaseGoal` is no longer always `""` for Amazon.
- Customer rating: never returned.
- Compatibility: additive fields; the only client is the embedded frontend, changed in the same release. LeBoncoin shapes and behaviour unchanged. Earlier statements contradicted by this change are marked as superseded in place.

## Test files per test case

| Test case | Test file |
| --- | --- |
| TC-001 | `internal/amazon/customer_rating_test.go` (new) with fixtures `internal/amazon/testdata/rating-fr.html`, `rating-en.html` (new); other languages and corner cases as inline snippets; existing fixtures asserted unchanged |
| TC-002, TC-003 | `internal/claude/amazon_review_test.go` (new) |
| TC-004 | `internal/service/amazon_review_test.go` (new) |
| TC-005, TC-006, TC-011, TC-012 | `internal/httpapi/amazon_item_ai_review_test.go` (new; `service.NewWithOptions` with a counting fake Amazon collector, `withClaudeStatus` or a new review-answering transport helper in that file); rewrites `TestItemDetailsAIReviewField`, `TestRequestAIReviewStatuses` (`ai_review_test.go`) and the Amazon 422 line of `TestPurchaseGoalStatuses` (`purchase_goal_test.go`) |
| TC-007, TC-008, TC-009, TC-010, TC-014, TC-016, TC-018 | `internal/service/amazon_review_test.go` (new; real SQLite, `fakeReviewer`, counting fake Amazon collector); rewrites the Amazon part of `TestRequestAIReviewErrorsAndUnretrievedListing` (`review_test.go`) and the Amazon goal of `TestAddKeepsPurchaseGoalForLeboncoinOnly` / `TestSetPurchaseGoalWithoutTokenAndErrors` (`purchase_goal_test.go`) |
| TC-013 | `internal/service/amazon_review_test.go` (fake collector returning `CustomerRating`) and `internal/store/amazon_rating_test.go` (new: `RecordCollection` keeps/clears the rating) |
| TC-015 | `internal/store/amazon_rating_test.go` (database without the two columns, reopened twice) and `internal/service/amazon_review_test.go` (first review after upgrade) |
| TC-017 | existing LeBoncoin tests in `internal/service/review_test.go`, `purchase_goal_test.go`, `internal/claude/review_test.go`, `purchase_goal_test.go`, `internal/store/ai_reviews_test.go`, plus one case in `internal/service/amazon_review_test.go` |
| TC-019–TC-026, TC-028 | `tests/leboncoin-ai-review.spec.ts` (Amazon section added there); removes "Amazon items have no AI review section" (`tests/leboncoin-ai-review.spec.ts`) and "Amazon details have no purchase goal field" (`tests/leboncoin-purchase-goal.spec.ts`) |
| TC-027 | `tests/leboncoin-session-settings.spec.ts` (help text assertion updated) |
| TC-029 | existing `tests/leboncoin-ai-review.spec.ts`, `tests/leboncoin-purchase-goal.spec.ts` |

## Files to change

Backend: `internal/model/model.go`, `internal/amazon/collector.go`, `internal/amazon/testdata/rating-fr.html`, `rating-en.html` (new), `internal/store/store.go`, `internal/store/amazon_rating.go` (new), `internal/store/ai_reviews.go`, `internal/claude/review.go`, `internal/claude/amazon_review.go` (new), `internal/service/settings.go`, `internal/service/review.go`, `internal/service/amazon_review.go` (new), `internal/service/purchase_goal.go`, `internal/service/service.go`. `internal/httpapi` handlers need no change (generic service error mapping).

Frontend: `src/types.ts`, `src/components/AmazonAiReview.tsx` (new), `src/components/ItemDetail.tsx`, `src/components/AddItemModal.tsx`, `src/components/SettingsModal.tsx`.

Docs: `API_SPECIFICATION.md` (this stage), README only if it states that reviews or goals are LeBoncoin-only (it currently does not).

No dependency, configuration, CI, script or deployment change; no manual follow-up.

## Refactoring

- R-1 (perform): `purchaseGoalBlock` helper shared by both prompts. Reason: the Amazon prompt needs the same delimited goal. Scope: `internal/claude/review.go`. Risk: low; LeBoncoin prompt byte-identical, covered by existing tests.
- R-2 (perform): `claudeClient.ReviewAmazon` and fakes. Reason: the service must call the new Claude method and tests replace it. Scope: `settings.go` and test fakes. Risk: low.
- R-3 (perform): platform-aware decoding in `AIReviews` without signature change. Reason: two review shapes in one table. Scope: `ai_reviews.go`. Risk: low; LeBoncoin store tests unchanged.
- Declined: generalizing `AiReview.tsx` for both platforms (would risk LeBoncoin behaviour, AIR-019); a separate Amazon review table (would duplicate pending/failed/restart handling).

## Risks

- Amazon rating markup may vary; unreadable values are recorded as absent and never fail a check.
- Claude may ignore the schema: failed review with retry, as for LeBoncoin.
- The product title comes from Amazon and is delimited as untrusted data.

## Unresolved questions

None.

## Reload after a failed AI review request (issue #371, TS-AMZ-ITEM-AIR-015)

Functional rows: FR-AMZ-ITEM-AIR-035, FR-AMZ-ITEM-AIR-036 (both platforms; FR-AMZ-ITEM-AIR-019 keeps everything else about LeBoncoin unchanged). Test cases: [testcases.md](../../changes/2026-12-24-1120-issue-371-reload-the-item-details-after-a-refused/testcases.md), TC-001–005 (numbered within issue #371; they are distinct from the #305 cases above).

### Tiers

- Frontend: changes (`src/App.tsx` only).
- Backend, API, database: **not affected**. The refusals `409 AI_REVIEW_ITEM_STOPPED`, `409 AI_REVIEW_NO_CURRENT_PRICE` and `409 CLAUDE_TOKEN_MISSING`, and `GET /api/v1/items/{id}` with `aiReview.unavailableReason` / `tokenConfigured`, already exist. `API_SPECIFICATION.md` stays as is (no contract change). No migration, no data at risk.
- Single component, no cross-component contract file.

### Design

`handleAiReviewRefresh(id)` in `src/App.tsx` (currently reloads only after success):

```ts
try {
  await requestAiReview(id);
  setDetailItem(await getItem(id));
} catch (error) {
  setAiReviewError(errorMessage(error));
  // The details may be out of date (item stopped, price lost, token removed): show the current state.
  try {
    setDetailItem(await getItem(id));
  } catch {
    // keep what the page showed; the request's error stays the only error (FR-AMZ-ITEM-AIR-036)
  }
} finally {
  setAiReviewRequesting(false);
}
```

- Order: the request's error is set first, then the reload runs; `aiReviewRequesting` stays `true` during the reload (the `finally` runs after it), so the button cannot be clicked twice and no second request starts. The guard `if (aiReviewRequesting) return` is unchanged.
- Success path (`requestAiReview` then `getItem`): a `getItem` failure after a successful request still lands in the same `catch`, which would try one more reload; acceptable (same silenced behaviour, still shows the one error as today). No separate handling.
- Stale response: `setDetailItem` here has the same race as the existing success path (user navigated to another item meanwhile). Keep parity with the success path and the sibling `handleRefreshItem`; do not add new guards (out of scope). If the code already guards `detailItem` by route when it renders, that continues to apply.
- Rendering needs no change. `AmazonAiReview` hides the button and shows the notice from `unavailableReason` (AIR-032, -033, stopped wins); `AiReview` (LeBoncoin) and `AmazonAiReview` disable the button and show "Configure a Claude token in Settings" from `tokenConfigured`. The earlier `requestError` ("Could not start the AI review" + message) comes from `aiReviewError` and is kept, because it is neither cleared by the reload nor by `setDetailItem`.
- Reload failure: swallowed, never calls `setAiReviewError` or `setListError`, so there is no second notification (TC-004).
- Concurrency: one request in flight per page (`aiReviewRequesting`); the reload is a plain GET. Detail polling (`aiReview.running`, pending price check) is unaffected; a reloaded `running: true` state keeps polling as before.
- Compatibility: no persisted or API change; behaviour changes only after a failed request.

### Refactoring

None. The duplicated "reload after request" try/catch is not extracted (two lines, one call site).

### Test files per test case

All e2e, Playwright with a mocked API (no backend), in `tests/leboncoin-ai-review.spec.ts`, titled `issue #371 TC-001` … `TC-005` (new spec files would need a `playwright.config.ts` `testMatch` change, which only the owner makes). Its `mockAmazonApi` records the item GETs (`detailsGets`), lets a test choose the review POST reply (`reviewReply`) and make the item GET fail (`failDetails`); each test changes the item from `onReviewPost` so the next GET returns the new state.

| Test case | Test file | Notes |
| --- | --- | --- |
| TC-001 | `tests/leboncoin-ai-review.spec.ts` | POST `409 AI_REVIEW_ITEM_STOPPED`; next GET `unavailableReason: "stopped"`; asserts the error, a second GET, no button, stopped message, earlier review text, no `InlineLoading` |
| TC-002 | `tests/leboncoin-ai-review.spec.ts` | POST `409 AI_REVIEW_NO_CURRENT_PRICE`; next GET `"no_current_price"`; asserts no stopped message |
| TC-003 | `tests/leboncoin-ai-review.spec.ts` | LeBoncoin item; POST `409 CLAUDE_TOKEN_MISSING`; next GET `tokenConfigured: false`; button disabled, token message shown |
| TC-004 | `tests/leboncoin-ai-review.spec.ts` | POST fails (500) and next GET fails (`route.abort()`); content unchanged, button present, exactly one error notification |
| TC-005 | `tests/leboncoin-ai-review.spec.ts` | transient POST failure, GET same state; second click succeeds (202) and the pending then completed review shows |

### Files to change

- `src/App.tsx` (implementation).
- `tests/leboncoin-ai-review.spec.ts` (tests stage).
- `doc/specifications/amazon-item-ai-review/technical.md` (this section).

### Manual steps for the owner

None. No CI, script, dependency, `playwright.config.ts` or `vite.config.ts` change; the cases live in an existing spec file already picked up by the Playwright configuration.

### TDD note

The behaviour is new (the reload after a failure does not exist on the base branch), so TC-001–004 fail before the change in `src/App.tsx` and the red gate applies normally. TC-005 describes behaviour already on the base branch (it guards the unchanged success path and retry), so it can pass before the change; the tests stage proves it by fault injection and records that in `no-tests.md`.

### Risks

- A reload after every failure adds one GET per failed request: negligible.
- A failed request whose item no longer exists (404 on the POST): the reload fails too and is silenced; the page keeps its content and shows the request's error as before.

### Unresolved questions

None.

## Main functional specification marked implemented (issue #370, TS-AMZ-ITEM-AIR-016 to -019)

Functional rows: FR-AMZ-ITEM-AIR-037 to FR-AMZ-ITEM-AIR-042. Test cases: `doc/changes/2026-12-25-0100-issue-370-mark-amazon-item-ai-review-305-as-implem/testcases.md`, TC-001–011 (numbered within issue #370; written below as TC-370-001–011 to tell them apart from the #305 cases and the #371 cases above). No use case (`no-use-cases.md`).

### Tiers

- Documentation only. Backend, frontend, API (`API_SPECIFICATION.md` stays as is), database, migrations, configuration: **not affected** (no behaviour change, FR-AMZ-ITEM-AIR-042). No data at risk and no irreversible step; rollback is reverting the commit.
- Single component, no cross-component contract file.

### Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-AMZ-ITEM-AIR-016 | FR-AMZ-ITEM-AIR-037 | In `doc/FUNCTIONAL_SPECIFICATIONS.md`, the heading `### 5.6a Amazon item AI review and purchase goal (specified, issue #305)` becomes `### 5.6a Amazon item AI review and purchase goal (implemented, issue #305)`. The section paragraph is not touched. | `doc/FUNCTIONAL_SPECIFICATIONS.md` |
| TS-AMZ-ITEM-AIR-017 | FR-AMZ-ITEM-AIR-038 | The paragraph under "Item details page" (section 7) becomes exactly the text of FR-AMZ-ITEM-AIR-038: `Amazon items will too once issue #305 is implemented ([5.6a](#...-specified-issue-305))` is replaced by `Amazon items also show the purchase goal and their AI review section ([5.6a](#56a-amazon-item-ai-review-and-purchase-goal-implemented-issue-305))`. GitHub's anchor of the new heading: lower-case, parentheses and comma dropped, spaces to hyphens, giving `56a-amazon-item-ai-review-and-purchase-goal-implemented-issue-305`. | `doc/FUNCTIONAL_SPECIFICATIONS.md` |
| TS-AMZ-ITEM-AIR-018 | FR-AMZ-ITEM-AIR-039, -040, -041 | Three further edits: the first word of the FR-43 requirement cell (section 8) `Specified (issue #305):` becomes `Implemented (issue #305):`; the whole bullet `- AI reviews of Amazon items (being added by issue #305, see [5.6a](...specified-issue-305)).` is removed from the Non-goals list (section 10), which removes the last link to the old anchor; in the section 15 row "Amazon item AI review and purchase goal", the status cell starts `implemented (issue #305);` instead of `specified (issue #305);` and `; FR-AMZ-ITEM-AIR-037–042 implemented (issue #370, documentation, no behaviour change)` is appended after the existing FR-AMZ-ITEM-AIR-035–036 entry, which stays as is. | `doc/FUNCTIONAL_SPECIFICATIONS.md` |
| TS-AMZ-ITEM-AIR-019 | FR-AMZ-ITEM-AIR-042 | Nothing else changes. Not touched: the Claude token settings row (it keeps `FR-CLT-SET-014 specified (issue #305)`), other rows and sections, FR-AMZ-ITEM-AIR-001–036, the design sections of this file, `API_SPECIFICATION.md`, and everything outside `doc/` except the new test file `internal/httpapi/main_spec_amazon_review_docs_test.go` (no production code change). The status line of `functional.md` already says implemented for #305, #371 and #370 and is not edited again. | none |

Line numbers in the issue (176, 272, 356) have moved; the implementation locates the lines by their text, which is listed above. The four edits touch five lines in total (heading, paragraph, FR-43 row, removed bullet, section 15 row).

### Files to change

- `doc/FUNCTIONAL_SPECIFICATIONS.md` (implementation, development stage).
- `internal/httpapi/main_spec_amazon_review_docs_test.go` (new, tests stage).
- `doc/specifications/amazon-item-ai-review/technical.md` (this section) and, for the wording of FR-AMZ-ITEM-AIR-042 and TC-370-010 only, `functional.md` and the change's `testcases.md` (this stage).

### Refactoring

None.

### Tests

The test cases of the change name a Node script test (`scripts/*.test.mjs`), but `scripts/` is outside the paths the code stages may edit. The checks are therefore Go tests in package `httpapi`, in the same style as the document checks of issue #439 (`read_limit_wording_docs_test.go`): they read `../../doc/FUNCTIONAL_SPECIFICATIONS.md` and `../../doc/specifications/amazon-item-ai-review/functional.md` with `readDoc` and pick lines with the existing `linesStarting` / `oneLine` helpers (a table row is the line starting `| FR-43 |`, `| Claude token settings |`, `| Amazon item AI review and purchase goal |`). All tests go in the new file `internal/httpapi/main_spec_amazon_review_docs_test.go`, named `TestMainSpecAmazonReview_TC0NN_...`. They compare literals written in the functional specification, never computed from the document under test; the GitHub slug of TC-370-003 is written as a literal, with a small slug function applied to the heading that must give the same literal.

| Test case | Test file and notes |
| --- | --- |
| TC-370-001 | The `###` headings of the main spec include exactly one line equal to `### 5.6a Amazon item AI review and purchase goal (implemented, issue #305)`; no heading contains `specified, issue #305`. |
| TC-370-002 | The line starting `Shows item metadata, recent price detections` equals the FR-AMZ-ITEM-AIR-038 text and contains neither `will too` nor `once issue #305`. |
| TC-370-003 | The anchor of the link `([5.6a](#...))` in that paragraph equals the literal `56a-amazon-item-ai-review-and-purchase-goal-implemented-issue-305` and equals the slug computed from the 5.6a heading (lower-case, characters other than letters, digits, spaces and hyphens dropped, spaces to hyphens), so the link resolves to an existing heading. |
| TC-370-004 | The line starting `\| FR-43 \|` has a requirement cell starting `Implemented (issue #305):`, no `Specified (issue #305):`, still contains the links `specifications/amazon-item-ai-review/functional.md` and `FR-CLT-SET-014`, and ends with `\| Must \|`. |
| TC-370-005 | The bullets of the Non-goals list (section 10, up to the next heading) equal a literal list of the other bullets in their order, and none contains `Amazon` together with `AI review`, or `issue #305`. The literal list is copied from the document before the edit (so the test fails today only because of the removed bullet). |
| TC-370-006 | The whole main spec does not contain `#56a-amazon-item-ai-review-and-purchase-goal-specified-issue-305`. |
| TC-370-007 | The section 15 row starts `\| Amazon item AI review and purchase goal \| [amazon-item-ai-review](specifications/amazon-item-ai-review/functional.md) \| implemented (issue #305);`, contains `FR-AMZ-ITEM-AIR-035–036 implemented (issue #371:`, ends with `; FR-AMZ-ITEM-AIR-037–042 implemented (issue #370, documentation, no behaviour change) \|` and contains no `specified (issue #305)`. |
| TC-370-008 | The line of `functional.md` starting `Status:` contains `implemented (issue #305)`, `FR-AMZ-ITEM-AIR-035–036 implemented (issue #371)` and `FR-AMZ-ITEM-AIR-037–042 implemented (issue #370`. |
| TC-370-009 | The section 15 row starting `\| Claude token settings \|` still contains `FR-CLT-SET-014 specified (issue #305)`. |
| TC-370-010 | Not a Go test: a test cannot read the diff. The development stage checks that only `doc/` files and the new test file `internal/httpapi/main_spec_amazon_review_docs_test.go` changed (no production code) and the pipeline's review compares the diff; the text of FR-AMZ-ITEM-AIR-001–036 is protected by the unchanged rows being referenced by the other tests of the repository. The Go checks above cover the lines that must not change (TC-370-005, -009). |
| TC-370-011 | No new test: the existing suites run unchanged (`go vet ./...`, `go test ./...`). |

### TDD note

No manual step for the TDD red gate is needed. The main spec still has the old text on the base branch, so TC-370-001 to -007 fail until the implementation edits it (real red gate). TC-370-008 and -009 describe text already on the base branch (the `functional.md` status line is already written, the Claude token row must stay as is), so they can pass before the change: the tests stage proves them by fault injection (replace `implemented` by `specified` in the status line; change `FR-CLT-SET-014 specified` to `implemented`) and records it in `no-tests.md`. TC-370-010 and -011 need no new test file.

### Manual steps for the owner

None. No CI, script, dependency, `playwright.config.ts` or `vite.config.ts` change. Aligning other rows (for example the Claude token settings row, FR-CLT-SET-014) stays out of scope of #370, as FR-AMZ-ITEM-AIR-042 says; the owner may open a separate issue.

### Risks

- A wrong anchor would leave a dead link in section 7: TC-370-003 compares it with the computed slug of the heading.
- An edit that reaches a neighbouring line would be silent in a document: TC-370-005 and -009 lock the neighbours they are most likely to disturb.

### Unresolved questions

None.

## Checks of issue #370 do not freeze other rows (issue #444, TS-AMZ-ITEM-AIR-020)

Functional row: FR-AMZ-ITEM-AIR-043. Test cases: `doc/changes/2026-12-25-0217-issue-444-370-drop-stale-status-assertion-in-tc-0/testcases.md`, TC-001–005 (numbered within issue #444; written below as TC-444-001–005). No use case (`no-use-cases.md`). This section supersedes TC-370-009 and the "Claude token settings row keeps `FR-CLT-SET-014 specified (issue #305)`" part of TS-AMZ-ITEM-AIR-019 above: those two no longer hold as a check, and FR-AMZ-ITEM-AIR-042 only says the row is out of scope of #370.

### Tiers

- Tests only. Backend production code, frontend, API (`API_SPECIFICATION.md` stays as is), database, migrations, configuration: **not affected** (no behaviour change). The main functional specification `doc/FUNCTIONAL_SPECIFICATIONS.md` is not edited.
- No data at risk and no irreversible step; rollback is reverting the commit. Single component, no cross-component contract file.

### Requirement mapping

| Technical ID | Functional IDs | Technical solution | Files |
| --- | --- | --- | --- |
| TS-AMZ-ITEM-AIR-020 | FR-AMZ-ITEM-AIR-043 | In `main_spec_amazon_review_docs_test.go`: (1) delete `TestMainSpecAmazonReview_TC009_ClaudeTokenRowUnchanged`, the only check on the Claude token settings row; no other test reads another row's status, and no replacement check on that row is added. (2) Make the checks of FR-AMZ-ITEM-AIR-037 to 042 runnable on a given main-specification text: each `TestMainSpecAmazonReview_TC0NN_*` that reads `mainSpec(t)` (TC001 to TC007) keeps its name and becomes a one-line call to a function `checkTC0NN(t, spec string)` holding the same assertions on `spec` instead of `mainSpec(t)`; TC008, TC010 and TC011 read other files and stay as they are. (3) Add one test that applies all those `check` functions to the real text and to a copy in which the Claude row has `implemented` in place of `specified` (see below). | `internal/httpapi/main_spec_amazon_review_docs_test.go` |

### Files to change

- `internal/httpapi/main_spec_amazon_review_docs_test.go` (tests stage). The only file outside `doc/`; no production code under `cmd/`, `config/` or `internal/` changes.
- `doc/specifications/amazon-item-ai-review/technical.md` (this section). `functional.md` and the change's `testcases.md` are already written.

### Design of the checks

- The modified text is built in memory (`strings.Replace` on the string read by `mainSpec(t)`), not as a file on disk: the checks take text, so no temporary file is needed, and the document on disk is never touched. The replaced and the replacement phrases are built from two literals joined with `+` (for example `"FR-CLT-SET-014 " + "specified (issue #305)"`), so that the test file never contains the whole phrase and TC-444-001 (a search of the file source for the whole phrase) cannot match the test itself.
- TC-444-003: the replacement only proves something when the text contains the old phrase. When a later issue has already marked FR-CLT-SET-014 implemented, the phrase is gone and the test skips the modified-text case with `t.Skip` instead of failing, so it does not freeze the row again. TC-444-002 (real text) always runs.
- The `check` functions take `t *testing.T` and run as `t.Run` subtests on both texts, so a failure names the check and the text.
- TC-444-001: the test reads its own source (`main_spec_amazon_review_docs_test.go`, relative path, read with `readDoc`) and fails when it contains the whole phrase `FR-CLT-SET-014 specified (issue #305)` (assembled from two literals) or `FR-CLT-SET-014 implemented`. The replacement of TC-444-003 uses the same two-literal phrase on the whole text, so it needs no row name; it must replace every occurrence of the phrase (the FR-43 row and the Claude row), which the checks accept because TC004 only requires `FR-CLT-SET-014` in the FR-43 row.
- TC-444-004: part of the unchanged TC007 check (row prefix, `FR-AMZ-ITEM-AIR-035–036 implemented (issue #371:` and the FR-AMZ-ITEM-AIR-041 ending, no `specified (issue #305)`), applied to both texts. The `specified (issue #305)` absence check in TC007 is limited to the Amazon row, so the Claude row in the second text does not trip it.
- TC-444-005 is the pipeline: `gofmt -l .`, `go vet ./...` and `go test ./...` pass, and the diff against master lists the test file, the documents of this change and this section only. It is not a Go test; no new test file.

### Test files per test case

| Test case | Test file and notes |
| --- | --- |
| TC-444-001 | `internal/httpapi/main_spec_amazon_review_docs_test.go`, new test `TestMainSpecAmazonReview_TC012_NoClaudeRowStatusCheck`: source search described above. |
| TC-444-002 | Same file, `TestMainSpecAmazonReview_TC013_ChecksPassOnCurrentAndModifiedText`, subtests on the real text. |
| TC-444-003 | Same test, subtests on the modified text (`implemented` in the Claude row). |
| TC-444-004 | Same test; the TC007 subtests on both texts cover the Amazon row prefix and ending. |
| TC-444-005 | No new test: `gofmt -l .`, `go vet ./...`, `go test ./...` unchanged. |

The existing tests TC001 to TC011 keep their names and numbers except TC009, which is deleted (its number is not reused; the new tests are TC012 and TC013).

### Refactoring

Extracting `check` functions from the existing tests is needed to run the same assertions on a modified text (TC-444-003). Scope: the six or seven tests of this one file, assertions moved without change; risk: a typo that weakens an assertion, covered by the tests stage proving each check by fault injection (it fails on the old document text, e.g. `specified, issue #305` in the heading). Nothing outside the file is refactored.

### TDD note

This change only edits tests for behaviour already on the base branch: no manual step for the TDD red gate is needed. The tests stage proves the tests by fault injection and records it in `no-tests.md`: TC-444-001 by restoring the old assertion (it must then fail), TC-444-003 by putting back an assertion on the Claude row inside one of the `check` functions (it must then fail on the modified text).

### Manual steps for the owner

None. No CI, script, dependency, `playwright.config.ts` or `vite.config.ts` change.

### Risks

- A future issue that edits the Claude row in a way these checks do not anticipate: they read no other row than FR-43 (TC004) and the Amazon row (TC007), so they pass whatever that row says.
- A check function that silently loses an assertion in the extraction: covered by the fault injection above.

### Unresolved questions

None.
