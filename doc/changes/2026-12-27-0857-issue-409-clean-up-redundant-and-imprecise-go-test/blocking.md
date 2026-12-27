# Blocking review findings (round 1)

## R1-01 [spec] `internal/amazon/amazontest/browser_profile.go:49`

Scope creep. The issue says: 'No production code changes, except a doc comment where an item says so (#248).' FR-TEST-HYG-178 says: 'Outside doc/, its diff is limited to the ten test files and the one non-test file named in the issue #409 scope. In internal/amazon/amazontest/server_dependencies.go, only the doc comment of listServerDependencies changes.' This diff changes the behaviour of the exported helper BrowserProcesses in a non-test file: it adds parentPID and leaves out processes whose parent has the same command line. No item of the issue asks for this. no-tests.md shows the reason: TestBrowserProcesses_Issue196_TC004 failed once on a forked sh, in code this change does not touch. The change also contradicts FR-TEST-HYG-116 ('one entry per running process whose command line contains profile'). The edit to the TS-TEST-HYG-151 row of technical.md has no functional requirement behind it either. Suggested fix: revert the BrowserProcesses/parentPID change and the TS-TEST-HYG-151 edit from this PR. Track the flaky TC-004 of issue #196 as its own issue, where FR-TEST-HYG-116 can be updated by the owner.

Triage: The diff changes the behaviour of the exported BrowserProcesses helper in a non-test file (internal/amazon/amazontest/browser_profile.go, +38 lines). FR-TEST-HYG-178 and the issue scope forbid that, and the change contradicts FR-TEST-HYG-116. The TS-TEST-HYG-151 edit has no requirement behind it either.

