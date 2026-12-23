package httpapi

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"pricefollower.local/config"
	"pricefollower.local/internal/renewal"
	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
)

// Issue #419: renewing the LeBoncoin session with a browser running on the server.

const renewalsPath = settingsPath + "/renewals"

const (
	notOfferedMessage      = "A renewal is only offered when the saved LeBoncoin session was rejected, failed, expired or was revoked."
	renewalNotFoundMessage = "The renewal was not found."
	invalidInputMessage    = "The input events are not valid."
)

// Messages of the API contract by failure cause.
var renewalFailureMessages = map[string]string{
	"browser_start":     "The server could not start a browser for the renewal. Try again later, or paste a session in Settings (for example one captured with the desktop helper).",
	"unreachable":       "LeBoncoin could not be reached from the server. Try again later, or paste a session in Settings (for example one captured with the desktop helper).",
	"browser_lost":      "The server browser stopped unexpectedly. Try again, or paste a session in Settings (for example one captured with the desktop helper).",
	"time_limit":        "The time limit of 10 minutes was reached before LeBoncoin gave a session. Start a renewal again, or paste a session in Settings (for example one captured with the desktop helper).",
	"save_failed":       "The session could not be saved. Try again, or paste a session in Settings (for example one captured with the desktop helper).",
	"started_elsewhere": "A renewal was started elsewhere, for example in another tab or on another device. This one ended and saved nothing.",
}

type renewalObject struct {
	ID               string  `json:"id"`
	State            string  `json:"state"`
	Cause            *string `json:"cause"`
	Message          *string `json:"message"`
	RemainingSeconds int     `json:"remainingSeconds"`
	Frame            int64   `json:"frame"`
	Viewport         struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	} `json:"viewport"`
}

func (r renewalObject) cause() string {
	if r.Cause == nil {
		return ""
	}
	return *r.Cause
}

func (r renewalObject) message() string {
	if r.Message == nil {
		return ""
	}
	return *r.Message
}

func (r renewalObject) final() bool {
	return r.State == "renewed" || r.State == "cancelled" || r.State == "failed"
}

// fastRenewal is the timing of most tests: quick observations, generous abandonment and limit.
var fastRenewal = renewal.Timing{Poll: 20 * time.Millisecond, Abandon: 10 * time.Second}

type renewalAPI struct {
	server   *Server
	database *store.Store
	config   config.Config
	driver   *fakeDriver
	site     *fakeSite
}

func newRenewalAPI(t *testing.T, page string, timing renewal.Timing) *renewalAPI {
	t.Helper()
	site := newFakeSite(t, page)
	driver := &fakeDriver{site: site}
	cfg := config.Config{DataDirectory: t.TempDir(), Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour, UserAgent: "test"}
	database, err := store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	items := service.NewWithOptions(cfg, database, service.Options{RenewalDriver: driver, RenewalTiming: timing})
	t.Cleanup(items.Close)
	return &renewalAPI{server: New(cfg, items), database: database, config: cfg, driver: driver, site: site}
}

// rejectSession saves value as owner's session and records a rejected attempt, so Settings shows the warning.
func rejectSession(t *testing.T, database *store.Store, owner int64, value string) {
	t.Helper()
	storeSecrets(t, database, owner, &value, nil)
	finishSessionAttempt(t, database, owner, store.LeboncoinSessionOutcome{Attempt: "rejected"})
}

func decodeRenewal(t *testing.T, recorder *httptest.ResponseRecorder) renewalObject {
	t.Helper()
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil || len(envelope) != 1 || envelope["renewal"] == nil {
		t.Fatalf("no renewal envelope (status %d): %s", recorder.Code, recorder.Body.String())
	}
	var object renewalObject
	if err := json.Unmarshal(envelope["renewal"], &object); err != nil {
		t.Fatalf("renewal %s: %v", envelope["renewal"], err)
	}
	return object
}

func (a *renewalAPI) start(t *testing.T, auth, body string) renewalObject {
	t.Helper()
	recorder := request(t, a.server, http.MethodPost, renewalsPath, body, auth)
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("start a renewal: status %d, want 202: %s", recorder.Code, recorder.Body.String())
	}
	return decodeRenewal(t, recorder)
}

func (a *renewalAPI) get(t *testing.T, auth, id string) renewalObject {
	t.Helper()
	recorder := request(t, a.server, http.MethodGet, renewalsPath+"/"+id, "", auth)
	if recorder.Code != http.StatusOK {
		t.Fatalf("get the renewal: status %d, want 200: %s", recorder.Code, recorder.Body.String())
	}
	return decodeRenewal(t, recorder)
}

// wait polls the renewal (the heartbeat) until done reports true, or fails after 5 s.
func (a *renewalAPI) wait(t *testing.T, auth, id, what string, done func(renewalObject) bool) renewalObject {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		current := a.get(t, auth, id)
		if done(current) {
			return current
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: renewal %+v (cause %q)", what, current, current.cause())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (a *renewalAPI) waitRunning(t *testing.T, auth, id string) renewalObject {
	t.Helper()
	return a.wait(t, auth, id, "the renewal is not running", func(r renewalObject) bool { return r.State == "running" || r.final() })
}

func (a *renewalAPI) waitFinal(t *testing.T, auth, id string) renewalObject {
	t.Helper()
	return a.wait(t, auth, id, "the renewal did not end", renewalObject.final)
}

// keepPolling polls the renewal for d, as the open view does, and returns the last state.
func (a *renewalAPI) keepPolling(t *testing.T, auth, id string, d time.Duration) renewalObject {
	t.Helper()
	deadline := time.Now().Add(d)
	current := a.get(t, auth, id)
	for time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
		current = a.get(t, auth, id)
	}
	return current
}

func (a *renewalAPI) input(t *testing.T, auth, id, body string) *httptest.ResponseRecorder {
	t.Helper()
	return request(t, a.server, http.MethodPost, renewalsPath+"/"+id+"/input", body, auth)
}

