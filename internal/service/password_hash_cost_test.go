package service

import (
	"context"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"pricefollower.local/internal/store"
)

// Password hash cost and upgrade at login (issue #269, FR-PWD-COST-001..009).

const (
	bobPassword   = "bob old password 1"
	alicePassword = "alice old password 1"
)

// legacyHash builds a stored hash at the given cost, independently of the service code.
func legacyHash(t *testing.T, password string, iterations int) string {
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

// storedIterations reads the iteration count written in a stored hash.
func storedIterations(t *testing.T, stored string) int {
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

// hashVerifies checks a password against a stored hash, independently of the service code.
func hashVerifies(t *testing.T, stored, password string) bool {
	t.Helper()
	parts := strings.Split(stored, "$")
	if len(parts) != 4 {
		return false
	}
	count, _ := strconv.Atoi(parts[1])
	salt, _ := base64.RawStdEncoding.DecodeString(parts[2])
	key, err := pbkdf2.Key(sha256.New, password, salt, count, 32)
	return err == nil && base64.RawStdEncoding.EncodeToString(key) == parts[3]
}

// withCurrentCost sets the current hash cost for one test.
func withCurrentCost(t *testing.T, iterations int) {
	t.Helper()
	previous := passwordIterations
	passwordIterations = iterations
	t.Cleanup(func() { passwordIterations = previous })
}

// newCostService returns a service at the current cost 600000.
func newCostService(t *testing.T) (*Service, *store.Store) {
	t.Helper()
	withCurrentCost(t, 600_000)
	return newSessionService(t)
}

func addUserWithHash(t *testing.T, database *store.Store, username, hash string) {
	t.Helper()
	if _, err := database.CreateUser(context.Background(), username, hash, time.Now()); err != nil {
		t.Fatal(err)
	}
}

func storedHash(t *testing.T, database *store.Store, username string) string {
	t.Helper()
	user, err := database.UserByUsername(context.Background(), username)
	if err != nil {
		t.Fatal(err)
	}
	return user.PasswordHash
}

// rawDatabase opens the service database file directly (seeding hashes and triggers).
func rawDatabase(t *testing.T, service *Service) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(service.config.DataDirectory, "pricefollower.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func setStoredHash(t *testing.T, db *sql.DB, username, hash string) {
	t.Helper()
	if _, err := db.Exec("UPDATE users SET password_hash = ? WHERE username = ?", hash, username); err != nil {
		t.Fatal(err)
	}
}

// TC-001
func TestPasswordHashCost_TC001_NewHashesUseTheCurrentCost(t *testing.T) {
	withCurrentCost(t, 600_000)
	ctx := context.Background()
	first, err := HashPassword(ctx, bobPassword)
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword(ctx, bobPassword)
	if err != nil {
		t.Fatal(err)
	}
	for _, hash := range []string{first, second} {
		if count := storedIterations(t, hash); count != 600000 {
			t.Fatalf("new hash records %d iterations, want 600000", count)
		}
		if !hashVerifies(t, hash, bobPassword) {
			t.Fatalf("new hash %q does not verify with its password", hash)
		}
		if hashVerifies(t, hash, "another password") {
			t.Fatalf("new hash %q verifies with a wrong password", hash)
		}
	}
	if first == second {
		t.Fatal("two hashes of the same password are equal: the salt is not random")
	}
}

// TC-009
func TestPasswordHashCost_TC009_MalformedHashNeverMatchesNorUpgrades(t *testing.T) {
	withCurrentCost(t, 600_000)
	service, _ := newSessionService(t)
	if count, _, _, ok := parsePasswordHash(legacyHash(t, bobPassword, 100_000)); !ok || count != 100000 {
		t.Fatalf("valid hash parsed as %d iterations, ok %v; want 100000, true", count, ok)
	}
	valid := legacyHash(t, bobPassword, 1000)
	parts := strings.Split(valid, "$")
	for name, stored := range map[string]string{
		"empty":         "",
		"wrong prefix":  "bcrypt$1000$" + parts[2] + "$" + parts[3],
		"non-numeric":   "pbkdf2-sha256$many$" + parts[2] + "$" + parts[3],
		"zero count":    "pbkdf2-sha256$0$" + parts[2] + "$" + parts[3],
		"missing parts": "pbkdf2-sha256$1000$" + parts[2],
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, _, ok := parsePasswordHash(stored); ok {
				t.Fatalf("malformed hash %q parsed as valid", stored)
			}
			matches, upgraded, err := service.checkPassword(context.Background(), stored, bobPassword)
			if matches || upgraded != "" || err != nil {
				t.Fatalf("malformed hash %q: matches %v, upgraded %q, error %v; want no match and no upgrade", stored, matches, upgraded, err)
			}
		})
	}
}

