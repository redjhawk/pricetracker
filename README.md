# PriceFollower

PriceFollower is a self-hosted price tracker for European Amazon and French LeBoncoin listings. Add a listing URL and the server checks its price twice a day, stores dated observations, and shows the latest price and recent history in a web interface. It runs as a single Go executable with a SQLite database.

## Features

- Track products from Amazon Germany, France, Spain, Italy, the Netherlands, and Belgium.
- Track listings from LeBoncoin France, including explicit donations displayed as “Gratuit”.
- Browse separate Amazon and LeBoncoin tabs, with search scoped to the selected platform and second-hand offers shown only for Amazon.
- Collect the first price as soon as a product is added, then check twice daily.
- View the latest detected price, its timestamp, collection status, and the three latest observations.
- Track the lowest-priced second-hand offer explicitly sold by Amazon, with its condition and recent history; third-party offers are ignored.
- Manually refresh all tracked item prices and Amazon-sold second-hand offers from the main page.
- Manually refresh an item from its details page.
- Keep checking after stale prices or collection failures.
- Delete tracked products and their stored price history.
- Use one shared collection without login, or add local users: each user logs in and has their own items, Claude token and LeBoncoin session, and changes their own password; an `admin` account only manages users (adds them with a temporary password, resets passwords, ends sessions and removes users).
- Run the backend and React frontend in development mode with sample data.
- Build a self-contained Linux amd64 executable with the frontend embedded, published as a GitHub release on every merge.

Prices are shown in euros and represent the item price. Shipping, taxes, alerts, trend charts, and marketplaces other than European Amazon and LeBoncoin France are outside the current v1 scope.

## Technology

- **Frontend:** React 19, TypeScript, Vite, IBM Carbon Design System
- **Backend:** Go HTTP server
- **Storage:** SQLite
- **Production deployment:** One Go executable serving the embedded frontend and API. Amazon checks also need Chromium or Google Chrome on the server (see [server setup](deploy/README.md#server-setup))

## Development

Install Node.js 22 or newer and Go 1.25 or newer. From the project directory:

```bash
npm ci
go mod download
npm run dev
```

Open <http://localhost:5173>. Vite serves the frontend and proxies API requests to the Go server on port `3001`. The development backend seeds sample products into `.data/pricefollower.sqlite` on its first run. This development database is separate from the production data directory.

The API contract is documented in [API_SPECIFICATION.md](API_SPECIFICATION.md). Product scope and behavior are in [doc/FUNCTIONAL_SPECIFICATIONS.md](doc/FUNCTIONAL_SPECIFICATIONS.md), with user and system flows listed in [doc/use-cases/README.md](doc/use-cases/README.md).

### Platform-tab browser tests

With Node.js 22+ and dependencies installed, install Playwright's Chromium browser once and run the focused suite:

```bash
npx playwright install chromium
npm run test:platform-tabs
```

The suite starts its own Vite frontend at `http://127.0.0.1:4173`; that port must be free. It intercepts API requests with in-memory fixtures and blocks external requests, so it needs no Go server or database. To use an existing Chromium installation, set `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH` to its executable path. Failed tests retain traces in `test-results/`.

## Build and release

Every merge to `master` builds a static Linux amd64 executable with the frontend embedded and publishes it as a GitHub release. Building by hand, releases and the administrator account are described in [deploy/README.md](deploy/README.md), together with the self-hosted CI runners.

For LeBoncoin verification challenges, follow [LeBoncoin verification: capture a session and paste it in Settings](doc/leboncoin-session.md).

## Automated development (agent factory)

Claude agents develop the issues of this repository with [customfactory](https://github.com/redjhawk/customfactory), installed in `.factory/`. An issue goes through specification, use cases, test cases, technical specification, tests first, implementation, two-axis review and triage to a merged pull request, and the merge publishes a release (`release.yml`).

- **Start an issue:** add the `ai-dev` label, or let the supervisor pick it from the queue. `factory:small` skips the use cases and the technical specification for a small change.
- **Answer questions:** the factory asks in a comment and stops with `factory:needs-input`; any comment by the owner resumes it.
- **Settings:** `.factory/config.sh` (commands, paths, effort), `.factory/local/` (this project's rules for the stages), repository variables such as `FACTORY_SUPERVISOR`, `FACTORY_MAX_ACTIVE` and `FACTORY_BASE_BRANCH`. Secrets: `FACTORY_TOKEN` and `CLAUDE_CODE_OAUTH_TOKEN`.
- **Reference:** the stages, stops and supervisor in [.factory/core/docs/WORKFLOW.md](.factory/core/docs/WORKFLOW.md); updates in [.factory/core/docs/UPDATING.md](.factory/core/docs/UPDATING.md). `.factory/core/bin/factory doctor` checks the installation.

The factory runs on GitHub-hosted runners. Its core is updated by the daily `factory-update` pull request.

## Project status

This is an early, single-instance application intended for a small shared collection of around 100 products. It does not include user accounts. Collection depends on product pages remaining accessible and parseable; a failed check is retained as a collection outcome and does not replace the last successful price.

## Similar projects and search terms

Self-hosted Amazon and LeBoncoin price tracker · European price history · Go and SQLite price tracking · React Carbon price tracker
