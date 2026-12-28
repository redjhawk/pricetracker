package docs_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	wantIndexStatus = "implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014); FR-GOAL-CHOICE-017–019 implemented (issue #373, maintenance, no behaviour change); FR-GOAL-CHOICE-020–022 implemented (issue #329, maintenance, no behaviour change); FR-GOAL-CHOICE-023–029 implemented (issue #412, maintenance, no behaviour change); FR-GOAL-CHOICE-030–036 implemented (issue #459: text typed in \"Goal text\" right after choosing a goal stays; TC-015 made stable)"
	wantStatusLine  = "Status: implemented (issue #304); FR-GOAL-CHOICE-011 pending sharing (TC-014); FR-GOAL-CHOICE-017–019 implemented (issue #373, maintenance); FR-GOAL-CHOICE-020–022 implemented (issue #329, maintenance); FR-GOAL-CHOICE-023–029 implemented (issue #412, maintenance); FR-GOAL-CHOICE-030–036 implemented (issue #459)"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve test file path")
	}
	return filepath.Join(filepath.Dir(file), "..", "..")
}

func readFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func rowCells(line string) []string {
	parts := strings.Split(strings.TrimSpace(line), "|")
	if len(parts) < 3 {
		return nil
	}
	parts = parts[1 : len(parts)-1]
	cells := make([]string, len(parts))
	for i, p := range parts {
		cells[i] = strings.TrimSpace(p)
	}
	return cells
}

func findRows(t *testing.T, subject string) [][]string {
	t.Helper()
	var rows [][]string
	for _, line := range strings.Split(readFile(t, "doc/FUNCTIONAL_SPECIFICATIONS.md"), "\n") {
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := rowCells(line)
		if len(cells) >= 3 && cells[0] == subject {
			rows = append(rows, cells)
		}
	}
	return rows
}

func indexRow(t *testing.T) []string {
	t.Helper()
	rows := findRows(t, "Purchase goal choice")
	if len(rows) != 1 {
		t.Fatalf("want exactly one Purchase goal choice row, got %d", len(rows))
	}
	return rows[0]
}

// TC-001: the index row status cell says implemented.
func TestPurchaseGoalChoiceIndexStatus_TC001_StatusCellSaysImplemented(t *testing.T) {
	if got := indexRow(t)[2]; got != wantIndexStatus {
		t.Errorf("status cell:\n got %q\nwant %q", got, wantIndexStatus)
	}
}

func TestPurchaseGoalChoiceIndexStatus_TC001_NoSpecifiedOrStoreMention(t *testing.T) {
	got := indexRow(t)[2]
	if strings.Contains(got, "specified (") || strings.Contains(got, "Store.PurchaseGoals") {
		t.Errorf("status cell still mentions specified or Store.PurchaseGoals: %q", got)
	}
}

// TC-002: the specification Status line says implemented.
func TestPurchaseGoalChoiceStatusLine_TC002_StatusLineSaysImplemented(t *testing.T) {
	var lines []string
	for _, line := range strings.Split(readFile(t, "doc/specifications/purchase-goal-choice/functional.md"), "\n") {
		if strings.HasPrefix(line, "Status:") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 || lines[0] != wantStatusLine {
		t.Errorf("Status lines:\n got %q\nwant [%q]", lines, wantStatusLine)
	}
}

// TC-003: the index row keeps its other cells.
func TestPurchaseGoalChoiceIndexRowKeepsCells_TC003_SubjectAndLinkUnchanged(t *testing.T) {
	row := indexRow(t)
	if row[1] != "[purchase-goal-choice](specifications/purchase-goal-choice/functional.md)" {
		t.Errorf("specification cell changed: %q", row[1])
	}
	if _, err := os.Stat(filepath.Join(repoRoot(t), "doc/specifications/purchase-goal-choice/functional.md")); err != nil {
		t.Errorf("link target missing: %v", err)
	}
}

func TestPurchaseGoalChoiceIndexRowKeepsCells_TC003_OtherSpecifiedRowsUntouched(t *testing.T) {
	for _, subject := range []string{"Masked secrets in Settings", "Claude token settings"} {
		rows := findRows(t, subject)
		if len(rows) != 1 || !strings.Contains(rows[0][2], "specified (issue #") {
			t.Errorf("row %q no longer says specified (issue #…): %q", subject, rows)
		}
	}
}

// TC-004: TC-014 stays test.fixme.
func TestPurchaseGoalChoiceFixmeKept_TC004_TC014StaysFixme(t *testing.T) {
	for _, line := range strings.Split(readFile(t, "tests/leboncoin-purchase-goal.spec.ts"), "\n") {
		if strings.Contains(line, "TC-014") && strings.Contains(line, "test.fixme(") {
			return
		}
	}
	t.Error("TC-014 is no longer marked test.fixme")
}
