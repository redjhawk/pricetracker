package amazon

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pricefollower.local/internal/amazon/amazontest"
)

// TC-003 (issue #413)
func TestBrowserRetrieval_Issue413_TC003_FailureCauseKeepsTheLastOfFortyStderrLines(t *testing.T) {
	const lastLine = "stub line 40: the browser reports a long diagnostic message on its error output"
	executable := filepath.Join(t.TempDir(), "chromium-stub")
	script := "#!/bin/sh\ni=1\nwhile [ $i -le 40 ]; do echo \"stub line $i: the browser reports a long diagnostic message on its error output\" >&2; i=$((i+1)); done\nexit 1\n"
	if err := os.WriteFile(executable, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	output := amazontest.CaptureOutput(t)
	collector := NewBrowserCollector(BrowserOptions{ExecPath: executable, ProfileDir: filepath.Join(t.TempDir(), "profile"), NoSandbox: true,
		NavigationTimeout: 5 * time.Second, Pause: func() time.Duration { return 0 }, Origin: "http://127.0.0.1:9"})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	got := collector.Collect(ctx, fixtureItem("B0PRICE001"))
	logged := output()

	if got.Result != "request_error" || got.Message != amazonCheckFailed {
		t.Fatalf("not a failure: %s", describe(got))
	}
	cause := got.FailureCause
	if !strings.Contains(cause, lastLine) {
		t.Fatalf("failure cause %q lacks the browser's last line %q", cause, lastLine)
	}
	if !strings.HasPrefix(cause, "browser could not start") || !strings.Contains(cause, "exit status 1") ||
		strings.ContainsAny(cause, "\r\n") || len(cause) > 1024 {
		t.Fatalf("failure cause is not one bounded line starting with the start failure and holding the exit status (%d bytes): %q", len(cause), cause)
	}
	if !strings.Contains(logged, "Amazon collection failed for amazon.fr/B0PRICE001: "+cause) {
		t.Fatalf("the logged failure does not carry the cause %q:\n%s", cause, logged)
	}
	for _, line := range strings.Split(logged, "\n") {
		if strings.Contains(line, "stub line") && !strings.Contains(line, "Amazon collection failed") {
			t.Fatalf("the browser's output broke the log entry over several lines:\n%s", logged)
		}
	}
}