func (a *renewalAPI) click(t *testing.T, auth, id string) {
	t.Helper()
	recorder := a.input(t, auth, id, `{"events":[{"type":"mouse","action":"down","x":180,"y":300},{"type":"mouse","action":"up","x":180,"y":300}]}`)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("click: status %d, want 204: %s", recorder.Code, recorder.Body.String())
	}
}

func (a *renewalAPI) storedSession(t *testing.T, owner int64) string {
	t.Helper()
	session, _ := storedSecrets(t, a.database, owner)
	return storedValue(session.Value)
}

func waitUntil(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal(what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func (a *renewalAPI) waitPageClosed(t *testing.T, index int) {
	t.Helper()
	waitUntil(t, "the server browser was not ended", func() bool {
		page := a.driver.page(index)
		return page != nil && page.closedByServer()
	})
}

// renewalUsers creates the users (protected mode) and returns their login tokens and ids.
func renewalUsers(t *testing.T, server *Server, database *store.Store, names ...string) (map[string]string, map[string]int64) {
	t.Helper()
	ctx := context.Background()
	adminPassword, _, err := server.service.ResetAdminPassword(ctx)
	if err != nil {
		t.Fatal(err)
	}
	admin := login(t, server, "admin", adminPassword)
	tokens, ids := map[string]string{}, map[string]int64{}
	for _, name := range names {
		if recorder := request(t, server, http.MethodPost, "/api/v1/admin/users", `{"username":"`+name+`","password":"long enough pw"}`, admin); recorder.Code != http.StatusCreated {
			t.Fatalf("create %s: %s", name, recorder.Body.String())
		}
		user, err := database.UserByUsername(ctx, name)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = user.ID
		tokens[name] = login(t, server, name, "long enough pw")
	}
	return tokens, ids
}

// refuseSessionWrites makes the database refuse every change of the LeBoncoin session, as a read-only
// database does, while reads keep working.
func refuseSessionWrites(t *testing.T, cfg config.Config) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(cfg.DataDirectory, "pricefollower.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER refuse_session_writes BEFORE UPDATE ON leboncoin_session BEGIN SELECT RAISE(ABORT, 'attempt to write a readonly database'); END`); err != nil {
		t.Fatal(err)
	}
}

// TC-004

func TestRenewalStart_TC004_StartIsAcceptedAndIgnoresOtherFields(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	gate := make(chan struct{})
	api.driver.setGate(gate)
	t.Cleanup(func() { close(gate) })
	rejectSession(t, api.database, 0, secretS)
	storeSecrets(t, api.database, 0, nil, text(secretT))
	started := api.start(t, "", `{"viewport":{"width":360,"height":600},"claudeToken":{"value":"`+secretU+`"},"leboncoinSession":{"value":"datadome=`+secretN+`","revision":2},"value":"datadome=`+secretN+`"}`)
	if len(started.ID) != 32 || strings.Trim(started.ID, "0123456789abcdef") != "" || started.State != "starting" || started.Cause != nil || started.Message != nil ||
		started.RemainingSeconds != 600 || started.Frame != 0 || started.Viewport.Width != 360 || started.Viewport.Height != 600 {
		t.Fatalf("started renewal %+v", started)
	}
}

func TestRenewalStart_TC004_StartLeavesTheClaudeTokenUnchanged(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	storeSecrets(t, api.database, 0, nil, text(secretT))
	before := request(t, api.server, http.MethodGet, claudeTokenPath, "", "").Body.String()
	api.start(t, "", `{"claudeToken":{"value":"`+secretU+`"},"claudeTokenValue":"`+secretU+`"}`)
	if after := request(t, api.server, http.MethodGet, claudeTokenPath, "", "").Body.String(); after != before {
		t.Fatalf("the Claude token changed:\nbefore %s\nafter  %s", before, after)
	}
}

func TestRenewalStart_TC004_StartLeavesTheStoredSessionUnchanged(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	before := request(t, api.server, http.MethodGet, settingsPath, "", "").Body.String()
	started := api.start(t, "", `{"leboncoinSession":{"value":"datadome=`+secretN+`","revision":2}}`)
	api.waitRunning(t, "", started.ID)
	if after := request(t, api.server, http.MethodGet, settingsPath, "", "").Body.String(); after != before {
		t.Fatalf("the session changed:\nbefore %s\nafter  %s", before, after)
	}
	if got := api.storedSession(t, 0); got != secretS {
		t.Fatalf("stored session %q, want the earlier one", got)
	}
}

func TestRenewalStart_TC004_EmptyBodyUsesTheDefaultViewport(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	if started.Viewport.Width != 1024 || started.Viewport.Height != 700 {
		t.Fatalf("viewport %+v, want 1024 × 700", started.Viewport)
	}
}

func TestRenewalStart_TC004_InvalidViewportIsRefused(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	for _, body := range []string{`{"viewport":{"width":319,"height":600}}`, `{"viewport":{"width":1281,"height":600}}`, `{"viewport":{"width":360,"height":359}}`,
		`{"viewport":{"width":360,"height":1001}}`, `{"viewport":{"width":"360","height":600}}`, `{"viewport":"large"}`} {
		assertError(t, request(t, api.server, http.MethodPost, renewalsPath, body, ""), http.StatusBadRequest, "INVALID_REQUEST",
			"Request must be empty or contain a valid viewport (width 320–1280, height 360–1000).")
	}
	if api.driver.startCount() != 0 {
		t.Fatalf("a refused start launched %d browsers", api.driver.startCount())
	}
}

// TC-002 and TC-033 on the server: no renewal without the Settings warning.
func TestRenewalStart_TC002_RefusedWithoutWarning(t *testing.T) {
	for _, setup := range []struct {
		name  string
		apply func(t *testing.T, database *store.Store)
	}{
		{"no saved session", func(*testing.T, *store.Store) {}},
		{"saved never used", func(t *testing.T, database *store.Store) { storeSecrets(t, database, 0, text(secretS), nil) }},
		{"last attempt accepted", func(t *testing.T, database *store.Store) {
			storeSecrets(t, database, 0, text(secretS), nil)
			finishSessionAttempt(t, database, 0, store.LeboncoinSessionOutcome{Attempt: "accepted"})
		}},
	} {
		t.Run(setup.name, func(t *testing.T) {
			api := newRenewalAPI(t, "normal", fastRenewal)
			setup.apply(t, api.database)
			assertError(t, request(t, api.server, http.MethodPost, renewalsPath, "", ""), http.StatusConflict, "RENEWAL_NOT_OFFERED", notOfferedMessage)
			if api.driver.startCount() != 0 {
				t.Fatalf("a refused start launched %d browsers", api.driver.startCount())
			}
		})
	}
}

func TestRenewalStart_TC001_OfferedForEachWarning(t *testing.T) {
	for _, outcome := range []string{"rejected", "failed"} {
		t.Run(outcome, func(t *testing.T) {
			api := newRenewalAPI(t, "challenge", fastRenewal)
			storeSecrets(t, api.database, 0, text(secretS), nil)
			finishSessionAttempt(t, api.database, 0, store.LeboncoinSessionOutcome{Attempt: outcome})
			api.start(t, "", "")
		})
	}
	for _, kind := range []string{"expired", "revoked"} {
		t.Run(kind, func(t *testing.T) {
			api := newRenewalAPI(t, "challenge", fastRenewal)
			storeSecrets(t, api.database, 0, text(secretS), nil)
			outcome := store.LeboncoinSessionOutcome{Attempt: "accepted", Revoked: true}
			if kind == "expired" {
				past := time.Now().Add(-time.Minute)
				outcome = store.LeboncoinSessionOutcome{Attempt: "accepted", Renewed: true, Value: secretS + "-renewed", ExpiresAt: &past}
			}
			finishSessionAttempt(t, api.database, 0, outcome)
			api.start(t, "", "")
		})
	}
}

// TC-005

func TestRenewalInput_TC005_EventsReachThePageInOrder(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", `{"viewport":{"width":360,"height":600}}`)
	api.waitRunning(t, "", started.ID)
	recorder := api.input(t, "", started.ID, `{"events":[
		{"type":"mouse","action":"down","x":100,"y":200},
		{"type":"mouse","action":"move","x":150,"y":200},
		{"type":"mouse","action":"up","x":150,"y":200},
		{"type":"mouse","action":"wheel","x":150,"y":200,"deltaX":0,"deltaY":300},
		{"type":"key","key":"Enter"},
		{"type":"text","text":"abc"}]}`)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("input: status %d, want 204: %s", recorder.Code, recorder.Body.String())
	}
	want := []renewal.InputEvent{
		{Type: "mouse", Action: "down", X: 100, Y: 200},
		{Type: "mouse", Action: "move", X: 150, Y: 200},
		{Type: "mouse", Action: "up", X: 150, Y: 200},
		{Type: "mouse", Action: "wheel", X: 150, Y: 200, DeltaX: 0, DeltaY: 300},
		{Type: "key", Key: "Enter"},
		{Type: "text", Text: "abc"},
	}
	if got := api.driver.page(0).receivedEvents(); !reflect.DeepEqual(got, want) {
		t.Fatalf("events received by the page:\n got %+v\nwant %+v", got, want)
	}
}

