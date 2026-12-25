package httpapi

import (
	"regexp"
	"strings"
	"testing"
)

// Main functional specification marks the Amazon item AI review (issue #305)
// as implemented (issue #370, FR-AMZ-ITEM-AIR-037 to -042). Documentation only.

const (
	mainSpecPath        = "../../doc/FUNCTIONAL_SPECIFICATIONS.md"
	amazonAIRFuncPath   = "../../doc/specifications/amazon-item-ai-review/functional.md"
	amazonAIRTechPath   = "../../doc/specifications/amazon-item-ai-review/technical.md"
	amazonAIRHeading    = "### 5.6a Amazon item AI review and purchase goal (implemented, issue #305)"
	amazonAIRAnchor     = "56a-amazon-item-ai-review-and-purchase-goal-implemented-issue-305"
	amazonAIROldAnchor  = "#56a-amazon-item-ai-review-and-purchase-goal-specified-issue-305"
	itemDetailsPrefix   = "Shows item metadata, recent price detections"
	itemDetailsExpected = "Shows item metadata, recent price detections, collection status, source listing, refresh action, and deletion action. LeBoncoin items also show the purchase goal and the AI review section; Amazon items also show the purchase goal and their AI review section ([5.6a](#56a-amazon-item-ai-review-and-purchase-goal-implemented-issue-305))."
)

func mainSpec(t *testing.T) string {
	return readDoc(t, mainSpecPath)
}

// githubSlug applies GitHub's heading anchor rules: lower-case, characters
// other than letters, digits, spaces and hyphens dropped, spaces to hyphens.
func githubSlug(heading string) string {
	text := strings.ToLower(strings.TrimSpace(strings.TrimLeft(heading, "#")))
	text = regexp.MustCompile(`[^a-z0-9 \-]`).ReplaceAllString(text, "")
	return strings.ReplaceAll(text, " ", "-")
}

// TC-001: the 5.6a heading is marked implemented.
func TestMainSpecAmazonReview_TC001_HeadingMarkedImplemented(t *testing.T) {
	headings := linesStarting(mainSpec(t), "###")
	count := 0
	for _, h := range headings {
		if h == amazonAIRHeading {
			count++
		}
		if strings.Contains(h, "specified, issue #305") {
			t.Errorf("heading still says specified: %q", h)
		}
	}
	if count != 1 {
		t.Errorf("%d headings equal %q, want 1", count, amazonAIRHeading)
	}
}

// TC-002: the item details paragraph states the review is shown.
func TestMainSpecAmazonReview_TC002_ItemDetailsParagraph(t *testing.T) {
	line := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), itemDetailsPrefix)
	if line != itemDetailsExpected {
		t.Errorf("item details paragraph = %q, want %q", line, itemDetailsExpected)
	}
	for _, old := range []string{"will too", "once issue #305"} {
		if strings.Contains(line, old) {
			t.Errorf("item details paragraph still contains %q", old)
		}
	}
}

// TC-003: the 5.6a link resolves to the heading.
func TestMainSpecAmazonReview_TC003_AnchorResolvesToHeading(t *testing.T) {
	line := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), itemDetailsPrefix)
	match := regexp.MustCompile(`\(\[5\.6a\]\(#([^)]+)\)\)`).FindStringSubmatch(line)
	if match == nil {
		t.Fatalf("no 5.6a link in item details paragraph: %q", line)
	}
	if match[1] != amazonAIRAnchor {
		t.Errorf("link anchor = %q, want %q", match[1], amazonAIRAnchor)
	}
	var slugs []string
	for _, h := range linesStarting(mainSpec(t), "### 5.6a ") {
		slugs = append(slugs, githubSlug(h))
	}
	found := false
	for _, s := range slugs {
		if s == match[1] {
			found = true
		}
	}
	if !found {
		t.Errorf("anchor %q matches no 5.6a heading slug %v", match[1], slugs)
	}
}

// TC-004: the FR-43 row is implemented.
func TestMainSpecAmazonReview_TC004_FR43RowImplemented(t *testing.T) {
	row := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), "| FR-43 |")
	if !strings.HasPrefix(row, "| FR-43 | Implemented (issue #305):") {
		t.Errorf("FR-43 requirement does not start with Implemented (issue #305): %q", row)
	}
	if strings.Contains(row, "Specified (issue #305):") {
		t.Errorf("FR-43 row still contains Specified (issue #305): %q", row)
	}
	for _, want := range []string{"specifications/amazon-item-ai-review/functional.md", "FR-CLT-SET-014"} {
		if !strings.Contains(row, want) {
			t.Errorf("FR-43 row lost %q: %q", want, row)
		}
	}
	if !strings.HasSuffix(row, "| Must |") {
		t.Errorf("FR-43 row priority is not Must: %q", row)
	}
}

