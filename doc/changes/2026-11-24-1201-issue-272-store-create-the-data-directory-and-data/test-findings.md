# Blocking review findings about the tests (round 1)

## R1-02 [spec] `cmd/pricefollower/main_test.go:127`

TC-011: "Given the TC-008 situation with the `admin` account having a known password hash ... afterwards the `admin` hash is unchanged (login with the earlier password still works)." Corner case: "Variant with no `admin` account: still none afterwards." `TestAdminPasswordRefuses_TC011` only covers the variant with no account (it uses `/usr` and checks that no `pricefollower.sqlite` appears). The main case, an existing `admin` whose password must survive the refused command, is never set up. A version of `admin-password` that reset the password before failing would not be caught when a database exists. The test also asserts `0755` instead of the `0770` given in TC-008/TC-011, so a `0770` group-writable directory owned by another account, the case in the FR-DATA-PERM-008 example, is never exercised. Suggested fix: add a case with an existing database and `admin` account whose mode cannot be set (for example the TC-009 symlink to a foreign file in a 0700 temp directory). Check the non-zero exit and that a login with the earlier password still works.

Triage: TestAdminPasswordRefuses_TC011 only covers the no-admin variant; the main TC-011 case (existing admin whose password must survive a refused command) is never set up, so the test does not prove its case.

