# Follow-ups of #419

Non-blocking review findings. Issues were opened only for those with a named consequence.

## R1-04 Move the `rejected || failed` last-attempt condition into `renewalOffered` and use named o

Move the `rejected || failed` last-attempt condition into `renewalOffered` and use named outcome constants (`internal/service/renewal.go:35`).

## R1-05 Use a role constant instead of `"user"` and reuse the resolved user in `Logout`, keeping t

Use a role constant instead of `"user"` and reuse the resolved user in `Logout`, keeping the owner rule in one helper with `ownerFrom` (`internal/service/auth.go:315`).

## R1-06 Export `validCookieValue` directly instead of the `ValidSessionValue` forwarder (`internal

Export `validCookieValue` directly instead of the `ValidSessionValue` forwarder (`internal/leboncoin/session.go:98`).

## R1-07 Replace `log.Print(strings.TrimSpace(...))` with `log.Printf` (`internal/renewal/manager.g

Replace `log.Print(strings.TrimSpace(...))` with `log.Printf` (`internal/renewal/manager.go:346`).

## R1-08 Extract the repeated 'or paste a session in Settings ...' suffix into a constant (`interna

Extract the repeated 'or paste a session in Settings ...' suffix into a constant (`internal/renewal/manager.go:123`).

## R1-09 Have `expired` return the final state and cause instead of overloading `""` (`internal/ren

Have `expired` return the final state and cause instead of overloading `""` (`internal/renewal/manager.go:428`).

## R1-10 Move `FindBrowser` from `internal/amazon` to `internal/cdp` so `internal/service/renewal.g

Move `FindBrowser` from `internal/amazon` to `internal/cdp` so `internal/service/renewal.go:8` does not depend on the Amazon package.

## R2-01 In `internal/renewal/chrome.go:271`, replace the tuple assignment `method, call["errorReas

In `internal/renewal/chrome.go:271`, replace the tuple assignment `method, call["errorReason"] = ...` with an explicit early-return branch for the blocked case, and rename the `call` map to avoid clashing with the `call` method.

## R2-02 In `internal/renewal/chrome.go:254`, drop the `inFrame` parameter of `requestPaused` and d

In `internal/renewal/chrome.go:254`, drop the `inFrame` parameter of `requestPaused` and derive it as `session != p.session`, so the two arguments cannot disagree.

## R2-03 In `internal/renewal/chrome.go:163`, move the `autoAttach` declaration next to `documentPa

In `internal/renewal/chrome.go:163`, move the `autoAttach` declaration next to `documentPatterns` in the top var block.
