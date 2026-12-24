package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pricefollower.local/config"
	"pricefollower.local/internal/service"
	"pricefollower.local/internal/store"
)

// HTTP server read and write timeouts (issue #411, FR-HTTP-TMO-001..008).

const (
	largeRoute         = "/test/large-response"
	largeResponseBytes = 64 << 20
	claudeTokenBody    = `{"claudeToken":{"value":"sk-ant-oat01-synthetic"}}`
)

// liveCase is one case of the concurrent group.
type liveCase struct {
	name string
	run  func(t *testing.T)
}

// runConcurrently runs every case as a subtest started from its own goroutine and waits for all of them.
// Parallel subtests are not used: their GOMAXPROCS limit would queue the long waits one behind the other.
func runConcurrently(t *testing.T, cases []liveCase) {
	t.Helper()
	var running sync.WaitGroup
	for _, c := range cases {
		running.Add(1)
		go func() {
			defer running.Done()
			t.Run(c.name, c.run)
		}()
	}
	running.Wait()
}

// loopbackOnly sends requests to 127.0.0.1 on the real network and answers every other outgoing
// request (listing fetches, the real Claude API) with 200 and an empty Claude answer.
type loopbackOnly struct{ real http.RoundTripper }

func (l loopbackOnly) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Hostname() == "127.0.0.1" {
		return l.real.RoundTrip(r)
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(`{"content":[]}`)), Request: r}, nil
}

// newLiveServer builds the application on a real SQLite database in a temporary directory.
func newLiveServer(t *testing.T, development bool, options service.Options) (*Server, config.Config) {
	t.Helper()
	cfg := config.Config{DataDirectory: t.TempDir(), Location: time.UTC, CheckTimes: []string{"08:00"}, StaleAfter: 36 * time.Hour, Development: development}
	database, err := store.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.Close() })
	items := service.NewWithOptions(cfg, database, options)
	t.Cleanup(items.Close)
	return New(cfg, items), cfg
}

// serveLive serves handler with the production constructor on a loopback listener and returns its address.
func serveLive(t *testing.T, handler http.Handler) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := NewHTTPServer("", handler)
	go server.Serve(listener)
	t.Cleanup(func() { server.Close() })
	return listener.Addr().String()
}

// liveClient is an HTTP client of its own, outside http.DefaultTransport.
func liveClient() *http.Client {
	return &http.Client{Transport: &http.Transport{}, Timeout: 70 * time.Second}
}

func liveDo(t *testing.T, method, url, body string, header http.Header) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatal(err)
	}
	for name, values := range header {
		req.Header[name] = values
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := liveClient().Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func readBody(t *testing.T, resp *http.Response) string {
	t.Helper()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read the response: %v", err)
	}
	return string(data)
}

func dial(t *testing.T, addr string) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

func writeRaw(t *testing.T, conn net.Conn, text string) {
	t.Helper()
	if _, err := io.WriteString(conn, text); err != nil {
		t.Fatalf("write the request: %v", err)
	}
}

// trickle writes data one byte per second from a goroutine until it is written or a write fails.
func trickle(conn net.Conn, data string) {
	go func() {
		for index := 0; index < len(data); index++ {
			if _, err := conn.Write([]byte{data[index]}); err != nil {
				return
			}
			time.Sleep(time.Second)
		}
	}()
}

// readUntilClosed reads conn until the server closes it; closed is false when within passes first.
func readUntilClosed(conn net.Conn, within time.Duration) (data []byte, closed bool) {
	conn.SetReadDeadline(time.Now().Add(within))
	var buffer bytes.Buffer
	_, err := io.Copy(&buffer, conn)
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return buffer.Bytes(), false
	}
	return buffer.Bytes(), true
}

// expectDropped checks that the server closed conn between 15 s and 20 s after start without a success answer.
func expectDropped(t *testing.T, conn net.Conn, start time.Time) {
	t.Helper()
	data, closed := readUntilClosed(conn, 25*time.Second)
	elapsed := time.Since(start)
	if !closed {
		t.Fatalf("the connection was still open %v after the request started (want closed between 15 s and 20 s)", elapsed)
	}
	if elapsed < 15*time.Second || elapsed > 20*time.Second {
		t.Fatalf("the connection was closed %v after the request started, want between 15 s and 20 s", elapsed)
	}
	if bytes.HasPrefix(data, []byte("HTTP/1.1 2")) {
		t.Fatalf("the dropped request received a success answer: %q", data)
	}
}

