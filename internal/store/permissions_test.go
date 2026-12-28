package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"pricefollower.local/config"
)

// Issue #272: the data directory and the database files are readable by the service user only.

func permissionConfig(dir string) config.Config {
	return config.Config{DataDirectory: dir, Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour}
}

// withUmask sets the process umask for the test and restores it afterwards.
func withUmask(t *testing.T, mask int) {
	t.Helper()
	previous := syscall.Umask(mask)
	t.Cleanup(func() { syscall.Umask(previous) })
}

func modeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func openPermissionStore(t *testing.T, dir string) *Store {
	t.Helper()
	database, err := Open(permissionConfig(dir))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

// createDatabase creates a database in dir and closes it.
func createDatabase(t *testing.T, dir string) {
	t.Helper()
	database, err := Open(permissionConfig(dir))
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Close(); err != nil {
		t.Fatal(err)
	}
}

func chmod(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func skipIfRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root can change the mode of any path")
	}
}

// foreignPath returns path when it exists, has exactly mode and belongs to another account; otherwise the test skips.
func foreignPath(t *testing.T, path string, mode os.FileMode, directory bool) string {
	t.Helper()
	skipIfRoot(t)
	info, err := os.Stat(path)
	if err != nil {
		t.Skipf("%s unavailable: %v", path, err)
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok || int(stat.Uid) == os.Geteuid() || info.Mode().Perm() != mode || info.IsDir() != directory {
		t.Skipf("%s is not a path of another account with mode %04o", path, mode)
	}
	return path
}

// TC-001
func TestOpenCreatesDataDirectoryOwnerOnly_TC001(t *testing.T) {
	for _, mask := range []int{0o002, 0o022} {
		withUmask(t, mask)
		root := t.TempDir()
		dir := filepath.Join(root, "missing", "parent", "data")
		openPermissionStore(t, dir)
		if _, err := os.Stat(filepath.Join(root, "missing", "parent")); err != nil {
			t.Fatalf("umask %04o: parent not created: %v", mask, err)
		}
		if got := modeOf(t, dir); got != 0o700 {
			t.Errorf("umask %04o: data directory mode %04o, want 0700", mask, got)
		}
	}
}

// TC-002
func TestOpenCreatesDatabaseFileOwnerOnly_TC002(t *testing.T) {
	for _, mask := range []int{0o002, 0o022} {
		withUmask(t, mask)
		dir := t.TempDir()
		openPermissionStore(t, dir)
		if got := modeOf(t, filepath.Join(dir, "pricefollower.sqlite")); got != 0o600 {
			t.Errorf("umask %04o: database file mode %04o, want 0600", mask, got)
		}
	}
}

// TC-004
func TestOpenTightensExistingDataDirectory_TC004(t *testing.T) {
	for _, mode := range []os.FileMode{0o750, 0o755, 0o770, 0o500} {
		dir := filepath.Join(t.TempDir(), "data")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		chmod(t, dir, mode)
		database, err := Open(permissionConfig(dir))
		if err == nil {
			database.Close()
		}
		if got := modeOf(t, dir); got != 0o700 {
			t.Errorf("existing mode %04o: data directory mode %04o, want 0700 (open error %v)", mode, got, err)
		}
	}
}

// TC-005
func TestOpenTightensExistingDatabaseFiles_TC005(t *testing.T) {
	for _, mode := range []os.FileMode{0o644, 0o664} {
		dir := t.TempDir()
		chmod(t, dir, 0o700)
		createDatabase(t, dir)
		main := filepath.Join(dir, "pricefollower.sqlite")
		chmod(t, main, mode)
		for _, suffix := range []string{"-wal", "-shm"} {
			if err := os.WriteFile(main+suffix, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			chmod(t, main+suffix, mode)
		}
		openPermissionStore(t, dir)
		for _, path := range []string{main, main + "-wal", main + "-shm"} {
			if got := modeOf(t, path); got != 0o600 {
				t.Errorf("existing mode %04o: %s mode %04o, want 0600", mode, filepath.Base(path), got)
			}
		}
	}
}

func TestSecureDatabaseFilesDoesNotCreateWalOrSharedMemory_TC005(t *testing.T) {
	dir := t.TempDir()
	chmod(t, dir, 0o700)
	createDatabase(t, dir)
	main := filepath.Join(dir, "pricefollower.sqlite")
	for _, suffix := range []string{"-wal", "-shm"} {
		if err := os.Remove(main + suffix); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
	}
	chmod(t, main, 0o644)
	if err := secureDatabaseFiles(dir, true); err != nil {
		t.Fatal(err)
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Stat(main + suffix); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s exists after the permission step: %v", suffix, err)
		}
	}
}

// TC-008
func TestOpenRefusesDirectoryItCannotChange_TC008(t *testing.T) {
	dir := foreignPath(t, "/usr", 0o755, true)
	before, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	database, err := Open(permissionConfig(dir))
	if err == nil {
		database.Close()
		t.Fatal("Open succeeded on a data directory whose mode cannot be set")
	}
	if !strings.Contains(err.Error(), "/usr") || !strings.Contains(err.Error(), "0755") {
		t.Errorf("error %q does not name the path and the mode 0755", err)
	}
	if got := modeOf(t, dir); got != 0o755 {
		t.Errorf("data directory mode changed to %04o", got)
	}
	after, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before) {
		t.Errorf("data directory content changed: %d entries, was %d", len(after), len(before))
	}
	if _, err := os.Stat(filepath.Join(dir, "pricefollower.sqlite")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a database file exists: %v", err)
	}
}

