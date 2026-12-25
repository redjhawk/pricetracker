# No use cases for issue #310

This change is documentation maintenance with no user-visible behaviour, so it has no use cases.

It aligns the Session cookie security row of the specification index (`doc/FUNCTIONAL_SPECIFICATIONS.md`) with the statuses in `doc/specifications/session-cookie-security/functional.md`. The requirements cover only that documentation row and the build:

- **FR-COOKIE-010**: the status cell of the Session cookie security row gives the same statuses as `functional.md`, in the short form of the other rows.
- **FR-COOKIE-011**: only that row of the index changes; no other line of the index changes.
- **FR-COOKIE-012**: nothing else changes; the text of FR-COOKIE-001 to 009 is unchanged, the diff outside `doc/` is empty, `go vet ./...` and `go test ./...` pass, and the operator observes no change in the application.

The session cookie behaviour does not change, and existing use cases already describe it:

- UC-COOKIE-001, UC-COOKIE-002, UC-COOKIE-003 (session cookie `Secure` attribute at login and logout; FR-COOKIE-001–006)

No API, database, user interface or runtime behaviour changes, and no actor goal or flow is involved. The deterministic gates check these requirements directly (the diff of the index file and the unchanged build).
