package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pricefollower.local/config"
	"pricefollower.local/internal/model"
	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
)

const goalLimitMessage = "The purchase goal must have at most 3 lines and 300 characters."

// longStoredGoal is a 500-character goal on 5 lines, saved before the limit.
var longStoredGoal = strings.Repeat(strings.Repeat("g", 100)+"\n", 4) + strings.Repeat("g", 96)

// openGoalLimitAPI serves a real service on the SQLite database in dir; Amazon checks use a double.
func openGoalLimitAPI(t *testing.T, dir string) (*Server, *store.Store, *amazonChecks) {
	t.Helper()
	cfg := config.Config{DataDirectory: dir, Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour}
	database, err := store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	checks := &amazonChecks{}
	items := service.NewWithOptions(cfg, database, service.Options{Amazon: checks})
	t.Cleanup(items.Close)
	return New(cfg, items), database, checks
}

func newGoalLimitAPI(t *testing.T) (*Server, *store.Store, *amazonChecks) {
	t.Helper()
	withClaudeStatus(t, http.StatusServiceUnavailable) // the LeBoncoin fetch never leaves the test
	return openGoalLimitAPI(t, t.TempDir())
}

func jsonText(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func addBodyWithGoal(t *testing.T, url, goal string) string {
	return jsonText(t, map[string]string{"url": url, "purchaseGoal": goal})
}

func goalBody(t *testing.T, goal string) string {
	return jsonText(t, map[string]string{"purchaseGoal": goal})
}

func detailsGoal(t *testing.T, server *Server, id string) string {
	t.Helper()
	recorder := callPath(server, http.MethodGet, "/api/v1/items/"+id, "")
	var item model.Item
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &item) != nil {
		t.Fatalf("details %s: %d %s", id, recorder.Code, recorder.Body.String())
	}
	return item.PurchaseGoal
}

func listedCount(t *testing.T, server *Server) int {
	t.Helper()
	recorder := callPath(server, http.MethodGet, "/api/v1/items", "")
	var listed struct{ Items []json.RawMessage }
	if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &listed) != nil {
		t.Fatalf("list: %d %s", recorder.Code, recorder.Body.String())
	}
	return len(listed.Items)
}

func assertGoalRefused(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()
	assertError(t, recorder, http.StatusBadRequest, "INVALID_PURCHASE_GOAL", goalLimitMessage)
}

type savedGoal struct {
	PurchaseGoal  string `json:"purchaseGoal"`
	Changed       bool   `json:"changed"`
	ReviewStarted bool   `json:"reviewStarted"`
}

func putGoal(t *testing.T, server *Server, id, goal string) (int, savedGoal) {
	t.Helper()
	recorder := callPath(server, http.MethodPut, "/api/v1/items/"+id+"/purchase-goal", goalBody(t, goal))
	var saved savedGoal
	if recorder.Code == http.StatusOK && json.Unmarshal(recorder.Body.Bytes(), &saved) != nil {
		t.Fatalf("save body %s", recorder.Body.String())
	}
	return recorder.Code, saved
}

func insertAmazonGoalItem(t *testing.T, database *store.Store, id, goal string) {
	t.Helper()
	url := "https://www.amazon.fr/dp/" + id
	listing := model.Listing{ID: id, Platform: "amazon", ListingID: id, ASIN: id, Marketplace: "amazon.fr", URL: url, PurchaseGoal: goal}
	if err := database.Insert(context.Background(), listing, url, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
}

// TC-003: an add with a goal above the limit is refused and adds nothing.
func TestPurchaseGoalLimit_TC003_AddAboveLimitIsRefused(t *testing.T) {
	for _, tc := range []struct{ name, url, goal string }{
		{"LeBoncoin 301 characters", "https://www.leboncoin.fr/ad/informatique/123456789", strings.Repeat("a", 301)},
		{"LeBoncoin 4 lines", "https://www.leboncoin.fr/ad/informatique/123456789", "a\nb\nc\nd"},
		{"Amazon 301 characters", "https://www.amazon.fr/dp/B012345678", strings.Repeat("a", 301)},
		{"Amazon 4 lines", "https://www.amazon.fr/dp/B012345678", "a\nb\nc\nd"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _, checks := newGoalLimitAPI(t)
			assertGoalRefused(t, callPath(server, http.MethodPost, "/api/v1/items", addBodyWithGoal(t, tc.url, tc.goal)))
			if count := listedCount(t, server); count != 0 {
				t.Fatalf("%d items after a refused add", count)
			}
			assertGoalsBody(t, callPath(server, http.MethodGet, purchaseGoalsPath, ""), `{"purchaseGoals":[]}`)
			time.Sleep(50 * time.Millisecond)
			if checks.total() != 0 {
				t.Fatalf("%d Amazon checks after a refused add", checks.total())
			}
		})
	}
}

