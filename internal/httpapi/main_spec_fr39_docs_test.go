package httpapi

import (
	"fmt"
	"strings"
	"testing"
)

// Issue #381: FR-39 index wording (FR-AMZ-BRET-010 – 012).

const (
	amazonBRETFuncPath = "../../doc/specifications/amazon-browser-retrieval/functional.md"
	amazonBRETLink     = "specifications/amazon-browser-retrieval/functional.md"
	fr39RowPrefix      = "| FR-39 | "
	fr39RowSuffix      = " | Must |"
	fr39NewPhrase      = "(issue #226), and shows the"
	fr39OldPhrase      = "(issue #226) and the"
	fr39ResponsePhrase = "and shows the `response` field"
	fr39Expected       = `On a documented installation, Amazon checks of available listings succeed with the same price and offer results as before the browser change; mentions of "captcha" or "robot" in a product page are not a robot check; failure causes are logged distinctly; the installation documentation lists the server's browser needs, including setting ` +
		"`PRICEFOLLOWER_BROWSER_PATH`" +
		` to Google Chrome when a Chromium snap is installed (issue #226), and shows the ` +
		"`response`" +
		` field of the failure log line (issue #210) ([FR-AMZ-BRET-*](specifications/amazon-browser-retrieval/functional.md)).`
)

func fr39Row(t *testing.T) string {
	t.Helper()
	return oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), "| FR-39 |")
}

// fr39Cell returns the description cell of the FR-39 row.
func fr39Cell(t *testing.T) string {
	t.Helper()
	row := fr39Row(t)
	if !strings.HasPrefix(row, fr39RowPrefix) || !strings.HasSuffix(row, fr39RowSuffix) {
		t.Fatalf("FR-39 row is not %q…%q: %q", fr39RowPrefix, fr39RowSuffix, row)
	}
	return strings.TrimSuffix(strings.TrimPrefix(row, fr39RowPrefix), fr39RowSuffix)
}

// TC-001: the FR-39 description cell is exactly the FR-AMZ-BRET-010 text.
func TestMainSpecFR39_TC001_DescriptionCellIsFRAMZBRET010Text(t *testing.T) {
	if got := fr39Cell(t); got != fr39Expected {
		t.Fatalf("FR-39 cell:\n got %q\nwant %q", got, fr39Expected)
	}
}

// TC-001: the cell keeps its backtick tokens and its link.
func TestMainSpecFR39_TC001_CellKeepsBackticksAndLink(t *testing.T) {
	cell := fr39Cell(t)
	for _, token := range []string{
		"`PRICEFOLLOWER_BROWSER_PATH`",
		"`response`",
		"([FR-AMZ-BRET-*](specifications/amazon-browser-retrieval/functional.md))",
	} {
		if !strings.Contains(cell, token) {
			t.Errorf("FR-39 cell lacks %q", token)
		}
	}
}

// TC-002: the row has the new wording and not the old one.
func TestMainSpecFR39_TC002_RowHasNewWordingNotOld(t *testing.T) {
	row := fr39Row(t)
	if !strings.Contains(row, fr39NewPhrase) || strings.Contains(row, fr39OldPhrase) {
		t.Fatalf("FR-39 row must contain %q and not %q: %q", fr39NewPhrase, fr39OldPhrase, row)
	}
}

// TC-002: the old wording is absent from the whole index.
func TestMainSpecFR39_TC002_OldWordingAbsentFromIndex(t *testing.T) {
	if strings.Contains(mainSpec(t), fr39OldPhrase) {
		t.Fatalf("FUNCTIONAL_SPECIFICATIONS.md still contains %q", fr39OldPhrase)
	}
}

// TC-003: the priority is Must and the row has exactly three cells.
func TestMainSpecFR39_TC003_PriorityIsMustInThirdCell(t *testing.T) {
	cell := fr39Cell(t)
	if strings.Contains(cell, "|") {
		t.Fatalf("FR-39 description cell holds a column separator: %q", cell)
	}
}

// TC-004: the section 5.6b paragraph and the Subject specifications row keep
// their place and do not take the FR-39 wording. The full "only one line
// differs" comparison with the base branch is a review check on the diff.
func TestMainSpecFR39_TC004_OtherAmazonBrowserLinesUntouched(t *testing.T) {
	text := mainSpec(t)
	for _, prefix := range []string{
		"Amazon checks through the browser work again (issue #204):",
		"| Amazon browser retrieval | [amazon-browser-retrieval](",
	} {
		line := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", text, prefix)
		if !strings.Contains(line, amazonBRETLink) {
			t.Errorf("line %q lacks link %q", prefix, amazonBRETLink)
		}
		if strings.Contains(line, fr39ResponsePhrase) {
			t.Errorf("line %q took the FR-39 phrase %q", prefix, fr39ResponsePhrase)
		}
	}
}

// TC-005: FR-AMZ-BRET-001 to 009 are still one row each, in order, and the
// documentation rows keep their key words.
func TestMainSpecFR39_TC005_BRETRequirementsUnchanged(t *testing.T) {
	text := readDoc(t, amazonBRETFuncPath)
	last := -1
	for n := 1; n <= 9; n++ {
		prefix := fmt.Sprintf("| FR-AMZ-BRET-%03d |", n)
		row := oneLine(t, "amazon-browser-retrieval/functional.md", text, prefix)
		pos := strings.Index(text, row)
		if pos <= last {
			t.Errorf("%s is out of order", prefix)
		}
		last = pos
	}
	for prefix, word := range map[string]string{
		"| FR-AMZ-BRET-006 |": "installation documentation",
		"| FR-AMZ-BRET-008 |": "PRICEFOLLOWER_BROWSER_PATH",
		"| FR-AMZ-BRET-009 |": "response=…",
	} {
		if row := oneLine(t, "amazon-browser-retrieval/functional.md", text, prefix); !strings.Contains(row, word) {
			t.Errorf("%s lacks %q", prefix, word)
		}
	}
}

// TC-006: the installation documentation keeps the browser setting and the
// documented response field. That no path outside doc/ changes is checked by
// the factory's diff gates and the review.
func TestMainSpecFR39_TC006_InstallationDocumentationKeepsBrowserNeeds(t *testing.T) {
	text := readDoc(t, "../../deploy/README.md")
	for _, word := range []string{"PRICEFOLLOWER_BROWSER_PATH", "response=…"} {
		if !strings.Contains(text, word) {
			t.Errorf("deploy/README.md lacks %q", word)
		}
	}
}

// TC-007 is the whole suite: `go vet ./...` and `go test ./...` exit 0.
