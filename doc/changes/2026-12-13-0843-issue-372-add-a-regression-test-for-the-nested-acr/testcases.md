# Test cases, issue #372

All cases are unit level (Go test next to the code, `internal/amazon/customer_rating_test.go`, test `TestCustomerRating_TC001_ProductPagesInSupportedLanguages`). No use case applies.

| ID | Covers | Level | Given / When / Then | Corner cases |
|---|---|---|---|---|
| TC-001 | FR-TEST-HYG-144, FR-TEST-HYG-145 | unit | Given a page with a price, an `id="acrPopover"` element without `title` holding the nested `span`, `a`, `span` (`4,5`), `i`, `a-icon-alt` `span` (`4,5 sur 5 étoiles`) of lines 14–17 of `rating-fr.html`, and an `acrCustomerReviewText` element `1 234 évaluations`; and the case name says the rating comes from the nested text with no `title`. When the rating table test runs. Then the case yields result `success`, the page's price, stars 45 and 1234 ratings, and passes. | No `title`; space-separated count; a rating of another product (recommended product) on the page is ignored. |
| TC-002 | FR-TEST-HYG-146 | unit | Given the earlier text reading `textContent(elementContentByID(page, "acrPopover"))` temporarily substituted for the current one in `customerRating`. When the rating table test runs. Then it fails, the message names the new case and holds `rating absent/1234, want 45/1234`, and no message names "rating in the text only", whose markup and expected values are unchanged. | Mutation check, reverted afterwards. |
| TC-003 | FR-TEST-HYG-147 | unit | Given the change applied. When `go test ./internal/amazon/`, `gofmt -l internal/amazon`, `go vet ./...` and `go test ./...` run. Then all pass and gofmt lists nothing; the test keeps its name and every existing case with its expected values; the diff outside `doc/` is only added lines in `internal/amazon/customer_rating_test.go`. | Other `internal/amazon` tests keep their results. |