func TestRenewalInput_TC005_NextFrameReflectsThePageChange(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	before := api.waitRunning(t, "", started.ID)
	api.click(t, "", started.ID)
	api.wait(t, "", started.ID, "the frame number did not increase after the input", func(r renewalObject) bool { return r.Frame > before.Frame })
}

func TestRenewalInput_TC005_FrameIsAJPEG(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	recorder := request(t, api.server, http.MethodGet, renewalsPath+"/"+started.ID+"/frame?n=1", "", "")
	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "image/jpeg" || recorder.Header().Get("Cache-Control") != "no-store" ||
		!strings.HasPrefix(recorder.Body.String(), "\xff\xd8") {
		t.Fatalf("frame: status %d, headers %v", recorder.Code, recorder.Header())
	}
}

func TestRenewalInput_TC005_InputBeforeThePageIsReadyIsRejected(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	gate := make(chan struct{})
	api.driver.setGate(gate)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	assertError(t, api.input(t, "", started.ID, `{"events":[{"type":"key","key":"Enter"}]}`), http.StatusConflict, "RENEWAL_NOT_RUNNING", "The renewal is not running.")
	close(gate)
	api.waitRunning(t, "", started.ID)
	time.Sleep(100 * time.Millisecond)
	if got := api.driver.page(0).receivedEvents(); len(got) != 0 {
		t.Fatalf("input sent before the page was ready was queued: %+v", got)
	}
}

func TestRenewalInput_TC005_MalformedInputIsRejectedAndNothingApplied(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", `{"viewport":{"width":360,"height":600}}`)
	api.waitRunning(t, "", started.ID)
	many := strings.TrimSuffix(strings.Repeat(`{"type":"key","key":"Enter"},`, 65), ",")
	for _, body := range []string{
		`not json`,
		`{}`,
		`{"events":[]}`,
		`{"events":[` + many + `]}`,
		`{"events":[{"type":"key","key":"Tab"}]}`,
		`{"events":[{"type":"key","key":"Escape"}]}`,
		`{"events":[{"type":"mouse","action":"down","x":361,"y":10}]}`,
		`{"events":[{"type":"mouse","action":"down","x":10,"y":-1}]}`,
		`{"events":[{"type":"mouse","action":"wheel","x":10,"y":10,"deltaX":0,"deltaY":2001}]}`,
		`{"events":[{"type":"mouse","action":"wheel","x":10,"y":10}]}`,
		`{"events":[{"type":"mouse","action":"click","x":10,"y":10}]}`,
		`{"events":[{"type":"navigate","url":"https://other.example/"}]}`,
		`{"events":[{"type":"text","text":""}]}`,
		`{"events":[{"type":"text","text":"a\u0007b"}]}`,
		`{"events":[{"type":"text","text":"` + strings.Repeat("a", 257) + `"}]}`,
		`{"events":[{"type":"mouse","action":"down","x":10,"y":10},{"type":"key","key":"Tab"}]}`,
	} {
		assertError(t, api.input(t, "", started.ID, body), http.StatusBadRequest, "INVALID_INPUT", invalidInputMessage)
	}
	if got := api.driver.page(0).receivedEvents(); len(got) != 0 {
		t.Fatalf("invalid input reached the page: %+v", got)
	}
}

