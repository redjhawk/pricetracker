# Agent factory configuration for this repository. Sourced (bash) by .factory/core/bin/*.
# This file is yours: the installer creates it once and updates never touch it. New settings of later
# versions appear in .factory/config.example.sh, and `factory doctor` lists the ones this file leaves at their default.

# ---- repository ----
FACTORY_BASE_BRANCH=master          # the branch the factory merges into
FACTORY_LABEL=ai-dev                # the label that starts the factory on an issue

# ---- documentation layout (all under FACTORY_DOCS) ----
FACTORY_DOCS=doc                    # specifications/, use-cases/, changes/, FUNCTIONAL_SPECIFICATIONS.md
FACTORY_API_CONTRACT=API_SPECIFICATION.md

# ---- the project, as the agents see it ----
FACTORY_STACK="Go + SQLite backend (cmd/, config/, internal/), React + Carbon frontend built with Vite (src/, embedded by web/), Go unit and integration tests next to the code, Playwright e2e tests (tests/), Node script tests (scripts/*.test.mjs)"
FACTORY_TEST_HINT="gofmt -l ., go vet ./..., go test ./..., node --test scripts/*.test.mjs, npm run build, npx playwright test"
FACTORY_REQUIRED_TOOLS=(go npm node npx)

# Paths the test author and the developer may edit (Claude Code Edit globs). Sensitive paths are refused.
FACTORY_CODE_PATHS=("cmd/**" "config/**" "internal/**" "src/**" "tests/**" "web/**"
  "doc/specifications/**" "doc/FUNCTIONAL_SPECIFICATIONS.md" "API_SPECIFICATION.md" "README.md" "deploy/README.md")
# Commands they may run (Claude Code Bash rules). Nothing else runs.
FACTORY_CODE_COMMANDS=("Bash(go test:*)" "Bash(go vet:*)" "Bash(go build:*)" "Bash(gofmt:*)" "Bash(npm run build)"
  "Bash(npx playwright test:*)" "Bash(node --test:*)")
# Test files (extended regex): locked after the TDD red gate.
FACTORY_TEST_FILE_PATTERN='(_test\.go|\.spec\.ts|\.test\.mjs)$'
# Files the gates execute that must not change after the red gate either.
FACTORY_LOCKED_EXTRA=("playwright.config.ts" "scripts/*.test.mjs")

# ---- what the factory never merges on its own ----
# Always protected: CI, the factory, agent instructions and skills, dependency manifests. Project additions:
# the skills under project-skills/, release and capture scripts, deployment (the ARC runner images included),
# and the build and test runner configuration.
FACTORY_SENSITIVE_PATTERN='^(project-skills/|scripts/|deploy/|vite\.config\.ts$|playwright\.config\.ts$|tsconfig\.json$)'
FACTORY_SENSITIVE_EXCEPT='^deploy/README\.md$'   # installation notes the developer keeps current
# SQLite schema lives in Go code (internal/store): a schema statement added outside tests is a one-way door.
# SQLite has no CREATE SCHEMA or CREATE DATABASE: those words only match prose ("create database file").
FACTORY_ONE_WAY_PATHS='(^|/)migrations?/'
FACTORY_ONE_WAY_PATTERN='\b(CREATE|ALTER|DROP)[[:space:]]+(TABLE|INDEX|COLUMN)\b'

# ---- stages ----
# FACTORY_SMALL_LABEL=factory:small   # an issue with this label skips usecases and techspec (a small change)
# Reasoning effort, as in the previous factory: high where a mistake goes on unchecked (the specifications and the
# reviews), medium for the code, low where a gate checks the work.
FACTORY_EFFORT=medium
FACTORY_EFFORT_SPEC=high
FACTORY_EFFORT_USECASES=high
FACTORY_EFFORT_TECHSPEC=high
FACTORY_EFFORT_TESTCASES=low
FACTORY_EFFORT_TESTS=low
FACTORY_EFFORT_TRIAGE=low
FACTORY_SKILL_DIRS=".agents/skills .claude/skills project-skills"
# The Node backend skills describe the stack before the move to Go; project-skills/ holds the current ones.
FACTORY_SKILL_EXCLUDE="node-sqlite-backend backend-architecture"
FACTORY_LOG_NOISE='^\[WebServer\]'

# ---- commands (bash functions) ----

# Install dependencies (CI, and the base-branch check in a fresh worktree). GitHub-hosted runners have no browser
# for Playwright: install Chromium with its system libraries when it is missing.
project_setup() {
  npm ci && go mod download &&
    { npx playwright install --list 2>/dev/null | grep -q chromium || npx playwright install --with-deps chromium; }
}

# The whole suite: it must fail at the TDD red gate and pass at the green gate. Runs without credentials.
project_tests() {
  local unformatted; unformatted=$(gofmt -l . 2>&1)
  [ -z "$unformatted" ] || { echo "gofmt -l reports:"; echo "$unformatted"; return 1; }
  go vet ./... && go test ./... && node --test scripts/*.test.mjs && npm run build && npx playwright test
}

# Locked tests can never be formatted later, and Playwright only runs the specs that testMatch lists.
project_red_checks() {
  local files=$1 unformatted listed f
  unformatted=$(grep -E '_test\.go$' <<<"$files" | xargs -r gofmt -l 2>&1 || true)
  [ -z "$unformatted" ] || { echo "gofmt reports (run gofmt -w on them):"; echo "$unformatted"; return 1; }
  listed=$(npx playwright test --list 2>/dev/null || true)
  for f in $(grep -E '\.spec\.ts$' <<<"$files" || true); do
    grep -qF "$(basename "$f")" <<<"$listed" || { echo "$f is not run by Playwright: add it to testMatch in playwright.config.ts (by hand, in its own PR)"; return 1; }
  done
}

# Security scan before merging (FACTORY_SECURITY=0 skips it), with the Go toolchain go.mod names.
GOVULNCHECK_VERSION=v1.1.4 GOSEC_VERSION=v2.22.10
project_security_scan() {
  # pkg@version builds with the system Go, not the toolchain go.mod names: pin it.
  local tc; tc=$(go env GOVERSION)
  GOTOOLCHAIN=$tc go run "golang.org/x/vuln/cmd/govulncheck@$GOVULNCHECK_VERSION" ./... &&
    GOTOOLCHAIN=$tc go run "github.com/securego/gosec/v2/cmd/gosec@$GOSEC_VERSION" -quiet ./...
}

# ---- verify stage: an agent drives the feature path on the running system ----
# Not enabled yet. To enable it, uncomment: the server runs with a temporary data directory and serves the built
# frontend, embedded from web/static/dist (ignored by git) as scripts/build-release.sh does.
# project_start() {
#   local data; data=$(mktemp -d)
#   npm run build >/dev/null && rm -rf web/static/dist && mkdir -p web/static/dist && cp -R dist/. web/static/dist/ &&
#     PRICEFOLLOWER_ENV=development PRICEFOLLOWER_DATA_DIR="$data" PORT=3001 go run ./cmd/pricefollower
# }
# project_ready() { curl -fs http://127.0.0.1:3001/ >/dev/null; }
# FACTORY_VERIFY_URL=http://127.0.0.1:3001
# FACTORY_VERIFY_COMMANDS=("Bash(npx playwright-cli:*)" "Bash(curl:*)")