// TC-007
func TestPasswordHashCost_TC007_HashAtOrAboveTheCurrentCostIsKept(t *testing.T) {
	service, database := newCostService(t)
	for _, test := range []struct {
		username   string
		iterations int
	}{{"equal", 600_000}, {"higher", 1_000_000}} {
		t.Run(test.username, func(t *testing.T) {
			before := legacyHash(t, bobPassword, test.iterations)
			addUserWithHash(t, database, test.username, before)
			expectLogin(t, service, clientA, test.username, bobPassword, "login at cost "+strconv.Itoa(test.iterations))
			if after := storedHash(t, database, test.username); after != before {
				t.Fatalf("stored hash changed from %q to %q", before, after)
			}
		})
	}
}

// TC-008
func TestPasswordHashCost_TC008_FailedOrCancelledLoginKeepsTheStoredHash(t *testing.T) {
	setup := func(t *testing.T) (*Service, *store.Store, string) {
		service, database := newCostService(t)
		before := legacyHash(t, bobPassword, 100_000)
		addUserWithHash(t, database, "bob", before)
		return service, database, before
	}
	expectUnchanged := func(t *testing.T, database *store.Store, before string) {
		t.Helper()
		if after := storedHash(t, database, "bob"); after != before {
			t.Fatalf("bob's stored hash changed from %q to %q", before, after)
		}
	}
	t.Run("wrong password", func(t *testing.T) {
		service, database, before := setup(t)
		expectLoginError(t, service, clientA, "bob", wrongPassword, "INVALID_CREDENTIALS", "wrong password")
		expectUnchanged(t, database, before)
	})
	t.Run("unknown username", func(t *testing.T) {
		service, database, before := setup(t)
		expectLoginError(t, service, clientA, "nobody", bobPassword, "INVALID_CREDENTIALS", "unknown username")
		expectUnchanged(t, database, before)
	})
	t.Run("locked pair", func(t *testing.T) {
		service, database, before := setup(t)
		failLogins(t, service, clientA, "bob", 5)
		expectLoginError(t, service, clientA, "bob", bobPassword, "LOGIN_LOCKED", "right password while locked")
		expectUnchanged(t, database, before)
	})
	t.Run("busy", func(t *testing.T) {
		service, database, before := setup(t)
		addUserWithHash(t, database, "alice", legacyHash(t, alicePassword, 600_000))
		hold := newCheckHold(t, service)
		held := hold.holdRunning(t, clientB, "alice", alicePassword)
		var waiting []<-chan loginResult
		for index := 0; index < maxWaitingLoginChecks; index++ {
			waiting = append(waiting, hold.start(context.Background(), waitingClient(index), "alice", alicePassword))
		}
		waitForWaiting(t, maxWaitingLoginChecks)
		expectRefused(t, atOnce(t, hold.start(context.Background(), clientA, "bob", bobPassword), "bob while busy"), "LOGIN_BUSY", "bob while busy")
		hold.Release()
		finished(t, held, "held login")
		for _, results := range waiting {
			finished(t, results, "waiting login")
		}
		expectUnchanged(t, database, before)
	})
	t.Run("cancelled before the upgrade computation", func(t *testing.T) {
		service, database, before := setup(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		service.beforeHashUpgrade = func(context.Context) { cancel() }
		result := login(service, ctx, clientA, "bob", bobPassword)
		if !errors.Is(result.err, context.Canceled) || result.token != "" {
			t.Fatalf("cancelled login: token %q error %v, want the cancellation error", result.token, result.err)
		}
		expectUnchanged(t, database, before)
	})
	t.Run("cancelled during the upgrade computation", func(t *testing.T) {
		service, database, before := setup(t)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		service.beforeHashUpgrade = func(context.Context) {
			go func() { time.Sleep(time.Millisecond); cancel() }()
		}
		result := login(service, ctx, clientA, "bob", bobPassword)
		if !errors.Is(result.err, context.Canceled) || result.token != "" {
			t.Fatalf("cancelled login: token %q error %v, want the cancellation error", result.token, result.err)
		}
		expectUnchanged(t, database, before)
	})
}

// TC-010
func TestPasswordHashCost_TC010_ReplacedHashIsNotOverwrittenByTheUpgrade(t *testing.T) {
	t.Run("admin password reset", func(t *testing.T) {
		service, database := newCostService(t)
		ctx := context.Background()
		if _, _, err := service.ResetAdminPassword(ctx); err != nil {
			t.Fatal(err)
		}
		const oldPassword = "admin old password 1"
		setStoredHash(t, rawDatabase(t, service), "admin", legacyHash(t, oldPassword, 100_000))
		var newPassword, resetHash string
		service.beforeHashUpgradeStore = func(hookCtx context.Context) {
			password, _, err := service.ResetAdminPassword(hookCtx)
			if err != nil {
				t.Error(err)
				return
			}
			newPassword, resetHash = password, storedHash(t, database, "admin")
		}
		login(service, ctx, clientA, "admin", oldPassword)
		service.beforeHashUpgradeStore = nil
		if newPassword == "" {
			t.Fatal("the hook before the upgrade store was not called")
		}
		if after := storedHash(t, database, "admin"); after != resetHash {
			t.Fatalf("stored admin hash %q, want the hash written by the reset %q", after, resetHash)
		}
		expectLoginError(t, service, clientB, "admin", oldPassword, "INVALID_CREDENTIALS", "old admin password")
		expectLogin(t, service, clientB, "admin", newPassword, "new admin password")
	})
	t.Run("regular user hash replaced", func(t *testing.T) {
		service, database := newCostService(t)
		addUserWithHash(t, database, "bob", legacyHash(t, bobPassword, 100_000))
		const newPassword = "bob new password 1"
		replacement := legacyHash(t, newPassword, 600_000)
		db := rawDatabase(t, service)
		called := false
		service.beforeHashUpgradeStore = func(context.Context) {
			called = true
			setStoredHash(t, db, "bob", replacement)
		}
		login(service, context.Background(), clientA, "bob", bobPassword)
		service.beforeHashUpgradeStore = nil
		if !called {
			t.Fatal("the hook before the upgrade store was not called")
		}
		if after := storedHash(t, database, "bob"); after != replacement {
			t.Fatalf("stored hash %q, want the replacement %q", after, replacement)
		}
		expectLoginError(t, service, clientB, "bob", bobPassword, "INVALID_CREDENTIALS", "old bob password")
		expectLogin(t, service, clientB, "bob", newPassword, "new bob password")
	})
}

// TC-012
func TestPasswordHashCost_TC012_UpgradeStoreFailureKeepsTheLogin(t *testing.T) {
	service, database := newCostService(t)
	before := legacyHash(t, bobPassword, 100_000)
	addUserWithHash(t, database, "bob", before)
	db := rawDatabase(t, service)
	if _, err := db.Exec("CREATE TRIGGER block_hash BEFORE UPDATE OF password_hash ON users BEGIN SELECT RAISE(ABORT, 'hash update blocked'); END"); err != nil {
		t.Fatal(err)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		expectLogin(t, service, fmt.Sprintf("198.51.100.%d", 10+attempt), "bob", bobPassword, fmt.Sprintf("login %d with the update failing", attempt))
		if after := storedHash(t, database, "bob"); after != before {
			t.Fatalf("login %d: stored hash changed from %q to %q", attempt, before, after)
		}
	}
	if _, err := db.Exec("DROP TRIGGER block_hash"); err != nil {
		t.Fatal(err)
	}
	expectLogin(t, service, clientA, "bob", bobPassword, "login after the failure is removed")
	if count := storedIterations(t, storedHash(t, database, "bob")); count != 600000 {
		t.Fatalf("stored hash records %d iterations after the failure is removed, want 600000", count)
	}
}

// upgradeHold blocks the first hash upgrade computation of a login until release.
type upgradeHold struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
	mu      sync.Mutex
	events  []string
	running sync.WaitGroup
}

