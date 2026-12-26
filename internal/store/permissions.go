package store

import (
	"errors"
	"os"
)

var errPermissionsNotImplemented = errors.New("not implemented")

// secureDataDirectory sets the data directory to 0700 (issue #272). Stub.
func secureDataDirectory(dir string) error { return errPermissionsNotImplemented }

// secureDatabaseFiles sets the database files to 0600 (issue #272). Stub.
func secureDatabaseFiles(dir string, beforeOpen bool) error { return errPermissionsNotImplemented }

// setMode sets the mode of path, naming the path and its mode on failure (issue #272). Stub.
func setMode(path string, mode os.FileMode) error { return errPermissionsNotImplemented }
