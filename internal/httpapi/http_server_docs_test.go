package httpapi

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Documents of the HTTP server limits (issue #411, FR-HTTP-TMO-009..013).

func readDoc(t *testing.T, pattern string) string {
	t.Helper()
	paths, err := filepath.Glob(pattern)
	if err != nil || len(paths) != 1 {
		t.Fatalf("%s: %v %v, want one file", pattern, paths, err)
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// section returns the text after the line starting with start, up to the next line starting with "#".
func section(text, start string) string {
	index := strings.Index(text, "\n"+start)
	if index < 0 {
		return ""
	}
	rest := text[index+1:]
	if end := strings.Index(rest[1:], "\n#"); end >= 0 {
		return rest[:end+1]
	}
	return rest
}

// tableRow returns the markdown table row starting with "| id |".
func tableRow(text, id string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "| "+id+" |") {
			return line
		}
	}
	return ""
}

// Documentation checks: TC-014, TC-015, TC-016, TC-017 and TC-018.
func TestHTTPServerDocs_TC014_APISpecificationStatesTheLimits(t *testing.T) {
	text := readDoc(t, "../../API_SPECIFICATION.md")
	limits := section(text, "- Connection limits (issue #411)")
	if limits == "" {
		limits = text[strings.Index(text, "Connection limits"):]
	}
	headerLimit := fmt.Sprintf("Header size limit: %d KiB", maxHeaderBytes>>10)
	for _, want := range []string{"Request read limit: 15 s", "Response write limit: 60 s", headerLimit, "431 Request Header Fields Too Large", "the request has no effect"} {
		if !strings.Contains(limits, want) {
			t.Errorf("API_SPECIFICATION.md connection limits do not contain %q", want)
		}
	}
}

func TestHTTPServerDocs_TC015_AbortCommentNamesTheGoroutineRule(t *testing.T) {
	source := readDoc(t, "http_server.go")
	if !strings.Contains(source, "http.ErrAbortHandler") {
		return // no abort: the rule does not apply
	}
	comment := regexp.MustCompile(`((?:\n//[^\n]*)+)\nfunc abortSlowBodies\(`).FindStringSubmatch(source)
	if comment == nil {
		t.Fatal("http_server.go uses http.ErrAbortHandler but abortSlowBodies has no comment")
	}
	text := strings.Join(strings.Fields(strings.ReplaceAll(comment[1], "//", "")), " ")
	for _, want := range []string{"must be read on the goroutine serving the request", "another goroutine", "whole server"} {
		if !strings.Contains(text, want) {
			t.Errorf("comment of abortSlowBodies does not contain %q: %s", want, text)
		}
	}
}

func TestHTTPServerDocs_TC016_UseCasePostconditionsAreScoped(t *testing.T) {
	dropped := section(readDoc(t, "../../doc/use-cases/http-server-timeouts/UC-HTTP-TMO-001-*.md"), "## Postconditions")
	if !strings.Contains(dropped, "For an endpoint that reads a request body: the connection is closed, the request was not handled and no data changed") {
		t.Errorf("UC-HTTP-TMO-001 postconditions are not scoped to an endpoint that reads a body: %s", dropped)
	}
	answered := section(readDoc(t, "../../doc/use-cases/http-server-timeouts/UC-HTTP-TMO-002-*.md"), "## Postconditions")
	if !strings.Contains(strings.ToLower(answered), "the request was handled and its response sent") {
		t.Errorf("UC-HTTP-TMO-002 postconditions lost the handled request: %s", answered)
	}
}

func TestHTTPServerDocs_TC017_TechnicalSpecificationDescribesTheTestMechanism(t *testing.T) {
	spec := readDoc(t, "../../doc/specifications/http-server-timeouts/technical.md")
	tests := readDoc(t, "http_server_limits_test.go")
	if strings.Contains(spec, "runConcurrently") && !strings.Contains(tests, "func runConcurrently(") {
		t.Error("technical.md names runConcurrently, which the tests do not define")
	}
	if strings.Contains(spec, "runConcurrently") && !strings.Contains(spec, "GOMAXPROCS") {
		t.Error("technical.md names runConcurrently without the GOMAXPROCS reason")
	}
	if strings.Contains(spec, "t.Parallel()") && !strings.Contains(tests, "t.Parallel()") {
		t.Error("technical.md names t.Parallel(), which the tests do not call")
	}
}

func TestHTTPServerDocs_TC018_SlowReaderCaseNamesNoBufferSetting(t *testing.T) {
	cases := tableRow(readDoc(t, "../../doc/changes/*-issue-411-*/testcases.md"), "TC-005")
	technical := tableRow(readDoc(t, "../../doc/specifications/http-server-timeouts/technical.md"), "TC-005")
	tests := readDoc(t, "http_server_limits_test.go")
	if !strings.Contains(cases, "between 59 s and 65 s") {
		t.Errorf("TC-005 does not hold the window between 59 s and 65 s: %s", cases)
	}
	for name, row := range map[string]string{"testcases.md": cases, "technical.md": technical} {
		if row == "" || !strings.Contains(row, "loopback buffers") {
			t.Errorf("%s TC-005 does not explain the loopback buffers: %s", name, row)
		}
		if strings.Contains(row, "SetReadBuffer") && !strings.Contains(tests, ".SetReadBuffer(") {
			t.Errorf("%s TC-005 names SetReadBuffer, which the test does not call", name)
		}
	}
}