// TC-007

func TestRenewalWatch_TC007_NoInputIsProducedWithoutTheOperator(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.keepPolling(t, "", started.ID, 3*time.Second)
	if got := api.driver.page(0).receivedEvents(); len(got) != 0 {
		t.Fatalf("the server acted on the page by itself: %+v", got)
	}
}

func TestRenewalWatch_TC007_ChallengeLeftAloneSavesNothing(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.keepPolling(t, "", started.ID, 3*time.Second)
	if got := api.storedSession(t, 0); got != secretS {
		t.Fatalf("stored session %q, want the earlier one", got)
	}
}

// TC-012

func TestRenewalSuccess_TC012_CompletedChallengeSavesTheCookie(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	api.site.show("challenge", "normal")
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.click(t, "", started.ID)
	api.waitFinal(t, "", started.ID)
	if got := api.storedSession(t, 0); got != renewedCookie {
		t.Fatalf("stored session %q, want %q", got, renewedCookie)
	}
}

func TestRenewalSuccess_TC012_StateIsRenewed(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	api.site.show("challenge", "normal")
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.click(t, "", started.ID)
	if final := api.waitFinal(t, "", started.ID); final.State != "renewed" || final.Cause != nil || final.Message != nil || final.RemainingSeconds != 0 {
		t.Fatalf("final renewal %+v", final)
	}
}

func TestRenewalSuccess_TC012_BrowserEnds(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	api.site.show("challenge", "normal")
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.click(t, "", started.ID)
	api.waitFinal(t, "", started.ID)
	api.waitPageClosed(t, 0)
}

// TC-013

func TestRenewalSuccess_TC013_NormalPageRenewsWithoutInput(t *testing.T) {
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	if final := api.waitFinal(t, "", started.ID); final.State != "renewed" {
		t.Fatalf("final renewal %+v (cause %q)", final, final.cause())
	}
	if got := api.storedSession(t, 0); got != renewedCookie {
		t.Fatalf("stored session %q, want %q", got, renewedCookie)
	}
	if got := api.driver.page(0).receivedEvents(); len(got) != 0 {
		t.Fatalf("input was sent to the page: %+v", got)
	}
}

// TC-014

func TestRenewalWatch_TC014_ChallengeAndBlockPagesNeverSave(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.keepPolling(t, "", started.ID, 1500*time.Millisecond)
	api.site.show("block", "")
	if last := api.keepPolling(t, "", started.ID, 1500*time.Millisecond); last.State != "running" {
		t.Fatalf("renewal %+v (cause %q), want still running", last, last.cause())
	}
	if got := api.storedSession(t, 0); got != secretS {
		t.Fatalf("stored session %q, want the earlier one", got)
	}
}

// TC-016

func TestRenewalSuccess_TC016_SettingsShowTheNewSessionWithoutWarning(t *testing.T) {
	withSecretNet(t, 200)
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	session, _ := loadSettings(t, api.server, "")
	if session["saved"] != true || session["hint"] != "ALUE" || session["status"] != "active" || session["lastAttempt"] != nil || session["expiresAt"] != nil || session["revokedAt"] != nil {
		t.Fatalf("session after the renewal %v", session)
	}
}

func TestRenewalSuccess_TC016_RenewalIsNoLongerOffered(t *testing.T) {
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	assertError(t, request(t, api.server, http.MethodPost, renewalsPath, "", ""), http.StatusConflict, "RENEWAL_NOT_OFFERED", notOfferedMessage)
}

func TestRenewalSuccess_TC016_ClaudeTokenUnchanged(t *testing.T) {
	withSecretNet(t, 200)
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	storeSecrets(t, api.database, 0, nil, text(secretT))
	rejectStoredToken(t, api.database, 0)
	_, before := loadSettings(t, api.server, "")
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	if _, after := loadSettings(t, api.server, ""); !reflect.DeepEqual(after, before) {
		t.Fatalf("Claude token changed:\nbefore %v\nafter  %v", before, after)
	}
}

func TestRenewalSuccess_TC016_NoPriceCheckIsStarted(t *testing.T) {
	net := withSecretNet(t, 200)
	api := newRenewalAPI(t, "normal", fastRenewal)
	insertItem(t, api.database, "lbc", "leboncoin")
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	time.Sleep(200 * time.Millisecond)
	if got := net.sentCookies(); len(got) != 0 {
		t.Fatalf("the renewal started %d LeBoncoin checks", len(got))
	}
}

// TC-017

func renewThenCheck(t *testing.T) (*renewalAPI, *secretNet) {
	t.Helper()
	net := withSecretNet(t, 200)
	api := newRenewalAPI(t, "normal", fastRenewal)
	insertItem(t, api.database, "lbc", "leboncoin")
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	if final := api.waitFinal(t, "", started.ID); final.State != "renewed" {
		t.Fatalf("final renewal %+v (cause %q)", final, final.cause())
	}
	return api, net
}

func refreshAndWaitCookie(t *testing.T, server *Server, net *secretNet, count int) string {
	t.Helper()
	if recorder := callPath(server, http.MethodPost, "/api/v1/items/lbc/refresh", ""); recorder.Code != http.StatusAccepted {
		t.Fatalf("refresh: %d %s", recorder.Code, recorder.Body.String())
	}
	waitUntil(t, "the LeBoncoin check was not made", func() bool { return len(net.sentCookies()) >= count })
	return net.sentCookies()[count-1]
}

func TestRenewalSuccess_TC017_NextCheckSendsTheRenewedSession(t *testing.T) {
	api, net := renewThenCheck(t)
	if got := refreshAndWaitCookie(t, api.server, net, 1); got != "datadome="+renewedCookie {
		t.Fatalf("cookie sent to LeBoncoin %q, want datadome=%s", got, renewedCookie)
	}
}

