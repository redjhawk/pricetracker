package service

import (
	"context"
	"errors"
	"os"

	"pricefollower.local/internal/amazon"
	"pricefollower.local/internal/renewal"
)

// newRenewalManager builds the manager of the LeBoncoin session renewals (issue #419).
func (s *Service) newRenewalManager(options Options) *renewal.Manager {
	driver := options.RenewalDriver
	if driver == nil {
		driver = renewal.ChromeDriver{Executable: amazon.FindBrowser, NoSandbox: os.Getenv(browserNoSandboxVariable) == "true", Origin: options.RenewalOrigin}
	}
	return renewal.NewManager(driver, s.saveRenewedSession, options.RenewalTiming)
}

// saveRenewedSession stores a renewed session as the owner's, whatever its stored revision. It starts no
// price check and never touches the Claude token.
func (s *Service) saveRenewedSession(ctx context.Context, owner int64, value string) error {
	_, err := s.store.ReplaceLeboncoinSession(ctx, owner, value, s.now())
	return err
}

// StartRenewal starts a renewal of the request owner's session when Settings offers it (FR-LBC-REN-001).
func (s *Service) StartRenewal(ctx context.Context, viewport renewal.Viewport) (renewal.Status, error) {
	owner := ownerFrom(ctx)
	session, err := s.store.LeboncoinSession(ctx, owner)
	if err != nil {
		return renewal.Status{}, err
	}
	if !renewalOffered(session.Status, session.LastAttempt != nil && (session.LastAttempt.Outcome == "rejected" || session.LastAttempt.Outcome == "failed")) {
		return renewal.Status{}, &Error{Status: 409, Code: "RENEWAL_NOT_OFFERED",
			Message: "A renewal is only offered when the saved LeBoncoin session was rejected, failed, expired or was revoked."}
	}
	return s.renewals.Start(owner, viewport), nil
}

// renewalOffered is the condition of the Settings warning: expired, revoked, or active with a rejected
// or failed last attempt.
func renewalOffered(status string, lastAttemptFailed bool) bool {
	return status == "expired" || status == "revoked" || (status == "active" && lastAttemptFailed)
}

// Renewal returns the owner's renewal (a heartbeat).
func (s *Service) Renewal(ctx context.Context, id string) (renewal.Status, error) {
	status, err := s.renewals.Status(ownerFrom(ctx), id)
	return status, renewalError(err, "")
}

// RenewalFrame returns the latest frame of the owner's running renewal (a heartbeat).
func (s *Service) RenewalFrame(ctx context.Context, id string) ([]byte, error) {
	frame, err := s.renewals.Frame(ownerFrom(ctx), id)
	return frame, renewalError(err, "The renewal has no frame.")
}

// SendRenewalInput relays validated input events to the owner's running renewal (a heartbeat).
func (s *Service) SendRenewalInput(ctx context.Context, id string, events []renewal.InputEvent) error {
	return renewalError(s.renewals.Input(ownerFrom(ctx), id, events), "The renewal is not running.")
}

// CancelRenewal ends the owner's renewal without saving.
func (s *Service) CancelRenewal(ctx context.Context, id string) error {
	return renewalError(s.renewals.Cancel(ownerFrom(ctx), id), "")
}

// renewalError maps the renewal package errors to API errors; notRunning is the message of 409.
func renewalError(err error, notRunning string) error {
	switch {
	case errors.Is(err, renewal.ErrNotFound):
		return &Error{Status: 404, Code: "RENEWAL_NOT_FOUND", Message: "The renewal was not found."}
	case errors.Is(err, renewal.ErrNotRunning):
		return &Error{Status: 409, Code: "RENEWAL_NOT_RUNNING", Message: notRunning}
	}
	return err
}
