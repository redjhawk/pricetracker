package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pricefollower.local/internal/store"
)

// Account management (issue #277): change own password, forced change of a temporary password,
// log out everywhere and the end of login sessions.

const (
	accountOldPassword   = "old-password-123"
	accountNewPassword   = "new-password-456"
	passwordPath         = "/api/v1/auth/password"
	logoutAllPath        = "/api/v1/auth/logout-all"
	adminUsersPath       = "/api/v1/admin/users"
	loggedOutMessage     = "Log in to continue."
	wrongLoginMessage    = "Incorrect username or password."
	tooShortMessage      = "The password must have at least 12 characters."
	tooLongMessage       = "The password must have at most 256 characters."
	unchangedMessage     = "The new password must be different from the current password."
	mismatchMessage      = "The new passwords do not match."
	currentWrongMessage  = "The current password is incorrect."
	changeNeededMessage  = "Choose your own password to continue."
	userMissingMessage   = "This user no longer exists."
	adminAccountMessage  = "The administrator account cannot be changed here."
	forbiddenPageMessage = "You do not have access to this page."
)

// accountServer is a server with the admin account and an admin login session.
type accountServer struct {
	*Server
	database      *store.Store
	adminPassword string
	admin         string
}

func newAccountServer(t *testing.T) *accountServer {
	t.Helper()
	server, database := newSettingsServer(t)
	adminPassword, _, err := server.service.ResetAdminPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return &accountServer{Server: server, database: database, adminPassword: adminPassword, admin: login(t, server, "admin", adminPassword)}
}

// seedUser creates a regular user with a chosen (not temporary) password.
func seedUser(t *testing.T, server *accountServer, username, password string) store.User {
	t.Helper()
	user, err := server.service.CreateUser(context.Background(), username, password)
	if err != nil {
		t.Fatalf("create %s: %v", username, err)
	}
	return user
}

func changeBody(current, next, confirmation string) string {
	data, _ := json.Marshal(map[string]string{"currentPassword": current, "newPassword": next, "newPasswordConfirmation": confirmation})
	return string(data)
}

func changePassword(t *testing.T, server *accountServer, token, current, next, confirmation string) *httptest.ResponseRecorder {
	t.Helper()
	return request(t, server.Server, http.MethodPost, passwordPath, changeBody(current, next, confirmation), token)
}

func expectChanged(t *testing.T, recorder *httptest.ResponseRecorder, what string) {
	t.Helper()
	expectStatus(t, recorder, http.StatusNoContent, what)
}

func loginAnswer(t *testing.T, server *accountServer, username, password string) *httptest.ResponseRecorder {
	t.Helper()
	return request(t, server.Server, http.MethodPost, "/api/v1/auth/login", `{"username":"`+username+`","password":"`+password+`"}`, "")
}

func expectWrongLogin(t *testing.T, server *accountServer, username, password, what string) {
	t.Helper()
	recorder := loginAnswer(t, server, username, password)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("%s: login status %d, want 401: %s", what, recorder.Code, recorder.Body.String())
	}
	assertError(t, recorder, http.StatusUnauthorized, "INVALID_CREDENTIALS", wrongLoginMessage)
}

// loginUser decodes the user object of a successful login.
func loginUser(t *testing.T, server *accountServer, username, password string) (string, map[string]any) {
	t.Helper()
	recorder := loginAnswer(t, server, username, password)
	if recorder.Code != http.StatusOK {
		t.Fatalf("login %s: %d %s", username, recorder.Code, recorder.Body.String())
	}
	var body struct{ User map[string]any }
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	token := ""
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == sessionCookie {
			token = cookie.Value
		}
	}
	return token, body.User
}

// expectSessionEnded checks that a login session gets the answer of a logged-out person.
func expectSessionEnded(t *testing.T, server *accountServer, token, path, what string) {
	t.Helper()
	recorder := request(t, server.Server, http.MethodGet, path, "", token)
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("%s: GET %s status %d, want 401: %s", what, path, recorder.Code, recorder.Body.String())
	}
	assertError(t, recorder, http.StatusUnauthorized, "AUTH_REQUIRED", loggedOutMessage)
}

