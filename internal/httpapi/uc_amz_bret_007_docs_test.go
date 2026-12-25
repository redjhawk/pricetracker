package httpapi

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Issue #449: UC-AMZ-BRET-007 postcondition aligned with FR-AMZ-BRET-012
// (FR-AMZ-BRET-013, FR-AMZ-BRET-014).

const (
	ucBRET007Path      = "../../doc/use-cases/amazon-browser-retrieval/UC-AMZ-BRET-007-read-fr-39-summary-in-specification-index.md"
	ucBRET007LastPost  = "- The application's behaviour and log lines are unchanged; outside `doc/`, the change's diff only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`."
	ucBRET007OldPost   = "the change's diff outside `doc/` is empty"
	ucBRET007FirstPost = "- The FR-39 row contains `(issue #226), and shows the` and not `(issue #226) and the`; its priority is still `Must`."
	ucBRET007SecPost   = "- The text of FR-AMZ-BRET-001 to 009 and the installation documentation are unchanged."
)

func ucBRET007(t *testing.T) string {
	t.Helper()
	return readDoc(t, ucBRET007Path)
}

// ucSectionLines returns the non-empty lines under the "## heading" line, up
// to the next heading.
func ucSectionLines(t *testing.T, text, heading string) []string {
	t.Helper()
	var out []string
	inside := false
	found := false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "#") {
			inside = line == "## "+heading
			found = found || inside
			continue
		}
		if inside && strings.TrimSpace(line) != "" {
			out = append(out, line)
		}
	}
	if !found {
		t.Fatalf("UC-AMZ-BRET-007 has no section %q", heading)
	}
	return out
}

func assertLines(t *testing.T, name string, got, want []string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("%s:\n got %q\nwant %q", name, got, want)
	}
}

