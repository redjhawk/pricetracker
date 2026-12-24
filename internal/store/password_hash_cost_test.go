package store

import (
	"context"
	"testing"
	"time"
)

// Conditional password hash upgrade (issue #269, FR-PWD-COST-006).

// TC-011
func TestPasswordHashCost_TC011_UpgradeOnlyReplacesTheExpectedOldHash(t *testing.T) {
	database := openTestStore(t, t.TempDir())
	ctx := context.Background()
	user, err := database.CreateUser(ctx, "bob", "hash-one", time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	t.Run("old hash differs", func(t *testing.T) {
		updated, err := database.UpgradePasswordHash(ctx, user.ID, "hash-zero", "hash-two")
		if err != nil || updated {
			t.Fatalf("upgrade with a stale old hash: updated %v, error %v; want false, nil", updated, err)
		}
		stored, err := database.UserByUsername(ctx, "bob")
		if err != nil || stored.PasswordHash != "hash-one" {
			t.Fatalf("stored hash %q (error %v), want hash-one", stored.PasswordHash, err)
		}
	})
	t.Run("old hash matches", func(t *testing.T) {
		updated, err := database.UpgradePasswordHash(ctx, user.ID, "hash-one", "hash-two")
		if err != nil || !updated {
			t.Fatalf("upgrade with the current old hash: updated %v, error %v; want true, nil", updated, err)
		}
		stored, err := database.UserByUsername(ctx, "bob")
		if err != nil || stored.PasswordHash != "hash-two" {
			t.Fatalf("stored hash %q (error %v), want hash-two", stored.PasswordHash, err)
		}
	})
}
