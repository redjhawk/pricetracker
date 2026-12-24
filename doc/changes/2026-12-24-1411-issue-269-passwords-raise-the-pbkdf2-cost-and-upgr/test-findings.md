# Blocking review findings about the tests (round 1)

## R1-01 [spec] `internal/httpapi/password_hash_cost_test.go:191`

TC-005 says "Given `bob` with a 100000 hash, an open session S1 and an item ... bob's items and settings are equal to before" (FR-PWD-COST-009: "their items and settings are unchanged"). The test never creates an item for bob, so `itemsBefore` is the empty list. The items comparison would still pass if the upgrade deleted or reassigned bob's items. Fix: create an item for bob through the API with `firstSession` before the hash is reseeded at line 194, then check that the same item is still listed after the upgrading login.

Triage: TC-005 requires bob to have an item, but the test never creates one (lines 187-194), so itemsBefore is an empty list. The test would still pass if the upgrade deleted or reassigned bob's items, so it does not prove FR-PWD-COST-009.

