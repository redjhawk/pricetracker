# No red phase, issue #372

The change only adds a regression test for behaviour already on the base branch (the nested `#acrPopover` text fallback in `internal/amazon/collector.go`). No production change is specified, so the new test passes before any implementation.

## Test written

`internal/amazon/customer_rating_test.go`, `TestCustomerRating_TC001_ProductPagesInSupportedLanguages`: new case "rating in the nested text with no title" — the nested markup of lines 14–19 of `rating-fr.html` without `title`, plus a recommended product's rating card; expects success, 4999, 45/1234.

## Proof per test case

- TC-001: `go test ./internal/amazon/` passes with the new case.
- TC-002: fault injection — in `customerRating`, replaced `textContent(page[popover[0]:elementEnd(page, popover[0])])` with `textContent(elementContentByID(page, "acrPopover"))`. `go test ./internal/amazon/ -run TestCustomerRating` failed with only:
  `customer_rating_test.go:107: rating in the nested text with no title: rating absent/1234, want 45/1234`
  ("rating in the text only" did not fail). Edit reverted; `git diff` shows no production change.
- TC-003: `gofmt -l internal` lists nothing, `go vet ./...` and `go test ./...` pass; the diff outside `doc/` is 7 added lines in `internal/amazon/customer_rating_test.go`.
