# Follow-ups of #329

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Remove redundant `TestPurchaseGoalChoiceIndexStatus_TC001_NoSpecifiedOrStoreMention` in `i

Remove redundant `TestPurchaseGoalChoiceIndexStatus_TC001_NoSpecifiedOrStoreMention` in `internal/docs/status_test.go:78`; the exact-match test covers it.

## R1-02 In `internal/docs/status_test.go:10`, build `wantIndexStatus` and `wantStatusLine` from sh

In `internal/docs/status_test.go:10`, build `wantIndexStatus` and `wantStatusLine` from shared fragments or comment why they differ.

## R1-03 In `internal/docs/status_test.go:107`, print the status line as a string instead of a %q s

In `internal/docs/status_test.go:107`, print the status line as a string instead of a %q slice in the failure message.