func newUpgradeHold(t *testing.T, service *Service) *upgradeHold {
	t.Helper()
	hold := &upgradeHold{entered: make(chan struct{}), release: make(chan struct{})}
	first := true
	service.beforePasswordCheck = func(context.Context) { hold.record("check") }
	service.beforeHashUpgrade = func(context.Context) {
		hold.record("upgrade")
		hold.mu.Lock()
		block := first
		first = false
		hold.mu.Unlock()
		if block {
			close(hold.entered)
			<-hold.release
		}
	}
	t.Cleanup(func() {
		hold.Release()
		hold.running.Wait()
	})
	return hold
}

func (h *upgradeHold) record(event string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, event)
}

func (h *upgradeHold) Events() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.events...)
}

func (h *upgradeHold) Release() { h.once.Do(func() { close(h.release) }) }

func (h *upgradeHold) start(service *Service, client, username, password string) <-chan loginResult {
	results := make(chan loginResult, 1)
	h.running.Add(1)
	go func() {
		defer h.running.Done()
		results <- login(service, context.Background(), client, username, password)
	}()
	return results
}

func (h *upgradeHold) waitEntered(t *testing.T, results <-chan loginResult) {
	t.Helper()
	select {
	case <-h.entered:
	case result := <-results:
		t.Fatalf("the hash upgrade was not held (BeforeHashUpgrade not called): %+v", result)
	case <-time.After(10 * time.Second):
		t.Fatal("the hash upgrade was not held (BeforeHashUpgrade not called)")
	}
}

