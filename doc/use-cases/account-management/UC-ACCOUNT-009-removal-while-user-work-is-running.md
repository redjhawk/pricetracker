# UC-ACCOUNT-009 — Remove a user while a check, review or renewal of theirs is running

**Primary actor:** Administrator
**Supporting systems:** PriceFollower application, price collection, AI review, LeBoncoin session renewal
**Trigger:** The administrator confirms the removal of a user while background work for that user is in progress.
**Origin:** Issue #277, owner answer 12: the removed user's data is deleted; nothing of theirs may come back.
**Covers:** FR-ACCOUNT-017, FR-ACCOUNT-016

## Preconditions

- The administrator is logged in; `alice` and `bob` exist.
- A price check or an AI review of one of `bob`'s items, or a LeBoncoin session renewal of `bob`, is running.

## Main flow

1. The administrator confirms the removal of `bob` ([UC-ACCOUNT-008](UC-ACCOUNT-008-remove-a-user.md)).
2. The removal completes: `bob`, his sessions and his data are deleted.
3. The running check, review or renewal ends without saving anything for `bob` (FR-ACCOUNT-017).
4. The administrator adds a user named `bob` again. That account shows no item, no observation, no review, no Claude token and no LeBoncoin session.

## Alternatives and errors

- **Running renewal:** the renewal ends and saves no LeBoncoin session (FR-ACCOUNT-017).
- **Result arriving after the removal:** a price, an AI review, a token or a session result that arrives after the removal is dropped; it never recreates a deleted item or record (FR-ACCOUNT-017).
- **Other users' running work:** it continues unchanged.

## Postconditions

- No item, observation, review, token or LeBoncoin session of `bob` exists.
