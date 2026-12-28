package httpapi

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"pricefollower.local/config"
	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
)

// Issue #272: the data directory and the database files are readable by the service user only.

type startedStack struct {
	server   *Server
	database *store.Store
	items    *service.Service
}

func (s startedStack) stop(t *testing.T) {
	t.Helper()
	s.items.Close()
	if err := s.database.Close(); err != nil {
		t.Fatal(err)
	}
}

// startStack opens the store and builds the real handlers on dir, as the server start-up does.
func startStack(t *testing.T, dir string) startedStack {
	t.Helper()
	cfg := config.Config{DataDirectory: dir, Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour}
	database, err := store.Open(cfg)
	if err != nil {
		t.Fatalf("start on %s: %v", dir, err)
	}
	items := service.New(cfg, database)
	return startedStack{server: New(cfg, items), database: database, items: items}
}

func permissionBits(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func ownerOf(t *testing.T, path string) [2]uint32 {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		t.Skip("file owner unavailable")
	}
	return [2]uint32{stat.Uid, stat.Gid}
}

// TC-003
func TestWalAndSharedMemoryFilesAreOwnerOnly_TC003(t *testing.T) {
	for _, mask := range []int{0o002, 0o022} {
		previous := syscall.Umask(mask)
		dir := filepath.Join(t.TempDir(), "data")
		stack := startStack(t, dir)
		insertItem(t, stack.database, "lbc", "leboncoin")
		if recorder := callPath(stack.server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", `{"purchaseGoal":"Gaming"}`); recorder.Code >= 300 {
			t.Fatalf("umask %04o: save purchase goal %d %s", mask, recorder.Code, recorder.Body.String())
		}
		found := 0
		for _, suffix := range []string{"-wal", "-shm"} {
			path := filepath.Join(dir, "pricefollower.sqlite"+suffix)
			info, err := os.Stat(path)
			if err != nil {
				continue
			}
			found++
			if got := info.Mode().Perm(); got != 0o600 {
				t.Errorf("umask %04o: %s mode %04o, want 0600", mask, suffix, got)
			}
		}
		stack.stop(t)
		syscall.Umask(previous)
		if found == 0 {
			t.Errorf("umask %04o: no -wal or -shm file while the store is open", mask)
		}
	}
}

// TC-006
func TestUpgradeKeepsDataAndOtherModes_TC006(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	ctx := context.Background()
	stack := startStack(t, dir)
	insertItem(t, stack.database, "lbc", "leboncoin")
	password, _, err := stack.items.ResetAdminPassword(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token := login(t, stack.server, "admin", password)
	sessionValue, claudeValue := "datadome=synthetic-lbc", "sk-ant-oat01-synthetic"
	if _, _, err := stack.database.SaveSettings(ctx, 0, &store.SessionChange{Value: &sessionValue}, &store.TokenChange{Value: &claudeValue}, time.Now()); err != nil {
		t.Fatal(err)
	}
	stack.stop(t)

	main := filepath.Join(dir, "pricefollower.sqlite")
	browser := filepath.Join(dir, "amazon-browser")
	browserFile := filepath.Join(browser, "Local State")
	if err := os.Mkdir(browser, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(browserFile, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	for path, mode := range map[string]os.FileMode{dir: 0o750, main: 0o644, browser: 0o755, browserFile: 0o644} {
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	dirOwner, mainOwner := ownerOf(t, dir), ownerOf(t, main)

	stack = startStack(t, dir)
	defer stack.stop(t)
	if items := callPath(stack.server, http.MethodGet, "/api/v1/items", ""); items.Code != http.StatusOK || !strings.Contains(items.Body.String(), `"id":"lbc"`) {
		t.Errorf("item not returned after start: %d %s", items.Code, items.Body.String())
	}
	if session := request(t, stack.server, http.MethodGet, "/api/v1/auth/session", "", token); !strings.Contains(session.Body.String(), `"username":"admin"`) {
		t.Errorf("admin session lost: %s", session.Body.String())
	}
	if lbc := callPath(stack.server, http.MethodGet, "/api/v1/settings/leboncoin-session", ""); !strings.Contains(lbc.Body.String(), `"saved":true`) {
		t.Errorf("LeBoncoin session lost: %s", lbc.Body.String())
	}
	if claude := callPath(stack.server, http.MethodGet, "/api/v1/settings/claude-token", ""); !strings.Contains(claude.Body.String(), `"saved":true,"hint":"etic"`) {
		t.Errorf("Claude token lost: %s", claude.Body.String())
	}
	if got := permissionBits(t, dir); got != 0o700 {
		t.Errorf("data directory mode %04o, want 0700", got)
	}
	if got := permissionBits(t, main); got != 0o600 {
		t.Errorf("database file mode %04o, want 0600", got)
	}
	if got := permissionBits(t, browser); got != 0o755 {
		t.Errorf("amazon-browser mode %04o, want 0755 unchanged", got)
	}
	if got := permissionBits(t, browserFile); got != 0o644 {
		t.Errorf("amazon-browser file mode %04o, want 0644 unchanged", got)
	}
	if ownerOf(t, dir) != dirOwner || ownerOf(t, main) != mainOwner {
		t.Error("owner or group of the data directory or database file changed")
	}
}

// TC-007
func TestRepeatedStartsKeepModes_TC007(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	stack := startStack(t, dir)
	insertItem(t, stack.database, "lbc", "leboncoin")
	stack.stop(t)
	main := filepath.Join(dir, "pricefollower.sqlite")
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(main, 0o600); err != nil {
		t.Fatal(err)
	}
	for start := 1; start <= 2; start++ {
		stack := startStack(t, dir)
		items := callPath(stack.server, http.MethodGet, "/api/v1/items", "")
		stack.stop(t)
		if !strings.Contains(items.Body.String(), `"id":"lbc"`) {
			t.Errorf("start %d: item not returned: %s", start, items.Body.String())
		}
		if got := permissionBits(t, dir); got != 0o700 {
			t.Errorf("start %d: data directory mode %04o, want 0700", start, got)
		}
		if got := permissionBits(t, main); got != 0o600 {
			t.Errorf("start %d: database file mode %04o, want 0600", start, got)
		}
	}
}
