package httpapi

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"pricefollower.local/config"
	"pricefollower.local/internal/model"
	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
)

// Password hash cost and upgrade at login through the real handlers (issue #269). The httpapi
// package cannot lower the cost, so these tests also prove the default cost of 600000.

const legacyBobPassword = "bob legacy password"

// costLegacyHash builds a stored hash at the given cost, independently of the service code.
func costLegacyHash(t *testing.T, password string, iterations int) string {
	t.Helper()
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		t.Fatal(err)
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, 32)
	if err != nil {
		t.Fatal(err)
	}
	return "pbkdf2-sha256$" + strconv.Itoa(iterations) + "$" + base64.RawStdEncoding.EncodeToString(salt) + "$" + base64.RawStdEncoding.EncodeToString(key)
}

func costIterations(t *testing.T, stored string) int {
	t.Helper()
	parts := strings.Split(stored, "$")
	if len(parts) != 4 {
		t.Fatalf("stored hash %q is not in the stored format", stored)
	}
	count, err := strconv.Atoi(parts[1])
	if err != nil {
		t.Fatalf("stored hash %q: %v", stored, err)
	}
	return count
}

func costStoredHash(t *testing.T, database *store.Store, username string) string {
	t.Helper()
	user, err := database.UserByUsername(context.Background(), username)
	if err != nil {
		t.Fatal(err)
	}
	return user.PasswordHash
}

