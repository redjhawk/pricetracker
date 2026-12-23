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