// sendSlowBody sends the headers of method path with the real Content-Length, then the body one byte per second.
func sendSlowBody(t *testing.T, addr, method, path, body string) (net.Conn, time.Time) {
	t.Helper()
	conn := dial(t, addr)
	start := time.Now()
	writeRaw(t, conn, fmt.Sprintf("%s %s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n", method, path, addr, len(body)))
	trickle(conn, body)
	return conn, start
}

func countRows(t *testing.T, cfg config.Config, table string) int {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(cfg.DataDirectory, "pricefollower.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM " + table).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// TC-001 and TC-013.
func testSlowBodyIsDropped(t *testing.T, development bool) {
	server, _ := newLiveServer(t, development, service.Options{})
	addr := serveLive(t, server.Handler())
	conn, start := sendSlowBody(t, addr, http.MethodPost, "/api/v1/items", addBody(1))
	expectDropped(t, conn, start)
	if count := itemCount(t, server, ""); count != 0 {
		t.Fatalf("%d items after the dropped add, want 0", count)
	}
}

// withLargeRoute adds a route answering 64 MiB; cut receives how long after the request its writes failed.
func withLargeRoute(next http.Handler, cut chan<- time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", next)
	mux.HandleFunc(largeRoute, func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		w.Header().Set("Content-Length", fmt.Sprint(largeResponseBytes))
		chunk := bytes.Repeat([]byte("x"), 64<<10)
		for written := 0; written < largeResponseBytes; written += len(chunk) {
			if _, err := w.Write(chunk); err != nil {
				cut <- time.Since(start)
				return
			}
		}
		cut <- -1
	})
	return mux
}

