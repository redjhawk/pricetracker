package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Account management (issue #277): change own password limits, temporary passwords, password rules.

const changedPassword = "changed horse battery"

var changeAnswers = map[string]struct {
	status  int
	message string
}{
	"CURRENT_PASSWORD_INCORRECT": {403, "The current password is incorrect."},
	"LOGIN_LOCKED":               {429, "Too many failed attempts. Wait one minute and try again."},
	"LOGIN_BUSY":                 {429, "Too many login attempts are being checked. Try again in a moment."},
}

// accountSession logs username in from a client of its own and returns the token.
func accountSession(t *testing.T, service *Service, username, password string) string {
	t.Helper()
	token, _, err := service.Login(context.Background(), "203.0.113.200", username, password)
	if err != nil {
		t.Fatalf("login %s: %v", username, err)
	}
	return token
}

func expectChangeError(t *testing.T, err error, code, what string) {
	t.Helper()
	want := changeAnswers[code]
	var typed *Error
	if !errors.As(err, &typed) || typed.Code != code || typed.Status != want.status || typed.Message != want.message {
		t.Fatalf("%s: want %d %s %q, got %#v", what, want.status, code, want.message, err)
	}
}

// failChanges sends count changes with a wrong current password from client.
func failChanges(t *testing.T, service *Service, client, token string, count int) {
	t.Helper()
	for attempt := 1; attempt <= count; attempt++ {
		err := service.ChangePassword(context.Background(), client, token, wrongPassword, changedPassword, changedPassword)
		expectChangeError(t, err, "CURRENT_PASSWORD_INCORRECT", fmt.Sprintf("wrong current password %d", attempt))
	}
}

func TestAccountManagement_TC005_FailedChangesAndLoginsAddUpToTheLock(t *testing.T) {
	service, _ := newLimitService(t)
	token := accountSession(t, service, "alice", rightPassword)
	failChanges(t, service, clientA, token, 3)
	failLogins(t, service, clientA, "alice", 2)
	expectLoginError(t, service, clientA, "alice", rightPassword, "LOGIN_LOCKED", "login after 3 failed changes and 2 failed logins")
}

func TestAccountManagement_TC005_LockedChangeIsRefusedWithoutACheck(t *testing.T) {
	service, _ := newLimitService(t)
	token := accountSession(t, service, "alice", rightPassword)
	failChanges(t, service, clientA, token, 3)
	failLogins(t, service, clientA, "alice", 2)
	checked := false
	service.beforePasswordCheck = func(context.Context) { checked = true }
	err := service.ChangePassword(context.Background(), clientA, token, rightPassword, changedPassword, changedPassword)
	expectChangeError(t, err, "LOGIN_LOCKED", "change with the right password while locked")
	if checked {
		t.Fatal("the locked change ran a password check")
	}
}

func TestAccountManagement_TC005_LockIsPerClientAddressAndEnds(t *testing.T) {
	service, clock := newLimitService(t)
	token := accountSession(t, service, "alice", rightPassword)
	failChanges(t, service, clientA, token, 3)
	failLogins(t, service, clientA, "alice", 2)
	expectLogin(t, service, clientB, "alice", rightPassword, "alice from another address")
	expectLogin(t, service, clientA, "bob", rightPassword, "bob from the same address")
	clock.Set(limitStart.Add(2 * time.Minute))
	if err := service.ChangePassword(context.Background(), clientA, token, rightPassword, changedPassword, changedPassword); err != nil {
		t.Fatalf("change after the lock ended: %v", err)
	}
}

func TestAccountManagement_TC006_SuccessfulChangeRestartsTheCount(t *testing.T) {
	service, _ := newLimitService(t)
	token := accountSession(t, service, "alice", rightPassword)
	failChanges(t, service, clientA, token, 4)
	if err := service.ChangePassword(context.Background(), clientA, token, rightPassword, changedPassword, changedPassword); err != nil {
		t.Fatalf("successful change: %v", err)
	}
	failLogins(t, service, clientA, "alice", 4)
	expectLogin(t, service, clientA, "alice", changedPassword, "login after 4 failures following a successful change")
}

func TestAccountManagement_TC007_BusyChangeIsRefusedAtOnceAndNotCounted(t *testing.T) {
	service, _ := newLimitService(t)
	token := accountSession(t, service, "alice", rightPassword)
	hold := newCheckHold(t, service)
	held := hold.holdRunning(t, clientB, "bob", rightPassword)
	var waiting []<-chan loginResult
	for index := 0; index < maxWaitingLoginChecks; index++ {
		waiting = append(waiting, hold.start(context.Background(), fmt.Sprintf("198.51.100.%d", 50+index), "bob", rightPassword))
	}
	waitForWaiting(t, maxWaitingLoginChecks)
	changed := make(chan error, 1)
	hold.run(func() {
		changed <- service.ChangePassword(context.Background(), clientA, token, rightPassword, changedPassword, changedPassword)
	})
	select {
	case err := <-changed:
		expectChangeError(t, err, "LOGIN_BUSY", "change with the maximum checks waiting")
	case <-time.After(2 * time.Second):
		t.Fatal("the busy change did not answer while the password checks are held")
	}
	hold.Release()
	for _, results := range append([]<-chan loginResult{held}, waiting...) {
		<-results
	}
	// Not counted: 4 more failures leave the pair unlocked.
	failLogins(t, service, clientA, "alice", 4)
	expectLogin(t, service, clientA, "alice", rightPassword, "login after the busy change and 4 failures")
}

func TestAccountManagement_TC013_AdminPasswordCommandEndsSessionsAndForcesNoChange(t *testing.T) {
	service, _ := newSessionService(t)
	ctx := context.Background()
	first, _, err := service.ResetAdminPassword(ctx)
	if err != nil {
		t.Fatal(err)
	}
	token := accountSession(t, service, "admin", first)
	if err := service.ChangePassword(ctx, clientA, token, first, changedPassword, changedPassword); err != nil {
		t.Fatalf("admin changes their password: %v", err)
	}
	second, _, err := service.ResetAdminPassword(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if second == "" || second == first {
		t.Fatalf("the command printed %q, want a new generated password", second)
	}
	if _, found, err := service.SessionUser(ctx, token); err != nil || found {
		t.Fatalf("admin session after the command: found %v, error %v; want ended", found, err)
	}
	_, user, err := service.Login(ctx, clientA, "admin", second)
	if err != nil || user.TemporaryPassword {
		t.Fatalf("admin login with the printed password: user %+v error %v; want no forced change", user, err)
	}
}

// TC-026: temporary passwords are long, use safe characters and do not repeat.
func TestAccountManagement_TC026_TemporaryPasswordsAreLongRandomAndSafe(t *testing.T) {
	allowed := regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	seen := map[string]bool{}
	for index := 0; index < 1000; index++ {
		password, err := newTemporaryPassword()
		if err != nil {
			t.Fatalf("generation %d: %v", index, err)
		}
		if len(password) < 12 || !allowed.MatchString(password) {
			t.Fatalf("generation %d: %q, want at least 12 characters of A-Z a-z 0-9 - _", index, password)
		}
		if seen[password] {
			t.Fatalf("generation %d: %q was generated twice", index, password)
		}
		seen[password] = true
	}
}

func TestAccountManagement_TC027_NewPasswordRules(t *testing.T) {
	const current = "current password 1"
	cases := []struct {
		name, next, confirmation, code, message string
	}{
		{"11 characters", "elevenchars", "elevenchars", "PASSWORD_TOO_SHORT", "The password must have at least 12 characters."},
		{"12 characters", "twelve chars", "twelve chars", "", ""},
		{"256 characters", strings.Repeat("a", 256), strings.Repeat("a", 256), "", ""},
		{"257 characters", strings.Repeat("a", 257), strings.Repeat("a", 257), "PASSWORD_TOO_LONG", "The password must have at most 256 characters."},
		{"equal to the current one", current, current, "PASSWORD_UNCHANGED", "The new password must be different from the current password."},
		{"mismatched confirmation", "new password 12", "new password 13", "PASSWORD_MISMATCH", "The new passwords do not match."},
		{"11 multi-byte characters", "ééééééééééé", "ééééééééééé", "PASSWORD_TOO_SHORT", "The password must have at least 12 characters."},
		{"12 multi-byte characters", "éééééééééééé", "éééééééééééé", "", ""},
		{"short and mismatched: length first", "short", "other", "PASSWORD_TOO_SHORT", "The password must have at least 12 characters."},
		{"unchanged and mismatched: unchanged first", current, "other password 1", "PASSWORD_UNCHANGED", "The new password must be different from the current password."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := validateNewPassword(current, tc.next, tc.confirmation)
			if tc.code == "" {
				if got != nil {
					t.Fatalf("got %+v, want no error", got)
				}
				return
			}
			if got == nil || got.Status != 400 || got.Code != tc.code || got.Message != tc.message {
				t.Fatalf("got %+v, want 400 %s %q", got, tc.code, tc.message)
			}
		})
	}
}
