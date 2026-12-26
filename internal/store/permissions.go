package store

import (
	"errors"
	"os"
)

var errPermissionsNotImplemented = errors.New("not implemented")

// secureDataDirectory creates dir as 0700 when missing and sets its mode to 0700.
func secureDataDirectory(dir string) error { return errPermissionsNotImplemented }

// secureDatabaseFiles creates the database file as 0600 when missing (create) and
// sets every existing database file to 0600.
func secureDatabaseFiles(dir string, create bool) error { return errPermissionsNotImplemented }

// setMode sets path to want when its permission bits differ.
func setMode(path string, want os.FileMode) error { return errPermissionsNotImplemented }
