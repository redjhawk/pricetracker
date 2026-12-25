# No red phase for issue #444

Tests-only change: the behaviour under test is the documentation already on master, and no production file changes (technical specification, TS-AMZ-ITEM-AIR-020). The new tests pass before any implementation, so each one was proved by fault injection instead.

## Tests written (`internal/httpapi/main_spec_amazon_review_docs_test.go`)

- Deleted `TestMainSpecAmazonReview_TC009_ClaudeTokenRowUnchanged` (the stale assertion).
- TC001–TC007 keep their names. Each now calls `checkTC0NN(t, spec)`, and the assertions are the same as before.
- `TestMainSpecAmazonReview_TC012_NoClaudeRowStatusCheck`: TC-001 of #444.
- `TestMainSpecAmazonReview_TC013_ChecksPassOnCurrentAndModifiedText`: TC-002 (`current` subtests), TC-003 (`claude-implemented` subtests), TC-004 (TC007 subtests on both texts).
- TC-005 is the pipeline itself: `gofmt -l .` prints nothing, `go vet ./...` and `go test ./...` pass, and no production file differs from master.

## Fault injection

I temporarily added this assertion to `checkTC006`: the Claude token settings row must contain `FR-CLT-SET-014 specified (issue #305)`. Running `go test ./internal/httpapi/ -run 'TestMainSpecAmazonReview_TC01[23]'` gave:

- TC012 failed: `test source still contains "FR-CLT-SET-014 specified (issue #305)"` (proves TC-001).
- TC013 `claude-implemented/TC006` failed with the injected error, while `current` passed (proves TC-003, so a check on the Claude row's status is caught).

Then I reverted the edit. TC-002 and TC-004 reuse the TC001–TC007 assertions, which are unchanged from master. TC-004 is the TC007 check on both texts.
