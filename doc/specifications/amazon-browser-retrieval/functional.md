# Functional specification: Amazon browser retrieval

Status: ready (issue #204); FR-AMZ-BRET-008 specified (issue #226); FR-AMZ-BRET-009 implemented (issue #210); FR-AMZ-BRET-010–012 implemented (issue #381, maintenance: index summary FR-39 reworded, no behaviour change); FR-AMZ-BRET-013–014 implemented (issue #449, maintenance: UC-AMZ-BRET-007 postcondition aligned with FR-AMZ-BRET-012, no behaviour change)
Owner: functional specification agent
User decision/reference: GitHub issue #204 ("Retrieval error": since Amazon prices are read through a web browser, every product returns a retrieval error); GitHub issue #226 (document the Ubuntu Chromium snap pitfall, from review comment R4-01 on PR #206); GitHub issue #210 (document the `response` field of the failure log line, from review comment R2-03 on #206); GitHub issue #381 (reword the FR-39 index summary so the `response` field is not listed as a browser need, from review comment R1-03 on #379).

## Purpose and scope

Since Amazon pages are requested through a real web browser ([FR-AMZ-HCHK-001](../amazon-human-checks/functional.md), issue #168), every tracked Amazon item shows **Retrieval error**: no Amazon check returns a price any more. The behaviour expected from browser checks is already specified ([FR-AMZ-HCHK-002](../amazon-human-checks/functional.md)): a usable Amazon answer gives the same results as before the change. The user asks that Amazon checks work again.

Included: the outcome of every Amazon check (first check after add, scheduled check, **Refresh all prices**, **Refresh price**) of a tracked Amazon item, on a server installed as documented; the information the operator gets to install the server and to understand a failed check.

Issue #226 adds one documentation requirement (FR-AMZ-BRET-008). On Ubuntu, the `chromium` and `chromium-browser` names usually lead to the snap Chromium, and the application finds it before Google Chrome. Snap confinement can stop it from starting for the service (profile under a system data directory, system service user), and then every Amazon check fails with "browser could not start". Issue #226 does not change the application's behaviour, including the order in which it looks for a browser.

Issue #210 adds one documentation requirement (FR-AMZ-BRET-009). The server's failure line ends with a `response` field holding the start of the page Amazon returned, but the installation documentation shows the line without it, so an operator may read that page text as part of the cause. Issue #210 does not change the application's behaviour or its log lines.

Issue #381 only rewords the FR-39 summary in the specification index (FR-AMZ-BRET-010–012): the server's browser needs (FR-AMZ-BRET-006, FR-AMZ-BRET-008) and the documented `response` field of the failure log line (FR-AMZ-BRET-009) are two separate documentation requirements; the `response` field is not a browser need. The requirements below, the application's behaviour and the installation documentation are unchanged.

Excluded: LeBoncoin; the use of a real web browser itself (FR-AMZ-HCHK-001 stays); the random check windows ([FR-AMZ-HCHK-004–009](../amazon-human-checks/functional.md)); the failure count, stop, warning and restart rules ([Amazon request stop](../amazon-request-stop/functional.md)), which stay unchanged; price and second-hand offer detection rules ([Amazon price detection](../amazon-price-detection/functional.md), FR-15); item states, labels and messages in the interface, which stay unchanged.

Actors: the user who tracks Amazon items; the operator who installs and runs the server. Amazon is the external system.

Terms:

- **Amazon check:** as in [Amazon human-like checks](../amazon-human-checks/functional.md).
- **Retrieval error:** the item status shown when the latest check did not succeed and the listing is not unavailable: a failed request ("Amazon could not be reached for a price check.") or a page without a detectable price ("Amazon did not show a detectable euro price.").
- **Available listing:** an Amazon product page of a supported marketplace that a person opening it in a desktop browser sees with its product and its price in euros.
- **Robot check:** an Amazon page that, instead of the product, asks the visitor to prove they are not a robot (for example to type the characters of an image).
- **Documented installation:** a server prepared as described in the repository's installation documentation (FR-AMZ-BRET-006).

## Requirements

| ID | Trigger / precondition | Required behavior | Observable acceptance criteria |
| --- | --- | --- | --- |
| FR-AMZ-BRET-001 | Any Amazon check of an available listing, on a documented installation, when Amazon shows the product page. | The check succeeds and records the listing's price, title and image as before the browser change (FR-AMZ-HCHK-002, FR-AMAZON-PRICE-001–004). The item shows its price, not **Retrieval error**. | For an available listing, **Refresh price** records the price that the product page shows; the item status is not Retrieval error and the latest attempt has no error message. |
| FR-AMZ-BRET-002 | Same as FR-AMZ-BRET-001. | The check's second-hand offer result is the same as before the browser change (FR-15): the latest offer sold by Amazon with its condition when the page or its used offers show one, otherwise no offer. | For a listing whose page shows a second-hand offer sold by Amazon, the check records that offer's price and condition. |
| FR-AMZ-BRET-003 | The product page shows the product and its price, and its content (texts, links, page scripts) contains words such as "captcha" or "robot" without the page being a robot check. | The page is read as a product page (FR-AMZ-BRET-001); it is not taken for a robot check or a failure. | A product page whose scripts mention "captcha" gives its price; no "blocked" failure is logged or counted. |
| FR-AMZ-BRET-004 | Amazon answers with a robot check, a non-success response, or no answer. | Unchanged: it is a failure, logged, counted and stopping items as in FR-AMZ-HCHK-003 and FR-AMZ-STOP-001–010. The last successful price is kept (FR-07). | A robot-check page gives Retrieval error and counts one failure; 5 consecutive failures stop every tracked Amazon item. |
| FR-AMZ-BRET-005 | An Amazon check fails. | The server log entry of the failure states its cause in words the operator can act on, distinguishing at least: the browser could not start (with the browser's own reason), the page could not be opened or did not finish loading, Amazon answered with a non-success status (with the status), Amazon showed a robot check, the page showed no detectable price. Logs never contain tokens or session secrets (FR-AMZ-HUMAN-012). | For each listed cause, the logged failure names that cause, and the request URL and time (FR-AMZ-STOP-001); two different causes never produce the same log text. |
| FR-AMZ-BRET-006 | The operator installs or updates the server. | The installation documentation states everything the server needs for Amazon checks to work: the web browser to install, how the application finds it, and the settings needed when the service runs in a container or as root. At start, when the browser cannot be found, the server log says so (as today). | Following only the installation documentation on a server without a browser gives a server whose Amazon checks of available listings succeed (FR-AMZ-BRET-001). |
| FR-AMZ-BRET-007 | Amazon items stopped by the failures of issue #204, after the fix is installed. | Unchanged rules: each stopped item stays stopped until a successful **Refresh price** restarts it (FR-AMZ-STOP-006); items not stopped get their next scheduled check. | After installation, **Refresh price** on a stopped item of an available listing records its price and restarts the item. |
| FR-AMZ-BRET-008 | The operator reads the installation documentation's section on the browser for Amazon checks (issue #226). | Next to the explanation of how the application finds the browser, the section has one sentence: when a Chromium snap is installed (usual on Ubuntu), set `PRICEFOLLOWER_BROWSER_PATH` to the Google Chrome executable, for example `/usr/bin/google-chrome-stable`. The executable names that the documentation lists as looked up on the service's `PATH` stay exactly those the application looks up, in the same order. | The section contains the sentence with the setting name and the example path. The documented list of looked-up names is still `chromium`, `chromium-browser`, `google-chrome-stable`, `google-chrome`. The repository test suite passes. |
| FR-AMZ-BRET-009 | The operator reads what the installation documentation says the server log shows for a failed Amazon check (issue #210). | The documented failure line is `Amazon request failed url=… at=… status=… cause=… response=…`, with its fields in the order the server logs them. One sentence says that `response` is the start of the page Amazon returned and that it can be empty. The rest of the list of log lines, including the description of the causes and the line for a page without a detectable price, stays unchanged. | The documentation shows the failure line ending with `cause=… response=…` and contains the sentence about `response`, including that it can be empty. The documented field order matches a failure line logged by the server. The repository test suite passes. |

### Index wording (issue #381, maintenance: no behaviour change)

- **FR-AMZ-BRET-010** The FR-39 row of the specification index (`doc/FUNCTIONAL_SPECIFICATIONS.md`, functional requirements table) has the cell text, exactly: ``On a documented installation, Amazon checks of available listings succeed with the same price and offer results as before the browser change; mentions of "captcha" or "robot" in a product page are not a robot check; failure causes are logged distinctly; the installation documentation lists the server's browser needs, including setting `PRICEFOLLOWER_BROWSER_PATH` to Google Chrome when a Chromium snap is installed (issue #226), and shows the `response` field of the failure log line (issue #210) ([FR-AMZ-BRET-*](specifications/amazon-browser-retrieval/functional.md)).``, and its priority cell stays `Must`. Check: the row contains `(issue #226), and shows the` and does not contain `(issue #226) and the`.
- **FR-AMZ-BRET-011** Only the FR-39 row of the index changes: the other rows, the section 5.6b paragraph on Amazon browser retrieval and the Amazon browser retrieval row of the Subject specifications table keep their text. Check: in the change's diff of `doc/FUNCTIONAL_SPECIFICATIONS.md` against the base branch, the only changed line is the FR-39 row.
- **FR-AMZ-BRET-012** Nothing else changes: the text of FR-AMZ-BRET-001 to 009 is unchanged, the installation documentation is unchanged, outside `doc/`, the change's diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go` (no production code, `deploy/README.md` or `README.md` changes), `go vet ./...` and `go test ./...` pass, and the operator observes no change in the application.

### Use case alignment (issue #449, maintenance: no behaviour change)

- **FR-AMZ-BRET-013** The last postcondition of use case UC-AMZ-BRET-007 (`doc/use-cases/amazon-browser-retrieval/UC-AMZ-BRET-007-read-fr-39-summary-in-specification-index.md`) is, exactly: ``- The application's behaviour and log lines are unchanged; outside `doc/`, the change's diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`.``, matching FR-AMZ-BRET-012. Check: the use case file contains that line and does not contain ``the change's diff outside `doc/` is empty``.
- **FR-AMZ-BRET-014** Nothing else changes: the preconditions, main flow, alternatives and the other two postconditions of UC-AMZ-BRET-007 keep their text; the text of FR-AMZ-BRET-001 to 012, `doc/FUNCTIONAL_SPECIFICATIONS.md` and the installation documentation are unchanged; outside `doc/`, the change's diff only adds or changes test files (`*_test.go`), with no production code, `deploy/README.md` or `README.md` changes; `go vet ./...` and `go test ./...` pass, and the operator observes no change in the application. Check: the change's diff against the base branch.

## States and corner cases

- Item states and messages are unchanged (pending, active, stale, retrieval issue, unavailable, stopped).
- A listing that is really unavailable (404/410 or Amazon's unavailable text) is still shown as **Listing unavailable**, not Retrieval error.
- A product page whose only price is an instalment amount still gives "price not found" (FR-AMAZON-PRICE-003).
- Cookie or consent banners shown by Amazon over the product page do not prevent reading the price.
- The browser is never shown to the user and needs no user action; no Amazon login is used.
- In protected mode the behaviour is the same for the Amazon items of all users.
- A server where only Google Chrome is installed, or where `PRICEFOLLOWER_BROWSER_PATH` is already set, needs no change for FR-AMZ-BRET-008.
- A failed check where Amazon returned no page (for example the browser could not start) logs an empty `response` (FR-AMZ-BRET-009).

## Open questions

None. Stopped items follow the existing restart rule (FR-AMZ-BRET-007); the issue asks for no other change. Issue #226 gives the sentence's content and the example path (FR-AMZ-BRET-008). Issue #210 gives the documented line and the sentence's content (FR-AMZ-BRET-009). Issue #381 gives the FR-39 index wording. Issue #449 gives the UC-AMZ-BRET-007 postcondition wording (FR-AMZ-BRET-013).

## Traceability

- Related: [Amazon human-like checks](../amazon-human-checks/functional.md), [Amazon browser profile recovery](../amazon-browser-profile/functional.md), [Amazon request stop](../amazon-request-stop/functional.md), [Amazon price detection](../amazon-price-detection/functional.md).
- Technical handoff target: `doc/specifications/amazon-browser-retrieval/technical.md`.
