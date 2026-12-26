package service

import (
	"strings"
	"testing"
)

// Issue #272: the server setup documentation states the data file modes and the ownership requirement.

// TC-014
func TestDeployReadmeDocumentsDataFileModes_TC014(t *testing.T) {
	section := serverSetupSection(readRepositoryFile(t, "deploy/README.md"))
	if section == "" {
		t.Fatal("deploy/README.md has no Server setup section")
	}
	lower := strings.ReplaceAll(strings.ToLower(section), "**", "")
	for _, want := range []string{"`0700`", "`0600`", "`pricefollower.sqlite`", "`pricefollower.sqlite-wal`", "`pricefollower.sqlite-shm`"} {
		if !strings.Contains(section, want) {
			t.Errorf("server setup does not contain %s", want)
		}
	}
	for _, want := range []string{"start-up", "must own", "current mode", "refuse to start"} {
		if !strings.Contains(lower, want) {
			t.Errorf("server setup does not say %q", want)
		}
	}
}
