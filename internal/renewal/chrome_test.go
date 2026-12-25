package renewal

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Fake Chromium of issue #419: the test binary run again in place of the browser. It speaks the DevTools
// protocol on the remote-debugging pipe, answers the driver's set-up, and after Page.navigate sends the
// Document response of the start page, then pauses two main-frame document requests (one to another site,
// one to LeBoncoin), announces a new page target (a popup) and a download. Every call received is recorded
// with its parameters, so a test sees what the driver allowed, refused and closed.

const fakeChromeVariable = "PRICEFOLLOWER_FAKE_RENEWAL_BROWSER"

const (
	fakeOrigin    = "http://127.0.0.1:9"
	fakeFrameID   = "fake-frame"
	fakeSessionID = "fake-session"
	fakeTargetID  = "fake-target"
	popupTargetID = "fake-popup"
	otherRequest  = "request-other-site"
	lbcRequest    = "request-leboncoin"
)

func TestMain(m *testing.M) {
	if record := os.Getenv(fakeChromeVariable); record != "" {
		os.Exit(runFakeChrome(record))
	}
	os.Exit(m.Run())
}

type fakeCall struct {
	ID        int64           `json:"id"`
	Method    string          `json:"method"`
	SessionID string          `json:"sessionId,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
}

type fakeChrome struct {
	mu     sync.Mutex
	output *os.File
	record *os.File
}

func runFakeChrome(recordPath string) int {
	record, err := os.OpenFile(recordPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) // #nosec G304 -- file of the test
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake browser record:", err)
		return 2
	}
	defer record.Close()
	fake := &fakeChrome{output: os.NewFile(4, "cdp-output"), record: record}
	reader := bufio.NewReaderSize(os.NewFile(3, "cdp-input"), 1<<20)
	for {
		data, err := reader.ReadBytes(0)
		if err != nil {
			return 0
		}
		var call fakeCall
		if json.Unmarshal(data[:len(data)-1], &call) != nil {
			continue
		}
		fake.write(fake.record, append(data[:len(data)-1:len(data)-1], '\n'))
		if fake.serve(call) {
			return 0
		}
	}
}

func (f *fakeChrome) serve(call fakeCall) bool {
	switch call.Method {
	case "Browser.getVersion":
		f.answer(call, map[string]any{"product": "HeadlessChrome/120.0.0.0",
			"userAgent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) HeadlessChrome/120.0.0.0 Safari/537.36"})
	case "Target.createTarget":
		f.answer(call, map[string]any{"targetId": fakeTargetID})
	case "Target.attachToTarget":
		f.answer(call, map[string]any{"sessionId": fakeSessionID})
	case "Runtime.evaluate":
		f.answer(call, map[string]any{"result": map[string]any{"type": "object", "value": map[string]any{"ready": "complete", "challenge": false}}})
	case "Network.getCookies":
		f.answer(call, map[string]any{"cookies": []any{}})
	case "Page.navigate":
		var params struct {
			URL string `json:"url"`
		}
		_ = json.Unmarshal(call.Params, &params)
		f.answer(call, map[string]any{"frameId": fakeFrameID, "loaderId": "fake-loader"})
		f.event("Network.responseReceived", call.SessionID, map[string]any{"requestId": "start", "loaderId": "fake-loader", "frameId": fakeFrameID, "type": "Document",
			"response": map[string]any{"url": params.URL, "status": 200, "mimeType": "text/html"}})
		f.event("Page.loadEventFired", call.SessionID, map[string]any{"timestamp": 1})
		go f.misbehave(call.SessionID)
	case "Browser.close":
		f.answer(call, map[string]any{})
		return true
	default:
		f.answer(call, map[string]any{})
	}
	return false
}

// misbehave is the page trying to leave LeBoncoin, open a window and download a file.
func (f *fakeChrome) misbehave(session string) {
	time.Sleep(200 * time.Millisecond)
	f.event("Fetch.requestPaused", session, map[string]any{"requestId": otherRequest, "frameId": fakeFrameID, "resourceType": "Document",
		"request": map[string]any{"url": "https://other.example/", "method": "GET", "headers": map[string]any{}}})
	f.event("Fetch.requestPaused", session, map[string]any{"requestId": lbcRequest, "frameId": fakeFrameID, "resourceType": "Document",
		"request": map[string]any{"url": fakeOrigin + "/ad/123", "method": "GET", "headers": map[string]any{}}})
	popup := map[string]any{"targetId": popupTargetID, "type": "page", "title": "", "url": "https://other.example/", "attached": true, "openerId": fakeTargetID}
	f.event("Target.targetCreated", "", map[string]any{"targetInfo": popup})
	f.event("Target.attachedToTarget", session, map[string]any{"sessionId": "fake-popup-session", "targetInfo": popup, "waitingForDebugger": true})
	f.event("Page.downloadWillBegin", session, map[string]any{"frameId": fakeFrameID, "guid": "fake-download", "url": fakeOrigin + "/file.bin", "suggestedFilename": "file.bin"})
	f.event("Browser.downloadWillBegin", "", map[string]any{"frameId": fakeFrameID, "guid": "fake-download", "url": fakeOrigin + "/file.bin", "suggestedFilename": "file.bin"})
}

func (f *fakeChrome) answer(call fakeCall, result map[string]any) {
	reply := map[string]any{"id": call.ID, "result": result}
	if call.SessionID != "" {
		reply["sessionId"] = call.SessionID
	}
	f.send(reply)
}

func (f *fakeChrome) event(method, session string, params map[string]any) {
	message := map[string]any{"method": method, "params": params}
	if session != "" {
		message["sessionId"] = session
	}
	f.send(message)
}

func (f *fakeChrome) send(message map[string]any) {
	data, err := json.Marshal(message)
	if err != nil {
		return
	}
	f.write(f.output, append(data, 0))
}

func (f *fakeChrome) write(file *os.File, data []byte) {
	f.mu.Lock()
	defer f.mu.Unlock()
	_, _ = file.Write(data)
}

// startFakeChrome opens the driver on the fake browser and returns the page, the record path and the profile.
func startFakeChrome(t *testing.T) (Page, string, string) {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(t.TempDir(), "record.jsonl")
	t.Setenv(fakeChromeVariable, record)
	profile := t.TempDir()
	driver := ChromeDriver{Executable: func() (string, error) { return executable, nil }, Origin: fakeOrigin}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	page, err := driver.Open(ctx, OpenOptions{ProfileDir: profile, Viewport: Viewport{Width: 360, Height: 600}})
	if err != nil {
		t.Fatalf("open the fake browser: %v", err)
	}
	t.Cleanup(page.Close)
	return page, record, profile
}

func readCalls(t *testing.T, path string) []fakeCall {
	t.Helper()
	data, err := os.ReadFile(path) // #nosec G304 -- file of the test
	if err != nil {
		return nil
	}
	var calls []fakeCall
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var call fakeCall
		if line != "" && json.Unmarshal([]byte(line), &call) == nil {
			calls = append(calls, call)
		}
	}
	return calls
}

// callsWith returns the calls of method whose parameters hold the field with the value.
func callsWith(calls []fakeCall, method, field, value string) int {
	count := 0
	for _, call := range calls {
		if call.Method != method {
			continue
		}
		var params map[string]any
		_ = json.Unmarshal(call.Params, &params)
		if fmt.Sprint(params[field]) == value {
			count++
		}
	}
	return count
}

// waitCalls waits until done reports true for the record, or fails after 10 s.
func waitCalls(t *testing.T, path, what string, done func([]fakeCall) bool) []fakeCall {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for {
		calls := readCalls(t, path)
		if done(calls) {
			return calls
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: calls received %s", what, describeCalls(calls))
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func describeCalls(calls []fakeCall) string {
	lines := make([]string, 0, len(calls))
	for _, call := range calls {
		lines = append(lines, call.Method+" "+string(call.Params))
	}
	return strings.Join(lines, "\n")
}

// TC-009
func TestChromeDriver_TC009_MainFrameRequestToAnotherSiteIsFailed(t *testing.T) {
	_, record, _ := startFakeChrome(t)
	waitCalls(t, record, "the request to https://other.example/ was not failed", func(calls []fakeCall) bool {
		return callsWith(calls, "Fetch.failRequest", "requestId", otherRequest) == 1
	})
}

func TestChromeDriver_TC009_RequestToAnotherSiteIsNeverContinued(t *testing.T) {
	_, record, _ := startFakeChrome(t)
	calls := waitCalls(t, record, "the LeBoncoin request was not continued", func(calls []fakeCall) bool {
		return callsWith(calls, "Fetch.continueRequest", "requestId", lbcRequest) == 1
	})
	if got := callsWith(calls, "Fetch.continueRequest", "requestId", otherRequest); got != 0 {
		t.Fatalf("the request to https://other.example/ was continued %d times: the other site would receive it", got)
	}
}

func TestChromeDriver_TC009_LeboncoinNavigationIsContinued(t *testing.T) {
	_, record, _ := startFakeChrome(t)
	waitCalls(t, record, "the LeBoncoin request was not continued", func(calls []fakeCall) bool {
		return callsWith(calls, "Fetch.continueRequest", "requestId", lbcRequest) == 1
	})
}

func TestChromeDriver_TC009_DocumentRequestsAreIntercepted(t *testing.T) {
	_, record, _ := startFakeChrome(t)
	calls := waitCalls(t, record, "Fetch.enable was not called", func(calls []fakeCall) bool {
		for _, call := range calls {
			if call.Method == "Fetch.enable" {
				return true
			}
		}
		return false
	})
	for _, call := range calls {
		if call.Method == "Fetch.enable" && !strings.Contains(string(call.Params), `"Document"`) {
			t.Fatalf("Fetch.enable does not pause Document requests: %s", call.Params)
		}
	}
}

func TestChromeDriver_TC009_NewWindowIsClosed(t *testing.T) {
	_, record, _ := startFakeChrome(t)
	waitCalls(t, record, "the new window was not closed", func(calls []fakeCall) bool {
		return callsWith(calls, "Target.closeTarget", "targetId", popupTargetID) >= 1
	})
}

// TC-010
func TestChromeDriver_TC010_DownloadsAreDenied(t *testing.T) {
	_, record, _ := startFakeChrome(t)
	waitCalls(t, record, "downloads were not denied", func(calls []fakeCall) bool {
		return callsWith(calls, "Browser.setDownloadBehavior", "behavior", "deny") >= 1
	})
}

func TestChromeDriver_TC010_DownloadLeavesNoFile(t *testing.T) {
	page, record, profile := startFakeChrome(t)
	waitCalls(t, record, "the page's attempts were not handled", func(calls []fakeCall) bool {
		return callsWith(calls, "Target.closeTarget", "targetId", popupTargetID) >= 1
	})
	page.Close()
	var files []string
	_ = filepath.WalkDir(profile, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.Contains(entry.Name(), "file.bin") {
			files = append(files, path)
		}
		return nil
	})
	if len(files) != 0 {
		t.Fatalf("downloaded files kept: %v", files)
	}
}
