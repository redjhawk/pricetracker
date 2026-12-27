package cdp

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// TC-001 (issue #413)
func TestLastBytes_TC001_KeepsTextWithinTheLimit(t *testing.T) {
	for _, text := range []string{
		"",
		"short",
		"nineteen bytes text",  // 19 bytes
		"twenty bytes of text", // 20 bytes
	} {
		if got := lastBytes(text, 20); got != text {
			t.Errorf("lastBytes(%q, 20) = %q, want the text unchanged", text, got)
		}
	}
}

// TC-001 (issue #413)
func TestLastBytes_TC001_CutsTextJustOverTheLimit(t *testing.T) {
	const text = "twenty-one bytes text" // 21 bytes
	if got, want := lastBytes(text, 20), "…ty-one bytes text"; got != want {
		t.Errorf("lastBytes(%q, 20) = %q, want %q", text, got, want)
	}
}

// TC-002 (a) (issue #413)
func TestLastBytes_TC002_LongTextKeepsItsLastLine(t *testing.T) {
	const text = "first line of the output\nsecond line of the output\nfatal: last"
	const limit = 20
	got := lastBytes(text, limit)
	if len(got) > limit || !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "fatal: last") ||
		!strings.HasSuffix(text, strings.TrimPrefix(got, "…")) {
		t.Errorf("lastBytes(%q, %d) = %q (%d bytes), want at most %d bytes starting with … and ending with the whole last line",
			text, limit, got, len(got), limit)
	}
}

// TC-002 (b) (issue #413)
func TestLastBytes_TC002_CutInsideARuneGivesValidUTF8(t *testing.T) {
	const base = "ééé€€€é€é€"
	for prefix := 0; prefix < 4; prefix++ {
		text := strings.Repeat("a", prefix) + base
		for limit := 6; limit <= 14; limit++ {
			got := lastBytes(text, limit)
			if !utf8.ValidString(got) || len(got) > limit || !strings.HasPrefix(got, "…") ||
				!strings.HasSuffix(text, strings.TrimPrefix(got, "…")) {
				t.Errorf("lastBytes(%q, %d) = %q (%d bytes), want valid UTF-8 of at most %d bytes: … then a suffix of the text",
					text, limit, got, len(got), limit)
			}
		}
	}
}
