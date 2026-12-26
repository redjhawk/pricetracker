package store

import (
	"os"
	"path/filepath"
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

func (e *permissionError) Error() string { return "not implemented" }

func (e *permissionError) Unwrap() error { return e.Err }

// databaseFiles lists the SQLite database files in the data directory.
func databaseFiles(dir string) []string {
	path := filepath.Join(dir, databaseFileName)
	return []string{path, path + "-wal", path + "-shm"}
}

// secureDataDirectory creates dir as 0700 when missing and sets its mode to 0700.
func secureDataDirectory(dir string) error { return nil }

// secureDatabaseFiles creates the database file as 0600 when missing (create) and
// sets every existing database file to 0600.
func secureDatabaseFiles(dir string, create bool) error { return nil }

// setMode sets path to want when its permission bits differ.
func setMode(path string, want os.FileMode) error { return nil }
