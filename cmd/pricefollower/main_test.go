package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"pricefollower.local/config"
	"pricefollower.local/internal/httpapi"
	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
)

// Issue #272: the server, development mode and admin-password refuse to start when the
// data directory mode cannot be set, and admin-password applies the modes like the server.

const runMainVariable = "PRICEFOLLOWER_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMainVariable) == "1" {
		os.Args = append([]string{"pricefollower"}, strings.Fields(os.Getenv("PRICEFOLLOWER_TEST_ARGS"))...)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

type mainResult struct {
	exitCode       int
	stdout, stderr string
}

// runMain runs main() in a child process of the test binary with the given environment and arguments.
func runMain(t *testing.T, environment []string, args ...string) mainResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, os.Args[0], "-test.run=^$") // #nosec G204 -- the test binary itself
	command.Env = append(os.Environ(), runMainVariable+"=1", "PRICEFOLLOWER_TEST_ARGS="+strings.Join(args, " "), "HOST=127.0.0.1", "PRICEFOLLOWER_ENV=")
	command.Env = append(command.Env, environment...)
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	err := command.Run()
	if ctx.Err() != nil {
		t.Fatalf("pricefollower %v did not exit: %s", args, stderr.String())
	}
	result := mainResult{stdout: stdout.String(), stderr: stderr.String()}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		result.exitCode = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result
}

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return port
}

// unchangeableDirectory returns a data directory of another account at 0755, the situation where
// the process cannot set the mode; otherwise the test skips.
func unchangeableDirectory(t *testing.T) string {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root can change the mode of any path")
	}
	const dir = "/usr"
	info, err := os.Stat(dir)
	if err != nil {
		t.Skipf("%s unavailable: %v", dir, err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) == os.Geteuid() || info.Mode().Perm() != 0o755 {
		t.Skipf("%s is not a directory of another account at 0755", dir)
	}
	return dir
}

func assertRefusedStart(t *testing.T, environment ...string) {
	t.Helper()
	dir := unchangeableDirectory(t)
	port := freePort(t)
	result := runMain(t, append(environment, "PRICEFOLLOWER_DATA_DIR="+dir, fmt.Sprintf("PORT=%d", port)))
	if result.exitCode == 0 {
		t.Fatalf("start succeeded: %s", result.stderr)
	}
	if !strings.Contains(result.stderr, dir) || !strings.Contains(result.stderr, "0755") {
		t.Errorf("error log %q does not name %s and the mode 0755", result.stderr, dir)
	}
	if connection, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second); err == nil {
		connection.Close()
		t.Errorf("something listens on port %d", port)
	}
}

// TC-010
func TestServerRefusesToStart_TC010(t *testing.T) {
	assertRefusedStart(t)
}

func TestDevelopmentModeRefusesToStart_TC010(t *testing.T) {
	assertRefusedStart(t, "PRICEFOLLOWER_ENV=development")
}

// TC-011
func TestAdminPasswordRefuses_TC011(t *testing.T) {
	dir := unchangeableDirectory(t)
	result := runMain(t, []string{"PRICEFOLLOWER_DATA_DIR=" + dir}, "admin-password")
	if result.exitCode == 0 {
		t.Fatalf("admin-password succeeded: %s", result.stdout)
	}
	if strings.Contains(result.stdout, "Password") {
		t.Errorf("a password was printed: %q", result.stdout)
	}
	if !strings.Contains(result.stderr, dir) || !strings.Contains(result.stderr, "0755") {
		t.Errorf("error %q does not name %s and the mode 0755", result.stderr, dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "pricefollower.sqlite")); err == nil {
		t.Error("a database, and so an admin account, exists afterwards")
	}
}

// TC-011: an existing admin account keeps its password when the command is refused.
func TestAdminPasswordRefusedKeepsExistingAdmin_TC011(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can change the mode of any path")
	}
	const target = "/etc/hostname"
	info, err := os.Stat(target)
	if err != nil {
		t.Skipf("%s unavailable: %v", target, err)
	}
	if stat, ok := info.Sys().(*syscall.Stat_t); !ok || int(stat.Uid) == os.Geteuid() || info.Mode().Perm() != 0o644 {
		t.Skipf("%s is not a file of another account at 0644", target)
	}

	dir := filepath.Join(t.TempDir(), "data")
	cfg := config.Config{DataDirectory: dir, Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour}
	database, err := store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	users := service.New(cfg, database)
	password, _, err := users.ResetAdminPassword(context.Background())
	users.Close()
	if closeErr := database.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		t.Fatal(err)
	}
	// The symbolic link makes the shared-memory file a file of another account at 0644.
	shm := filepath.Join(dir, "pricefollower.sqlite-shm")
	if err := os.Remove(shm); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if err := os.Symlink(target, shm); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}

	result := runMain(t, []string{"PRICEFOLLOWER_DATA_DIR=" + dir}, "admin-password")
	if result.exitCode == 0 {
		t.Fatalf("admin-password succeeded: %s", result.stdout)
	}
	if strings.Contains(result.stdout, "Password") {
		t.Errorf("a password was printed: %q", result.stdout)
	}
	if !strings.Contains(result.stderr, shm) || !strings.Contains(result.stderr, "0644") {
		t.Errorf("error %q does not name %s and the mode 0644", result.stderr, shm)
	}

	if err := os.Remove(shm); err != nil {
		t.Fatal(err)
	}
	database, err = store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	items := service.New(cfg, database)
	defer items.Close()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"`+password+`"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	httpapi.New(cfg, items).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Errorf("login with the earlier admin password: %d %s", recorder.Code, recorder.Body.String())
	}
}

// TC-013
func TestAdminPasswordTightensModes_TC013(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	cfg := config.Config{DataDirectory: dir, Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour}
	database, err := store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
	databaseFile := filepath.Join(dir, "pricefollower.sqlite")
	if err := os.Chmod(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(databaseFile, 0o644); err != nil {
		t.Fatal(err)
	}

	result := runMain(t, []string{"PRICEFOLLOWER_DATA_DIR=" + dir}, "admin-password")
	if result.exitCode != 0 {
		t.Fatalf("admin-password failed (%d): %s", result.exitCode, result.stderr)
	}
	for path, want := range map[string]os.FileMode{dir: 0o700, databaseFile: 0o600} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s mode %04o, want %04o", path, got, want)
		}
	}
	password := ""
	for _, line := range strings.Split(result.stdout, "\n") {
		if value, ok := strings.CutPrefix(line, "Password: "); ok {
			password = value
		}
	}
	if password == "" {
		t.Fatalf("no password printed: %q", result.stdout)
	}

	database, err = store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()
	items := service.New(cfg, database)
	defer items.Close()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"username":"admin","password":"`+password+`"}`))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	httpapi.New(cfg, items).Handler().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Errorf("login with the printed password: %d %s", recorder.Code, recorder.Body.String())
	}
}
