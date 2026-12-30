package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"pricefollower.local/internal/store"
)

// Account management (issue #277): change own password, temporary passwords, reset, end sessions
// and removal of users.

func authRequiredError() *Error {
	return &Error{Status: 401, Code: "AUTH_REQUIRED", Message: "Log in to continue."}
}

func userNotFoundError() *Error {
	return &Error{Status: 404, Code: "USER_NOT_FOUND", Message: "This user no longer exists."}
}

// validateNewPassword checks the new-password rules in their order; nil when they all pass.
func validateNewPassword(current, next, confirmation string) *Error {
	if err := validatePasswordLength(next); err != nil {
		return err
	}
	if next == current {
		return &Error{Status: 400, Code: "PASSWORD_UNCHANGED", Message: "The new password must be different from the current password."}
	}
	if next != confirmation {
		return &Error{Status: 400, Code: "PASSWORD_MISMATCH", Message: "The new passwords do not match."}
	}
	return nil
}

// newTemporaryPassword returns a generated temporary password: 24 characters of A-Z a-z 0-9 - _.
func newTemporaryPassword() (string, error) {
	return randomText(18)
}

// ChangePassword replaces the password of the session's account and ends its other sessions. The
// new-password rules come first and are not counted; a wrong current password counts as a failed
// login of the pair of client address and username.
func (s *Service) ChangePassword(ctx context.Context, client, token, current, next, confirmation string) error {
	user, found, err := s.SessionUser(ctx, token)
	if err != nil {
		return err
	}
	if !found {
		return authRequiredError()
	}
	if err := validateNewPassword(current, next, confirmation); err != nil {
		return err
	}
	key := loginKey{client: client, username: strings.ToLower(user.Username)}
	if err := s.lockedError(key, s.now()); err != nil {
		return err
	}
	// The upgrade hash is not needed: the password is replaced below.
	matches, _, err := s.checkPassword(ctx, user.PasswordHash, current)
	if err != nil {
		return err
	}
	if !matches {
		s.recordLoginFailure(key, s.now())
		return &Error{Status: 403, Code: "CURRENT_PASSWORD_INCORRECT", Message: "The current password is incorrect."}
	}
	s.clearFailures(key)
	hash, err := HashPassword(ctx, next)
	if err != nil {
		return err
	}
	err = s.store.ChangePassword(ctx, user.ID, tokenHash(token), hash, s.now())
	if errors.Is(err, store.ErrSessionEnded) {
		return authRequiredError()
	}
	return err
}

// AddUser adds a regular user with a generated temporary password, returned once.
func (s *Service) AddUser(ctx context.Context, username string) (store.User, string, error) {
	if !usernamePattern.MatchString(username) {
		return store.User{}, "", invalidUsernameError()
	}
	password, hash, err := s.temporaryPassword(ctx)
	if err != nil {
		return store.User{}, "", err
	}
	user, err := s.createdUser(s.store.CreateTemporaryUser(ctx, username, hash, s.now()))
	if err != nil {
		return store.User{}, "", err
	}
	return user, password, nil
}

// temporaryPassword generates a temporary password and its hash.
func (s *Service) temporaryPassword(ctx context.Context) (string, string, error) {
	password, err := newTemporaryPassword()
	if err != nil {
		return "", "", err
	}
	hash, err := HashPassword(ctx, password)
	if err != nil {
		return "", "", err
	}
	return password, hash, nil
}

// targetUser finds the regular user an administrator action names.
func (s *Service) targetUser(ctx context.Context, username string) (store.User, error) {
	if !usernamePattern.MatchString(username) {
		return store.User{}, userNotFoundError()
	}
	user, err := s.store.UserByUsername(ctx, username)
	if errors.Is(err, sql.ErrNoRows) {
		return store.User{}, userNotFoundError()
	}
	if err != nil {
		return store.User{}, err
	}
	if user.Role == "admin" {
		return store.User{}, &Error{Status: 403, Code: "ADMIN_ACCOUNT", Message: "The administrator account cannot be changed here."}
	}
	return user, nil
}

// ResetUserPassword gives the user a new temporary password, returned once, and ends their sessions.
func (s *Service) ResetUserPassword(ctx context.Context, username string) (store.User, string, error) {
	user, err := s.targetUser(ctx, username)
	if err != nil {
		return store.User{}, "", err
	}
	password, hash, err := s.temporaryPassword(ctx)
	if err != nil {
		return store.User{}, "", err
	}
	err = s.store.ResetPassword(ctx, user.ID, hash)
	if errors.Is(err, store.ErrUserNotFound) {
		return store.User{}, "", userNotFoundError()
	}
	if err != nil {
		return store.User{}, "", err
	}
	s.renewals.CancelOwner(user.ID)
	user.PasswordHash = hash
	user.TemporaryPassword = true
	return user, password, nil
}

// EndUserSessions ends every login session of the user and their session renewal.
func (s *Service) EndUserSessions(ctx context.Context, username string) error {
	user, err := s.targetUser(ctx, username)
	if err != nil {
		return err
	}
	if err := s.store.DeleteUserSessions(ctx, user.ID); err != nil {
		return err
	}
	s.renewals.CancelOwner(user.ID)
	return nil
}

// RemoveUser deletes the user with all their data; the only regular user cannot be removed.
func (s *Service) RemoveUser(ctx context.Context, username string) error {
	user, err := s.targetUser(ctx, username)
	if err != nil {
		return err
	}
	removed, err := s.store.RemoveUser(ctx, user.ID)
	switch {
	case errors.Is(err, store.ErrLastUser):
		return &Error{Status: 409, Code: "LAST_USER", Message: fmt.Sprintf("%s is the last user and cannot be removed. Add another user first.", removed.Username)}
	case errors.Is(err, store.ErrUserNotFound):
		return userNotFoundError()
	case err != nil:
		return err
	}
	s.renewals.CancelOwner(user.ID)
	return nil
}

// LogoutEverywhere ends every login session of the caller's regular account, the calling one included.
func (s *Service) LogoutEverywhere(ctx context.Context, token string) error {
	user, found, err := s.SessionUser(ctx, token)
	if err != nil {
		return err
	}
	if !found {
		return authRequiredError()
	}
	if user.Role == "admin" {
		return &Error{Status: 403, Code: "FORBIDDEN", Message: "You do not have access to this page."}
	}
	if err := s.store.DeleteUserSessions(ctx, user.ID); err != nil {
		return err
	}
	s.renewals.CancelOwner(user.ID)
	return nil
}
