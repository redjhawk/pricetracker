package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"pricefollower.local/internal/model"
	"pricefollower.local/internal/store"
)

// Account management (issue #277): administrator actions on users.

// listRows answers the rows of GET /api/v1/admin/users as raw JSON objects.
func listRows(t *testing.T, server *accountServer) []map[string]json.RawMessage {
	t.Helper()
	recorder := request(t, server.Server, http.MethodGet, adminUsersPath, "", server.admin)
	var body struct {
		Users []map[string]json.RawMessage `json:"users"`
	}
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &body) != nil {
		t.Fatalf("list users: %d %s", recorder.Code, recorder.Body.String())
	}
	return body.Users
}

// listedUsers answers username -> mustChangePassword of the administrator's list.
func listedUsers(t *testing.T, server *accountServer) map[string]bool {
	t.Helper()
	users := map[string]bool{}
	for _, row := range listRows(t, server) {
		var username string
		var temporary bool
		if json.Unmarshal(row["username"], &username) != nil || json.Unmarshal(row["mustChangePassword"], &temporary) != nil {
			t.Fatalf("list row %v", row)
		}
		users[username] = temporary
	}
	return users
}

type temporaryAnswer struct {
	User struct {
		Username           string     `json:"username"`
		LastLoginAt        *time.Time `json:"lastLoginAt"`
		MustChangePassword bool       `json:"mustChangePassword"`
	} `json:"user"`
	TemporaryPassword string `json:"temporaryPassword"`
}

func decodeTemporary(t *testing.T, recorder *httptest.ResponseRecorder, status int, what string) temporaryAnswer {
	t.Helper()
	expectStatus(t, recorder, status, what)
	var answer temporaryAnswer
	if err := json.Unmarshal(recorder.Body.Bytes(), &answer); err != nil {
		t.Fatalf("%s: body %s: %v", what, recorder.Body.String(), err)
	}
	return answer
}

func adminAction(t *testing.T, server *accountServer, method, username, action, token string) *httptest.ResponseRecorder {
	t.Helper()
	path := adminUsersPath + "/" + username
	if action != "" {
		path += "/" + action
	}
	return request(t, server.Server, method, path, "", token)
}

func resetPassword(t *testing.T, server *accountServer, username string) *httptest.ResponseRecorder {
	t.Helper()
	return adminAction(t, server, http.MethodPost, username, "reset-password", server.admin)
}

func endSessions(t *testing.T, server *accountServer, username string) *httptest.ResponseRecorder {
	t.Helper()
	return adminAction(t, server, http.MethodPost, username, "end-sessions", server.admin)
}

func removeUser(t *testing.T, server *accountServer, username string) *httptest.ResponseRecorder {
	t.Helper()
	return adminAction(t, server, http.MethodDelete, username, "", server.admin)
}

func accountSettings(t *testing.T, server *accountServer, token string) string {
	t.Helper()
	recorder := request(t, server.Server, http.MethodGet, settingsPath, "", token)
	expectStatus(t, recorder, http.StatusOK, "settings")
	return recorder.Body.String()
}

func saveOwnerToken(t *testing.T, database *store.Store, owner int64, value string) {
	t.Helper()
	if _, _, err := database.SaveSettings(context.Background(), owner, nil, &store.TokenChange{Value: &value}, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestAccountAdmin_TC009_AddUserGeneratesATemporaryPasswordShownOnce(t *testing.T) {
	server := newAccountServer(t)
	answer := decodeTemporary(t, request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"alice"}`, server.admin), http.StatusCreated, "add alice")
	t.Run("answer", func(t *testing.T) {
		if answer.User.Username != "alice" || answer.User.LastLoginAt != nil || !answer.User.MustChangePassword || len([]rune(answer.TemporaryPassword)) < 12 {
			t.Fatalf("answer %+v, want alice, no last login, mustChangePassword and a password of at least 12 characters", answer)
		}
	})
	t.Run("login with the temporary password", func(t *testing.T) { login(t, server.Server, "alice", answer.TemporaryPassword) })
	t.Run("list never carries it", func(t *testing.T) {
		recorder := request(t, server.Server, http.MethodGet, adminUsersPath, "", server.admin)
		if strings.Contains(recorder.Body.String(), answer.TemporaryPassword) || strings.Contains(recorder.Body.String(), `"password"`) {
			t.Fatalf("list %s carries a password", recorder.Body.String())
		}
	})
	t.Run("next add gets a different password", func(t *testing.T) {
		if other := addUser(t, server, "bob"); other == answer.TemporaryPassword {
			t.Fatalf("bob got alice's temporary password %q", other)
		}
	})
}

func TestAccountAdmin_TC009_ASentPasswordIsIgnored(t *testing.T) {
	server := newAccountServer(t)
	answer := decodeTemporary(t, request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"carol","password":"long enough pw"}`, server.admin), http.StatusCreated, "add carol with a password")
	if answer.TemporaryPassword == "" || answer.TemporaryPassword == "long enough pw" {
		t.Fatalf("temporary password %q, want a generated one", answer.TemporaryPassword)
	}
	expectWrongLogin(t, server, "carol", "long enough pw", "sent password")
}

