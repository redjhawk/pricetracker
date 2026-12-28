# Test problem: TC-020 "empty settings" subtest

Test: `internal/httpapi/account_admin_test.go`, `TestAccountAdmin_TC020_ReusedUsernameIsANewAccount`, subtest `empty settings` (line 389–394).

Problem: the subtest reads the settings with `accountSettings`, which calls `GET settingsPath`. `settingsPath` (`internal/httpapi/settings_test.go:18`) is `/api/v1/settings/leboncoin-session`. By the contract (API_SPECIFICATION.md, "Get the LeBoncoin session") that endpoint answers only `{"session": {...}}`; the Claude token is served by `GET /api/v1/settings/claude-token`, and `/api/v1/settings` accepts only `PUT`. So the body can never contain `"claudeToken":{"saved":false,`, and the subtest fails whatever the implementation:

```
account_admin_test.go:392: Bob's settings {"session":{"saved":false,"hint":null,"revision":0,"updatedAt":null,"status":"none","expiresAt":null,"revokedAt":null,"lastAttempt":null}}
    , want no Claude token and no LeBoncoin session
```

The new `Bob` does have an empty LeBoncoin session (shown above) and no Claude token row; only the way the test reads the Claude token is wrong.

Fix: check the two settings on their own endpoints, for example

- `GET /api/v1/settings/leboncoin-session` body contains `"session":{"saved":false,`;
- `GET /api/v1/settings/claude-token` body contains `"claudeToken":{"saved":false,`.

State of the implementation: the backend of this change is implemented (store, service, HTTP routes); every other Go test of this change passes, also with `-race` (TC-019). The frontend is not done yet in this run.