// TC-005 and TC-013. The loopback buffers are much smaller than the 64 MiB response, so the writes
// block until the write deadline; no client buffer setting is made.
func testUnreadResponseIsCutOff(t *testing.T, development bool) {
	server, _ := newLiveServer(t, development, service.Options{})
	cut := make(chan time.Duration, 1)
	addr := serveLive(t, withLargeRoute(server.Handler(), cut))
	conn := dial(t, addr)
	writeRaw(t, conn, "GET "+largeRoute+" HTTP/1.1\r\nHost: "+addr+"\r\n\r\n")

	time.Sleep(time.Second)
	other := make(chan int, 1)
	go func() {
		resp, err := liveClient().Get("http://" + addr + "/api/v1/items")
		if err != nil {
			other <- 0
			return
		}
		resp.Body.Close()
		other <- resp.StatusCode
	}()
	select {
	case status := <-other:
		if status != http.StatusOK {
			t.Fatalf("second client: status %d, want 200", status)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the second client was not answered while the first one reads nothing")
	}

	select {
	case elapsed := <-cut:
		if elapsed < 59*time.Second || elapsed > 65*time.Second {
			t.Fatalf("the response was cut off %v after the request, want between 59 s and 65 s (-1 = sent completely)", elapsed)
		}
	case <-time.After(70 * time.Second):
		t.Fatal("the unread response was still being sent 70 s after the request")
	}
	data, closed := readUntilClosed(conn, 10*time.Second)
	if !closed || len(data) >= largeResponseBytes {
		t.Fatalf("after the cut: closed %v, %d bytes received, want a closed connection with part of %d bytes", closed, len(data), largeResponseBytes)
	}
	if resp := liveDo(t, http.MethodGet, "http://"+addr+"/api/v1/items", "", nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("after the cut: status %d, want 200", resp.StatusCode)
	}
}

// TC-006 and TC-013.
func testOversizedHeadersAreRefused(t *testing.T, development bool) {
	server, _ := newLiveServer(t, development, service.Options{})
	addr := serveLive(t, server.Handler())
	conn := dial(t, addr)
	body := addBody(1)
	raw := fmt.Sprintf("POST /api/v1/items HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nX-Large: %s\r\nContent-Length: %d\r\n\r\n%s",
		addr, strings.Repeat("a", 1<<20), len(body), body)
	// The server may answer and close before the client finished writing.
	go io.WriteString(conn, raw)
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("read the answer to a 1 MiB header: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusRequestHeaderFieldsTooLarge {
		t.Fatalf("1 MiB header: status %d, want 431", resp.StatusCode)
	}
	if count := itemCount(t, server, ""); count != 0 {
		t.Fatalf("%d items after the refused request, want 0", count)
	}
}

func testSlowSettingsSaveIsDropped(t *testing.T) {
	server, _ := newLiveServer(t, false, service.Options{})
	saved := callPath(server, http.MethodPut, "/api/v1/settings", `{"leboncoinSession":{"value":"datadome=first","revision":0}}`)
	if saved.Code != http.StatusOK {
		t.Fatalf("first save: %d %s", saved.Code, saved.Body.String())
	}
	addr := serveLive(t, server.Handler())
	conn, start := sendSlowBody(t, addr, http.MethodPut, "/api/v1/settings", `{"leboncoinSession":{"value":"datadome=second","revision":1}}`)
	expectDropped(t, conn, start)
	got := callPath(server, http.MethodGet, settingsPath, "")
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"saved":true`) || !strings.Contains(got.Body.String(), `"revision":1,`) {
		t.Fatalf("settings after the dropped save: %d %s, want the first session at revision 1", got.Code, got.Body.String())
	}
}

func testSlowLoginIsDropped(t *testing.T) {
	server, cfg := newLiveServer(t, false, service.Options{})
	if _, err := server.service.CreateUser(context.Background(), "alice", limitPassword); err != nil {
		t.Fatal(err)
	}
	addr := serveLive(t, server.Handler())
	conn, start := sendSlowBody(t, addr, http.MethodPost, "/api/v1/auth/login", `{"username":"alice","password":"`+limitPassword+`"}`)
	expectDropped(t, conn, start)
	if count := countRows(t, cfg, "sessions"); count != 0 {
		t.Fatalf("%d sessions after the dropped login, want 0", count)
	}
	// Not counted: 4 more failures from the same address still allow a login (the 5th failure locks).
	failHTTPLogins(t, server, 4, "127.0.0.1:40000")
	expectHTTPLogin(t, postLogin(server, "127.0.0.1:40000", "alice", limitPassword), "login after the dropped one and 4 failures")
}

func testSlowClientWithoutBodyIsAnswered(t *testing.T) {
	server, _ := newLiveServer(t, false, service.Options{})
	added := addItem(t, server, "https://www.leboncoin.fr/ad/test/1")
	addr := serveLive(t, server.Handler())
	conn := dial(t, addr)
	start := time.Now()
	writeRaw(t, conn, "GET /api/v1/items HTTP/1.1\r\nHost: "+addr+"\r\n\r\n")
	trickle(conn, strings.Repeat("x", 30))
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatalf("GET /api/v1/items with a slow client: %v", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `"id":"`+added.ID+`"`) {
		t.Fatalf("GET /api/v1/items with a slow client: status %d, %v: %s", resp.StatusCode, err, body)
	}
	conn.SetReadDeadline(start.Add(20 * time.Second))
	_, err = io.Copy(io.Discard, reader)
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		t.Fatalf("the connection was still open 20 s after the start")
	}
}

func testLongSettingsSaveIsAnswered(t *testing.T) {
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Longer than the request read limit, shorter than the 20 s verification limit of the client.
		select {
		case <-time.After(19 * time.Second):
		case <-release:
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"content":[]}`)
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(release) })
	server, _ := newLiveServer(t, false, service.Options{ClaudeURL: slow.URL})
	addr := serveLive(t, server.Handler())
	start := time.Now()
	resp := liveDo(t, http.MethodPut, "http://"+addr+"/api/v1/settings", claudeTokenBody, nil)
	body := readBody(t, resp)
	if elapsed := time.Since(start); resp.StatusCode != http.StatusOK || elapsed < 18*time.Second {
		t.Fatalf("save with a verification of 19 s: status %d after %v, want 200 after the stub's answer: %s", resp.StatusCode, elapsed, body)
	}
	got := callPath(server, http.MethodGet, "/api/v1/settings/claude-token", "")
	if !strings.Contains(got.Body.String(), `"saved":true`) {
		t.Fatalf("token not saved: %s", got.Body.String())
	}
}

