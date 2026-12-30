package httpapi

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pricefollower.local/internal/model"
)

// TC-019 (issue #277): work of a user that is running when the user is removed saves nothing.
// Run with -race.

// heldTransport holds every outgoing request (listing fetch, Claude) until release is closed.
type heldTransport struct {
	entered  chan string
	release  chan struct{}
	finished atomic.Int32
	once     sync.Once
}

func (h *heldTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	select {
	case h.entered <- r.URL.Host:
	default:
	}
	<-h.release
	defer h.finished.Add(1)
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"content":[]}`)), Request: r}, nil
}

func (h *heldTransport) Release() { h.once.Do(func() { close(h.release) }) }

func holdOutgoingRequests(t *testing.T) *heldTransport {
	t.Helper()
	held := &heldTransport{entered: make(chan string, 16), release: make(chan struct{})}
	original := http.DefaultTransport
	http.DefaultTransport = held
	t.Cleanup(func() {
		held.Release()
		http.DefaultTransport = original
	})
	return held
}

func TestAccountRemoval_TC019_RunningPriceCheckAndAIReviewSaveNothing(t *testing.T) {
	server := newAccountServer(t)
	// Registered after the server, so its cleanup releases the held requests before the service closes.
	held := holdOutgoingRequests(t)
	seedUser(t, server, "alice", accountOldPassword)
	bob := seedUser(t, server, "bob", accountOldPassword)
	insertGoalItem(t, server.database, "bob-lbc", "Gaming", bob.ID)
	recordCheck(t, server.database, "bob-lbc", model.CollectionResult{Result: "success", AmountCents: 4500}, reviewCheckAt)
	saveOwnerToken(t, server.database, bob.ID, "sk-ant-oat01-bob")
	session := login(t, server.Server, "bob", accountOldPassword)

	expectStatus(t, request(t, server.Server, http.MethodPost, "/api/v1/items/bob-lbc/refresh", "", session), http.StatusAccepted, "price check")
	expectStatus(t, request(t, server.Server, http.MethodPost, "/api/v1/items/bob-lbc/ai-review", "", session), http.StatusAccepted, "AI review")
	for index := 0; index < 2; index++ {
		select {
		case <-held.entered:
		case <-time.After(5 * time.Second):
			t.Fatalf("%d of 2 outgoing requests held", index)
		}
	}
	expectStatus(t, removeUser(t, server, "bob"), http.StatusNoContent, "remove bob while his work runs")
	held.Release()
	waitUntil(t, "the held requests did not finish", func() bool { return held.finished.Load() >= 2 })
	// Give the finished work time to try to save its results.
	time.Sleep(300 * time.Millisecond)

	for _, check := range []struct {
		query string
		arg   any
	}{
		{"SELECT COUNT(*) FROM items WHERE owner_id = ?", bob.ID},
		{"SELECT COUNT(*) FROM items WHERE id = ?", "bob-lbc"},
		{"SELECT COUNT(*) FROM price_observations WHERE item_id = ?", "bob-lbc"},
		{"SELECT COUNT(*) FROM collection_attempts WHERE item_id = ?", "bob-lbc"},
		{"SELECT COUNT(*) FROM ai_reviews WHERE item_id = ?", "bob-lbc"},
		{"SELECT COUNT(*) FROM claude_token WHERE owner_id = ?", bob.ID},
		{"SELECT COUNT(*) FROM sessions WHERE user_id = ?", bob.ID},
	} {
		if got := ownerRows(t, server, check.query, check.arg); got != 0 {
			t.Errorf("%s: %d rows after the removal, want none", check.query, got)
		}
	}
	temporary := addUser(t, server, "bob")
	token, _ := loginUser(t, server, "bob", temporary)
	expectChanged(t, changePassword(t, server, token, temporary, accountNewPassword, accountNewPassword), "new bob chooses a password")
	if count := itemCount(t, server.Server, token); count != 0 {
		t.Fatalf("the new bob has %d items, want none", count)
	}
}

func TestAccountRemoval_TC019_RunningRenewalSavesNothing(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	api.site.show("challenge", "normal")
	tokens, ids := renewalUsers(t, api.server, api.database, "alice", "bob")
	rejectSession(t, api.database, ids["bob"], secretN)
	started := api.start(t, tokens["bob"], "")
	api.waitRunning(t, tokens["bob"], started.ID)

	adminPassword, _, err := api.server.service.ResetAdminPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	admin := login(t, api.server, "admin", adminPassword)
	if recorder := request(t, api.server, http.MethodDelete, adminUsersPath+"/bob", "", admin); recorder.Code != http.StatusNoContent {
		t.Fatalf("remove bob: %d %s", recorder.Code, recorder.Body.String())
	}
	waitUntil(t, "the server browser of bob's renewal was not ended", func() bool {
		page := api.driver.page(0)
		return page != nil && page.isClosed()
	})
	time.Sleep(300 * time.Millisecond)
	raw := costRawDatabase(t, api.config.DataDirectory)
	var rows int
	if err := raw.QueryRow("SELECT COUNT(*) FROM leboncoin_session WHERE owner_id = ?", ids["bob"]).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("bob's LeBoncoin session rows %d (%v), want none", rows, err)
	}
}