// TC-013
func TestPasswordHashCost_TC013_UpgradeComputationHoldsThePasswordCheckSlot(t *testing.T) {
	service, database := newCostService(t)
	addUserWithHash(t, database, "bob", legacyHash(t, bobPassword, 100_000))
	addUserWithHash(t, database, "alice", legacyHash(t, alicePassword, 100_000))
	hold := newUpgradeHold(t, service)
	first := hold.start(service, clientA, "bob", bobPassword)
	hold.waitEntered(t, first)
	second := hold.start(service, clientB, "alice", alicePassword)
	waitForWaiting(t, 1)
	stillWaiting(t, second, "second login during the first upgrade")
	hold.Release()
	expectLoggedIn(t, finished(t, first, "first login"), "bob", "first login")
	expectLoggedIn(t, finished(t, second, "second login"), "alice", "second login")
	if events := strings.Join(hold.Events(), ","); events != "check,upgrade,check,upgrade" {
		t.Fatalf("hook events %q, want check,upgrade,check,upgrade", events)
	}
}

// TC-014
func TestPasswordHashCost_TC014_BusyBehindABlockedUpgrade(t *testing.T) {
	service, database := newCostService(t)
	addUserWithHash(t, database, "bob", legacyHash(t, bobPassword, 100_000))
	addUserWithHash(t, database, "alice", legacyHash(t, alicePassword, 600_000))
	hold := newUpgradeHold(t, service)
	first := hold.start(service, clientA, "bob", bobPassword)
	hold.waitEntered(t, first)
	var waiting []<-chan loginResult
	for index := 0; index < maxWaitingLoginChecks; index++ {
		waiting = append(waiting, hold.start(service, waitingClient(index), "alice", alicePassword))
	}
	waitForWaiting(t, maxWaitingLoginChecks)
	busy := hold.start(service, clientB, "alice", alicePassword)
	expectRefused(t, atOnce(t, busy, "login behind the blocked upgrade"), "LOGIN_BUSY", "login behind the blocked upgrade")
	hold.Release()
	expectLoggedIn(t, finished(t, first, "upgrading login"), "bob", "upgrading login")
	for index, results := range waiting {
		expectLoggedIn(t, finished(t, results, "waiting login"), "alice", fmt.Sprintf("waiting login %d", index))
	}
}

// TC-015
func TestPasswordHashCost_TC015_UnknownUsernameCostsACurrentCostCheck(t *testing.T) {
	service, database := newCostService(t)
	addUserWithHash(t, database, "bob", legacyHash(t, bobPassword, 600_000))
	if count := storedIterations(t, dummyPasswordHash()); count != 600000 {
		t.Fatalf("dummy hash records %d iterations, want 600000", count)
	}
	unknown := login(service, context.Background(), clientA, "nobody", bobPassword)
	existing := login(service, context.Background(), clientB, "bob", wrongPassword)
	expectRefused(t, unknown, "INVALID_CREDENTIALS", "unknown username")
	expectRefused(t, existing, "INVALID_CREDENTIALS", "existing username with a wrong password")
}
