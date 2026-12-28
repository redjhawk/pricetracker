package service

import (
	"context"
	"errors"
)

// Account management (issue #277). Stubs for the tests stage; the behaviour is implemented later.

var errNotImplemented = errors.New("not implemented")

// validateNewPassword checks the new-password rules in their order; nil when they all pass.
func validateNewPassword(current, next, confirmation string) *Error {
	return nil
}

// newTemporaryPassword returns a generated temporary password.
func newTemporaryPassword() (string, error) {
	return "", errNotImplemented
}

// ChangePassword replaces the password of the session's account and ends its other sessions.
func (s *Service) ChangePassword(ctx context.Context, client, token, current, next, confirmation string) error {
	return errNotImplemented
}
