package httpapi

import (
	"regexp"
	"strings"
	"testing"
)

// Wording of the request read limit (issue #439, FR-HTTP-TMO-014).
// TC-005 of the issue is covered by the existing testSlowBodyIsDropped of TestHTTPServerLimits_Live.

const (
	readLimitFromHeaders = "counted from the moment the request headers were received"
	readLimitOldPhrase   = "counted from the start of the request"
)

// linesStarting returns the lines of text that start with prefix.
func linesStarting(text, prefix string) []string {
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, prefix) {
			lines = append(lines, line)
		}
	}
	return lines
}

// oneLine returns the only line of text starting with prefix, or fails the test.
func oneLine(t *testing.T, name, text, prefix string) string {
	t.Helper()
	lines := linesStarting(text, prefix)
	if len(lines) != 1 {
		t.Fatalf("%s: %d lines start with %q, want 1", name, len(lines), prefix)
	}
	return lines[0]
}

func glossaryReadLimit(t *testing.T) string {
	return oneLine(t, "GLOSSARY.md", readDoc(t, "../../doc/GLOSSARY.md"), "- **Request read limit**")
}

func functionalReadLimit(t *testing.T) string {
	return oneLine(t, "functional.md", readDoc(t, "../../doc/specifications/http-server-timeouts/functional.md"), "- **Request read limit:**")
}

func useCaseStep3(t *testing.T) string {
	return oneLine(t, "UC-HTTP-TMO-001", readDoc(t, "../../doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-*.md"), "3.")
}

func checkCountedFromHeaders(t *testing.T, name, text string, wants ...string) {
	t.Helper()
	for _, want := range append([]string{"15 s", readLimitFromHeaders}, wants...) {
		if !strings.Contains(text, want) {
			t.Errorf("%s does not contain %q: %s", name, want, text)
		}
	}
	if strings.Contains(text, readLimitOldPhrase) {
		t.Errorf("%s still contains %q: %s", name, readLimitOldPhrase, text)
	}
}

func TestReadLimitWording_TC001_GlossaryEntry(t *testing.T) {
	checkCountedFromHeaders(t, "GLOSSARY.md request read limit", glossaryReadLimit(t), "5 s header time limit")
}

func TestReadLimitWording_TC002_FunctionalTerm(t *testing.T) {
	checkCountedFromHeaders(t, "functional.md request read limit term", functionalReadLimit(t), "5 s header time limit")
}

func TestReadLimitWording_TC003_UseCaseStep3(t *testing.T) {
	checkCountedFromHeaders(t, "UC-HTTP-TMO-001 step 3", useCaseStep3(t))
}

func TestReadLimitWording_TC004_NoWholeRequestBound(t *testing.T) {
	wholeBound := []*regexp.Regexp{
		regexp.MustCompile(`15 s[^.;]*whole request`),
		regexp.MustCompile(`whole request[^.;]*(bounded|limited)[^.;]*15 s`),
	}
	texts := map[string]string{
		"GLOSSARY.md":     glossaryReadLimit(t),
		"functional.md":   functionalReadLimit(t),
		"UC-HTTP-TMO-001": useCaseStep3(t),
	}
	for name, text := range texts {
		for _, pattern := range wholeBound {
			if match := pattern.FindString(strings.ToLower(text)); match != "" {
				t.Errorf("%s bounds the whole request to 15 s: %q", name, match)
			}
		}
	}
	contract := oneLine(t, "API_SPECIFICATION.md", readDoc(t, "../../API_SPECIFICATION.md"), "  - Request read limit:")
	for _, want := range []string{"15 s", "20 s"} {
		if !strings.Contains(contract, want) {
			t.Errorf("API_SPECIFICATION.md request read limit does not contain %q: %s", want, contract)
		}
	}
}