func testUnansweredVerificationIsUnreachable(t *testing.T) {
	release := make(chan struct{})
	silent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(silent.Close)
	t.Cleanup(func() { close(release) })
	server, _ := newLiveServer(t, false, service.Options{ClaudeURL: silent.URL})
	addr := serveLive(t, server.Handler())
	resp := liveDo(t, http.MethodPut, "http://"+addr+"/api/v1/settings", claudeTokenBody, nil)
	body := readBody(t, resp)
	if resp.StatusCode != http.StatusBadGateway || !strings.Contains(body, `"code":"CLAUDE_UNREACHABLE"`) {
		t.Fatalf("save with a verification that never answers: status %d: %s, want 502 CLAUDE_UNREACHABLE", resp.StatusCode, body)
	}
}

func testLoginWithWaitingChecksIsAnswered(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	var first atomic.Bool
	server, _ := newLiveServer(t, false, service.Options{BeforePasswordCheck: func(context.Context) {
		if first.CompareAndSwap(false, true) {
			close(entered)
			<-release
		}
	}})
	if _, err := server.service.CreateUser(context.Background(), "alice", limitPassword); err != nil {
		t.Fatal(err)
	}
	var released sync.Once
	var running sync.WaitGroup
	releaseAll := func() { released.Do(func() { close(release) }) }
	t.Cleanup(func() {
		releaseAll()
		running.Wait()
	})
	for index := 0; index < 3; index++ {
		running.Add(1)
		go func() {
			defer running.Done()
			postLogin(server, fmt.Sprintf("192.0.2.%d:1000", 40+index), "alice", limitPassword)
		}()
		if index == 0 {
			select {
			case <-entered:
			case <-time.After(5 * time.Second):
				t.Fatal("the password check was not held")
			}
		}
	}
	waitChecks := func(want int) {
		for deadline := time.Now().Add(5 * time.Second); service.WaitingLoginChecks() != want; time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("%d logins waiting, want %d", service.WaitingLoginChecks(), want)
			}
		}
	}
	waitChecks(2)
	addr := serveLive(t, server.Handler())
	answered := make(chan *http.Response, 1)
	go func() {
		resp, err := liveClient().Post("http://"+addr+"/api/v1/auth/login", "application/json", strings.NewReader(`{"username":"alice","password":"`+limitPassword+`"}`))
		if err != nil {
			answered <- nil
			return
		}
		resp.Body.Close()
		answered <- resp
	}()
	waitChecks(3)
	// The login waits longer than the request read limit before its check.
	time.Sleep(16 * time.Second)
	releaseAll()
	select {
	case resp := <-answered:
		if resp == nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("login behind 3 password checks: %+v, want 200", resp)
		}
		var cookie bool
		for _, c := range resp.Cookies() {
			cookie = cookie || (c.Name == sessionCookie && c.Value != "")
		}
		if !cookie {
			t.Fatal("login behind 3 password checks: no session cookie")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the login was not answered after the release")
	}
}

func testRenewalOverTheLiveServer(t *testing.T) {
	api := newRenewalAPI(t, "challenge", fastRenewal)
	rejectSession(t, api.database, 0, secretS)
	addr := serveLive(t, api.server.Handler())
	base := "http://" + addr + renewalsPath
	resp := liveDo(t, http.MethodPost, base, "", nil)
	var envelope struct{ Renewal renewalObject }
	if resp.StatusCode != http.StatusAccepted || json.Unmarshal([]byte(readBody(t, resp)), &envelope) != nil || envelope.Renewal.ID == "" {
		t.Fatalf("start a renewal: status %d, want 202 with the renewal", resp.StatusCode)
	}
	id := envelope.Renewal.ID
	t.Cleanup(func() { request(t, api.server, http.MethodDelete, renewalsPath+"/"+id, "", "") })
	api.waitRunning(t, "", id)
	frame := liveDo(t, http.MethodGet, base+"/"+id+"/frame?n=1", "", nil)
	if data := readBody(t, frame); frame.StatusCode != http.StatusOK || frame.Header.Get("Content-Type") != "image/jpeg" || !strings.HasPrefix(data, "\xff\xd8") {
		t.Fatalf("frame: status %d, Content-Type %q", frame.StatusCode, frame.Header.Get("Content-Type"))
	}
	input := liveDo(t, http.MethodPost, base+"/"+id+"/input", `{"events":[{"type":"key","key":"Enter"}]}`, nil)
	if input.StatusCode != http.StatusNoContent {
		t.Fatalf("input: status %d, want 204: %s", input.StatusCode, readBody(t, input))
	}
}