// TC-003: an invalid URL keeps its own error even with a goal above the limit.
func TestPurchaseGoalLimit_TC003_InvalidURLKeepsItsError(t *testing.T) {
	server, _, _ := newGoalLimitAPI(t)
	assertError(t, callPath(server, http.MethodPost, "/api/v1/items", addBodyWithGoal(t, "not a url", strings.Repeat("a", 301))), http.StatusBadRequest, "INVALID_URL", "")
}

// TC-004: goals within the limit are added and shown trimmed.
func TestPurchaseGoalLimit_TC004_AddWithinLimit(t *testing.T) {
	long := strings.Repeat("a", 300)
	for _, tc := range []struct{ name, url, goal, want string }{
		{"LeBoncoin 300 characters", "https://www.leboncoin.fr/ad/informatique/4121", long, long},
		{"Amazon 300 characters", "https://www.amazon.fr/dp/B041200001", long, long},
		{"3 lines", "https://www.leboncoin.fr/ad/informatique/4122", "a\nb\nc", "a\nb\nc"},
		{"300 characters with surrounding whitespace", "https://www.leboncoin.fr/ad/informatique/4123", "  \n" + long + " \n", long},
		{"whitespace only", "https://www.leboncoin.fr/ad/informatique/4124", " \n ", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, _, _ := newGoalLimitAPI(t)
			recorder := callPath(server, http.MethodPost, "/api/v1/items", addBodyWithGoal(t, tc.url, tc.goal))
			var item model.Item
			if recorder.Code != http.StatusCreated || json.Unmarshal(recorder.Body.Bytes(), &item) != nil {
				t.Fatalf("add %d %s", recorder.Code, recorder.Body.String())
			}
			if goal := detailsGoal(t, server, item.ID); goal != tc.want {
				t.Fatalf("details goal %q, want %q", goal, tc.want)
			}
		})
	}
}

// TC-005: a goal change above the limit is refused and the stored goal stays.
func TestPurchaseGoalLimit_TC005_ChangeAboveLimitIsRefused(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", "old", 0)
	insertAmazonGoalItem(t, database, "B041200005", "old")
	for _, id := range []string{"lbc", "B041200005"} {
		for _, goal := range []string{"a\nb\nc\nd", strings.Repeat("a", 301)} {
			assertGoalRefused(t, callPath(server, http.MethodPut, "/api/v1/items/"+id+"/purchase-goal", goalBody(t, goal)))
			if stored := detailsGoal(t, server, id); stored != "old" {
				t.Fatalf("%s goal %q after a refused change", id, stored)
			}
		}
	}
}

// TC-005: exactly 300 characters, and exactly 3 lines, are accepted and stored.
func TestPurchaseGoalLimit_TC005_ChangeAtLimitIsStored(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", "old", 0)
	insertAmazonGoalItem(t, database, "B041200006", "old")
	for _, id := range []string{"lbc", "B041200006"} {
		for _, goal := range []string{strings.Repeat("é", 300), "a\nb\nc"} {
			if status, saved := putGoal(t, server, id, goal); status != http.StatusOK || !saved.Changed || saved.PurchaseGoal != goal {
				t.Fatalf("%s save %d %+v", id, status, saved)
			}
			if stored := detailsGoal(t, server, id); stored != goal {
				t.Fatalf("%s goal %q, want %q", id, stored, goal)
			}
		}
	}
}

// TC-006: clearing is accepted, also when the stored goal is above the limit.
func TestPurchaseGoalLimit_TC006_ClearingIsAccepted(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", "old", 0)
	insertAmazonGoalItem(t, database, "B041200007", longStoredGoal)
	insertGoalItem(t, database, "lbc-long", longStoredGoal, 0)
	for _, id := range []string{"lbc", "B041200007", "lbc-long"} {
		for _, goal := range []string{" \n ", ""} {
			if status, saved := putGoal(t, server, id, goal); status != http.StatusOK || saved.PurchaseGoal != "" {
				t.Fatalf("%s clear with %q: %d %+v", id, goal, status, saved)
			}
			if stored := detailsGoal(t, server, id); stored != "" {
				t.Fatalf("%s goal %q after clearing", id, stored)
			}
		}
	}
}

