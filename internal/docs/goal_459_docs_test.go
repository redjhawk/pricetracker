package docs_test

import (
	"regexp"
	"strings"
	"testing"
)

const (
	goal459Spec      = "tests/leboncoin-purchase-goal.spec.ts"
	goal459Technical = "doc/specifications/purchase-goal-choice/technical.md"
	// waitForTimeout calls already on the base branch (issue #412 tests), left as they are.
	goal459BaseWaitForTimeout = 3
)

// goal459Entry returns the issue #459 section of the technical specification.
func goal459Entry(t *testing.T) string {
	t.Helper()
	text := readFile(t, goal459Technical)
	start := strings.Index(text, "## Issue #459")
	if start < 0 {
		t.Fatal("technical.md has no \"## Issue #459\" entry")
	}
	rest := text[start+len("## Issue #459"):]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// TC-006: no fixed delay added to the spec file.
func TestGoal459Hygiene_TC006_NoNewWaitForTimeout(t *testing.T) {
	if got := strings.Count(readFile(t, goal459Spec), "waitForTimeout"); got != goal459BaseWaitForTimeout {
		t.Errorf("waitForTimeout occurrences: got %d, want %d", got, goal459BaseWaitForTimeout)
	}
}

func TestGoal459Hygiene_TC006_NoToPassRetry(t *testing.T) {
	if strings.Contains(readFile(t, goal459Spec), "toPass") {
		t.Error("spec file uses toPass")
	}
}

func TestGoal459Hygiene_TC006_NoRetriesOrRepeatInConfigOrSpec(t *testing.T) {
	retries := regexp.MustCompile(`retries\s*[:=(]\s*[1-9]|repeatEach|describe\.configure`)
	for _, rel := range []string{"playwright.config.ts", goal459Spec} {
		if m := retries.FindString(readFile(t, rel)); m != "" {
			t.Errorf("%s sets retries or repeat: %q", rel, m)
		}
	}
}

func TestGoal459Hygiene_TC006_TechnicalEntryNamesOtherSelectThenTypeTests(t *testing.T) {
	entry := goal459Entry(t)
	for _, id := range []string{"TC-014", "TC-016"} {
		if !strings.Contains(entry, id) {
			t.Errorf("issue #459 entry does not name %s", id)
		}
	}
}

// TC-007: cause and status documented.
func TestGoal459Docs_TC007_TechnicalEntryStatesCauseAndSequence(t *testing.T) {
	entry := goal459Entry(t)
	if !strings.Contains(entry, "application") && !strings.Contains(entry, "test only") {
		t.Error("issue #459 entry does not say whether the cause is in the application or test only")
	}
	if !strings.Contains(entry, "Sequence") && !strings.Contains(entry, "sequence") {
		t.Error("issue #459 entry has no sequence of events")
	}
}

func TestGoal459Docs_TC007_FunctionalStatusLineSaysImplemented(t *testing.T) {
	for _, line := range strings.Split(readFile(t, "doc/specifications/purchase-goal-choice/functional.md"), "\n") {
		if strings.HasPrefix(line, "Status:") {
			if !strings.HasSuffix(line, "; FR-GOAL-CHOICE-030–036 implemented (issue #459)") {
				t.Errorf("Status line does not end with the issue #459 implemented form: %q", line)
			}
			return
		}
	}
	t.Error("functional.md has no Status line")
}

func TestGoal459Docs_TC007_IndexRowSaysImplemented(t *testing.T) {
	want := `; FR-GOAL-CHOICE-030–036 implemented (issue #459: text typed in "Goal text" right after choosing a goal stays; TC-015 made stable)`
	if got := indexRow(t)[2]; !strings.HasSuffix(got, want) {
		t.Errorf("index status cell does not end with %q: %q", want, got)
	}
}

func TestGoal459Docs_TC007_SpecifiedFormGone(t *testing.T) {
	const specified = "FR-GOAL-CHOICE-030–036 specified"
	for _, rel := range []string{"doc/specifications/purchase-goal-choice/functional.md", "doc/FUNCTIONAL_SPECIFICATIONS.md"} {
		if strings.Contains(readFile(t, rel), specified) {
			t.Errorf("%s still says %q", rel, specified)
		}
	}
}
