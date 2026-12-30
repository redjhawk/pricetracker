# Build and release

Everything about building, releasing and running PriceFollower in production. The production backend is Go. The release build embeds the React `dist/` files in the Go executable, so a server needs only one application file; the SQLite database stays in a separate data directory (`PRICEFOLLOWER_DATA_DIR`).

## Build a release

On a Linux or macOS build machine with Node.js 22 or newer and Go 1.25 or newer, from the project root:

```bash
npm ci
go mod download
./scripts/build-release.sh
```

The script builds the React app, embeds its files, and writes a static Linux amd64 binary (`CGO_ENABLED=0`) to `release/pricefollower`. The Go SQLite driver is pure Go, so no C compiler or native module is needed on the server.

## Publish a GitHub release (amd64)

Every push to `master` (a merged PR) runs the `release` workflow, which builds the Linux amd64 binary with `./scripts/build-release.sh amd64` and publishes a GitHub release `v<UTC timestamp>` with `pricefollower-linux-amd64` and its `.sha256`. Use the script below only for a manual release.

From a clean, committed clone with Go, Node.js, `git` and an authenticated GitHub CLI (`gh auth login`), run:

```bash
./scripts/create-github-release.sh
```

The script refuses a dirty working tree, builds the Linux amd64 binary with `./scripts/build-release.sh amd64`, tags HEAD as `vYYYY.MM.DD-N` (UTC date; N is the first number not already used locally or on origin), pushes the tag, and creates a GitHub release titled after the tag with GitHub-generated notes and a single asset, `pricefollower-linux-amd64`. It prints the tag and the release URL. If the release step fails after the tag was pushed, do not rerun the script (it would create a new tag): the error prints the exact `gh release create` command to finish the release by hand, and the command to delete the tag instead.

Installing the release on the server is outside this repository: the server checks for new GitHub releases and downloads them itself.

## Server setup

The service user **must own** the data directory (`PRICEFOLLOWER_DATA_DIR`) and the database files in it, and be able to write them. The directory holds the SQLite database and the browser profile used for Amazon checks, `amazon-browser/`.

The database holds password hashes, the Claude token and the LeBoncoin session, so the application creates the data directory with mode `0700` and the database files `pricefollower.sqlite`, `pricefollower.sqlite-wal` and `pricefollower.sqlite-shm` with mode `0600`. At each start-up it also sets these modes on an existing data directory and database, so other accounts, including the service user's group, cannot read them. Other files in the data directory keep their modes.

When a mode cannot be set (for example the data directory belongs to another account), the server, development mode and `admin-password` refuse to start, leaving the data directory and database files as they were, with an error naming the path and its current mode, such as `cannot set mode 0700 on /var/lib/pricefollower (current mode 0770): operation not permitted`. Give the path to the service user (`chown`), or set the mode as its owner (`chmod 0700` for the directory, `chmod 0600` for a database file), and start again.

Login limits count failed attempts per client address, which the server takes from the `CF-Connecting-IP` header when present, and the session cookie is marked `Secure` when the request carries `X-Forwarded-Proto: https` (set by Cloudflare), so the server must only be reachable through Cloudflare. State-changing API requests are refused unless their `Origin` header matches the `Host` header, so the reverse proxy must forward the browser's `Host` unchanged (Cloudflare does; a tunnel must not rewrite it, for example with `httpHostHeader`).

### Browser for Amazon checks

Amazon prices are read through a headless web browser, so the server needs Chromium or Google Chrome. On Debian:

```bash
sudo apt-get install -y chromium
```

On Ubuntu and other amd64 systems: `wget https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb && sudo apt-get install -y ./google-chrome-stable_current_amd64.deb`.

The application uses `PRICEFOLLOWER_BROWSER_PATH` (full path to the browser executable) when it is set, otherwise the first of `chromium`, `chromium-browser`, `google-chrome-stable`, `google-chrome` found on the service's `PATH`. It looks for the browser again at each check, so a browser installed later is used without a restart.

When a Chromium snap is installed (usual on Ubuntu, where `chromium` and `chromium-browser` lead to it), snap confinement can stop it from starting for the service and every Amazon check then fails with "browser could not start", so set `PRICEFOLLOWER_BROWSER_PATH` to the Google Chrome executable, for example `/usr/bin/google-chrome-stable`.

In a container or for a service running as root, the browser cannot use its sandbox: set `PRICEFOLLOWER_BROWSER_NO_SANDBOX=true`. In Docker, also give the container enough shared memory (`--shm-size=1g`).

What the server log shows:

