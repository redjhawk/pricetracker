package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TC-012 (issue #277): accounts of a database created before account management are not forced to
// change their password, and the migration can run twice.
func TestAccountManagement_TC012_ExistingAccountsKeepNoTemporaryPassword(t *testing.T) {
	dir := t.TempDir()
	legacy, err := sql.Open("sqlite", filepath.Join(dir, "pricefollower.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := legacy.Exec(`CREATE TABLE users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE COLLATE NOCASE,
  role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
  password_hash TEXT NOT NULL,
  created_at TEXT NOT NULL,
  last_login_at TEXT
);
INSERT INTO users (username, role, password_hash, created_at) VALUES ('admin', 'admin', 'hash-admin', '2026-01-01T00:00:00.000Z');
INSERT INTO users (username, role, password_hash, created_at, last_login_at) VALUES ('alice', 'user', 'hash-alice', '2026-01-01T00:00:00.000Z', '2026-02-01T00:00:00.000Z');
INSERT INTO users (username, role, password_hash, created_at) VALUES ('bob', 'user', 'hash-bob', '2026-01-01T00:00:00.000Z');`); err != nil {
		t.Fatal(err)
	}
	legacy.Close()
	ctx := context.Background()
	for run := 1; run <= 2; run++ {
		database := openTestStore(t, dir)
		var columns int
		if err := database.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM pragma_table_info('users') WHERE name = 'temporary_password'").Scan(&columns); err != nil || columns != 1 {
			t.Fatalf("open %d: %d temporary_password columns (%v), want 1", run, columns, err)
		}
		users, err := database.ListUsers(ctx)
		if err != nil || len(users) != 2 {
			t.Fatalf("open %d: users %+v %v, want alice and bob", run, users, err)
		}
		for _, user := range users {
			if user.TemporaryPassword || user.PasswordHash != "hash-"+user.Username {
				t.Fatalf("open %d: %+v, want its hash kept and no temporary password", run, user)
			}
		}
		admin, err := database.UserByUsername(ctx, "admin")
		if err != nil || admin.TemporaryPassword {
			t.Fatalf("open %d: admin %+v %v, want no temporary password", run, admin, err)
		}
		database.Close()
	}
}
