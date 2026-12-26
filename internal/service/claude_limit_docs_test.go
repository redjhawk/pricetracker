package service

import (
	"strings"
	"testing"
)

// Issue #288: the documents state that the 1024-character Claude token limit applies
// to the trimmed value, separately from the 8192-character session rule.

const (
	claudeLimitAPIFile       = "API_SPECIFICATION.md"
	claudeLimitTechnicalFile = "doc/specifications/settings-secret-masking/technical.md"
	// The 8192 sentence of "LeBoncoin session input", as issue #289 worded it (counted on the input as sent).
	claudeLimitSessionRule = "- `400 INVALID_SESSION` when the input is unusable: longer than 8192 characters, counted on the input as sent with surrounding whitespace included, and not whitespace only;"
)

// claudeTokenValueBullet returns the `claudeToken.value` bullet of "Save settings".
func claudeTokenValueBullet(t *testing.T) string {
	t.Helper()
	document := readRepositoryFile(t, claudeLimitAPIFile)
	_, after, found := strings.Cut(document, "- `claudeToken` (optional), exactly one of:")
	if !found {
		t.Fatal("no claudeToken part in Save settings")
	}
	_, after, found = strings.Cut(after, "  - `value` (string):")
	if !found {
		t.Fatal("no claudeToken.value bullet")
	}
	bullet, _, _ := strings.Cut(after, "\n")
	return bullet
}

// longWhitespaceAPIParagraph returns the "### API" paragraph of the issue #286 section.
func longWhitespaceAPIParagraph(t *testing.T) string {
	t.Helper()
	document := readRepositoryFile(t, claudeLimitTechnicalFile)
	_, section, found := strings.Cut(document, "\n## Long whitespace-only input (issue #286)\n")
	if !found {
		t.Fatal("no Long whitespace-only input section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	_, paragraph, found := strings.Cut(section, "\n### API\n")
	if !found {
		t.Fatal("no API subsection")
	}
	paragraph, _, _ = strings.Cut(paragraph, "\n### ")
	return paragraph
}

// TC-005
func TestClaudeLimit_TC005_APIContractSaysTheLimitAppliesToTheTrimmedValue(t *testing.T) {
	bullet := claudeTokenValueBullet(t)
	for _, want := range []string{"the 1024-character limit applies to the trimmed value", "never makes it too long"} {
		if !strings.Contains(bullet, want) {
			t.Fatalf("claudeToken.value bullet lacks %q: %s", want, bullet)
		}
	}
}

// TC-005
func TestClaudeLimit_TC005_APIContractDropsTheOldClause(t *testing.T) {
	if document := readRepositoryFile(t, claudeLimitAPIFile); strings.Contains(document, "applies only to a value that is not whitespace only") {
		t.Fatal("API_SPECIFICATION.md still says the limit applies only to a value that is not whitespace only")
	}
}

// TC-006
func TestClaudeLimit_TC006_TechnicalSpecificationDropsTheJointClause(t *testing.T) {
	if paragraph := longWhitespaceAPIParagraph(t); strings.Contains(paragraph, "the 8192 / 1024-character limits apply only to input that is not whitespace only") {
		t.Fatalf("API paragraph still states the joint rule: %s", paragraph)
	}
}

// TC-006
func TestClaudeLimit_TC006_TechnicalSpecificationStatesTheTwoRulesSeparately(t *testing.T) {
	paragraph := longWhitespaceAPIParagraph(t)
	for _, want := range []string{
		"the 8192-character session limit applies to the input as pasted when it is not whitespace only",
		"the 1024-character Claude token limit applies to the trimmed value",
		"never makes the token too long",
	} {
		if !strings.Contains(paragraph, want) {
			t.Fatalf("API paragraph lacks %q: %s", want, paragraph)
		}
	}
}

// TC-007
func TestClaudeLimit_TC007_BothDocumentsKeepTheTrimmedLimitWording(t *testing.T) {
	for _, name := range []string{claudeLimitAPIFile, claudeLimitTechnicalFile} {
		document := readRepositoryFile(t, name)
		for _, want := range []string{"1024", "applies to the trimmed value"} {
			if !strings.Contains(document, want) {
				t.Fatalf("%s lacks %q", name, want)
			}
		}
	}
}

// TC-007
func TestClaudeLimit_TC007_SessionLimitWordingIsUnchanged(t *testing.T) {
	if document := readRepositoryFile(t, claudeLimitAPIFile); !strings.Contains(document, "\n"+claudeLimitSessionRule) {
		t.Fatalf("API_SPECIFICATION.md lost the LeBoncoin 8192 rule %q", claudeLimitSessionRule)
	}
}