func TestRenewalSuccess_TC017_RenewedSessionSurvivesARestart(t *testing.T) {
	api, net := renewThenCheck(t)
	reopened, err := store.Open(api.config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { reopened.Close() })
	items := service.NewWithOptions(api.config, reopened, service.Options{RenewalDriver: &fakeDriver{site: api.site}})
	t.Cleanup(items.Close)
	if got := refreshAndWaitCookie(t, New(api.config, items), net, 1); got != "datadome="+renewedCookie {
		t.Fatalf("cookie sent after the restart %q, want datadome=%s", got, renewedCookie)
	}
}

// TC-018

func TestRenewalConcurrency_TC018_OldSettingsSaveGetsSessionChanged(t *testing.T) {
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	session, _ := loadSettings(t, api.server, "")
	revision := int64(session["revision"].(float64))
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	assertError(t, callPath(api.server, http.MethodPut, settingsSavePath, fmt.Sprintf(`{"leboncoinSession":{"value":"datadome=%s","revision":%d}}`, secretN, revision)),
		http.StatusConflict, "SESSION_CHANGED", sessionChangedMessage)
}

func TestRenewalConcurrency_TC018_RenewalValueIsSavedLast(t *testing.T) {
	for _, change := range []struct{ name, entry string }{
		{"replaced during the renewal", `"value":"datadome=` + secretN + `"`},
		{"removed during the renewal", `"remove":true`},
	} {
		t.Run(change.name, func(t *testing.T) {
			api := newRenewalAPI(t, "challenge", fastRenewal)
			api.site.show("challenge", "normal")
			rejectSession(t, api.database, 0, secretS)
			started := api.start(t, "", "")
			api.waitRunning(t, "", started.ID)
			session, _ := loadSettings(t, api.server, "")
			body := fmt.Sprintf(`{"leboncoinSession":{%s,"revision":%d}}`, change.entry, int64(session["revision"].(float64)))
			if recorder := callPath(api.server, http.MethodPut, settingsSavePath, body); recorder.Code != http.StatusOK {
				t.Fatalf("operator change during the renewal: %d %s", recorder.Code, recorder.Body.String())
			}
			api.click(t, "", started.ID)
			if final := api.waitFinal(t, "", started.ID); final.State != "renewed" {
				t.Fatalf("final renewal %+v (cause %q)", final, final.cause())
			}
			if got := api.storedSession(t, 0); got != renewedCookie {
				t.Fatalf("stored session %q, want the renewal's %q", got, renewedCookie)
			}
		})
	}
}

// TC-019

func TestRenewalCleanup_TC019_ProfileIsDeletedOnEveryEnding(t *testing.T) {
	for _, ending := range []struct {
		name   string
		page   string
		timing renewal.Timing
		end    func(t *testing.T, api *renewalAPI, id string)
	}{
		{"renewed", "normal", fastRenewal, func(*testing.T, *renewalAPI, string) {}},
		{"cancelled", "challenge", fastRenewal, func(t *testing.T, api *renewalAPI, id string) {
			api.waitRunning(t, "", id)
			request(t, api.server, http.MethodDelete, renewalsPath+"/"+id, "", "")
		}},
		{"failed", "challenge", fastRenewal, func(t *testing.T, api *renewalAPI, id string) {
			api.waitRunning(t, "", id)
			api.driver.page(0).kill()
		}},
		{"time limit", "challenge", renewal.Timing{Poll: 20 * time.Millisecond, Abandon: 10 * time.Second, Limit: 500 * time.Millisecond}, func(*testing.T, *renewalAPI, string) {}},
	} {
		t.Run(ending.name, func(t *testing.T) {
			api := newRenewalAPI(t, ending.page, ending.timing)
			rejectSession(t, api.database, 0, secretS)
			started := api.start(t, "", "")
			ending.end(t, api, started.ID)
			api.waitFinal(t, "", started.ID)
			profile := api.driver.profile(0)
			waitUntil(t, "the browser profile "+profile+" was not deleted", func() bool {
				_, err := os.Stat(profile)
				return errors.Is(err, os.ErrNotExist)
			})
		})
	}
}

func TestRenewalCleanup_TC019_OnlyTheSessionChanges(t *testing.T) {
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	storeSecrets(t, api.database, 0, nil, text(secretT))
	_, token := storedSecrets(t, api.database, 0)
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	assertStoredToken(t, api.database, 0, token)
}

func TestRenewalCleanup_TC019_SecondRenewalStartsWithAnEmptyProfile(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	first := api.start(t, "", "")
	api.waitRunning(t, "", first.ID)
	request(t, api.server, http.MethodDelete, renewalsPath+"/"+first.ID, "", "")
	api.waitFinal(t, "", first.ID)
	second := api.start(t, "", "")
	api.waitRunning(t, "", second.ID)
	api.driver.mu.Lock()
	defer api.driver.mu.Unlock()
	if len(api.driver.opens) != 2 || api.driver.opens[0].ProfileDir == api.driver.opens[1].ProfileDir || api.driver.profileFilesAtOpen[1] != 0 {
		t.Fatalf("profiles %+v, entries at open %v: the second renewal does not start from an empty profile", api.driver.opens, api.driver.profileFilesAtOpen)
	}
}

// TC-020

