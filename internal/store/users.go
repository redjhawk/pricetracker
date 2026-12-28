package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrUsernameTaken reports that a username already exists, ignoring case.
var ErrUsernameTaken = errors.New("username taken")

// ErrUserNotFound reports that the regular user does not exist (never existed or removed).
var ErrUserNotFound = errors.New("user not found")

// ErrLastUser reports that the user is the only regular user and cannot be removed.
var ErrLastUser = errors.New("last user")

// ErrSessionEnded reports that the calling login session ended before the change was stored.
var ErrSessionEnded = errors.New("session ended")

const temporaryPasswordDeclaration = "INTEGER NOT NULL DEFAULT 0 CHECK (temporary_password IN (0, 1))"

// User is a login account; Role is "admin" or "user".
type User struct {
	ID           int64
	Username     string
	Role         string
	PasswordHash string
	LastLoginAt  *time.Time
	// TemporaryPassword is true while the account must choose its own password (issue #277).
	TemporaryPassword bool
}

func (s *Store) createUserSchema(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT NOT NULL UNIQUE COLLATE NOCASE,
  role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
  password_hash TEXT NOT NULL,
  created_at TEXT NOT NULL,
  last_login_at TEXT,
  temporary_password `+temporaryPasswordDeclaration+`
);
CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS sessions_user ON sessions(user_id);
`)
	if err != nil {
		return fmt.Errorf("create user schema: %w", err)
	}
	// Databases created before issue #277: existing accounts get 0, so nobody is forced.
	return s.ensureColumn(ctx, "users", "temporary_password", temporaryPasswordDeclaration)
}

// CreateAdminOrResetPassword creates the admin account, or replaces its password
// and ends its sessions. It reports whether the account was created.
func (s *Store) CreateAdminOrResetPassword(ctx context.Context, passwordHash string, now time.Time) (bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE users SET password_hash = ?, temporary_password = 0 WHERE role = 'admin'", passwordHash)
	if err != nil {
		return false, err
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	if updated > 0 {
		_, err = tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id IN (SELECT id FROM users WHERE role = 'admin')")
	} else {
		_, err = tx.ExecContext(ctx, "INSERT INTO users (username, role, password_hash, created_at) VALUES ('admin', 'admin', ?, ?)",
			passwordHash, now.UTC().Format(timestampLayout))
	}
	if err != nil {
		return false, err
	}
	return updated == 0, tx.Commit()
}

// CreateUser adds a regular user. The first regular user receives the open-mode (owner 0)
// items, LeBoncoin session and Claude token.
func (s *Store) CreateUser(ctx context.Context, username, passwordHash string, now time.Time) (User, error) {
	return s.createUser(ctx, username, passwordHash, false, now)
}

// CreateTemporaryUser adds a regular user whose password is temporary, as CreateUser otherwise.
func (s *Store) CreateTemporaryUser(ctx context.Context, username, passwordHash string, now time.Time) (User, error) {
	return s.createUser(ctx, username, passwordHash, true, now)
}

func (s *Store) createUser(ctx context.Context, username, passwordHash string, temporary bool, now time.Time) (User, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	var others int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE role = 'user'").Scan(&others); err != nil {
		return User{}, err
	}
	result, err := tx.ExecContext(ctx, "INSERT INTO users (username, role, password_hash, created_at, temporary_password) VALUES (?, 'user', ?, ?, ?)",
		username, passwordHash, now.UTC().Format(timestampLayout), temporary)
	if IsUniqueConstraint(err) {
		return User{}, ErrUsernameTaken
	}
	if err != nil {
		return User{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return User{}, err
	}
	if others == 0 {
		for _, statement := range []string{
			"UPDATE items SET owner_id = ? WHERE owner_id = 0",
			// Any settings row of the new user is replaced by the inherited one.
			"DELETE FROM leboncoin_session WHERE owner_id = ?",
			"UPDATE leboncoin_session SET owner_id = ? WHERE owner_id = 0",
			"DELETE FROM claude_token WHERE owner_id = ?",
			"UPDATE claude_token SET owner_id = ? WHERE owner_id = 0",
		} {
			if _, err := tx.ExecContext(ctx, statement, id); err != nil {
				return User{}, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return User{}, err
	}
	return User{ID: id, Username: username, Role: "user", PasswordHash: passwordHash, TemporaryPassword: temporary}, nil
}

const userColumns = "users.id, users.username, users.role, users.password_hash, users.last_login_at, users.temporary_password"

func scanUser(row scanner) (User, error) {
	var user User
	var lastLogin sql.NullString
	if err := row.Scan(&user.ID, &user.Username, &user.Role, &user.PasswordHash, &lastLogin, &user.TemporaryPassword); err != nil {
		return User{}, err
	}
	user.LastLoginAt = optionalTimestamp(lastLogin)
	return user, nil
}

// UserByUsername finds a user ignoring case; a missing user is sql.ErrNoRows.
func (s *Store) UserByUsername(ctx context.Context, username string) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE username = ?", username))
}

// UpgradePasswordHash replaces the user's password hash only while it is still oldHash; it
// reports whether the row was updated. A single statement, so it is atomic.
func (s *Store) UpgradePasswordHash(ctx context.Context, userID int64, oldHash, newHash string) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE users SET password_hash = ? WHERE id = ? AND password_hash = ?", newHash, userID, oldHash)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows > 0, err
}

// ListUsers returns the regular users ordered by username.
func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+userColumns+" FROM users WHERE role = 'user' ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	users := make([]User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

// HasRegularUser reports whether protected mode is on.
func (s *Store) HasRegularUser(ctx context.Context) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, "SELECT 1 FROM users WHERE role = 'user' LIMIT 1").Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// CreateSession stores a login session by the hash of its token.
func (s *Store) CreateSession(ctx context.Context, tokenHash string, userID int64, now, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO sessions (token_hash, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)",
		tokenHash, userID, now.UTC().Format(timestampLayout), expiresAt.UTC().Format(timestampLayout))
	return err
}

// SessionUser returns the user of an unexpired session; otherwise sql.ErrNoRows.
func (s *Store) SessionUser(ctx context.Context, tokenHash string, now time.Time) (User, error) {
	return scanUser(s.db.QueryRowContext(ctx, "SELECT "+userColumns+` FROM sessions JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = ? AND sessions.expires_at > ?`, tokenHash, now.UTC().Format(timestampLayout)))
}

// DeleteSession ends a session; an unknown token is not an error.
func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE token_hash = ?", tokenHash)
	return err
}

// DeleteExpiredSessions removes sessions that can no longer be used.
func (s *Store) DeleteExpiredSessions(ctx context.Context, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ?", now.UTC().Format(timestampLayout))
	return err
}

// ChangePassword replaces the user's password, clears the temporary-password state and ends the
// user's other sessions, only while the calling session is still valid; otherwise ErrSessionEnded.
func (s *Store) ChangePassword(ctx context.Context, userID int64, currentTokenHash, newHash string, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, temporary_password = 0 WHERE id = ? AND EXISTS (
SELECT 1 FROM sessions WHERE token_hash = ? AND user_id = users.id AND expires_at > ?)`,
		newHash, userID, currentTokenHash, now.UTC().Format(timestampLayout))
	if err != nil {
		return err
	}
	if updated, err := result.RowsAffected(); err != nil || updated == 0 {
		return errors.Join(ErrSessionEnded, err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ? AND token_hash <> ?", userID, currentTokenHash); err != nil {
		return err
	}
	return tx.Commit()
}