// TC-009
func TestOpenRefusesFileItCannotChange_TC009(t *testing.T) {
	target := foreignPath(t, "/etc/hostname", 0o644, false)
	dir := t.TempDir()
	chmod(t, dir, 0o700)
	main := filepath.Join(dir, "pricefollower.sqlite")
	// The symbolic link makes the database file a file of another account at 0644.
	if err := os.Symlink(target, main); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	database, err := Open(permissionConfig(dir))
	if err == nil {
		database.Close()
		t.Fatal("Open succeeded on a database file whose mode cannot be set")
	}
	if !strings.Contains(err.Error(), main) || !strings.Contains(err.Error(), "0644") {
		t.Errorf("error %q does not name %s and the mode 0644", err, main)
	}
	if got := modeOf(t, main); got != 0o644 {
		t.Errorf("database file mode changed to %04o", got)
	}
}

// TC-009: an own data directory not at 0700 holding a database file of another
// account is refused before any mode is changed (FR-DATA-PERM-008).
func TestOpenRefusesForeignFileInOwnDirectoryBeforeChmod_TC009(t *testing.T) {
	target := foreignPath(t, "/etc/hostname", 0o644, false)
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(dir, "pricefollower.sqlite")
	if err := os.Symlink(target, main); err != nil {
		t.Skipf("symbolic link unavailable: %v", err)
	}
	chmod(t, dir, 0o750)
	database, err := Open(permissionConfig(dir))
	if err == nil {
		database.Close()
		t.Fatal("Open succeeded on a database file whose mode cannot be set")
	}
	if !strings.Contains(err.Error(), main) || !strings.Contains(err.Error(), "0644") {
		t.Errorf("error %q does not name %s and the mode 0644", err, main)
	}
	if got := modeOf(t, dir); got != 0o750 {
		t.Errorf("data directory mode changed to %04o before the refusal, want 0750", got)
	}
}

// TC-012
func TestOpenAcceptsOwnerOnlyPathsOfAnotherOwner_TC012(t *testing.T) {
	dir := foreignPath(t, "/root", 0o700, true)
	if err := secureDataDirectory(dir); err != nil {
		t.Errorf("data directory of another account already at 0700: %v", err)
	}
	for _, file := range []string{"/etc/ssh/ssh_host_ed25519_key", "/etc/ssh/ssh_host_rsa_key", "/etc/ssh/ssh_host_ecdsa_key"} {
		if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
			continue
		}
		path := foreignPath(t, file, 0o600, false)
		if err := setMode(path, 0o600); err != nil {
			t.Errorf("file of another account already at 0600: %v", err)
		}
		return
	}
}

func TestSetModeErrorNamesPathAndMode_TC008(t *testing.T) {
	skipIfRoot(t)
	const path = "/proc/self/cmdline"
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o444 {
		t.Skip("/proc/self/cmdline with mode 0444 unavailable")
	}
	err := setMode(path, 0o600)
	if err == nil {
		t.Fatal("setMode succeeded on a path whose mode cannot be set")
	}
	if text := err.Error(); !strings.Contains(text, path) || !strings.Contains(text, "0444") || !strings.Contains(text, "0600") {
		t.Errorf("error %q does not name the path, the current mode 0444 and the wanted 0600", text)
	}
}
