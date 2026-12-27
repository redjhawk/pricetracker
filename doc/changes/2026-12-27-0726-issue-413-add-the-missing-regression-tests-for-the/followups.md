# Follow-ups of #413

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-01 Problem:** the synthetic-then-real-key round loops and `assertRound` closure are copied in

**Problem:** the synthetic-then-real-key round loops and `assertRound` closure are copied in four tests in `tests/app-information.spec.ts` (around line 304) and `tests/leboncoin-session-settings.spec.ts`.

**Suggested work:** pull them into a small shared helper that takes the key sequence for each round and an assertion callback.

## R1-02 Problem:** `internal/amazon/amazontest/capture_test.go:468-474` reports TC-005 through a m

**Problem:** `internal/amazon/amazontest/capture_test.go:468-474` reports TC-005 through a marker printed by a cleanup, and that cleanup runs after any cleanup registered later by `StartCapture`. If a future change registers the restoring cleanup before the pipe can fail, the check would see the restored state instead.

**Suggested work:** consider giving `StartCapture` an injectable pipe factory so the failed-setup state can be asserted in-process.