// ResetPassword gives the regular user a temporary password and ends all their sessions.
func (s *Store) ResetPassword(ctx context.Context, userID int64, newHash string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, "UPDATE users SET password_hash = ?, temporary_password = 1 WHERE id = ? AND role = 'user'", newHash, userID)
	if err != nil {
		return err
	}
	if updated, err := result.RowsAffected(); err != nil || updated == 0 {
		return errors.Join(ErrUserNotFound, err)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteUserSessions ends every session of the user; none is not an error.
func (s *Store) DeleteUserSessions(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE user_id = ?", userID)
	return err
}

// RemoveUser deletes a regular user with their sessions, items (cascading to their history and
// reviews), Claude token and LeBoncoin session, in one transaction. The only regular user is
// refused with ErrLastUser. It returns the removed user.
func (s *Store) RemoveUser(ctx context.Context, userID int64) (User, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback()
	user, err := scanUser(tx.QueryRowContext(ctx, "SELECT "+userColumns+" FROM users WHERE id = ? AND role = 'user'", userID))
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	if err != nil {
		return User{}, err
	}
	var users int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE role = 'user'").Scan(&users); err != nil {
		return User{}, err
	}
	if users <= 1 {
		return user, ErrLastUser
	}
	for _, statement := range []string{
		"DELETE FROM items WHERE owner_id = ?",
		"DELETE FROM leboncoin_session WHERE owner_id = ?",
		"DELETE FROM claude_token WHERE owner_id = ?",
		"DELETE FROM sessions WHERE user_id = ?",
		"DELETE FROM users WHERE id = ?",
	} {
		if _, err := tx.ExecContext(ctx, statement, userID); err != nil {
			return User{}, err
		}
	}
	return user, tx.Commit()
}

// UserExists reports whether a user with this id exists.
func (s *Store) UserExists(ctx context.Context, id int64) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, "SELECT 1 FROM users WHERE id = ?", id).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// RecordLogin saves the user's last login time.
func (s *Store) RecordLogin(ctx context.Context, userID int64, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE users SET last_login_at = ? WHERE id = ?", now.UTC().Format(timestampLayout), userID)
	return err
}
