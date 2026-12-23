# Technical specification: LeBoncoin session renewal from Settings

Status: ready (issue #419)\
Functional specification: [functional.md](functional.md), FR-LBC-REN-001 – 015\
Test cases: [testcases.md](../../changes/2026-12-22-2013-issue-419-renew-the-leboncoin-session-from-setting/testcases.md), TC-001 – 037\
API: [API_SPECIFICATION.md](../../../API_SPECIFICATION.md), section "LeBoncoin session renewal (issue #419)" (written in this stage; agents decide the contract, AGENTS.md)\
Companions: [LeBoncoin session settings](../leboncoin-session-settings/technical.md), [masked secrets](../settings-secret-masking/technical.md), [session collection](../leboncoin-session-collection/technical.md), [session capture](../leboncoin-session-capture/technical.md)

## Summary

Settings offers **Renew session** next to the session warning. The server starts a headless Chromium (the same executable lookup as the Amazon checks) with a fresh temporary profile, loads `https://www.leboncoin.fr/`, and streams the page to the operator as JPEG frames (DevTools `Page.startScreencast`). The operator's clicks, drags, wheel scrolls and keys are relayed as DevTools `Input.*` calls. A server-side loop watches the page; when LeBoncoin shows normal content (no challenge, no block) and the browser holds a valid `datadome` cookie, in two consecutive observations, the server saves the value as the owner's session and ends the browser. Everything else (cancel, abandonment, time limit, failures, ownership) is a small state machine in one new package, `internal/renewal`.

Transport: plain HTTP with polling, because the repository has no WebSocket dependency and dependency changes are manual steps. The client polls the renewal (about every 500 ms, also the heartbeat), fetches the JPEG when its frame number changes, and posts input batches. Each renewal has an `id`; the API is in `API_SPECIFICATION.md`.

No schema change and no migration. One new store method. One refactoring (R-1). No new dependency.

## Requirement mapping

`REN-*` abbreviates `FR-LBC-REN-*`.

| Technical ID | Functional IDs | Technical solution | Files expected to change | Verification |
| --- | --- | --- | --- | --- |
| TS-LBC-REN-001 | REN-001, REN-013 | The offer shows exactly when the existing warning shows (`sessionWarning(settings) !== null`), or while a renewal is active. The server refuses a start when the session is `none` or `active` without a `rejected`/`failed` last attempt (`409 RENEWAL_NOT_OFFERED`). Paste, validation and "Remove session" code is not touched; collection never calls the renewal package | `src/components/SettingsModal.tsx`, `internal/service/renewal.go` | TC-001, TC-002, TC-032, TC-033, TC-034 |
| TS-LBC-REN-002 | REN-002, REN-003, REN-004 | `POST …/renewals`, `GET …/renewals/{id}`, `GET …/{id}/frame`, `POST …/{id}/input`. Chromium screencast frames kept in memory (latest only); input relayed verbatim as `Input.dispatchMouseEvent`, `Input.dispatchKeyEvent`, `Input.insertText`. No code path produces input; no credentials field | `internal/renewal/*.go`, `internal/httpapi/renewal.go`, `internal/service/renewal.go`, `src/api/renewal.ts`, `src/components/SessionRenewal.tsx` | TC-003 – TC-008 |
| TS-LBC-REN-003 | REN-005 | `renewal.AllowedURL`; the Chrome driver pauses every `Document` request with `Fetch`, also in out-of-process frames, and fails main-frame requests to other URLs and sub-frame requests to URLs other than LeBoncoin and its verification provider; new windows are attached paused and closed; downloads denied; no address entry in the view | `internal/renewal/policy.go`, `internal/renewal/chrome.go` | TC-009 – TC-011 |
| TS-LBC-REN-004 | REN-006, REN-007 | Watch loop (`Observe` every `Poll`); success after `Settle` = 2 consecutive qualifying observations with the same cookie; `Service` saves with `Store.ReplaceLeboncoinSession`, which replaces whatever the stored revision is and increments it | `internal/renewal/manager.go`, `internal/store/store.go`, `internal/service/renewal.go`, `internal/leboncoin/session.go` | TC-012 – TC-018 |
| TS-LBC-REN-005 | REN-008 | The manager owns a `0700` temporary profile directory per renewal and removes it after the browser ended, on every outcome; the value lives only in memory between `Observe` and the save; status and logs never contain it | `internal/renewal/manager.go`, `internal/renewal/chrome.go` | TC-019, TC-020 |
| TS-LBC-REN-006 | REN-009, REN-010 | `DELETE …/{id}`; logout cancels; heartbeat expiry (`Abandon` = 30 s); time limit (`Limit` = 10 min); remaining time from an injectable clock; the page cancels with `fetch(keepalive)` on `pagehide` and on unmount | `internal/renewal/manager.go`, `internal/service/auth.go`, `src/components/SessionRenewal.tsx` | TC-021 – TC-026 |
| TS-LBC-REN-007 | REN-011 | Six distinct causes with fixed messages (API contract); the five causes of the specification plus `started_elsewhere` | `internal/renewal/manager.go`, `src/components/SessionRenewal.tsx` | TC-027, TC-028 |
| TS-LBC-REN-008 | REN-012 | Renewals keyed by owner id (`ownerFrom`, 0 in open mode); one at a time per owner (the earlier ends `failed`/`started_elsewhere`, and the new browser starts only after the earlier one is gone); foreign `id` → `404` | `internal/renewal/manager.go`, `internal/service/renewal.go`, `internal/httpapi/renewal.go` | TC-029 – TC-031 |
| TS-LBC-REN-009 | REN-014 | Viewport sent by the client from its container width, `img` fitted to the container, touch drag = press-drag, "Scroll up/down" buttons, keys never trapped (Tab and Escape not forwarded), live regions for start, success and failure | `src/components/SessionRenewal.tsx`, `src/index.css` | TC-035, TC-036 |
| TS-LBC-REN-010 | REN-015 | Operator guide rewritten in this stage; installation documentation gains a subsection | `doc/leboncoin-session.md` (done in this stage), `deploy/README.md`, `README.md` (link text only if needed) | TC-037 |
| TS-LBC-REN-011 | (enabler of REN-002) | Refactoring R-1: the DevTools pipe client leaves `internal/amazon` for `internal/cdp` | `internal/cdp/cdp.go` (moved), `internal/amazon/browser.go`, delete `internal/amazon/cdp.go` | Existing `internal/amazon` and `internal/httpapi/amazon_*` tests stay green |

## Refactoring

**R-1 (needed by the feature).** `internal/amazon/cdp.go` holds the DevTools client over `--remote-debugging-pipe` (process launch in its own process group, message dispatch, `call`, event handlers, orderly close then kill, exit diagnostics). The renewal needs the same client. Copying 220 lines of process and protocol code would double the places to fix when Chromium changes, so it moves to a new package `internal/cdp`:

- Moved: `cdpBrowser` → `cdp.Browser`, `launchBrowser` → `cdp.Launch`, `call`/`on`/`close`/`exitError` → `Call`/`On`/`Close`/`ExitError`, `errBrowserExited` → `cdp.ErrBrowserExited`, `tailBuffer`, `lastBytes`, `exitReasonBytes`, and `userAgentOverride` → `cdp.UserAgentOverride` (used by both drivers to remove the headless marker). Bodies are unchanged. One addition: `Browser.Stopped()` returns the channel closed when the message reader stops, which the renewal driver uses for `Page.Done()`.
- Stays in `internal/amazon`: `FindBrowser`, `BrowserNames`, `BrowserPathVariable` (public and tested there; the renewal gets the lookup injected), `BrowserCollector` and everything Amazon-specific. `internal/amazon/browser.go` only changes its references to the moved names.
- Risk: low. The amazon tests drive the browser as a separate process (the test binary re-executed as a fake Chromium, `fake_browser_test.go`) and call none of the moved identifiers; they are the safety net and must pass unchanged. If a moved identifier is referenced by an amazon test file, keep a one-line alias in `internal/amazon` instead of editing the locked test. Done first, in its own commit-sized step, before the feature code.

No other refactoring.

## Backend

### Package `internal/renewal`

Owns the renewal state machine and the browser driver. It imports `internal/cdp` only (no store, no service).

```go
// Viewport is the size in CSS pixels of the server browser's page.
type Viewport struct{ Width, Height int }

// Driver starts server browsers. Tests replace it with a fake that browses a fake LeBoncoin site.
type Driver interface {
	// Open starts a browser with the profile directory, loads the start page, and returns when the first
	// document was answered. Errors wrap ErrBrowserStart (cannot start) or ErrUnreachable (no answer).
	Open(ctx context.Context, options OpenOptions) (Page, error)
}

type OpenOptions struct {
	ProfileDir string // empty, created by the manager, removed by the manager
	Viewport   Viewport
}

// Page is one running server browser.
type Page interface {
	Observe(ctx context.Context) (Observation, error) // ErrBrowserLost when the browser is gone
	Frame() (jpeg []byte, number int64)                // latest frame; number 0 = none yet
	Input(ctx context.Context, event InputEvent) error // relays one validated event
	Done() <-chan struct{}                              // closed when the browser ended on its own
	Close()                                             // ends the browser and its processes; idempotent; returns when ended
}

type Observation struct {
	URL       string // main frame URL
	Status    int    // HTTP status of the main document
	Loaded    bool   // the main document finished loading
	Challenge bool   // a verification challenge is displayed, or the status is 403 or 429 (block page)
	Cookie    string // applicable `datadome` value, "" when none, several different ones or invalid
}

var (
	ErrBrowserStart = errors.New("the server browser could not start")
	ErrUnreachable  = errors.New("LeBoncoin could not be reached")
	ErrBrowserLost  = errors.New("the server browser stopped")
)

// SaveFunc stores a renewed session for an owner; the service supplies it.
type SaveFunc func(ctx context.Context, owner int64, value string) error

// Timing holds the durations tests shorten. Zero values mean the defaults.
type Timing struct {
	Limit   time.Duration // 10 min; never below 5 min in production (TC-025)
	Abandon time.Duration // 30 s without a client request ends the renewal
	Poll    time.Duration // 500 ms between observations
	Retain  time.Duration // 10 min a finished renewal stays readable
	Now     func() time.Time
}

func NewManager(driver Driver, save SaveFunc, timing Timing) *Manager
func (m *Manager) Start(owner int64, viewport Viewport) Status
func (m *Manager) Status(owner int64, id string) (Status, error)       // heartbeat
func (m *Manager) Frame(owner int64, id string) ([]byte, error)        // heartbeat
func (m *Manager) Input(owner int64, id string, events []InputEvent) error // heartbeat
func (m *Manager) Cancel(owner int64, id string) error
func (m *Manager) CancelOwner(owner int64) // logout
func (m *Manager) Close()                  // service shutdown: ends every browser, waits
```

`Status` holds the fields of the API's renewal object. `ErrNotFound` (unknown, expired or foreign id) and `ErrNotRunning` (input or frame when not `running`, or no frame) are the package errors the service maps to `404 RENEWAL_NOT_FOUND` and `409 RENEWAL_NOT_RUNNING`. `DefaultLimit = 10 * time.Minute`, `DefaultAbandon = 30 * time.Second`, `DefaultPoll = 500 * time.Millisecond`, `DefaultRetain = 10 * time.Minute`, `settle = 2`.

**State machine** (one goroutine `run` per renewal, state guarded by the manager mutex):

1. `Start` creates the renewal (`starting`, random 16-byte hex id, `startedAt = Now()`, `lastSeen = Now()`). If the owner has a running renewal it is ended with `failed`/`started_elsewhere`; the new renewal's goroutine first waits for the earlier one's `closed` channel (browser ended, profile removed), so only one browser runs per owner (TC-030). `Start` returns at once.
2. `run`: create the profile directory (`os.MkdirTemp("", "pricefollower-renewal-")`, `0700`), `driver.Open` with a context bounded by `Limit` and cancelled when the renewal ends. `ErrBrowserStart` → `failed`/`browser_start`; `ErrUnreachable` → `unreachable`; the `Limit` deadline → `time_limit`; another error → `browser_start`; an `Open` interrupted because the renewal already ended records nothing. On success: `running`. The `run` goroutine owns the page: it calls `page.Close()` and removes the profile when the loop stops, then closes `closed`.
3. Loop every `Poll`, in this order: browser `Done()` closed → `browser_lost`; `Now() - startedAt ≥ Limit` → `time_limit`; `Now() - lastSeen > Abandon` → `cancelled` (nobody watches); `page.Observe`: `ErrBrowserLost` → `browser_lost`; any other error → ignored for this tick. A qualifying observation is `Loaded && !Challenge && Status in 200–299 && AllowedURL(URL) && Cookie != ""`. After `settle` consecutive qualifying observations carrying the same `Cookie`, the renewal is marked `saving` under the mutex (nothing happens if it already ended), then `save(context.WithoutCancel(ctx), owner, cookie)` runs: an error → `save_failed`; success → `renewed`. A non-qualifying observation resets the count (TC-014: challenge or block with a cookie never saves).
4. Ending (`finish(state, cause)`, once, under the mutex): record the final state and `endedAt`, close the renewal's `stop` channel and cancel its context; the `run` goroutine then, outside the mutex, calls `page.Close()` and `os.RemoveAll(profile)` (a removal error is logged without paths of cookies and does not change the outcome), then closes the `closed` channel. The status shows the final state immediately; cleanup follows. `Cancel`, `CancelOwner` and `Close` end the renewal as `cancelled`, and `Start` ends the owner's earlier one as `failed`/`started_elsewhere`, unless it is `saving`: a saving renewal is already decided and ends with the save's outcome (`renewed` or `save_failed`), so a renewal reported as ended without saving never replaced the session (FR-LBC-REN-009, FR-LBC-REN-012). `Close` waits for that save; a new `Start` still waits for the earlier renewal's `closed` channel.
5. Retention: a finished renewal stays in the owner's `ended` slot until the owner starts another renewal, or `Retain` after `endedAt` (checked lazily on access). A `running` renewal of the owner and the owner's `ended` slot coexist, so the tab of an earlier renewal sees `started_elsewhere` while the new one runs.
6. `remainingSeconds = max(0, ceil((Limit - (Now() - startedAt)).Seconds()))` while `starting`/`running`, else `0`.

The cookie value is a local variable of `run`; it is passed to `save` and dropped. It is never put in `Status`, an error, a log line or a struct field (TC-020).

**Input validation** (`renewal.ParseInput(body, viewport)` in `internal/renewal/input.go`, used by the HTTP layer; `renewal.ErrInvalidInput`): the rules of the API table (`events` 1–64; mouse `action` and bounds against the renewal's viewport; `key` allow-list; `text` 1–256 runes without control characters; unknown `type` or extra fields in an event → invalid). Validation happens before any event is applied (all or none). The HTTP handler first reads the renewal (`404` for an unknown or foreign id, and a heartbeat) to get its viewport, then validates (`400`), then relays (`409` when not running). An event that the page fails to apply ends the batch with `409 RENEWAL_NOT_RUNNING`.

**Policy** (`internal/renewal/policy.go`):

```go
// AllowedURL reports whether the browser may load raw as a page: https, host leboncoin.fr or a subdomain
// of it, port empty or 443, no user information. origin is the tests' replacement host (scheme and host).
func AllowedURL(raw, origin string) bool
```

`https://www.leboncoin.fr/x` → true; `https://other.example`, `http://www.leboncoin.fr.evil.example`, `https://leboncoin.fr.evil.example`, `http://www.leboncoin.fr` (not https), `file:///etc/passwd`, `javascript:1`, `data:…`, `about:blank` → false (TC-011). Host comparison is on the lowercased `Hostname()` with an exact `leboncoin.fr` or a `.leboncoin.fr` suffix; never a substring match.

### Chrome driver (`internal/renewal/chrome.go`)

```go
type ChromeDriver struct {
	Executable func() (string, error) // service passes amazon.FindBrowser
	NoSandbox  bool                   // PRICEFOLLOWER_BROWSER_NO_SANDBOX=true
	Origin     string                 // tests only: scheme+host replacing https://www.leboncoin.fr and accepted by AllowedURL
}
```

`Open`: find the executable (`ErrBrowserStart` on failure), `cdp.Launch(executable, ["--headless=new", "--remote-debugging-pipe", "--user-data-dir=<profile>", "--no-first-run", "--no-default-browser-check", "--disable-blink-features=AutomationControlled", "--lang=fr-FR", "--window-size=W,H"] + "--no-sandbox"?)`, then, as in `internal/amazon/browser.go` `setUp`: `Browser.getVersion`, `Browser.setDownloadBehavior {behavior: "deny"}` (TC-010), `Target.createTarget`/`attachToTarget {flatten: true}`, `Network.enable`, `Page.enable`, `Emulation.setUserAgentOverride` (`cdp.UserAgentOverride`, language `fr-FR,fr`), and in addition:

- `Emulation.setDeviceMetricsOverride {width, height, deviceScaleFactor: 1, mobile: false}`.
- Event handlers run on the DevTools reader goroutine, so every call they make (`Fetch.*`, `Target.closeTarget`, acknowledgements) is sent from its own goroutine.
- `Fetch.enable {patterns: [{resourceType: "Document"}]}`. The driver records sub-frames from `Page.frameAttached` (a `parentFrameId`); every other frame counts as the main frame, so the first navigation, paused before its frame id is known, is checked too. On `Fetch.requestPaused`: a document request of the main frame is allowed only when its URL passes `AllowedURL`; a document request of a sub-frame is allowed when its URL passes `AllowedURL` (LeBoncoin, or the test `Origin`) or is an https page of the verification provider (`captcha-delivery.com` or a subdomain, port empty or 443, no user information). An allowed request gets `Fetch.continueRequest`; any other gets `Fetch.failRequest {errorReason: "BlockedByClient"}` and is never continued, so the other site receives nothing and a link inside an iframe cannot take that frame to another site (TC-009). The answer goes to the session that paused the request. Redirects are checked hop by hop because each hop is paused. Sub-resources (scripts, images) are not intercepted: LeBoncoin's verification loads from other hosts by design and is "verification content LeBoncoin displays" (FR-LBC-REN-005).
- `Target.setAutoAttach {autoAttach: true, waitForDebuggerOnStart: true, flatten: true}` on the page session and `Target.setDiscoverTargets` (enabled after the page target exists, so it is never taken for another window): any other page target (window.open, `target=_blank`, the initial blank tab) is closed with `Target.closeTarget` before it runs. An auto-attached out-of-process frame (`iframe` target) gets the same policy before it runs: its session's handler is set, then `Fetch.enable` with the `Document` pattern and `Target.setAutoAttach` (for frames nested in it) are called on its session, and only then `Runtime.runIfWaitingForDebugger`; if either call fails the frame stays paused. Every document request of such a session is a sub-frame request. Another auto-attached target (a worker) is resumed with `Runtime.runIfWaitingForDebugger`.
- `Page.javascriptDialogOpening` → `Page.handleJavaScriptDialog {accept: false}` (a dialog would freeze the screencast).
- `Page.startScreencast {format: "jpeg", quality: 60, maxWidth: W, maxHeight: H, everyNthFrame: 1}`; each `Page.screencastFrame` stores the decoded bytes, increments the frame number, and is acknowledged with `Page.screencastFrameAck` (otherwise frames stop).
- `Page.navigate` to `https://www.leboncoin.fr/` (or `Origin`). `Open` returns when a `Document` response of the main frame arrived (any status: a 403 block or challenge page is a normal page here); a navigation `errorText` or no response within 45 s is `ErrUnreachable`.

`Observe`: `Runtime.evaluate` of one small script returning `{ready: document.readyState, challenge: <bool>}` where `challenge` is true when the DOM holds an `iframe`, `script` or `link` whose URL host is `captcha-delivery.com` or ends with `.captcha-delivery.com` (the marker already used by `internal/leboncoin/collector.go`); plus the driver's record of the last main-frame `Document` response (`Network.responseReceived`: URL, status). `Challenge` = DOM marker or status 403 or 429. `Cookie`: `Network.getCookies {urls: [start URL]}`, the cookies named exactly `datadome`; exactly one distinct value that passes `leboncoin.ValidSessionValue` → it, otherwise `""`.

`Input`: `mouse down/up` → `Input.dispatchMouseEvent {type: mousePressed/mouseReleased, button: left, clickCount: 1, x, y}`; `move` → `mouseMoved` (with `buttons: 1` while the left button is down, so a drag works); `wheel` → `mouseWheel {deltaX, deltaY}`; `key` → `Input.dispatchKeyEvent` `keyDown` then `keyUp` with `key`, `code` and `windowsVirtualKeyCode` from a fixed table of the allow-list; `text` → `Input.insertText`. Nothing else is ever sent to the page: no `Runtime.evaluate` besides the read-only observation script, and no event the operator did not send (FR-LBC-REN-004, TC-007).

`Close`: `cdp.Browser.Close` (orderly close, then kill of the process group), once. `Done()` is closed when the browser's message reader stops (`cdp.Browser.Stopped()`), also after `Close`, when the manager no longer watches it. A DevTools call failing because the browser ended is reported as `ErrBrowserLost`.

`Origin` replaces the start page and is accepted by the navigation policy. The manager's qualifying check still uses `AllowedURL(URL, "")`, so a page of the test origin never saves a session; the Chrome driver tests cover the policy, not the success path.

### Store (`internal/store/store.go`)

```go
// ReplaceLeboncoinSession replaces the owner's session with value whatever its stored revision is
// (a renewal gives the new value precedence, FR-LBC-REN-007). Same effect as an operator save:
// revision + 1, expiry, revocation and last attempt cleared, updated_at = now.
func (s *Store) ReplaceLeboncoinSession(ctx context.Context, ownerID int64, value string, now time.Time) (model.LeboncoinSession, error)
```

One transaction: `ensureSettings`, `readLeboncoinSession`, then the existing `saveLeboncoinSessionTx` with the revision just read (so the conditional update cannot lose a race inside the transaction). The Claude token row is not touched. No schema change, no migration, nothing at risk.

`internal/leboncoin/session.go` gains `func ValidSessionValue(value string) bool` (exported wrapper of the existing `validCookieValue`) for the driver's cookie check.

### Service (`internal/service/renewal.go`, new)

```go
func (s *Service) StartRenewal(ctx context.Context, viewport renewal.Viewport) (renewal.Status, error)
func (s *Service) Renewal(ctx context.Context, id string) (renewal.Status, error)
func (s *Service) RenewalFrame(ctx context.Context, id string) ([]byte, error)
func (s *Service) SendRenewalInput(ctx context.Context, id string, events []renewal.InputEvent) error
func (s *Service) CancelRenewal(ctx context.Context, id string) error
```

- Owner: `ownerFrom(ctx)`. `StartRenewal` reads the owner's session (`store.LeboncoinSession`) and returns `&Error{409, "RENEWAL_NOT_OFFERED", …}` unless it is offered: status `expired` or `revoked`, or `active` with `LastAttempt.Outcome` `rejected` or `failed`. It does not read, verify or save the Claude token or anything from the request body besides the viewport.
- Package errors map to `&Error{404, "RENEWAL_NOT_FOUND", "The renewal was not found."}` and `&Error{409, "RENEWAL_NOT_RUNNING", …}`.
- The manager's `SaveFunc` calls `store.ReplaceLeboncoinSession(ctx, owner, value, s.now())`. It starts no collection (collector call count 0, TC-016) and reads no item.
- `Service.Logout` resolves the token's user with `SessionUser` before deleting the session and, for a regular user, calls `renewals.CancelOwner(userID)` (TC-022). The administrator has no renewals.
- The `409` message is "The renewal is not running." for input and "The renewal has no frame." for the frame (API contract).
- `NewWithOptions` builds the manager: `Options.RenewalDriver renewal.Driver` (nil = `ChromeDriver{Executable: amazon.FindBrowser, NoSandbox: os.Getenv(browserNoSandboxVariable) == "true", Origin: options.RenewalOrigin}`), `Options.RenewalOrigin string` (tests only), `Options.RenewalTiming renewal.Timing`. `Service.Close` calls `renewals.Close()` before waiting for workers, so shutdown ends every server browser and removes its profile.

### HTTP (`internal/httpapi/renewal.go`, new; one branch in `handleData`)

`handleData` routes any path under `/api/v1/settings/leboncoin-session/renewals` to `handleRenewals` before the exact-path checks. The access rules of `handleAPI` apply unchanged (401 in protected mode without login, 403 for the administrator).

| Path | Method | Handler |
| --- | --- | --- |
| `…/renewals` | `POST` | decode the optional body (limit 1024 bytes through `http.MaxBytesReader`; empty body = default viewport 1024 × 700; `viewport` bounds 320–1280 × 360–1000; unknown fields ignored), `StartRenewal`, `202` with `{"renewal": …}` |
| `…/renewals/{id}` | `GET`, `DELETE` | status; cancel (`204`) |
| `…/renewals/{id}/frame` | `GET` | `Content-Type: image/jpeg`, `Cache-Control: no-store` |
| `…/renewals/{id}/input` | `POST` | body limit 16 384 bytes; `204` |

`id` must be 32 lowercase hex characters, otherwise `404 RENEWAL_NOT_FOUND` (no path or id echoed). Any other method → `405 METHOD_NOT_ALLOWED` with the `Allow` header of the API contract. Errors use `serviceError`/`writeError`; `serverError` logs only the store error. Nothing logs bodies; the server logs one line per renewal end, `leboncoin session renewal ended: <state> <cause>`, without ids of cookies or values.

### Concurrency

The manager mutex guards the maps and states; `Observe`, `Input`, `save`, `Close` run outside it. Input of one renewal is serialized by the driver (one DevTools write at a time, `cdp.Browser` already serializes writes). The client sends one input request at a time, so events stay in order. `Save` runs once per renewal. `Service.Close`/`Manager.Close` end all renewals and wait for their goroutines. Memory: one Chromium per running renewal (about 300–500 MB each); renewals are rare and bounded by the number of users who have a session warning. No global cap in this change; recorded as a risk below.

### Errors and compatibility

All new codes are listed in the API contract. Existing endpoints, shapes and messages are unchanged. An older client ignores the new routes. Downgrade: an older binary ignores everything (no schema change).

## Frontend

Follows the repository's existing structure (`src/api`, `src/components`) as `SettingsModal` does. No router change, no page-level state in `App.tsx`.

### `src/api/renewal.ts` (new)

```ts
export type RenewalState = "starting" | "running" | "renewed" | "cancelled" | "failed";
export type RenewalCause = "browser_start" | "unreachable" | "browser_lost" | "time_limit" | "save_failed" | "started_elsewhere";
export interface Renewal {
  id: string; state: RenewalState; cause: RenewalCause | null; message: string | null;
  remainingSeconds: number; frame: number; viewport: { width: number; height: number };
}
export type RenewalInput =
  | { type: "mouse"; action: "down" | "up" | "move"; x: number; y: number }
  | { type: "mouse"; action: "wheel"; x: number; y: number; deltaX: number; deltaY: number }
  | { type: "key"; key: string }
  | { type: "text"; text: string };
export function startRenewal(viewport: { width: number; height: number }): Promise<Renewal>;
export function getRenewal(id: string): Promise<Renewal>;
export function renewalFrameUrl(id: string, frame: number): string;
export function sendRenewalInput(id: string, events: RenewalInput[]): Promise<void>;
export function cancelRenewal(id: string, options?: { keepalive?: boolean }): Promise<void>;
```

They reuse `request` and `ApiError` from `src/api/client.ts` (unwrap `{ renewal }`; `204` handled like the existing delete calls; check that `request` supports an empty body, else use `fetch` directly in the two `204` helpers).

### `src/components/SessionRenewal.tsx` (new)

Props: `onRenewed(): void` (the modal reloads its settings), `onActiveChange(active: boolean): void` (the modal keeps the component mounted and widens itself while a renewal is active). State (local): `phase`: `idle` | `starting` | `running` | `failed` | `startError`; `renewal: Renewal | null`; `message`.

| State | Rendering |
| --- | --- |
| `idle` | Carbon `Button` kind `tertiary` size `sm`, visible text "Renew session", with a visually hidden suffix so the accessible name is "Renew session for the LeBoncoin session" (`data-testid="renewal-start"`); under it helper text: "Opens LeBoncoin in a browser running on the server, where you complete any verification. The new session is saved automatically." Shown next to the warning (FR-LBC-REN-001) |
| `starting` | Carbon `InlineLoading` "Starting the server browser…" (`role=status`) and a "Cancel" button |
| `running` | The view (below), instructions "Complete any verification LeBoncoin shows below. The session is saved automatically when LeBoncoin accepts it. Tab leaves the view.", "Time left: m:ss" (`data-testid="renewal-time-left"`, not in a live region), "Cancel" (visible text "Cancel", hidden suffix "renewal of the LeBoncoin session" for the accessible name) |
| `renewed` | Not rendered by this component: it calls `onRenewed()` and the modal shows `InlineNotification kind="success"` "LeBoncoin session renewed" (`role=status`), reloads the session, and so hides the offer |
| `failed` | `InlineNotification kind="error"` (`role=alert`) with `renewal.message` as the subtitle, then the "Renew session" button again |
| `startError` | `InlineNotification kind="error"` "Could not start the renewal" with the API error's message; the button again |
| `cancelled` by the operator | back to `idle` with no message |

**Lifecycle.** "Renew session" → `startRenewal({ width, height })` with `width = clamp(container width, 320, 1280)` and `height = clamp(round(window.innerHeight × 0.6), 360, 700)`; the container is the modal body (measured at click). While `starting`/`running`, a polling effect calls `getRenewal(id)` every 500 ms (sequential `setTimeout`, one request in flight; this is the heartbeat), updates `renewal`, and stops at a final state. A network failure of a poll is retried; after 10 s of failures the view shows `failed` with the message "The connection with the server was lost. Try again, or paste a session in Settings." (client-side only, the server ends the renewal by abandonment). `renewed` → `onRenewed()`; `failed` → show its `message`; `cancelled` seen by polling (logout elsewhere) → `idle`. A `404` while polling → `failed` with "The renewal ended. Start a renewal again, or paste a session in Settings." "Cancel", the unmount of the component (modal closed, Settings left) and `pagehide` call `cancelRenewal(id, { keepalive: true })`.

**View.** A `section` (`aria-label="LeBoncoin page from the server browser"`, `data-testid="renewal-view"`) containing: an `img` (`data-testid="renewal-frame"`, `src = renewalFrameUrl(id, renewal.frame)`, `alt="Current LeBoncoin page"`, `draggable={false}`, `width:100%; height:auto`, no `object-fit` distortion) once `frame > 0`; an overlay `div` with `touch-action: none` (`data-testid="renewal-surface"`, `tabIndex=0`, `role="group"`, `aria-label="LeBoncoin page. Click, drag and type here. Press Tab to leave."`, `contenteditable="plaintext-only"` and `inputmode="text"` so a phone shows its keyboard; it is a `div`, never an `input` or `textarea`, and its content is cleared after each event); and two ghost buttons "Scroll up" and "Scroll down" (for touch, where a drag is a press-drag) that send a `wheel` event of ∓300 at the centre.

- Pointer coordinates are `round((clientX − rect.left) × viewport.width / rect.width)` (same for y), clamped to the viewport. `pointerdown`/`pointerup`/`pointercancel` → `mouse` `down`/`up` (with `setPointerCapture`), `pointermove` → `move` (throttled to one per 40 ms, only while the pointer is down or has just moved; the last one before `up` is always sent), `wheel` → `mouse` `wheel` (`preventDefault`, deltas rounded and clamped to ±2000).
- Keyboard: `keydown` for the keys of the API allow-list → `key` event with `preventDefault`; `Tab` and `Escape` are never forwarded and keep their browser meaning (focus leaves the view; Escape closes Settings, which cancels the renewal). `beforeinput` with `insertText` data → `text` event (`preventDefault`); `compositionend` data likewise. Other keys do nothing.
- Events are queued and sent in batches of at most 64 by one in-flight `sendRenewalInput` (the next batch leaves when the previous returned, or after 30 ms), so order is kept. A `409` stops sending until the poll shows the final state.
- The frame `img` URL changes only when `renewal.frame` changes; the view never reloads the application page.

**Implementation notes.** `InlineLoading` has no `role` of its own, so the starting state wraps it in a `div role="status"`. The failure notification's title is "Renewal stopped" (`role="alert"`, message as subtitle). Focus moves to "Cancel" when a renewal starts and back to "Renew session" when it ends. Wheel, `keydown`, `beforeinput` and `compositionend` use native listeners on the surface (a wheel listener must not be passive). A cancel sent while the start request is pending makes the late answer cancelled at once. In `SettingsModal`, `onRenewed` bumps `reload`, which runs a separate effect that loads only the session entry, so the typed Claude token is kept.

**Live regions and accessibility.** Announcements use Carbon notifications and `InlineLoading` (`role=status`, `role=alert` for errors); the countdown is deliberately outside any live region. The accessible names of the two buttons contain "LeBoncoin session" (visible label first, hidden suffix after). All controls are keyboard reachable; the surface never traps Tab. The accessibility of LeBoncoin's own verification is outside the application's control (FR-LBC-REN-014).

**Layout (`src/index.css`).** The view is `max-width: 100%`, `overflow: hidden`; the modal switches to `size="lg"` while `onActiveChange(true)`; at 320–360 px the viewport sent is 320–360 wide, so the frame is shown at scale 1 and the page has no horizontal scrolling (TC-035). Spacing uses Carbon tokens only.

### `src/components/SettingsModal.tsx`

- `const [renewalActive, setRenewalActive] = useState(false)`; `const [renewedNotice, setRenewedNotice] = useState(false)`; a `reload` counter in the load effect's dependencies.
- Render `<SessionRenewal onRenewed={…} onActiveChange={setRenewalActive} />` directly under the existing session warning when `warning !== null || renewalActive`, so the offer is shown exactly with the warning (FR-LBC-REN-001) and a running renewal survives the warning disappearing (functional specification, "The warning disappears while a renewal runs"). Nothing renders for `none`, a never-used session or an accepted one.
- `onRenewed`: `setRenewedNotice(true)`, reset the session entry's typed `value`, `removeSession` and `invalidMessage` (the session changed), and bump `reload` so `getLeboncoinSession` refreshes the hint, the `revision` and the warning. `renewedNotice` is an `InlineNotification kind="success" title="LeBoncoin session renewed"` (role `status`), cleared when the modal closes (the existing close cleanup).
- `size={renewalActive ? "lg" : "sm"}` on the `Modal`. Save, Cancel and the paste field behave as before while a renewal runs; closing the modal unmounts the component, which cancels the renewal.
- No change to the Claude entry, to `saveSettings`, or to the paste/remove code paths.

## Tests

Test files are locked after the tests stage; new Playwright spec files would need `testMatch` in `playwright.config.ts`, which the code stages cannot edit, so the e2e cases go into the existing `tests/leboncoin-session-settings.spec.ts`. Go test files are new unless named otherwise.

| Test case | Test file(s) | Notes |
| --- | --- | --- |
| TC-001, TC-002, TC-034 | `tests/leboncoin-session-settings.spec.ts` | Mocked settings per status; existing paste and remove cases stay as they are |
| TC-003, TC-006, TC-008, TC-015, TC-023, TC-026, TC-028, TC-031 | `tests/leboncoin-session-settings.spec.ts` | Mock `**/api/v1/settings/leboncoin-session/renewals**` with `page.route` (start 202, status per poll from a scripted sequence, a 1×1 JPEG for the frame, input recorded); `data-testid` values above |
| TC-035, TC-036 | `tests/leboncoin-session-settings.spec.ts` | 360 and 320 px viewports; keyboard-only start; accessible names and roles |
| TC-004, TC-005, TC-007, TC-012 – TC-018, TC-021, TC-022, TC-024, TC-027, TC-029, TC-030, TC-032, TC-033 | `internal/httpapi/leboncoin_renewal_test.go` (real SQLite, real handlers through `httptest`) with a fake `renewal.Driver` in `internal/httpapi/leboncoin_renewal_fake_test.go`: it browses a fake LeBoncoin site (`httptest.Server`, pages `normal`, `challenge`, `block`, `external-link`, `download`), keeps a cookie jar, records the input events it receives, and reports `Done()` on a simulated kill | `service.Options{RenewalDriver, RenewalTiming}`; short `Limit`, `Abandon`, `Poll`; injected `Now`; the driver start count proves TC-033; the fake collector's call count proves TC-016 |
| TC-019, TC-020 | same files | The fake driver records `OpenOptions.ProfileDir`; the test checks the directory is gone after each ending; response bodies and `log.SetOutput` capture checked for the value |
| TC-009, TC-010 | `internal/renewal/chrome_test.go` (`TestMain` re-executes the test binary as a scripted fake Chromium on the DevTools pipe, like `internal/amazon/fake_browser_test.go`) | The fake emits `Fetch.requestPaused` for a main-frame request to `https://other.example/` and for a LeBoncoin request, a new target, and a download; asserts `Fetch.failRequest` for the first and no `Fetch.continueRequest` for it, `Fetch.continueRequest` for the second, `Target.closeTarget` for the new target, `Browser.setDownloadBehavior {deny}`, and an empty profile tree. "The other site receives no request" is shown by the absence of `continueRequest` |
| TC-011, TC-025 | `internal/renewal/policy_test.go`, `internal/renewal/manager_test.go` | Unit tests; `Timing.Now` injected |
| TC-037 | `internal/service/leboncoin_session_renewal_docs_test.go` | Reads `doc/leboncoin-session.md` (already updated by this stage) and `deploy/README.md` (updated by the developer) |

`TC-004` also asserts the stored Claude token's hint is unchanged after a start whose body carries a token field.

Commands: `gofmt -l .`, `go vet ./...`, `go test ./...`, `npm run build`, `npx playwright test`.

## Files to change

- Refactoring R-1: `internal/cdp/cdp.go` (new, moved), `internal/amazon/cdp.go` (deleted: list it in `delete.txt`), `internal/amazon/browser.go`.
- Backend: `internal/renewal/manager.go`, `internal/renewal/policy.go`, `internal/renewal/chrome.go`, `internal/renewal/input.go` (new); `internal/cdp/cdp.go` (moved, R-1); `internal/store/store.go`, `internal/leboncoin/session.go`, `internal/service/renewal.go` (new), `internal/service/service.go` (options, manager, `Close`), `internal/service/auth.go` (`Logout`), `internal/httpapi/renewal.go` (new), `internal/httpapi/server.go` (route branch).
- Frontend: `src/api/renewal.ts` (new), `src/components/SessionRenewal.tsx` (new), `src/components/SettingsModal.tsx`, `src/index.css`.
- Documentation: `deploy/README.md` (new subsection "Browser for LeBoncoin session renewal": the renewal uses the same Chromium or Chrome as the Amazon checks, found the same way (`PRICEFOLLOWER_BROWSER_PATH`, `PATH`), the same `PRICEFOLLOWER_BROWSER_NO_SANDBOX` and shared-memory notes; headless, so no screen, display server or desktop session is needed; outbound HTTPS to `www.leboncoin.fr` and LeBoncoin's verification provider (`captcha-delivery.com`); about 300–500 MB of memory while a renewal runs; the temporary profile `pricefollower-renewal-*` lives in the temporary directory and is removed after each renewal); `doc/leboncoin-session.md` (done in this stage); `README.md` only if its link text to the guide needs the new capability.
- Specifications: this file; `API_SPECIFICATION.md` (done in this stage).
- Tests: as in "Tests".
- Not changed: schema, collector, AI reviews, auth rules, `playwright.config.ts`, `vite.config.ts`, `package.json`, `go.mod`, `scripts/`.

## Manual follow-ups

None required. Optional, for the owner: give the e2e cases their own spec file by adding it to `testMatch` in `playwright.config.ts` (the cases live in `tests/leboncoin-session-settings.spec.ts` until then); install Chromium on the server if it is not (already needed for Amazon).

## Risks

- **Real LeBoncoin acceptance is not testable in CI.** Every test uses fakes; whether DataDome gives a cookie to a headless Chromium on the server, and whether the heuristics (`Challenge` marker, status 403/429, two consecutive observations) classify real pages right, needs a manual check on the deployed server. The functional specification promises no acceptance (FR-LBC-REN-015). The classification lives in `Observe` (one place) and the thresholds in `Timing`/`settle`, so they can be tuned without changing the state machine.
- **Memory.** One Chromium per concurrent renewal, plus the Amazon browser during checks; there is no global cap. A Raspberry-class server with several users renewing at once could run out of memory; the abandonment and 10-minute limits bound the duration. A cap with its own error would be a functional addition for the owner to decide.
- **Poll transport latency.** Frames arrive at the poll rate (about 2 per second plus the screencast rate). Enough for click, hold and slider verifications; a WebSocket transport could replace it later without changing the state machine.
- **R-1** is described above (low).
- A hostile logged-in user can drive a server browser, but only on LeBoncoin (policy), with no file download, no address entry and no data kept; the browser runs as the service user like the Amazon browser.

## Unresolved questions

None.