func TestAccountAdmin_TC009_UsernameRulesUnchanged(t *testing.T) {
	server := newAccountServer(t)
	addUser(t, server, "alice")
	assertError(t, request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"al"}`, server.admin), http.StatusBadRequest, "INVALID_USERNAME", "Use 3 to 32 letters, digits, dots, dashes or underscores.")
	assertError(t, request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"ALICE"}`, server.admin), http.StatusConflict, "USERNAME_TAKEN", "This username is already used.")
	assertError(t, request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"Admin"}`, server.admin), http.StatusConflict, "USERNAME_TAKEN", "This username is already used.")
}

func TestAccountAdmin_TC009_FirstAddedUserInheritsOpenModeData(t *testing.T) {
	server := newAccountServer(t)
	insertGoalItem(t, server.database, "open-item", "Office", 0)
	temporary := addUser(t, server, "alice")
	expectStatus(t, request(t, server.Server, http.MethodGet, "/api/v1/items", "", ""), http.StatusUnauthorized, "open mode ended")
	token, _ := loginUser(t, server, "alice", temporary)
	expectChanged(t, changePassword(t, server, token, temporary, accountNewPassword, accountNewPassword), "change")
	if count := itemCount(t, server.Server, token); count != 1 {
		t.Fatalf("alice has %d items, want the open-mode item", count)
	}
}

func TestAccountAdmin_TC014_ResetReplacesThePasswordAndEndsSessions(t *testing.T) {
	server := newAccountServer(t)
	alice := seedUser(t, server, "alice", accountOldPassword)
	insertGoalItem(t, server.database, "alice-item", "Office", alice.ID)
	sessionA := login(t, server.Server, "alice", accountOldPassword)
	sessionB := login(t, server.Server, "alice", accountOldPassword)
	answer := decodeTemporary(t, resetPassword(t, server, "alice"), http.StatusOK, "reset")
	t.Run("answer", func(t *testing.T) {
		if answer.User.Username != "alice" || !answer.User.MustChangePassword || len([]rune(answer.TemporaryPassword)) < 12 {
			t.Fatalf("answer %+v, want alice with mustChangePassword and a temporary password", answer)
		}
	})
	t.Run("old password refused", func(t *testing.T) { expectWrongLogin(t, server, "alice", accountOldPassword, "old password") })
	t.Run("sessions ended", func(t *testing.T) {
		expectSessionEnded(t, server, sessionA, "/api/v1/items", "session A")
		expectSessionEnded(t, server, sessionB, "/api/v1/items", "session B")
	})
	t.Run("temporary password forces a change and keeps the items", func(t *testing.T) {
		token, user := loginUser(t, server, "alice", answer.TemporaryPassword)
		if user["mustChangePassword"] != true {
			t.Fatalf("login user %v, want mustChangePassword true", user)
		}
		expectChanged(t, changePassword(t, server, token, answer.TemporaryPassword, accountNewPassword, accountNewPassword), "change")
		if count := itemCount(t, server.Server, token); count != 1 {
			t.Fatalf("alice has %d items after the reset, want 1", count)
		}
	})
}

func TestAccountAdmin_TC014_SecondResetReplacesTheTemporaryPassword(t *testing.T) {
	server := newAccountServer(t)
	first := addUser(t, server, "alice")
	second := decodeTemporary(t, resetPassword(t, server, "ALICE"), http.StatusOK, "reset")
	if second.TemporaryPassword == first {
		t.Fatal("the reset kept the previous temporary password")
	}
	expectWrongLogin(t, server, "alice", first, "previous temporary password")
	login(t, server.Server, "alice", second.TemporaryPassword)
}

func TestAccountAdmin_TC014_ResetRefusals(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "bob", accountOldPassword)
	assertError(t, resetPassword(t, server, "zed"), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
	bob := login(t, server.Server, "bob", accountOldPassword)
	assertError(t, adminAction(t, server, http.MethodPost, "bob", "reset-password", bob), http.StatusForbidden, "FORBIDDEN", forbiddenPageMessage)
	login(t, server.Server, "bob", accountOldPassword)
}

func TestAccountAdmin_TC015_ListShowsExactlyUsernameLastLoginAndTemporaryFlag(t *testing.T) {
	server := newAccountServer(t)
	temporary := addUser(t, server, "alice")
	seedUser(t, server, "bob", accountOldPassword)
	t.Run("fields", func(t *testing.T) {
		for _, row := range listRows(t, server) {
			keys := []string{}
			for key := range row {
				keys = append(keys, key)
			}
			sort.Strings(keys)
			if !reflect.DeepEqual(keys, []string{"lastLoginAt", "mustChangePassword", "username"}) {
				t.Fatalf("row keys %v, want exactly username, lastLoginAt, mustChangePassword", keys)
			}
		}
	})
	t.Run("flags", func(t *testing.T) {
		if got := listedUsers(t, server); !reflect.DeepEqual(got, map[string]bool{"alice": true, "bob": false}) {
			t.Fatalf("users %v, want alice true and bob false, no admin", got)
		}
	})
	t.Run("flag cleared after the change", func(t *testing.T) {
		token, _ := loginUser(t, server, "alice", temporary)
		expectChanged(t, changePassword(t, server, token, temporary, accountNewPassword, accountNewPassword), "change")
		if got := listedUsers(t, server); got["alice"] {
			t.Fatalf("users %v, want alice false", got)
		}
	})
}

func TestAccountAdmin_TC015_EmptyListInOpenMode(t *testing.T) {
	server := newAccountServer(t)
	recorder := request(t, server.Server, http.MethodGet, adminUsersPath, "", server.admin)
	if recorder.Code != http.StatusOK || strings.TrimSpace(recorder.Body.String()) != `{"users":[]}` {
		t.Fatalf("list %d %s, want an empty list", recorder.Code, recorder.Body.String())
	}
}

func TestAccountAdmin_TC016_EndSessionsKeepsPasswordAndData(t *testing.T) {
	server := newAccountServer(t)
	alice := seedUser(t, server, "alice", accountOldPassword)
	insertGoalItem(t, server.database, "alice-item", "Office", alice.ID)
	saveOwnerToken(t, server.database, alice.ID, "sk-ant-oat01-alice")
	sessionA := login(t, server.Server, "alice", accountOldPassword)
	sessionB := login(t, server.Server, "alice", accountOldPassword)
	settingsBefore := accountSettings(t, server, sessionA)
	expectStatus(t, endSessions(t, server, "alice"), http.StatusNoContent, "end sessions")
	t.Run("sessions ended", func(t *testing.T) {
		expectSessionEnded(t, server, sessionA, "/api/v1/items", "session A")
		expectSessionEnded(t, server, sessionB, "/api/v1/items", "session B")
	})
	t.Run("password, items, settings and flag kept", func(t *testing.T) {
		token := login(t, server.Server, "alice", accountOldPassword)
		if count := itemCount(t, server.Server, token); count != 1 {
			t.Fatalf("alice has %d items, want 1", count)
		}
		if after := accountSettings(t, server, token); after != settingsBefore {
			t.Fatalf("settings %s, want %s", after, settingsBefore)
		}
		if got := listedUsers(t, server); got["alice"] {
			t.Fatalf("users %v, want alice without a temporary password", got)
		}
	})
}

func TestAccountAdmin_TC016_EndSessionsCornerCases(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	expectStatus(t, endSessions(t, server, "alice"), http.StatusNoContent, "user without a session")
	assertError(t, endSessions(t, server, "zed"), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
	alice := login(t, server.Server, "alice", accountOldPassword)
	assertError(t, adminAction(t, server, http.MethodPost, "alice", "end-sessions", alice), http.StatusForbidden, "FORBIDDEN", forbiddenPageMessage)
	expectItemsOK(t, server, alice, "alice after the refused request")
}

// ownerRows counts rows of a query on the database file, bypassing the application.
func ownerRows(t *testing.T, server *accountServer, query string, args ...any) int {
	t.Helper()
	var count int
	if err := costRawDatabase(t, server.config.DataDirectory).QueryRow(query, args...).Scan(&count); err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return count
}

func seedOwnerData(t *testing.T, server *accountServer, user store.User, prefix string) {
	t.Helper()
	ctx := context.Background()
	insertGoalItem(t, server.database, prefix+"-lbc", "Gaming", user.ID)
	recordCheck(t, server.database, prefix+"-lbc", model.CollectionResult{Result: "success", AmountCents: 4500}, reviewCheckAt)
	recordCheck(t, server.database, prefix+"-lbc", model.CollectionResult{Result: "request_error", Message: "down"}, reviewCheckAt.Add(time.Hour))
	if _, err := server.database.StartAIReview(ctx, prefix+"-lbc", reviewCheckAt.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	saveOwnerToken(t, server.database, user.ID, "sk-ant-oat01-"+prefix)
	session := "datadome=" + prefix
	if _, err := server.database.SaveLeboncoinSession(ctx, user.ID, &session, 0, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestAccountAdmin_TC018_RemovalDeletesTheUserAndAllTheirData(t *testing.T) {
	server := newAccountServer(t)
	alice := seedUser(t, server, "alice", accountOldPassword)
	bob := seedUser(t, server, "bob", accountOldPassword)
	seedOwnerData(t, server, alice, "alice")
	seedOwnerData(t, server, bob, "bob")
	aliceSession := login(t, server.Server, "alice", accountOldPassword)
	bobSession := login(t, server.Server, "bob", accountOldPassword)
	aliceSettings := accountSettings(t, server, aliceSession)
	expectStatus(t, removeUser(t, server, "bob"), http.StatusNoContent, "remove bob")
	t.Run("not listed", func(t *testing.T) {
		if got := listedUsers(t, server); !reflect.DeepEqual(got, map[string]bool{"alice": false}) {
			t.Fatalf("users %v, want only alice", got)
		}
	})
	t.Run("session ended", func(t *testing.T) { expectSessionEnded(t, server, bobSession, "/api/v1/items", "bob's session") })
	t.Run("login refused", func(t *testing.T) { expectWrongLogin(t, server, "bob", accountOldPassword, "bob's password") })
	t.Run("rows deleted", func(t *testing.T) {
		for _, check := range []struct {
			query string
			arg   any
		}{
			{"SELECT COUNT(*) FROM users WHERE id = ?", bob.ID},
			{"SELECT COUNT(*) FROM sessions WHERE user_id = ?", bob.ID},
			{"SELECT COUNT(*) FROM items WHERE owner_id = ?", bob.ID},
			{"SELECT COUNT(*) FROM claude_token WHERE owner_id = ?", bob.ID},
			{"SELECT COUNT(*) FROM leboncoin_session WHERE owner_id = ?", bob.ID},
			{"SELECT COUNT(*) FROM price_observations WHERE item_id = ?", "bob-lbc"},
			{"SELECT COUNT(*) FROM collection_attempts WHERE item_id = ?", "bob-lbc"},
			{"SELECT COUNT(*) FROM ai_reviews WHERE item_id = ?", "bob-lbc"},
		} {
			if got := ownerRows(t, server, check.query, check.arg); got != 0 {
				t.Errorf("%s: %d rows of bob, want none", check.query, got)
			}
		}
	})
	t.Run("alice unchanged", func(t *testing.T) {
		if count := itemCount(t, server.Server, aliceSession); count != 1 {
			t.Fatalf("alice has %d items, want 1", count)
		}
		if after := accountSettings(t, server, aliceSession); after != aliceSettings {
			t.Fatalf("alice's settings %s, want %s", after, aliceSettings)
		}
		if got := ownerRows(t, server, "SELECT COUNT(*) FROM ai_reviews WHERE item_id = ?", "alice-lbc"); got != 1 {
			t.Fatalf("alice has %d AI reviews, want 1", got)
		}
	})
}

func TestAccountAdmin_TC018_RemovalRefusals(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	seedUser(t, server, "bob", accountOldPassword)
	seedUser(t, server, "carol", accountOldPassword)
	assertError(t, removeUser(t, server, "zed"), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
	expectStatus(t, removeUser(t, server, "bob"), http.StatusNoContent, "first removal")
	assertError(t, removeUser(t, server, "bob"), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
	alice := login(t, server.Server, "alice", accountOldPassword)
	assertError(t, adminAction(t, server, http.MethodDelete, "carol", "", alice), http.StatusForbidden, "FORBIDDEN", forbiddenPageMessage)
	if got := listedUsers(t, server); !reflect.DeepEqual(got, map[string]bool{"alice": false, "carol": false}) {
		t.Fatalf("users %v, want alice and carol", got)
	}
}

func TestAccountAdmin_TC020_ReusedUsernameIsANewAccount(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	bob := seedUser(t, server, "bob", accountOldPassword)
	seedOwnerData(t, server, bob, "bob")
	expectStatus(t, removeUser(t, server, "bob"), http.StatusNoContent, "remove bob")
	answer := decodeTemporary(t, request(t, server.Server, http.MethodPost, adminUsersPath, `{"username":"Bob"}`, server.admin), http.StatusCreated, "add Bob")
	if answer.User.Username != "Bob" {
		t.Fatalf("added %+v, want Bob", answer.User)
	}
	expectWrongLogin(t, server, "bob", accountOldPassword, "the removed bob's password")
	token, _ := loginUser(t, server, "bob", answer.TemporaryPassword)
	expectChanged(t, changePassword(t, server, token, answer.TemporaryPassword, accountNewPassword, accountNewPassword), "change")
	t.Run("no items", func(t *testing.T) {
		if count := itemCount(t, server.Server, token); count != 0 {
			t.Fatalf("Bob has %d items, want none", count)
		}
	})
	t.Run("empty settings", func(t *testing.T) {
		session := accountSettings(t, server, token)
		claude := request(t, server.Server, http.MethodGet, claudeTokenPath, "", token)
		expectStatus(t, claude, http.StatusOK, "Claude token")
		if !strings.Contains(session, `"session":{"saved":false,`) || !strings.Contains(claude.Body.String(), `"claudeToken":{"saved":false,`) {
			t.Fatalf("Bob's settings %s and %s, want no Claude token and no LeBoncoin session", session, claude.Body.String())
		}
	})
}

const lastUserMessage = "alice is the last user and cannot be removed. Add another user first."

func TestAccountAdmin_TC021_LastUserCannotBeRemoved(t *testing.T) {
	server := newAccountServer(t)
	alice := seedUser(t, server, "alice", accountOldPassword)
	insertGoalItem(t, server.database, "alice-item", "Office", alice.ID)
	session := login(t, server.Server, "alice", accountOldPassword)
	assertError(t, removeUser(t, server, "ALICE"), http.StatusConflict, "LAST_USER", lastUserMessage)
	t.Run("nothing deleted", func(t *testing.T) {
		if count := itemCount(t, server.Server, session); count != 1 {
			t.Fatalf("alice has %d items, want 1", count)
		}
	})
	t.Run("still protected mode", func(t *testing.T) {
		expectStatus(t, request(t, server.Server, http.MethodGet, "/api/v1/items", "", ""), http.StatusUnauthorized, "logged out")
	})
	t.Run("removable after adding another user", func(t *testing.T) {
		addUser(t, server, "bob")
		expectStatus(t, removeUser(t, server, "alice"), http.StatusNoContent, "remove alice")
	})
}

func TestAccountAdmin_TC021_ConcurrentRemovalsLeaveOneUser(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	seedUser(t, server, "bob", accountOldPassword)
	var wait sync.WaitGroup
	statuses := make([]int, 2)
	for index, name := range []string{"alice", "bob"} {
		wait.Add(1)
		go func() {
			defer wait.Done()
			req := httptest.NewRequest(http.MethodDelete, adminUsersPath+"/"+name, nil)
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: server.admin})
			recorder := httptest.NewRecorder()
			server.Handler().ServeHTTP(recorder, req)
			statuses[index] = recorder.Code
		}()
	}
	wait.Wait()
	sort.Ints(statuses)
	if !reflect.DeepEqual(statuses, []int{http.StatusNoContent, http.StatusConflict}) {
		t.Fatalf("statuses %v, want one 204 and one 409", statuses)
	}
	if got := listedUsers(t, server); len(got) != 1 {
		t.Fatalf("users %v, want exactly one", got)
	}
}

// TC-022: the administrator account cannot be changed from the user list.
func TestAccountAdmin_TC022_AdministratorAccountCannotBeChangedHere(t *testing.T) {
	server := newAccountServer(t)
	seedUser(t, server, "alice", accountOldPassword)
	other := login(t, server.Server, "admin", server.adminPassword)
	for name, recorder := range map[string]func() *httptest.ResponseRecorder{
		"remove":         func() *httptest.ResponseRecorder { return removeUser(t, server, "admin") },
		"reset":          func() *httptest.ResponseRecorder { return resetPassword(t, server, "admin") },
		"end sessions":   func() *httptest.ResponseRecorder { return endSessions(t, server, "admin") },
		"remove (Admin)": func() *httptest.ResponseRecorder { return removeUser(t, server, "Admin") },
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, recorder(), http.StatusForbidden, "ADMIN_ACCOUNT", adminAccountMessage)
		})
	}
	expectAdminOK(t, server, other, "other admin session")
	login(t, server.Server, "admin", server.adminPassword)
	if got := listedUsers(t, server); !reflect.DeepEqual(got, map[string]bool{"alice": false}) {
		t.Fatalf("users %v, want only alice", got)
	}
}

// TC-024: a failed admin action carries its message and changes nothing.
func TestAccountAdmin_TC024_FailedActionsCarryTheMessageAndChangeNothing(t *testing.T) {
	t.Run("user missing", func(t *testing.T) {
		server := newAccountServer(t)
		seedUser(t, server, "alice", accountOldPassword)
		for _, name := range []string{"zed", "a", "not%20valid"} {
			assertError(t, resetPassword(t, server, name), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
			assertError(t, endSessions(t, server, name), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
			assertError(t, removeUser(t, server, name), http.StatusNotFound, "USER_NOT_FOUND", userMissingMessage)
		}
	})
	t.Run("store error on removal", func(t *testing.T) {
		server := newAccountServer(t)
		seedUser(t, server, "alice", accountOldPassword)
		seedUser(t, server, "bob", accountOldPassword)
		bob := login(t, server.Server, "bob", accountOldPassword)
		if _, err := costRawDatabase(t, server.config.DataDirectory).Exec(`CREATE TRIGGER injected_failure BEFORE DELETE ON users BEGIN SELECT RAISE(ABORT, 'injected failure'); END`); err != nil {
			t.Fatal(err)
		}
		assertError(t, removeUser(t, server, "bob"), http.StatusInternalServerError, "INTERNAL_ERROR", "The server could not complete the request.")
		expectItemsOK(t, server, bob, "bob's session after the failed removal")
		if got := listedUsers(t, server); !reflect.DeepEqual(got, map[string]bool{"alice": false, "bob": false}) {
			t.Fatalf("users %v, want alice and bob", got)
		}
	})
	t.Run("store error on reset", func(t *testing.T) {
		server := newAccountServer(t)
		seedUser(t, server, "alice", accountOldPassword)
		alice := login(t, server.Server, "alice", accountOldPassword)
		if _, err := costRawDatabase(t, server.config.DataDirectory).Exec(`CREATE TRIGGER injected_failure BEFORE UPDATE OF password_hash ON users BEGIN SELECT RAISE(ABORT, 'injected failure'); END`); err != nil {
			t.Fatal(err)
		}
		recorder := resetPassword(t, server, "alice")
		assertError(t, recorder, http.StatusInternalServerError, "INTERNAL_ERROR", "The server could not complete the request.")
		if strings.Contains(recorder.Body.String(), "temporaryPassword") {
			t.Fatalf("failed reset answered a password: %s", recorder.Body.String())
		}
		expectItemsOK(t, server, alice, "alice's session after the failed reset")
		login(t, server.Server, "alice", accountOldPassword)
	})
}