func TestRenewalSecrecy_TC020_ValueNeverInResponsesOrLogs(t *testing.T) {
	logs := captureSecretLogs(t)
	api := newRenewalAPI(t, "challenge", fastRenewal)
	api.site.show("challenge", "normal")
	rejectSession(t, api.database, 0, secretS)
	var responses []string
	record := func(recorder *httptest.ResponseRecorder) *httptest.ResponseRecorder {
		responses = append(responses, responseText(recorder))
		return recorder
	}
	started := decodeRenewal(t, record(request(t, api.server, http.MethodPost, renewalsPath, "", "")))
	api.waitRunning(t, "", started.ID)
	record(request(t, api.server, http.MethodGet, renewalsPath+"/"+started.ID+"/frame", "", ""))
	record(api.input(t, "", started.ID, `{"events":[{"type":"mouse","action":"down","x":180,"y":300},{"type":"mouse","action":"up","x":180,"y":300}]}`))
	waitUntil(t, "the renewal did not end", func() bool {
		return decodeRenewal(t, record(request(t, api.server, http.MethodGet, renewalsPath+"/"+started.ID, "", ""))).final()
	})
	record(request(t, api.server, http.MethodDelete, renewalsPath+"/"+started.ID, "", ""))
	record(request(t, api.server, http.MethodGet, settingsPath, "", ""))
	record(request(t, api.server, http.MethodGet, claudeTokenPath, "", ""))
	record(request(t, api.server, http.MethodPost, renewalsPath, "", ""))
	if got := api.storedSession(t, 0); got != renewedCookie {
		t.Fatalf("precondition: stored session %q, want %q", got, renewedCookie)
	}
	assertNoSecret(t, "renewal and settings responses", strings.Join(responses, "\n"), renewedCookie)
	assertNoSecret(t, "logs", logs.String(), renewedCookie)
}

// TC-021

func TestRenewalCancel_TC021_CancelEndsTheBrowser(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	if recorder := request(t, api.server, http.MethodDelete, renewalsPath+"/"+started.ID, "", ""); recorder.Code != http.StatusNoContent {
		t.Fatalf("cancel: %d %s", recorder.Code, recorder.Body.String())
	}
	api.waitPageClosed(t, 0)
	if got := api.get(t, "", started.ID); got.State != "cancelled" || got.Cause != nil {
		t.Fatalf("renewal after cancel %+v", got)
	}
}

func TestRenewalCancel_TC021_SessionHintAndWarningUnchanged(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	before := request(t, api.server, http.MethodGet, settingsPath, "", "").Body.String()
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	request(t, api.server, http.MethodDelete, renewalsPath+"/"+started.ID, "", "")
	api.waitFinal(t, "", started.ID)
	if after := request(t, api.server, http.MethodGet, settingsPath, "", "").Body.String(); after != before {
		t.Fatalf("the session changed:\nbefore %s\nafter  %s", before, after)
	}
}

func TestRenewalCancel_TC021_OfferIsAvailableAgain(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	request(t, api.server, http.MethodDelete, renewalsPath+"/"+started.ID, "", "")
	api.waitFinal(t, "", started.ID)
	api.start(t, "", "")
}

func TestRenewalCancel_TC021_CancelTwiceIsIdempotent(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	for attempt := 1; attempt <= 2; attempt++ {
		if recorder := request(t, api.server, http.MethodDelete, renewalsPath+"/"+started.ID, "", ""); recorder.Code != http.StatusNoContent {
			t.Fatalf("cancel %d: %d %s", attempt, recorder.Code, recorder.Body.String())
		}
	}
	if got := api.get(t, "", started.ID); got.State != "cancelled" {
		t.Fatalf("renewal after two cancels %+v", got)
	}
}

