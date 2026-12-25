package service

import (
	"strings"
	"testing"
)

// Issue #419 (FR-LBC-REN-015, FR-LBC-CAP-013, FR-SECRET-012): the operator guide explains the renewal from
// Settings and keeps the paste and helper steps; the installation documentation names what the server needs.

const deployReadmePath = "deploy/README.md"

const renewalInstallHeading = "Browser for LeBoncoin session renewal"

// markdownSection returns the section whose heading ends with title, up to the next heading of the same
// or a higher level, or "" when there is none.
func markdownSection(text, title string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		trimmed := strings.TrimLeft(line, "#")
		level := len(line) - len(trimmed)
		if level == 0 || strings.TrimSpace(trimmed) != title {
			continue
		}
		end := len(lines)
		for next := index + 1; next < len(lines); next++ {
			rest := strings.TrimLeft(lines[next], "#")
			if nextLevel := len(lines[next]) - len(rest); nextLevel > 0 && nextLevel <= level && strings.HasPrefix(rest, " ") {
				end = next
				break
			}
		}
		return strings.Join(lines[index:end], "\n")
	}
	return ""
}

// TC-037
func TestRenewalDocs_TC037_GuideNamesRenewSession(t *testing.T) {
	if guide := prose(readRepositoryFile(t, sessionGuidePath)); !strings.Contains(guide, "**Renew session**") {
		t.Fatal("the guide does not name the **Renew session** button")
	}
}

func TestRenewalDocs_TC037_GuideSaysTheBrowserRunsOnTheServer(t *testing.T) {
	if !guideSentence(prose(readRepositoryFile(t, sessionGuidePath)), "browser", "runs on the PriceFollower server") {
		t.Fatal("no sentence says that the browser runs on the server")
	}
}

func TestRenewalDocs_TC037_GuideSaysTheOperatorCompletesVerification(t *testing.T) {
	guide := prose(readRepositoryFile(t, sessionGuidePath))
	if !guideSentence(guide, "complete any verification") || !guideSentence(guide, "nothing is solved for you") {
		t.Fatal("the guide does not say that the operator completes the verification and nothing is solved automatically")
	}
}

func TestRenewalDocs_TC037_GuideSaysOnlyDatadomeIsKept(t *testing.T) {
	if !guideSentence(prose(readRepositoryFile(t, sessionGuidePath)), "only the `datadome` cookie is kept") {
		t.Fatal("no sentence says that only the datadome cookie is kept")
	}
}

func TestRenewalDocs_TC037_GuidePromisesNoAcceptanceOrLifetime(t *testing.T) {
	if !guideSentence(prose(readRepositoryFile(t, sessionGuidePath)), "acceptance", "lifetime", "not guaranteed") {
		t.Fatal("no sentence says that acceptance and lifetime are not guaranteed")
	}
}

func TestRenewalDocs_TC037_GuideKeepsThePasteAndHelperSteps(t *testing.T) {
	guide := readRepositoryFile(t, sessionGuidePath)
	if !strings.Contains(guide, "node scripts/capture-leboncoin-session.mjs --url") || !strings.Contains(guide, "\n## Capture a session\n") {
		t.Fatal("the desktop helper steps are missing")
	}
	if err := sessionGuideError(guide); err != nil {
		t.Fatalf("paste, remove and secret steps (FR-SECRET-012): %v", err)
	}
}

func TestRenewalDocs_TC037_InstallationNamesTheRenewalBrowser(t *testing.T) {
	if markdownSection(readRepositoryFile(t, deployReadmePath), renewalInstallHeading) == "" {
		t.Fatalf("%s has no %q section", deployReadmePath, renewalInstallHeading)
	}
}

func TestRenewalDocs_TC037_InstallationNamesTheServerRequirements(t *testing.T) {
	section := markdownSection(readRepositoryFile(t, deployReadmePath), renewalInstallHeading)
	for _, required := range []string{"Chromium", "PRICEFOLLOWER_BROWSER_PATH", "PRICEFOLLOWER_BROWSER_NO_SANDBOX", "display", "www.leboncoin.fr", "captcha-delivery.com", "memory"} {
		if !strings.Contains(section, required) {
			t.Errorf("the %q section does not mention %q", renewalInstallHeading, required)
		}
	}
}

func TestRenewalDocs_TC037_SectionCheckFindsOnlyAHeading(t *testing.T) {
	text := "# Install\n\nText.\n\n## Browser for LeBoncoin session renewal\n\nNeeds Chromium.\n\n### Detail\n\nMore.\n\n## Next\n\nOther.\n"
	section := markdownSection(text, renewalInstallHeading)
	if !strings.Contains(section, "Needs Chromium.") || !strings.Contains(section, "More.") || strings.Contains(section, "Other.") {
		t.Fatalf("section %q", section)
	}
	if markdownSection("Browser for LeBoncoin session renewal is mentioned in text only.\n", renewalInstallHeading) != "" {
		t.Fatal("a sentence was taken for a heading")
	}
}