- At start, when no browser is found: `Amazon browser not found; Amazon checks will fail until Chromium is installed or …`.
- For each failed Amazon check: `Amazon request failed url=… at=… status=… cause=… response=…`. The cause says whether the browser could not start (with the browser's own reason), the page could not be opened or did not finish loading, Amazon returned a non-success HTTP status, or Amazon showed a robot check. `response` is the start of the page Amazon returned; it can be empty, for example when the browser could not start.
- For a page without a detectable price: `Amazon check found no price url=… at=… status=… cause=…`. It is not counted as a failed request.

### Service user without a home directory

Chromium needs a writable configuration directory. A service user created without a home directory has none, and the browser then exits at startup with `chrome_crashpad_handler: --database is required`. Give the service two directories it can write to, for example inside the data directory (`systemctl edit <service>`), then restart it:

```ini
[Service]
Environment=XDG_CONFIG_HOME=<data directory>/.config
Environment=XDG_CACHE_HOME=<data directory>/.cache
```

### Outbound proxy or firewall

An Amazon page loads its scripts, styles and images from other hosts (`m.media-amazon.com`, `*.ssl-images-amazon.com` and others), and PriceFollower waits up to 45 seconds for the whole page to load. A proxy or firewall that allows only `amazon.fr` or `amazon.es` must therefore **reject** every other destination at once (TCP reset, refused connection or HTTP 403), never drop it silently: a single request left hanging makes every check fail with `did not finish loading`. Check it from the server; a blocked host must fail in milliseconds, not after the 15-second limit:

```bash
curl -m 15 -s -o /dev/null -w '%{http_code} %{time_total}s\n' https://www.amazon.fr/        # an HTTP code
curl -m 15 -s -o /dev/null -w '%{http_code} %{time_total}s\n' https://m.media-amazon.com/  # 000 in a few ms
```

To tell the network from the service, load a product page with Chromium alone (add `--no-sandbox` as root). It should print about 2,000,000 bytes within seconds:

```bash
time timeout 60 chromium --headless=new --user-data-dir=/tmp/cr-test --dump-dom "https://www.amazon.fr/dp/<ASIN>" | wc -c
```

If that works but the service still times out, compare the service's environment (`tr '\0' '\n' < /proc/<service PID>/environ`), in particular any `http_proxy`/`https_proxy` variable, and try a fresh browser profile: stop the service, move `amazon-browser/` aside and start it again.

### Amazon checks stopped

After 5 consecutive failed Amazon requests the application logs `Amazon checks stopped after 5 consecutive failures` and stops every Amazon item. Fixing the cause does not restart them: press "Refresh price" on each Amazon item. A manual check runs even while stopped, and a successful answer restarts that item's scheduled checks.

### Browser for LeBoncoin session renewal

**Renew session** in Settings runs a browser on the server and shows it inside the page (see the [LeBoncoin session guide](../doc/leboncoin-session.md)). It uses the same Chromium or Google Chrome as the Amazon checks, found the same way (`PRICEFOLLOWER_BROWSER_PATH`, otherwise the service's `PATH`), with the same `PRICEFOLLOWER_BROWSER_NO_SANDBOX` setting, shared-memory note and writable configuration directory as above.

- The browser runs headless: the server needs no screen, display server or desktop session.
- The server must reach `https://www.leboncoin.fr` and LeBoncoin's verification provider (`captcha-delivery.com` and its subdomains) over outbound HTTPS.
- Each running renewal uses one browser, about 300–500 MB of memory, for at most 10 minutes.
- The browser profile is a temporary directory `pricefollower-renewal-*` in the system temporary directory, removed after each renewal however it ends. Only the `datadome` cookie is kept, as the user's LeBoncoin session.

The server log shows one line per renewal end: `leboncoin session renewal ended: <state> <cause>` (for example `failed browser_start` when no browser could start). It never contains the session value.

## Administrator account

Without regular users, PriceFollower works without login (open mode). To add users, create the `admin` account on the server, as the service user and with the service's data directory:

```bash
PRICEFOLLOWER_DATA_DIR=<data directory> ./pricefollower admin-password
```

The command prints `Username: admin` and a new random password; keep it safe. The password stays in the terminal scrollback, so do not run the command where the output is logged, such as CI jobs or shared terminals. Run the same command again to reset a forgotten administrator password: the old password stops working and the administrator's open sessions end. It cannot be run from the browser and it does not change other users' passwords.

Then open the application, choose "Log in", and log in as `admin` to add users. Creating the first user turns on login for everyone and gives that user the existing items and settings.

In the application the administrator adds a user by username only: the server generates a temporary password, shown once, that the user replaces at the first login. The administrator also resets a user's password (a new temporary password), ends all sessions of a user, and removes a user with all their items and settings (the last user cannot be removed). Users and the administrator change their own password from the header menu. The device command above stays the way to recover the `admin` account.

## CI runners

`release.yml` and the agent factory (`factory*.yml`) run on GitHub-hosted runners (`ubuntu-latest`); the self-hosted
`arc-build` and `arc-dev` scale sets are no longer used. Their image, Helm values, install scripts and troubleshooting stay
in [arc/README.md](arc/README.md).
