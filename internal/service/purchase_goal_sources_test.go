package service

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readSource(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// TC-024: one goals request and one outdated-answer check in the client helpers.
func TestPurchaseGoalSources_TC024_SingleLoadAndStaleCheck(t *testing.T) {
	source := readSource(t, filepath.Join("..", "..", "src", "purchaseGoalChoice.ts"))
	if count := strings.Count(source, "listPurchaseGoals("); count != 1 {
		t.Fatalf("listPurchaseGoals( appears %d times, want 1", count)
	}
	if count := strings.Count(source, "latest.current === request"); count != 1 {
		t.Fatalf("outdated-answer comparison appears %d times, want 1", count)
	}
}

// TC-024: the client holds no copy of the server comparator.
func TestPurchaseGoalSources_TC024_NoClientComparatorCopy(t *testing.T) {
	err := filepath.WalkDir(filepath.Join("..", "..", "src"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		source := readSource(t, path)
		for _, name := range []string{"baseLetters", "compareGoals"} {
			if strings.Contains(source, name) {
				t.Errorf("%s contains %s", path, name)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TC-025: the goal choice technical specification describes the FR-GOAL-CHOICE-021 placement.
func TestPurchaseGoalSources_TC025_TechnicalSpecificationWording(t *testing.T) {
	text := readSource(t, filepath.Join("..", "..", "doc", "specifications", "purchase-goal-choice", "technical.md"))
	oldPhrase := "mirror of the server" + " comparator"
	if strings.Contains(text, oldPhrase) || !strings.Contains(text, "just before the first server goal") {
		t.Fatalf("technical.md still has %q or lacks the placement wording", oldPhrase)
	}
}