// TC-007: a stored over-limit goal is shown in full and survives a restart.
func TestPurchaseGoalLimit_TC007_StoredLongGoalShownAndKeptAfterRestart(t *testing.T) {
	withClaudeStatus(t, http.StatusServiceUnavailable)
	dir := t.TempDir()
	server, database, _ := openGoalLimitAPI(t, dir)
	insertGoalItem(t, database, "lbc", longStoredGoal, 0)
	insertAmazonGoalItem(t, database, "B041200008", longStoredGoal)
	for _, id := range []string{"lbc", "B041200008"} {
		if goal := detailsGoal(t, server, id); goal != longStoredGoal {
			t.Fatalf("%s details goal %q", id, goal)
		}
	}
	restarted, _, _ := openGoalLimitAPI(t, dir)
	for _, id := range []string{"lbc", "B041200008"} {
		if goal := detailsGoal(t, restarted, id); goal != longStoredGoal {
			t.Fatalf("%s goal after restart %q", id, goal)
		}
	}
}

// TC-008: re-saving the stored over-limit goal changes nothing.
func TestPurchaseGoalLimit_TC008_SameLongGoalIsUnchanged(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", longStoredGoal, 0)
	for _, goal := range []string{longStoredGoal, "  " + longStoredGoal + "\n", longStoredGoal} {
		status, saved := putGoal(t, server, "lbc", goal)
		if status != http.StatusOK || saved.Changed || saved.ReviewStarted || saved.PurchaseGoal != longStoredGoal {
			t.Fatalf("same long goal: %d %+v", status, saved)
		}
	}
}

// TC-008: a different over-limit goal is refused; a goal within the limit replaces it, after which the old one is refused.
func TestPurchaseGoalLimit_TC008_DifferentLongGoalRefusedThenReplaced(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", longStoredGoal, 0)
	assertGoalRefused(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", goalBody(t, longStoredGoal+"x")))
	if stored := detailsGoal(t, server, "lbc"); stored != longStoredGoal {
		t.Fatalf("goal %q after a refused change", stored)
	}
	if status, saved := putGoal(t, server, "lbc", "short"); status != http.StatusOK || !saved.Changed || saved.PurchaseGoal != "short" {
		t.Fatalf("replace: %d %+v", status, saved)
	}
	assertGoalRefused(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", goalBody(t, longStoredGoal)))
	if stored := detailsGoal(t, server, "lbc"); stored != "short" {
		t.Fatalf("goal %q, want short", stored)
	}
}

// TC-009: the existing goals list carries an over-limit goal in full.
func TestPurchaseGoalLimit_TC009_GoalsListCarriesLongGoal(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", longStoredGoal, 0)
	assertGoalsBody(t, callPath(server, http.MethodGet, purchaseGoalsPath, ""), `{"purchaseGoals":[`+jsonText(t, longStoredGoal)+`]}`)
}

// TC-010: a 10 kB goal is refused by the limit, not only by the body cap.
func TestPurchaseGoalLimit_TC010_TenKilobyteGoalRefused(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", "old", 0)
	goal := strings.Repeat("Light Linux distro. ", 500)
	assertGoalRefused(t, callPath(server, http.MethodPost, "/api/v1/items", addBodyWithGoal(t, "https://www.leboncoin.fr/ad/informatique/4110", goal)))
	assertGoalRefused(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", goalBody(t, goal)))
}

// TC-010: a body above 1 MiB keeps its transport error.
func TestPurchaseGoalLimit_TC010_BodyAboveOneMebibyteKeepsTransportError(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	insertGoalItem(t, database, "lbc", "old", 0)
	goal := strings.Repeat("a", maxGoalBodyBytes)
	assertError(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", goalBody(t, goal)), http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "")
}

// TC-019: the goals endpoint lists accents and ligatures in the documented order.
func TestPurchaseGoalLimit_TC019_GoalsEndpointOrder(t *testing.T) {
	server, database, _ := newGoalLimitAPI(t)
	for i, goal := range []string{"zoom", "écran", "dessin", "ecran", "Œuvre", "ordinateur"} {
		insertGoalItem(t, database, "order"+string(rune('a'+i)), goal, 0)
	}
	assertGoalsBody(t, callPath(server, http.MethodGet, purchaseGoalsPath, ""), `{"purchaseGoals":["dessin","ecran","écran","Œuvre","ordinateur","zoom"]}`)
}
