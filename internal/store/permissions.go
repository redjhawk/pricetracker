package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const (
	dataDirectoryMode os.FileMode = 0o700
	databaseFileMode  os.FileMode = 0o600
	databaseFileName              = "pricefollower.sqlite"
)

// permissionError reports a data path whose mode could not be set.
type permissionError struct {
	Path string
	Mode os.FileMode
	Want os.FileMode
	Err  error
}

func (e *permissionError) Error() string {
	return fmt.Sprintf("cannot set mode %04o on %s (current mode %04o): %v", e.Want, e.Path, e.Mode, e.Err)
}

func (e *permissionError) Unwrap() error { return e.Err }

// databaseFiles lists the SQLite database files in the data directory.
func databaseFiles(dir string) []string {
	path := filepath.Join(dir, databaseFileName)
	return []string{path, path + "-wal", path + "-shm"}
}

// checkModes refuses, before anything is created or changed, a data path whose
// mode differs and that belongs to another account, so a refused start leaves
// the data directory and the database files as they were.
func checkModes(dir string) error {
	if os.Geteuid() == 0 {
		return nil
	}
	info, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect mode of %s: %w", dir, err)
	}
	if !info.IsDir() {
		// secureDataDirectory reports a data path that is not a directory.
		return nil
	}
	// An own directory that is not 0700 may not be enterable yet; its files
	// that cannot be inspected are left to secureDatabaseFiles after the chmod.
	skipUnreachable := info.Mode().Perm() != dataDirectoryMode
	if skipUnreachable && !ownedByProcess(info) {
		return &permissionError{Path: dir, Mode: info.Mode().Perm(), Want: dataDirectoryMode, Err: syscall.EPERM}
	}
	for _, path := range databaseFiles(dir) {
		if err := checkMode(path, databaseFileMode, skipUnreachable); err != nil {
			return err
		}
	}
	return nil
}

// checkMode returns a permissionError when path exists with another mode than
// want and is owned by another account; a missing path is accepted, and so is a
// path that cannot be inspected for lack of permission when skipUnreachable.
func checkMode(path string, want os.FileMode, skipUnreachable bool) error {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if skipUnreachable && errors.Is(err, fs.ErrPermission) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect mode of %s: %w", path, err)
	}
	if info.Mode().Perm() == want {
		return nil
	}
	if !ownedByProcess(info) {
		return &permissionError{Path: path, Mode: info.Mode().Perm(), Want: want, Err: syscall.EPERM}
	}
	return nil
}

// ownedByProcess reports whether info belongs to the effective user of the process.
func ownedByProcess(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return !ok || int(stat.Uid) == os.Geteuid()
}

// secureDataDirectory creates dir as 0700 when missing and sets its mode to 0700.
func secureDataDirectory(dir string) error {
	info, err := os.Stat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o750); err != nil {
			return fmt.Errorf("create data directory: %w", err)
		}
		if err := os.Mkdir(dir, dataDirectoryMode); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("create data directory: %w", err)
		}
		info, err = os.Stat(dir)
	}
	if err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("data directory %s is not a directory", dir)
	}
	return setMode(dir, dataDirectoryMode)
}

// secureDatabaseFiles creates the database file as 0600 when missing (create) and
// sets every existing database file to 0600.
func secureDatabaseFiles(dir string, create bool) error {
	if create {
		if err := createDatabaseFile(filepath.Join(dir, databaseFileName)); err != nil {
			return err
		}
	}
	for _, path := range databaseFiles(dir) {
		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := setMode(path, databaseFileMode); err != nil {
			return err
		}
	}
	return nil
}

// createDatabaseFile creates an empty owner-only database file when none exists.
func createDatabaseFile(path string) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, databaseFileMode) // #nosec G304 -- path in the configured data directory
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create database file: %w", err)
	}
	return file.Close()
}

// setMode sets path to want when its permission bits differ.
func setMode(path string, want os.FileMode) error {
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("inspect mode of %s: %w", path, err)
	}
	if info.Mode().Perm() == want {
		return nil
	}
	if err := os.Chmod(path, want); err != nil {
		return &permissionError{Path: path, Mode: info.Mode().Perm(), Want: want, Err: err}
	}
	return nil
}