func testMaximumBodyAndManyItems(t *testing.T) {
	server, _ := newLiveServer(t, false, service.Options{})
	addr := serveLive(t, server.Handler())
	body := `{"url":"https://www.leboncoin.fr/ad/test/1"}`
	body += strings.Repeat(" ", maxGoalBodyBytes-len(body))
	if resp := liveDo(t, http.MethodPost, "http://"+addr+"/api/v1/items", body, nil); resp.StatusCode != http.StatusCreated {
		t.Fatalf("add with a 1 MiB body: status %d, want 201: %s", resp.StatusCode, readBody(t, resp))
	}

	many, _ := newLiveServer(t, false, service.Options{})
	var last string
	for n := 0; n < 100; n++ {
		last = addItem(t, many, fmt.Sprintf("https://www.leboncoin.fr/ad/test/%d", 1000+n)).ID
	}
	manyAddr := serveLive(t, many.Handler())
	list := liveDo(t, http.MethodGet, "http://"+manyAddr+"/api/v1/items", "", nil)
	var listed struct{ Items []json.RawMessage }
	if list.StatusCode != http.StatusOK || json.Unmarshal([]byte(readBody(t, list)), &listed) != nil || len(listed.Items) != 100 {
		t.Fatalf("list of 100 items: status %d, %d items", list.StatusCode, len(listed.Items))
	}
	if details := liveDo(t, http.MethodGet, "http://"+manyAddr+"/api/v1/items/"+last, "", nil); details.StatusCode != http.StatusOK {
		t.Fatalf("item details: status %d, want 200", details.StatusCode)
	}
}

func testIncompleteHeadersAreClosed(t *testing.T) {
	server, _ := newLiveServer(t, false, service.Options{})
	addr := serveLive(t, server.Handler())
	conn := dial(t, addr)
	start := time.Now()
	writeRaw(t, conn, "GET /api/v1/items HTTP/1.1\r\nHost: "+addr+"\r\n")
	_, closed := readUntilClosed(conn, 10*time.Second)
	if elapsed := time.Since(start); !closed || elapsed < 4*time.Second || elapsed >= 8*time.Second {
		t.Fatalf("incomplete header block: closed %v after %v, want closed after about 5 s (before 8 s)", closed, elapsed)
	}
}

