package httpapi

import (
	"net/http"
	"strings"
	"testing"
)

func TestPurchaseGoalStatuses(t *testing.T) {
	server, database := newSettingsServer(t)
	insertItem(t, database, "lbc", "leboncoin")
	insertItem(t, database, "amz", "amazon")
	if details := callPath(server, http.MethodGet, "/api/v1/items/lbc", ""); !strings.Contains(details.Body.String(), `"purchaseGoal":""`) {
		t.Fatalf("existing item goal %s", details.Body.String())
	}
	// Issue #412: a goal above 3 lines or 300 characters is refused.
	long := strings.Repeat("Light Linux distro. ", 500)
	assertError(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", `{"purchaseGoal":"`+long+`"}`), 400, "INVALID_PURCHASE_GOAL", "The purchase goal must have at most 3 lines and 300 characters.")
	within := strings.Repeat("Light Linux distro. ", 15)
	saved := callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", `{"purchaseGoal":"`+within+`"}`)
	want := `{"changed":true,"purchaseGoal":"` + strings.TrimSpace(within) + `","reviewStarted":false}`
	if saved.Code != 200 || strings.TrimSpace(saved.Body.String()) != want {
		t.Fatalf("save %d %s", saved.Code, saved.Body.String())
	}
	if details := callPath(server, http.MethodGet, "/api/v1/items/lbc", ""); !strings.Contains(details.Body.String(), `"purchaseGoal":"`+strings.TrimSpace(within)+`"`) {
		t.Fatal("goal not returned in details")
	}
	assertError(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", `{"purchaseGoal":3}`), 400, "INVALID_JSON", "")
	assertError(t, callPath(server, http.MethodPut, "/api/v1/items/lbc/purchase-goal", `{}`), 400, "INVALID_JSON", "")
	assertError(t, callPath(server, http.MethodPut, "/api/v1/items/missing/purchase-goal", `{"purchaseGoal":""}`), 404, "ITEM_NOT_FOUND", "Tracked item was not found.")
	// Issue #305 (TC-006): Amazon goals are saved and start no review.
	if saved := callPath(server, http.MethodPut, "/api/v1/items/amz/purchase-goal", `{"purchaseGoal":" gift "}`); saved.Code != 200 ||
		strings.TrimSpace(saved.Body.String()) != `{"changed":true,"purchaseGoal":"gift","reviewStarted":false}` {
		t.Fatalf("Amazon save %d %s", saved.Code, saved.Body.String())
	}
	recorder := callPath(server, http.MethodPost, "/api/v1/items/lbc/purchase-goal", "")
	assertError(t, recorder, 405, "METHOD_NOT_ALLOWED", "")
	if recorder.Header().Get("Allow") != "PUT" {
		t.Fatalf("Allow %q", recorder.Header().Get("Allow"))
	}
}