// TC-005: the non-goals no longer list Amazon AI reviews.
func TestMainSpecAmazonReview_TC005_NonGoalsWithoutAmazonReview(t *testing.T) {
	text := mainSpec(t)
	start := strings.Index(text, "## 10. Non-goals for v1\n")
	if start < 0 {
		t.Fatal("section 10 Non-goals for v1 not found")
	}
	section := text[start+len("## 10. Non-goals for v1\n"):]
	if end := strings.Index(section, "\n## "); end >= 0 {
		section = section[:end]
	}
	bullets := linesStarting(section, "- ")
	want := []string{
		"- Item sharing between users, self-registration, email, external identity providers, and multi-factor authentication.",
		"- Marketplaces other than European Amazon and LeBoncoin France (Temu, Vinted, and Wallapop remain future work).",
		"- Price trends, percentage changes, or charts.",
		"- Notifications or target-price alerts.",
		"- Shipping/tax-inclusive prices, currency conversion, or price ranges.",
		"- Retaining records after an item is deleted.",
		"- Export of data or per-user privacy controls.",
	}
	if strings.Join(bullets, "\n") != strings.Join(want, "\n") {
		t.Errorf("non-goals bullets =\n%s\nwant\n%s", strings.Join(bullets, "\n"), strings.Join(want, "\n"))
	}
	for _, b := range bullets {
		if (strings.Contains(b, "Amazon") && strings.Contains(b, "AI review")) || strings.Contains(b, "issue #305") {
			t.Errorf("non-goal still mentions Amazon AI reviews: %q", b)
		}
	}
}

// TC-006: the old anchor is gone.
func TestMainSpecAmazonReview_TC006_OldAnchorGone(t *testing.T) {
	if strings.Contains(mainSpec(t), amazonAIROldAnchor) {
		t.Errorf("main spec still contains old anchor %q", amazonAIROldAnchor)
	}
}

// TC-007: the status table row is implemented.
func TestMainSpecAmazonReview_TC007_StatusRowImplemented(t *testing.T) {
	row := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), "| Amazon item AI review and purchase goal |")
	prefix := "| Amazon item AI review and purchase goal | [amazon-item-ai-review](specifications/amazon-item-ai-review/functional.md) | implemented (issue #305);"
	if !strings.HasPrefix(row, prefix) {
		t.Errorf("status row does not start with %q: %q", prefix, row)
	}
	if !strings.Contains(row, "FR-AMZ-ITEM-AIR-035–036 implemented (issue #371:") {
		t.Errorf("status row lost the issue #371 entry: %q", row)
	}
	suffix := "; FR-AMZ-ITEM-AIR-037–042 implemented (issue #370, documentation, no behaviour change) |"
	if !strings.HasSuffix(row, suffix) {
		t.Errorf("status row does not end with %q: %q", suffix, row)
	}
	if strings.Contains(row, "specified (issue #305)") {
		t.Errorf("status row still contains specified (issue #305): %q", row)
	}
}

// TC-008: the functional.md status line is implemented.
func TestMainSpecAmazonReview_TC008_FunctionalStatusLine(t *testing.T) {
	line := oneLine(t, "amazon-item-ai-review/functional.md", readDoc(t, amazonAIRFuncPath), "Status:")
	for _, want := range []string{
		"implemented (issue #305)",
		"FR-AMZ-ITEM-AIR-035–036 implemented (issue #371)",
		"FR-AMZ-ITEM-AIR-037–042 implemented (issue #370",
	} {
		if !strings.Contains(line, want) {
			t.Errorf("functional.md status line does not contain %q: %q", want, line)
		}
	}
}

// TC-009: the Claude token settings row is unchanged.
func TestMainSpecAmazonReview_TC009_ClaudeTokenRowUnchanged(t *testing.T) {
	row := oneLine(t, "FUNCTIONAL_SPECIFICATIONS.md", mainSpec(t), "| Claude token settings |")
	if !strings.Contains(row, "FR-CLT-SET-014 specified (issue #305)") {
		t.Errorf("Claude token settings row no longer lists FR-CLT-SET-014 specified (issue #305): %q", row)
	}
}

// TC-010: the diff itself is checked by the development stage and the review;
// this test locks the design sections of technical.md that must stay in place.
func TestMainSpecAmazonReview_TC010_DesignSectionsKept(t *testing.T) {
	tech := readDoc(t, amazonAIRTechPath)
	for _, want := range []string{
		"## Requirement mapping",
		"## Frontend",
		"## Main functional specification marked implemented (issue #370, TS-AMZ-ITEM-AIR-016 to -019)",
	} {
		if len(linesStarting(tech, want)) != 1 {
			t.Errorf("technical.md does not have exactly one %q", want)
		}
	}
}

// TC-011: no behaviour change; the existing suites (go vet, go test) run
// unchanged. This test only checks the API contract section is still there.
func TestMainSpecAmazonReview_TC011_APIContractUnchanged(t *testing.T) {
	api := readDoc(t, "../../API_SPECIFICATION.md")
	if !strings.Contains(api, "Amazon item AI review and purchase goal (issue #305)") {
		t.Error("API_SPECIFICATION.md lost its Amazon item AI review section")
	}
}