func expectItemsOK(t *testing.T, server *accountServer, token, what string) {
	t.Helper()
	expectStatus(t, request(t, server.Server, http.MethodGet, "/api/v1/items", "", token), http.StatusOK, what)
}

func expectAdminOK(t *testing.T, server *accountServer, token, what string) {
	t.Helper()
	expectStatus(t, request(t, server.Server, http.MethodGet, adminUsersPath, "", token), http.StatusOK, what)
}

// sessionUserObject answers the user object of GET /api/v1/auth/session (nil for user null).
func sessionUserObject(t *testing.T, server *accountServer, token string) map[string]any {
	t.Helper()
	recorder := request(t, server.Server, http.MethodGet, "/api/v1/auth/session", "", token)
	var body struct{ User map[string]any }
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &body) != nil {
		t.Fatalf("session: %d %s", recorder.Code, recorder.Body.String())
	}
	return body.User
}

// addUser adds username through the administrator API and returns the temporary password.
func addUser(t *testing.T, server *accountServer, username string) string {
	t.Helper()
	recorder := request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"`+username+`"}`, server.admin)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("add %s: %d %s", username, recorder.Code, recorder.Body.String())
	}
	var body struct{ TemporaryPassword string }
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil || body.TemporaryPassword == "" {
		t.Fatalf("add %s: no temporary password in %s", username, recorder.Body.String())
	}
	return body.TemporaryPassword
}

func TestAccountPassword_TC001_ChangeEndsTheOtherSessionsOfAUser(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	sessionA := login(t, server.Server, "alice", accountOldPassword)
	sessionB := login(t, server.Server, "alice", accountOldPassword)
	expectChanged(t, changePassword(t, server, sessionA, accountOldPassword, accountNewPassword, accountNewPassword), "change")
	t.Run("old password refused", func(t *testing.T) { expectWrongLogin(t, server, "alice", accountOldPassword, "old password") })
	t.Run("new password accepted", func(t *testing.T) { login(t, server.Server, "alice", accountNewPassword) })
	t.Run("calling session kept", func(t *testing.T) { expectItemsOK(t, server, sessionA, "session A") })
	t.Run("other session ended", func(t *testing.T) { expectSessionEnded(t, server, sessionB, "/api/v1/items", "session B") })
}

func TestAccountPassword_TC001_AdministratorChangesTheirPassword(t *testing.T) {
	server := newAccountServer(t)
	other := login(t, server.Server, "admin", server.adminPassword)
	expectChanged(t, changePassword(t, server, server.admin, server.adminPassword, accountNewPassword, accountNewPassword), "admin change")
	expectWrongLogin(t, server, "admin", server.adminPassword, "admin old password")
	login(t, server.Server, "admin", accountNewPassword)
	expectAdminOK(t, server, server.admin, "calling admin session")
	expectSessionEnded(t, server, other, adminUsersPath, "other admin session")
}

func TestAccountPassword_TC002_RefusedNewPasswords(t *testing.T) {
	cases := []struct {
		name, current, next, confirmation, code, message string
	}{
		{"11 characters", accountOldPassword, "elevenchars", "elevenchars", "PASSWORD_TOO_SHORT", tooShortMessage},
		{"257 characters", accountOldPassword, strings.Repeat("b", 257), strings.Repeat("b", 257), "PASSWORD_TOO_LONG", tooLongMessage},
		{"equal to the current one", accountOldPassword, accountOldPassword, accountOldPassword, "PASSWORD_UNCHANGED", unchangedMessage},
		{"two different confirmations", accountOldPassword, accountNewPassword, "new-password-789", "PASSWORD_MISMATCH", mismatchMessage},
		{"rules before the current password", "wrong current password", "elevenchars", "elevenchars", "PASSWORD_TOO_SHORT", tooShortMessage},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := newAccountServer(t)
			seedUser(t, server, "alice", accountOldPassword)
			sessionA := login(t, server.Server, "alice", accountOldPassword)
			sessionB := login(t, server.Server, "alice", accountOldPassword)
			assertError(t, changePassword(t, server, sessionA, tc.current, tc.next, tc.confirmation), http.StatusBadRequest, tc.code, tc.message)
			expectItemsOK(t, server, sessionB, "other session after the refusal")
			login(t, server.Server, "alice", accountOldPassword)
		})
	}
}

func TestAccountPassword_TC002_BoundaryLengthsAccepted(t *testing.T) {
	for _, next := range []string{"twelve chars", strings.Repeat("c", 256)} {
		t.Run(fmt.Sprintf("%d characters", len(next)), func(t *testing.T) {
			server := newAccountServer(t)
			seedUser(t, server, "alice", accountOldPassword)
			session := login(t, server.Server, "alice", accountOldPassword)
			expectChanged(t, changePassword(t, server, session, accountOldPassword, next, next), "change")
			login(t, server.Server, "alice", next)
		})
	}
}

func TestAccountPassword_TC003_RuleRefusalsAreNotCounted(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	session := login(t, server.Server, "alice", accountOldPassword)
	for attempt := 1; attempt <= 5; attempt++ {
		assertError(t, changePassword(t, server, session, "wrong current password", "short", "short"), http.StatusBadRequest, "PASSWORD_TOO_SHORT", tooShortMessage)
	}
	// request() sends every request from the same client address.
	expectHTTPLogin(t, loginAnswer(t, server, "alice", accountOldPassword), "login after 5 refused changes")
}

func TestAccountPassword_TC004_WrongCurrentPasswordChangesNothing(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	sessionA := login(t, server.Server, "alice", accountOldPassword)
	sessionB := login(t, server.Server, "alice", accountOldPassword)
	recorder := changePassword(t, server, sessionA, "wrong current password", accountNewPassword, accountNewPassword)
	assertError(t, recorder, http.StatusForbidden, "CURRENT_PASSWORD_INCORRECT", currentWrongMessage)
	expectItemsOK(t, server, sessionA, "calling session")
	expectItemsOK(t, server, sessionB, "other session")
	login(t, server.Server, "alice", accountOldPassword)
	expectWrongLogin(t, server, "alice", accountNewPassword, "refused new password")
}

func TestAccountPassword_TC008_ChangeWithoutAValidSession(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	ended := login(t, server.Server, "alice", accountOldPassword)
	expectStatus(t, request(t, server.Server, http.MethodPost, "/api/v1/auth/logout", "", ended), http.StatusNoContent, "logout")
	for name, token := range map[string]string{"ended session": ended, "no cookie": ""} {
		t.Run(name, func(t *testing.T) {
			recorder := changePassword(t, server, token, accountOldPassword, accountNewPassword, accountNewPassword)
			assertError(t, recorder, http.StatusUnauthorized, "AUTH_REQUIRED", loggedOutMessage)
		})
	}
	login(t, server.Server, "alice", accountOldPassword)
}

func TestAccountPassword_TC010_TemporaryPasswordAllowsOnlyAuthEndpoints(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "bob", accountOldPassword)
	insertGoalItem(t, server.database, "bob-item", "Office", seedUserID(t, server, "bob"))
	temporary := addUser(t, server, "alice")
	token, user := loginUser(t, server, "alice", temporary)
	if user["mustChangePassword"] != true {
		t.Fatalf("login user %v, want mustChangePassword true", user)
	}
	for _, path := range []string{"/api/v1/items", "/api/v1/items/bob-item", "/api/v1/settings", "/api/v1/purchase-goals", adminUsersPath} {
		t.Run("GET "+path, func(t *testing.T) {
			assertError(t, request(t, server.Server, http.MethodGet, path, "", token), http.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", changeNeededMessage)
		})
	}
	t.Run("POST /api/v1/items", func(t *testing.T) {
		recorder := request(t, server.Server, http.MethodPost, "/api/v1/items", `{"url":"https://www.leboncoin.fr/ad/x/123"}`, token)
		assertError(t, recorder, http.StatusForbidden, "PASSWORD_CHANGE_REQUIRED", changeNeededMessage)
	})
	t.Run("session reports the state", func(t *testing.T) {
		if got := sessionUserObject(t, server, token); got["mustChangePassword"] != true || got["username"] != "alice" {
			t.Fatalf("session user %v, want alice with mustChangePassword true", got)
		}
	})
	t.Run("logout works", func(t *testing.T) {
		expectStatus(t, request(t, server.Server, http.MethodPost, "/api/v1/auth/logout", "", token), http.StatusNoContent, "logout")
		if got := sessionUserObject(t, server, token); got != nil {
			t.Fatalf("session user after logout %v, want null", got)
		}
	})
}

func seedUserID(t *testing.T, server *accountServer, username string) int64 {
	t.Helper()
	user, err := server.database.UserByUsername(context.Background(), username)
	if err != nil {
		t.Fatal(err)
	}
	return user.ID
}

func TestAccountPassword_TC011_ChoosingOwnPasswordLiftsTheTemporaryState(t *testing.T) {
	server := newAccountServer(t)
	temporary := addUser(t, server, "alice")
	sessionA, _ := loginUser(t, server, "alice", temporary)
	sessionB, _ := loginUser(t, server, "alice", temporary)
	assertError(t, changePassword(t, server, sessionA, temporary, temporary, temporary), http.StatusBadRequest, "PASSWORD_UNCHANGED", unchangedMessage)
	expectChanged(t, changePassword(t, server, sessionA, temporary, accountNewPassword, accountNewPassword), "change from the temporary password")
	t.Run("items allowed", func(t *testing.T) { expectItemsOK(t, server, sessionA, "calling session") })
	t.Run("other session ended", func(t *testing.T) { expectSessionEnded(t, server, sessionB, "/api/v1/items", "session B") })
	t.Run("next login not forced", func(t *testing.T) {
		if _, user := loginUser(t, server, "alice", accountNewPassword); user["mustChangePassword"] != false {
			t.Fatalf("login user %v, want mustChangePassword false", user)
		}
	})
	t.Run("temporary password refused", func(t *testing.T) { expectWrongLogin(t, server, "alice", temporary, "temporary password") })
}

func TestAccountPassword_TC011_WrongCurrentTemporaryPasswordIsCounted(t *testing.T) {
	server := newAccountServer(t)
	temporary := addUser(t, server, "alice")
	session, _ := loginUser(t, server, "alice", temporary)
	for attempt := 1; attempt <= 5; attempt++ {
		assertError(t, changePassword(t, server, session, "wrong current password", accountNewPassword, accountNewPassword), http.StatusForbidden, "CURRENT_PASSWORD_INCORRECT", currentWrongMessage)
	}
	expectHTTPLocked(t, loginAnswer(t, server, "alice", temporary), "login after 5 wrong current passwords")
}

func TestAccountPassword_TC017_LogOutEverywhereEndsEverySession(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	sessionA := login(t, server.Server, "alice", accountOldPassword)
	sessionB := login(t, server.Server, "alice", accountOldPassword)
	recorder := request(t, server.Server, http.MethodPost, logoutAllPath, "", sessionA)
	expectStatus(t, recorder, http.StatusNoContent, "log out everywhere")
	t.Run("cookie cleared", func(t *testing.T) {
		if cookies := recorder.Result().Cookies(); len(cookies) != 1 || cookies[0].Name != sessionCookie || cookies[0].MaxAge != -1 {
			t.Fatalf("cookies %v, want the session cookie cleared", cookies)
		}
	})
	t.Run("calling session ended", func(t *testing.T) { expectSessionEnded(t, server, sessionA, "/api/v1/items", "session A") })
	t.Run("other session ended", func(t *testing.T) { expectSessionEnded(t, server, sessionB, "/api/v1/items", "session B") })
	t.Run("password kept", func(t *testing.T) { login(t, server.Server, "alice", accountOldPassword) })
}

func TestAccountPassword_TC017_AdministratorIsRefusedLogOutEverywhere(t *testing.T) {
	server := newAccountServer(t)
	recorder := request(t, server.Server, http.MethodPost, logoutAllPath, "", server.admin)
	assertError(t, recorder, http.StatusForbidden, "FORBIDDEN", forbiddenPageMessage)
	expectAdminOK(t, server, server.admin, "admin session after the refusal")
}

// TC-025: login, its messages, the 30-day session, logout, the modes and the username rules are
// unchanged (the existing tests of those also run unchanged).
func TestAccountPassword_TC025_LoginLogoutAndModesUnchanged(t *testing.T) {
	server := newAccountServer(t)
	expectItemsOK(t, server, "", "open mode without login")
	if _, err := server.service.CreateUser(context.Background(), "al", accountOldPassword); err == nil {
		t.Fatal("the username al was accepted")
	}
	seedUser(t, server, "alice", accountOldPassword)
	expectSessionEnded(t, server, "", "/api/v1/items", "protected mode without login")
	expectWrongLogin(t, server, "alice", "wrong password 1", "wrong password")
	session := login(t, server.Server, "ALICE", accountOldPassword) // checks the 30-day HttpOnly cookie
	expectItemsOK(t, server, session, "logged in")
	if user := sessionUserObject(t, server, session); user["username"] != "alice" || user["role"] != "user" || user["mustChangePassword"] != false {
		t.Fatalf("session user %v, want alice, role user, mustChangePassword false", user)
	}
	expectStatus(t, request(t, server.Server, http.MethodPost, "/api/v1/auth/logout", "", session), http.StatusNoContent, "logout")
	expectSessionEnded(t, server, session, "/api/v1/items", "after logout")
}

// TC-023: every way a session ends gives the same 401 as a logged-out person.
func TestAccountPassword_TC023_EveryEndingCauseLooksLikeALoggedOutPerson(t *testing.T) {
	causes := map[string]func(t *testing.T, server *accountServer, calling string){
		"password change": func(t *testing.T, server *accountServer, calling string) {
			expectChanged(t, changePassword(t, server, calling, accountOldPassword, accountNewPassword, accountNewPassword), "change")
		},
		"reset": func(t *testing.T, server *accountServer, _ string) {
			expectStatus(t, request(t, server.Server, http.MethodPost, adminUsersPath+"/alice/reset-password", "", server.admin), http.StatusOK, "reset")
		},
		"end sessions": func(t *testing.T, server *accountServer, _ string) {
			expectStatus(t, request(t, server.Server, http.MethodPost, adminUsersPath+"/alice/end-sessions", "", server.admin), http.StatusNoContent, "end sessions")
		},
		"log out everywhere": func(t *testing.T, server *accountServer, calling string) {
			expectStatus(t, request(t, server.Server, http.MethodPost, logoutAllPath, "", calling), http.StatusNoContent, "log out everywhere")
		},
		"removal": func(t *testing.T, server *accountServer, _ string) {
			expectStatus(t, request(t, server.Server, http.MethodDelete, adminUsersPath+"/alice", "", server.admin), http.StatusNoContent, "removal")
		},
	}
	for name, cause := range causes {
		t.Run(name, func(t *testing.T) {
			server := newAccountServer(t)
			seedUser(t, server, "alice", accountOldPassword)
			seedUser(t, server, "bob", accountOldPassword)
			calling := login(t, server.Server, "alice", accountOldPassword)
			ended := login(t, server.Server, "alice", accountOldPassword)
			cause(t, server, calling)
			expectSessionEnded(t, server, ended, "/api/v1/items", "items")
			expectSessionEnded(t, server, ended, "/api/v1/settings", "settings")
			if user := sessionUserObject(t, server, ended); user != nil {
				t.Fatalf("session user %v, want null", user)
			}
		})
	}
}