// TC-001: the new postcondition line appears exactly once.
func TestUCAMZBRET007_TC001_NewPostconditionAppearsOnce(t *testing.T) {
	count := 0
	for _, line := range strings.Split(ucBRET007(t), "\n") {
		if strings.TrimRight(line, "\r") == ucBRET007LastPost {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("UC-AMZ-BRET-007 has %d lines equal to %q, want 1", count, ucBRET007LastPost)
	}
}

// TC-001: the new postcondition is the last line of the Postconditions section.
func TestUCAMZBRET007_TC001_NewPostconditionIsLast(t *testing.T) {
	lines := ucSectionLines(t, ucBRET007(t), "Postconditions")
	if len(lines) == 0 || lines[len(lines)-1] != ucBRET007LastPost {
		t.Fatalf("last postcondition:\n got %q\nwant %q", lines, ucBRET007LastPost)
	}
}

// TC-002: the old wording is absent from the use case.
func TestUCAMZBRET007_TC002_OldWordingAbsent(t *testing.T) {
	if strings.Contains(ucBRET007(t), ucBRET007OldPost) {
		t.Fatalf("UC-AMZ-BRET-007 still contains %q", ucBRET007OldPost)
	}
}

// TC-003: the Postconditions section has three bullets, the first two unchanged.
func TestUCAMZBRET007_TC003_PostconditionsAreThreeWithFirstTwoUnchanged(t *testing.T) {
	assertLines(t, "Postconditions", ucSectionLines(t, ucBRET007(t), "Postconditions"),
		[]string{ucBRET007FirstPost, ucBRET007SecPost, ucBRET007LastPost})
}

// TC-004: the preconditions keep their text.
func TestUCAMZBRET007_TC004_PreconditionsUnchanged(t *testing.T) {
	assertLines(t, "Preconditions", ucSectionLines(t, ucBRET007(t), "Preconditions"), []string{
		"- The specification index (`doc/FUNCTIONAL_SPECIFICATIONS.md`) has a functional requirements table with an FR-39 row of priority `Must`.",
	})
}

// TC-004: the main flow keeps its five steps.
func TestUCAMZBRET007_TC004_MainFlowUnchanged(t *testing.T) {
	assertLines(t, "Main flow", ucSectionLines(t, ucBRET007(t), "Main flow"), []string{
		"1. The reader opens the functional requirements table of the specification index and finds the FR-39 row.",
		"2. The row says that the installation documentation lists the server's browser needs, including setting `PRICEFOLLOWER_BROWSER_PATH` to Google Chrome when a Chromium snap is installed (issue #226).",
		"3. The same row then says, as a separate item, that the documentation shows the `response` field of the failure log line (issue #210).",
		"4. The reader understands that the browser needs (FR-AMZ-BRET-006, FR-AMZ-BRET-008) and the documented `response` field (FR-AMZ-BRET-009) are two separate documentation requirements.",
		"5. The reader follows the link `FR-AMZ-BRET-*` to the subject specification for the full requirements.",
	})
}

// TC-004: the alternatives keep their text.
func TestUCAMZBRET007_TC004_AlternativesUnchanged(t *testing.T) {
	assertLines(t, "Alternatives and errors", ucSectionLines(t, ucBRET007(t), "Alternatives and errors"), []string{
		"- **The reader only needs the browser setup:** steps 1–2 are enough; the `response` field is not part of what the operator must install or set.",
		"- **The reader checks the change:** the FR-39 row is the only changed line of `doc/FUNCTIONAL_SPECIFICATIONS.md`; the other rows, section 5.6b and the Subject specifications table keep their text.",
	})
}

// TC-005: FR-AMZ-BRET-001 to 012 each start exactly one line.
func TestUCAMZBRET007_TC005_RequirementsOneLineEach(t *testing.T) {
	text := readDoc(t, amazonBRETFuncPath)
	for n := 1; n <= 12; n++ {
		id := fmt.Sprintf("FR-AMZ-BRET-%03d", n)
		prefix := "| " + id + " |"
		if n >= 10 {
			prefix = "- **" + id + "**"
		}
		oneLine(t, "amazon-browser-retrieval/functional.md", text, prefix)
	}
}

// TC-005: FR-AMZ-BRET-010 to 012 keep their key phrases.
func TestUCAMZBRET007_TC005_RequirementsKeepKeyPhrases(t *testing.T) {
	text := readDoc(t, amazonBRETFuncPath)
	for prefix, phrase := range map[string]string{
		"- **FR-AMZ-BRET-010**": "(issue #226), and shows the",
		"- **FR-AMZ-BRET-011**": "Only the FR-39 row of the index changes",
		"- **FR-AMZ-BRET-012**": "only adds the documentation test `internal/httpapi/main_spec_fr39_docs_test.go`",
	} {
		if line := oneLine(t, "amazon-browser-retrieval/functional.md", text, prefix); !strings.Contains(line, phrase) {
			t.Errorf("%s lacks %q", prefix, phrase)
		}
	}
}

// TC-006: the FR-39 index row keeps the #381 wording and priority Must.
func TestUCAMZBRET007_TC006_FR39RowUnchanged(t *testing.T) {
	row := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), "| FR-39 |")
	if !strings.Contains(row, "(issue #226), and shows the") ||
		strings.Contains(row, "(issue #226) and the") ||
		!strings.HasSuffix(row, " | Must |") {
		t.Fatalf("FR-39 row changed: %q", row)
	}
}

// TC-007: the documentation test named in the postcondition exists.
func TestUCAMZBRET007_TC007_NamedDocumentationTestExists(t *testing.T) {
	if _, err := os.Stat("main_spec_fr39_docs_test.go"); err != nil {
		t.Fatalf("internal/httpapi/main_spec_fr39_docs_test.go: %v", err)
	}
}

// TC-008 is the whole suite: `go vet ./...` and `go test ./...` exit 0; that no
// production, README.md or deploy/README.md file differs from the base branch
// is checked by the factory's diff gates and the review.