func testIdleConnectionIsClosed(t *testing.T) {
	server, _ := newLiveServer(t, false, service.Options{})
	addr := serveLive(t, server.Handler())
	conn := dial(t, addr)
	writeRaw(t, conn, "GET /api/v1/items HTTP/1.1\r\nHost: "+addr+"\r\n\r\n")
	conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	reader := bufio.NewReader(conn)
	resp, err := http.ReadResponse(reader, nil)
	if err != nil {
		t.Fatalf("keep-alive request: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	answered := time.Now()
	conn.SetReadDeadline(answered.Add(70 * time.Second))
	_, err = io.Copy(io.Discard, reader)
	elapsed := time.Since(answered)
	var netErr net.Error
	if (errors.As(err, &netErr) && netErr.Timeout()) || elapsed < 59*time.Second || elapsed > 65*time.Second {
		t.Fatalf("idle keep-alive connection closed after %v (%v), want between 59 s and 65 s", elapsed, err)
	}
}

func skipLong(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("long timing test")
	}
}

// TestHTTPServerLimits_Live runs the long timing cases concurrently (about 70 s in total):
// TC-001, TC-002, TC-003, TC-004, TC-005, TC-006, TC-007, TC-008, TC-009, TC-010, TC-012 and TC-013.
func TestHTTPServerLimits_Live(t *testing.T) {
	skipLong(t)
	original := http.DefaultTransport
	http.DefaultTransport = loopbackOnly{real: original}
	t.Cleanup(func() { http.DefaultTransport = original })
	logs := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(logs) })
	runConcurrently(t, []liveCase{
		{"TC001_SlowItemBodyIsDropped", func(t *testing.T) { testSlowBodyIsDropped(t, false) }},
		{"TC002_SlowSettingsSaveIsDroppedAndSettingsUnchanged", testSlowSettingsSaveIsDropped},
		{"TC003_SlowLoginIsDroppedWithoutSessionOrFailure", testSlowLoginIsDropped},
		{"TC004_RequestWithoutBodyIsAnsweredToASlowClient", testSlowClientWithoutBodyIsAnswered},
		{"TC005_UnreadResponseIsCutOffBetween59And65Seconds", func(t *testing.T) { testUnreadResponseIsCutOff(t, false) }},
		{"TC006_OneMiBHeaderIsRefusedWith431", func(t *testing.T) { testOversizedHeadersAreRefused(t, false) }},
		{"TC007_SixteenKiBHeadersAreAccepted", testSixteenKiBHeadersAreAccepted},
		{"TC008_SettingsSaveWithA19SecondVerificationIsSaved", testLongSettingsSaveIsAnswered},
		{"TC008_VerificationThatNeverAnswersIsUnreachable", testUnansweredVerificationIsUnreachable},
		{"TC009_LoginBehindThreeWaitingChecksIsAnswered", testLoginWithWaitingChecksIsAnswered},
		{"TC009_RenewalStartFrameAndInputAnswerAsBefore", testRenewalOverTheLiveServer},
		{"TC010_MaximumBodyAndHundredItemsAnswerAsBefore", testMaximumBodyAndManyItems},
		{"TC012_IncompleteHeadersAreClosedWithinFiveSeconds", testIncompleteHeadersAreClosed},
		{"TC012_IdleKeepAliveConnectionIsClosedAfterSixtySeconds", testIdleConnectionIsClosed},
		{"TC013_DevelopmentModeDropsASlowBody", func(t *testing.T) { testSlowBodyIsDropped(t, true) }},
		{"TC013_DevelopmentModeCutsAnUnreadResponse", func(t *testing.T) { testUnreadResponseIsCutOff(t, true) }},
		{"TC013_DevelopmentModeRefusesOversizedHeaders", func(t *testing.T) { testOversizedHeadersAreRefused(t, true) }},
	})
}

func testSixteenKiBHeadersAreAccepted(t *testing.T) {
	server, _ := newLiveServer(t, false, service.Options{})
	addr := serveLive(t, server.Handler())
	header := http.Header{}
	for index := 0; index < 4; index++ {
		header.Set(fmt.Sprintf("X-Filler-%d", index), strings.Repeat("b", 4<<10))
	}
	if resp := liveDo(t, http.MethodGet, "http://"+addr+"/api/v1/items", "", header); resp.StatusCode != http.StatusOK {
		t.Fatalf("16 KiB of headers: status %d, want 200", resp.StatusCode)
	}
}

// TC-011.
func TestHTTPServerLimits_TC011_ConstructorSetsTheLimits(t *testing.T) {
	server := NewHTTPServer("127.0.0.1:3001", http.NotFoundHandler())
	got := fmt.Sprintf("addr=%s readHeader=%v idle=%v read=%v write=%v maxHeader=%d handler=%v",
		server.Addr, server.ReadHeaderTimeout, server.IdleTimeout, server.ReadTimeout, server.WriteTimeout, server.MaxHeaderBytes, server.Handler != nil)
	want := "addr=127.0.0.1:3001 readHeader=5s idle=1m0s read=15s write=1m0s maxHeader=32768 handler=true"
	if got != want {
		t.Fatalf("server limits\n got %s\nwant %s", got, want)
	}
}
