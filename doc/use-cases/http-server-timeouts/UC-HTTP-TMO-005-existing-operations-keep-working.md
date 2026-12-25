# UC-HTTP-TMO-005 — Existing operations keep working under the limits

**Primary actor:** User (operator, or a logged-in user or the administrator in protected mode)
**Supporting systems:** Browser, reverse proxy, PriceFollower server, Claude (token verification)
**Trigger:** The user uses the application at normal connection speed after the limits are in place.
**Origin:** Issue #411.
**Covers:** FR-HTTP-TMO-005

## Preconditions

- The server is running with the request read limit (15 s), the response write limit (60 s) and the header size limit.
- The user's client sends its requests and reads its responses at normal speed.

## Main flow

1. The user opens the tracked-items page and an item's details page, with about 100 items; both load completely.
2. The user adds an item whose request body is as large as the route allows (1 MiB); the item is added.
3. The user saves Settings with a Claude token whose verification takes 20 s. The server waits for the verification and answers `200`, as before (FR-HTTP-TMO-005).
4. The user starts a session renewal; its start request, its frames and its input all succeed as before.
5. The user logs in while 3 other password checks are waiting (the most that still waits, FR-LOGIN-LIM-*); the login completes.

## Alternatives and errors

- **Claude does not answer within 20 s:** the Settings save is answered `502 CLAUDE_UNREACHABLE`, as before; the answer is sent well before the response write limit.
- **Long work:** collections, AI reviews and session renewal stay asynchronous; the client polls for their state, and no endpoint keeps a response open beyond 60 s (ADR 0002).

## Postconditions

- Every operation gives the same result as before the limits.
- No new loading, empty or error state and no new message appear in the interface.
