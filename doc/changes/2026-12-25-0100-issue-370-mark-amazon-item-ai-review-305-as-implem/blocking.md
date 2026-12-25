# Blocking review findings (round 1)

## R1-01 [spec] `internal/httpapi/main_spec_amazon_review_docs_test.go:1`

FR-AMZ-ITEM-AIR-042 says "the change's diff outside `doc/` is empty", and TC-010 says "the only changed paths are under `doc/`". This pull request adds `internal/httpapi/main_spec_amazon_review_docs_test.go`, so the diff is not empty outside `doc/`. The technical specification chose Go tests because `scripts/` cannot be edited, but the functional text and TC-010 were not updated to match. The file is a test and changes no behaviour, so the intent of FR-AMZ-ITEM-AIR-042 (no application change) is met; only the literal wording is wrong. Suggested fix: reword FR-AMZ-ITEM-AIR-042 and TC-010 to say that outside `doc/` only the new document-check test file is added, with no production code change. Do not remove the tests.

Triage: The PR adds internal/httpapi/main_spec_amazon_review_docs_test.go, so FR-AMZ-ITEM-AIR-042 ('diff outside doc/ is empty') and TC-010 are literally contradicted by the change itself. The spec text must match what was delivered; rewording it is within the code stage's editable paths.