func costRawDatabase(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(dir, "pricefollower.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func costSetHash(t *testing.T, db *sql.DB, username, hash string) {
	t.Helper()
	if _, err := db.Exec("UPDATE users SET password_hash = ? WHERE username = ?", hash, username); err != nil {
		t.Fatal(err)
	}
}

// costAdminServer returns a server with the admin account and an admin session.
func costAdminServer(t *testing.T) (*Server, *store.Store, string, string) {
	t.Helper()
	server, database := newSettingsServer(t)
	adminPassword, _, err := server.service.ResetAdminPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return server, database, adminPassword, login(t, server, "admin", adminPassword)
}

func createUserThroughAPI(t *testing.T, server *Server, adminToken, username, password string) {
	t.Helper()
	// Issue #277: the API no longer takes a chosen password; users with one are seeded through the service.
	if _, err := server.service.CreateUser(context.Background(), username, password); err != nil {
		t.Fatalf("create %s: %v", username, err)
	}
}

// TC-002
func TestPasswordHashCost_TC002_CreatedUserHashUsesTheCurrentCost(t *testing.T) {
	server, database, _, adminToken := costAdminServer(t)
	createUserThroughAPI(t, server, adminToken, "alice", "alice long password")
	createUserThroughAPI(t, server, adminToken, "carol", "alice long password")
	alice := costStoredHash(t, database, "alice")
	if count := costIterations(t, alice); count != 600000 {
		t.Fatalf("alice's stored hash records %d iterations, want 600000", count)
	}
	if alice == costStoredHash(t, database, "carol") {
		t.Fatal("two users with the same password have the same stored hash")
	}
	login(t, server, "alice", "alice long password")
}

// TC-003
func TestPasswordHashCost_TC003_AdminPasswordCommandUsesTheCurrentCost(t *testing.T) {
	server, database := newSettingsServer(t)
	var previous string
	for run := 1; run <= 2; run++ {
		password, _, err := server.service.ResetAdminPassword(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		hash := costStoredHash(t, database, "admin")
		if count := costIterations(t, hash); count != 600000 {
			t.Fatalf("run %d: admin hash records %d iterations, want 600000", run, count)
		}
		if hash == previous {
			t.Fatalf("run %d: admin hash equals the previous run's hash", run)
		}
		previous = hash
		login(t, server, "admin", password)
	}
}

// TC-004
func TestPasswordHashCost_TC004_StartUpKeepsStoredHashes(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{DataDirectory: dir, Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour}
	const adminOldPassword = "admin legacy password"
	start := func() (*Server, *store.Store) {
		database, err := store.Open(cfg)
		if err != nil {
			t.Fatal(err)
		}
		items := service.New(cfg, database)
		return New(cfg, items), database
	}
	stop := func(server *Server, database *store.Store) {
		server.service.Close()
		database.Close()
	}
	server, database := start()
	if _, _, err := server.service.ResetAdminPassword(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := database.CreateUser(context.Background(), "bob", "placeholder", time.Now()); err != nil {
		t.Fatal(err)
	}
	stop(server, database)
	db := costRawDatabase(t, dir)
	bobHash := costLegacyHash(t, legacyBobPassword, 100_000)
	adminHash := costLegacyHash(t, adminOldPassword, 100_000)
	costSetHash(t, db, "bob", bobHash)
	costSetHash(t, db, "admin", adminHash)

	for run := 1; run <= 2; run++ {
		server, database = start()
		if got := costStoredHash(t, database, "bob"); got != bobHash {
			t.Fatalf("start %d: bob's hash changed from %q to %q", run, bobHash, got)
		}
		if got := costStoredHash(t, database, "admin"); got != adminHash {
			t.Fatalf("start %d: admin's hash changed from %q to %q", run, adminHash, got)
		}
		if run == 1 {
			stop(server, database)
		}
	}
	t.Cleanup(func() { stop(server, database) })
	login(t, server, "bob", legacyBobPassword)
	login(t, server, "admin", adminOldPassword)
}

// TC-005
func TestPasswordHashCost_TC005_LoginUpgradesALowerCostHash(t *testing.T) {
	server, database, _, adminToken := costAdminServer(t)
	createUserThroughAPI(t, server, adminToken, "bob", legacyBobPassword)
	old := costLegacyHash(t, legacyBobPassword, 100_000)
	costSetHash(t, costRawDatabase(t, server.config.DataDirectory), "bob", old)
	firstSession := login(t, server, "bob", legacyBobPassword)
	added := request(t, server, http.MethodPost, "/api/v1/items", `{"url":"https://www.amazon.fr/dp/B000000269"}`, firstSession)
	var bobItem model.Item
	if added.Code != http.StatusCreated || json.Unmarshal(added.Body.Bytes(), &bobItem) != nil || bobItem.ID == "" {
		t.Fatalf("add bob's item: %d %s", added.Code, added.Body.String())
	}
	itemIDs := func(t *testing.T) []string {
		t.Helper()
		recorder := request(t, server, http.MethodGet, "/api/v1/items", "", firstSession)
		var list struct {
			Items []model.Item `json:"items"`
		}
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &list) != nil {
			t.Fatalf("items with the earlier session: %d %s", recorder.Code, recorder.Body.String())
		}
		ids := []string{}
		for _, item := range list.Items {
			ids = append(ids, item.ID)
		}
		return ids
	}
	if ids := itemIDs(t); len(ids) != 1 || ids[0] != bobItem.ID {
		t.Fatalf("bob's items before the login under test %v, want [%s]", ids, bobItem.ID)
	}
	settingsBefore := request(t, server, http.MethodGet, settingsPath, "", firstSession).Body.String()
	// The first login above already upgraded; reseed the legacy hash for the login under test.
	costSetHash(t, costRawDatabase(t, server.config.DataDirectory), "bob", old)

	recorder := request(t, server, http.MethodPost, "/api/v1/auth/login", `{"username":"bob","password":"`+legacyBobPassword+`"}`, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("login: %d %s", recorder.Code, recorder.Body.String())
	}
	if body := strings.TrimSpace(recorder.Body.String()); body != `{"user":{"username":"bob","role":"user","mustChangePassword":false}}` {
		t.Fatalf("login body %s", body)
	}
	t.Run("stored hash upgraded", func(t *testing.T) {
		after := costStoredHash(t, database, "bob")
		if count := costIterations(t, after); count != 600000 || after == old {
			t.Fatalf("stored hash %q records %d iterations, want a new hash at 600000", after, count)
		}
	})
	t.Run("last login recorded", func(t *testing.T) {
		var list struct {
			Users []struct {
				Username    string     `json:"username"`
				LastLoginAt *time.Time `json:"lastLoginAt"`
			} `json:"users"`
		}
		if err := json.Unmarshal(request(t, server, http.MethodGet, "/api/v1/admin/users", "", adminToken).Body.Bytes(), &list); err != nil {
			t.Fatal(err)
		}
		if len(list.Users) != 1 || list.Users[0].LastLoginAt == nil {
			t.Fatalf("users %+v, want bob with a last login", list.Users)
		}
	})
	t.Run("existing session, items and settings kept", func(t *testing.T) {
		if ids := itemIDs(t); len(ids) != 1 || ids[0] != bobItem.ID {
			t.Fatalf("bob's items after the upgrading login %v, want [%s]", ids, bobItem.ID)
		}
		if settings := request(t, server, http.MethodGet, settingsPath, "", firstSession); settings.Body.String() != settingsBefore {
			t.Fatalf("settings %s, want %s", settings.Body.String(), settingsBefore)
		}
	})
	t.Run("second login and wrong password", func(t *testing.T) {
		login(t, server, "bob", legacyBobPassword)
		wrong := request(t, server, http.MethodPost, "/api/v1/auth/login", `{"username":"bob","password":"wrong password"}`, "")
		assertError(t, wrong, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Incorrect username or password.")
	})
}

// TC-006
func TestPasswordHashCost_TC006_AdminLoginUpgradesALowerCostHash(t *testing.T) {
	server, database := newSettingsServer(t)
	if _, _, err := server.service.ResetAdminPassword(context.Background()); err != nil {
		t.Fatal(err)
	}
	const adminOldPassword = "admin legacy password"
	old := costLegacyHash(t, adminOldPassword, 100_000)
	costSetHash(t, costRawDatabase(t, server.config.DataDirectory), "admin", old)
	login(t, server, "admin", adminOldPassword)
	after := costStoredHash(t, database, "admin")
	if count := costIterations(t, after); count != 600000 || after == old {
		t.Fatalf("admin hash %q records %d iterations, want a new hash at 600000", after, count)
	}
	login(t, server, "admin", adminOldPassword)
}