func TestRenewalCancel_TC021_CancelKeepsARenewedState(t *testing.T) {
	api := newRenewalAPI(t, "normal", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitFinal(t, "", started.ID)
	if recorder := request(t, api.server, http.MethodDelete, renewalsPath+"/"+started.ID, "", ""); recorder.Code != http.StatusNoContent {
		t.Fatalf("cancel after the end: %d %s", recorder.Code, recorder.Body.String())
	}
	if got := api.get(t, "", started.ID); got.State != "renewed" {
		t.Fatalf("renewal after a late cancel %+v", got)
	}
}

func TestRenewalRoutes_TC021_UnknownIDsAndMethods(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	unknown := strings.Repeat("a", 32)
	for _, path := range []string{renewalsPath + "/" + unknown, renewalsPath + "/" + unknown + "/frame", renewalsPath + "/not-an-id"} {
		assertError(t, request(t, api.server, http.MethodGet, path, "", ""), http.StatusNotFound, "RENEWAL_NOT_FOUND", renewalNotFoundMessage)
	}
	assertError(t, request(t, api.server, http.MethodDelete, renewalsPath+"/"+unknown, "", ""), http.StatusNotFound, "RENEWAL_NOT_FOUND", renewalNotFoundMessage)
	assertError(t, api.input(t, "", unknown, `{"events":[{"type":"key","key":"Enter"}]}`), http.StatusNotFound, "RENEWAL_NOT_FOUND", renewalNotFoundMessage)
	for _, check := range []struct{ method, path, allow string }{
		{http.MethodGet, renewalsPath, "POST"},
		{http.MethodPut, renewalsPath + "/" + unknown, "GET, DELETE"},
		{http.MethodPost, renewalsPath + "/" + unknown + "/frame", "GET"},
		{http.MethodGet, renewalsPath + "/" + unknown + "/input", "POST"},
	} {
		recorder := request(t, api.server, check.method, check.path, "", "")
		assertError(t, recorder, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "")
		if recorder.Header().Get("Allow") != check.allow {
			t.Fatalf("%s %s: Allow %q, want %q", check.method, check.path, recorder.Header().Get("Allow"), check.allow)
		}
	}
}

// TC-022

func TestRenewalAbandon_TC022_UnwatchedRenewalEnds(t *testing.T) {
	api := newRenewalAPI(t, "challenge", renewal.Timing{Poll: 20 * time.Millisecond, Abandon: 300 * time.Millisecond})
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	api.waitPageClosed(t, 0)
	if got := api.storedSession(t, 0); got != secretS {
		t.Fatalf("stored session %q, want the earlier one", got)
	}
}

func TestRenewalAbandon_TC022_WatchedRenewalKeepsRunning(t *testing.T) {
	api := newRenewalAPI(t, "challenge", renewal.Timing{Poll: 20 * time.Millisecond, Abandon: 300 * time.Millisecond})
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	api.waitRunning(t, "", started.ID)
	if last := api.keepPolling(t, "", started.ID, time.Second); last.State != "running" {
		t.Fatalf("a polled renewal ended: %+v (cause %q)", last, last.cause())
	}
}

func TestRenewalAbandon_TC022_LogoutEndsTheRenewal(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	tokens, ids := renewalUsers(t, api.server, api.database, "alice")
	rejectSession(t, api.database, ids["alice"], secretS)
	started := api.start(t, tokens["alice"], "")
	api.waitRunning(t, tokens["alice"], started.ID)
	if recorder := request(t, api.server, http.MethodPost, logoutPath, "", tokens["alice"]); recorder.Code != http.StatusNoContent {
		t.Fatalf("logout: %d %s", recorder.Code, recorder.Body.String())
	}
	api.waitPageClosed(t, 0)
	if got := api.storedSession(t, ids["alice"]); got != secretS {
		t.Fatalf("stored session %q, want the earlier one", got)
	}
}

// TC-024

func TestRenewalLimit_TC024_TimeLimitEndsTheRenewal(t *testing.T) {
	api := newRenewalAPI(t, "challenge", renewal.Timing{Poll: 20 * time.Millisecond, Abandon: 10 * time.Second, Limit: 500 * time.Millisecond})
	rejectSession(t, api.database, 0, secretS)
	started := api.start(t, "", "")
	final := api.waitFinal(t, "", started.ID)
	if final.State != "failed" || final.cause() != "time_limit" || final.message() != renewalFailureMessages["time_limit"] {
		t.Fatalf("final renewal %+v (cause %q, message %q)", final, final.cause(), final.message())
	}
	api.waitPageClosed(t, 0)
	if got := api.storedSession(t, 0); got != secretS {
		t.Fatalf("stored session %q, want the earlier one", got)
	}
}

// TC-027

func TestRenewalFailure_TC027_EachFaultHasItsOwnCause(t *testing.T) {
	for _, fault := range []struct {
		cause  string
		timing renewal.Timing
		before func(t *testing.T, api *renewalAPI)
		during func(t *testing.T, api *renewalAPI, id string)
	}{
		{"browser_start", fastRenewal, func(t *testing.T, api *renewalAPI) {
			api.driver.setOpenError(fmt.Errorf("%w: no Chromium installed", renewal.ErrBrowserStart))
		}, nil},
		{"unreachable", fastRenewal, func(t *testing.T, api *renewalAPI) { api.site.server.Close() }, nil},
		{"browser_lost", fastRenewal, nil, func(t *testing.T, api *renewalAPI, id string) {
			api.waitRunning(t, "", id)
			api.driver.page(0).kill()
		}},
		{"save_failed", fastRenewal, nil, func(t *testing.T, api *renewalAPI, id string) {
			api.site.show("challenge", "normal")
			api.waitRunning(t, "", id)
			refuseSessionWrites(t, api.config)
			api.click(t, "", id)
		}},
		{"time_limit", renewal.Timing{Poll: 20 * time.Millisecond, Abandon: 10 * time.Second, Limit: 500 * time.Millisecond}, nil, nil},
	} {
		t.Run(fault.cause, func(t *testing.T) {
			api := newRenewalAPI(t, "challenge", fault.timing)
			rejectSession(t, api.database, 0, secretS)
			if fault.before != nil {
				fault.before(t, api)
			}
			started := api.start(t, "", "")
			if fault.during != nil {
				fault.during(t, api, started.ID)
			}
			final := api.waitFinal(t, "", started.ID)
			if final.State != "failed" || final.cause() != fault.cause || final.message() != renewalFailureMessages[fault.cause] {
				t.Fatalf("final renewal %+v (cause %q, message %q), want failed %s", final, final.cause(), final.message(), fault.cause)
			}
			if strings.Contains(strings.ToLower(final.message()), "renewed") {
				t.Fatalf("failure message says renewed: %q", final.message())
			}
			if got := api.storedSession(t, 0); got != secretS {
				t.Fatalf("stored session %q, want the earlier one", got)
			}
			if page := api.driver.page(0); page != nil {
				waitUntil(t, "the server browser was not ended", page.isClosed)
			}
		})
	}
}

// TC-029

func TestRenewalOwnership_TC029_RenewalChangesOnlyTheOwnersSession(t *testing.T) {
	api := newRenewalAPI(t, "normal", fastRenewal)
	tokens, ids := renewalUsers(t, api.server, api.database, "alice", "bob")
	rejectSession(t, api.database, ids["alice"], secretS)
	rejectSession(t, api.database, ids["bob"], secretN)
	bobBefore, _ := storedSecrets(t, api.database, ids["bob"])
	started := api.start(t, tokens["alice"], "")
	if final := api.waitFinal(t, tokens["alice"], started.ID); final.State != "renewed" {
		t.Fatalf("final renewal %+v (cause %q)", final, final.cause())
	}
	if got := api.storedSession(t, ids["alice"]); got != renewedCookie {
		t.Fatalf("alice's session %q, want %q", got, renewedCookie)
	}
	assertStoredSession(t, api.database, ids["bob"], bobBefore)
}

func TestRenewalOwnership_TC029_OtherUserCannotReachTheRenewal(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	tokens, ids := renewalUsers(t, api.server, api.database, "alice", "bob")
	rejectSession(t, api.database, ids["alice"], secretS)
	rejectSession(t, api.database, ids["bob"], secretN)
	started := api.start(t, tokens["alice"], "")
	api.waitRunning(t, tokens["alice"], started.ID)
	for _, call := range []struct{ method, path, body string }{
		{http.MethodGet, renewalsPath + "/" + started.ID, ""},
		{http.MethodGet, renewalsPath + "/" + started.ID + "/frame", ""},
		{http.MethodPost, renewalsPath + "/" + started.ID + "/input", `{"events":[{"type":"key","key":"Enter"}]}`},
		{http.MethodDelete, renewalsPath + "/" + started.ID, ""},
	} {
		assertError(t, request(t, api.server, call.method, call.path, call.body, tokens["bob"]), http.StatusNotFound, "RENEWAL_NOT_FOUND", renewalNotFoundMessage)
	}
	if got := api.get(t, tokens["alice"], started.ID); got.State != "running" {
		t.Fatalf("bob's requests changed alice's renewal: %+v", got)
	}
	if got := api.driver.page(0).receivedEvents(); len(got) != 0 {
		t.Fatalf("bob's input reached alice's browser: %+v", got)
	}
}

func TestRenewalOwnership_TC029_AccessRules(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	renewalUsers(t, api.server, api.database, "alice")
	assertError(t, request(t, api.server, http.MethodPost, renewalsPath, "", ""), http.StatusUnauthorized, "AUTH_REQUIRED", "")
	adminPassword, _, err := api.server.service.ResetAdminPassword(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	admin := login(t, api.server, "admin", adminPassword)
	assertError(t, request(t, api.server, http.MethodPost, renewalsPath, "", admin), http.StatusForbidden, "FORBIDDEN", "")
}

// TC-030

func TestRenewalOwnership_TC030_SecondStartEndsTheFirst(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	first := api.start(t, "", "")
	api.waitRunning(t, "", first.ID)
	api.start(t, "", "")
	ended := api.waitFinal(t, "", first.ID)
	if ended.State != "failed" || ended.cause() != "started_elsewhere" || ended.message() != renewalFailureMessages["started_elsewhere"] {
		t.Fatalf("first renewal %+v (cause %q, message %q)", ended, ended.cause(), ended.message())
	}
}

func TestRenewalOwnership_TC030_OnlyOneBrowserPerOwner(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	first := api.start(t, "", "")
	api.waitRunning(t, "", first.ID)
	second := api.start(t, "", "")
	api.waitRunning(t, "", second.ID)
	if got := api.driver.mostRunning(); got != 1 {
		t.Fatalf("%d server browsers ran at once for one owner", got)
	}
}

func TestRenewalOwnership_TC030_SecondRenewalSavesTheSharedSession(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	api.site.show("challenge", "normal")
	rejectSession(t, api.database, 0, secretS)
	first := api.start(t, "", "")
	api.waitRunning(t, "", first.ID)
	second := api.start(t, "", "")
	api.waitRunning(t, "", second.ID)
	api.click(t, "", second.ID)
	if final := api.waitFinal(t, "", second.ID); final.State != "renewed" {
		t.Fatalf("second renewal %+v (cause %q)", final, final.cause())
	}
	if got := api.storedSession(t, 0); got != renewedCookie {
		t.Fatalf("shared session %q, want %q", got, renewedCookie)
	}
}

func TestRenewalOwnership_TC030_RenewalsOfTwoUsersRunIndependently(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	tokens, ids := renewalUsers(t, api.server, api.database, "alice", "bob")
	rejectSession(t, api.database, ids["alice"], secretS)
	rejectSession(t, api.database, ids["bob"], secretN)
	alice := api.start(t, tokens["alice"], "")
	api.waitRunning(t, tokens["alice"], alice.ID)
	bob := api.start(t, tokens["bob"], "")
	api.waitRunning(t, tokens["bob"], bob.ID)
	if got := api.get(t, tokens["alice"], alice.ID); got.State != "running" {
		t.Fatalf("bob's start ended alice's renewal: %+v (cause %q)", got, got.cause())
	}
}

// TC-032

func TestRenewalPaste_TC032_PasteWithWarningStillSaves(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	session, _ := loadSettings(t, api.server, "")
	body := fmt.Sprintf(`{"leboncoinSession":{"value":"Cookie: a=1; datadome=%s","revision":%d}}`, secretN, int64(session["revision"].(float64)))
	saved := callPath(api.server, http.MethodPut, settingsSavePath, body)
	if saved.Code != http.StatusOK {
		t.Fatalf("paste: %d %s", saved.Code, saved.Body.String())
	}
	if got := decodeObject(t, saved, "session"); got["hint"] != "n0p1" || got["status"] != "active" || got["lastAttempt"] != nil {
		t.Fatalf("pasted session %v", got)
	}
}

func TestRenewalPaste_TC032_RemoveWithWarningStillRemoves(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	session, _ := loadSettings(t, api.server, "")
	body := fmt.Sprintf(`{"leboncoinSession":{"remove":true,"revision":%d}}`, int64(session["revision"].(float64)))
	removed := callPath(api.server, http.MethodPut, settingsSavePath, body)
	if removed.Code != http.StatusOK {
		t.Fatalf("remove: %d %s", removed.Code, removed.Body.String())
	}
	if got := decodeObject(t, removed, "session"); got["saved"] != false || got["hint"] != nil || got["status"] != "none" {
		t.Fatalf("removed session %v", got)
	}
}

func TestRenewalPaste_TC032_InvalidValueStillRejected(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	session, _ := loadSettings(t, api.server, "")
	body := fmt.Sprintf(`{"leboncoinSession":{"value":"datadome=","revision":%d}}`, int64(session["revision"].(float64)))
	assertError(t, callPath(api.server, http.MethodPut, settingsSavePath, body), http.StatusBadRequest, "INVALID_SESSION", "The datadome cookie value is empty.")
}

// TC-033

func TestRenewalPaste_TC033_CollectionSendsOnlyTheSavedSession(t *testing.T) {
	net := withSecretNet(t, 200)
	api := newRenewalAPI(t, "normal", fastRenewal)
	insertItem(t, api.database, "lbc", "leboncoin")
	rejectSession(t, api.database, 0, secretS)
	if got := refreshAndWaitCookie(t, api.server, net, 1); got != "datadome="+secretS {
		t.Fatalf("cookie sent to LeBoncoin %q, want datadome=%s", got, secretS)
	}
}

func TestRenewalPaste_TC033_CollectionLaunchesNoServerBrowser(t *testing.T) {
	net := withSecretNet(t, 200)
	api := newRenewalAPI(t, "normal", fastRenewal)
	insertItem(t, api.database, "lbc", "leboncoin")
	rejectSession(t, api.database, 0, secretS)
	refreshAndWaitCookie(t, api.server, net, 1)
	if got := api.driver.startCount(); got != 0 {
		t.Fatalf("a LeBoncoin check started %d server browsers", got)
	}
}
