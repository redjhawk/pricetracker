// Package cdp drives a Chromium process through the Chrome DevTools Protocol over --remote-debugging-pipe.
// The Amazon checks and the LeBoncoin session renewal use it.
package cdp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

// Browser is a Chromium process driven through the Chrome DevTools Protocol over
// --remote-debugging-pipe: JSON messages separated by NUL bytes, read by the browser on file
// descriptor 3 and written by it on file descriptor 4.
type Browser struct {
	cmd      *exec.Cmd
	input    *os.File // written by us, read by the browser
	output   *os.File // written by the browser, read by us
	writeMu  sync.Mutex
	mu       sync.Mutex
	nextID   int64
	pending  map[int64]chan message
	handlers map[string]func(method string, params json.RawMessage) // by session ID
	read     chan struct{}                                          // closed when the reader stops
	exited   chan struct{}                                          // closed when the process has exited
	stderr   *tailBuffer                                            // end of the browser's error output
}

// tailBuffer keeps the last bytes written to it.
type tailBuffer struct {
	mu   sync.Mutex
	data []byte
}

const stderrTailBytes = 2048

func (t *tailBuffer) Write(data []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data = append(t.data, data...)
	if len(t.data) > stderrTailBytes {
		t.data = append([]byte(nil), t.data[len(t.data)-stderrTailBytes:]...)
	}
	return len(data), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.data)
}

type message struct {
	ID        int64           `json:"id,omitempty"`
	Method    string          `json:"method,omitempty"`
	SessionID string          `json:"sessionId,omitempty"`
	Params    json.RawMessage `json:"params,omitempty"`
	Result    json.RawMessage `json:"result,omitempty"`
	Error     *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// ErrBrowserExited reports that the browser process ended.
var ErrBrowserExited = errors.New("the browser exited")

// Launch starts the browser executable with args. The browser runs in its own process
// group, so Close can end it with every child process.
func Launch(executable string, args []string) (*Browser, error) {
	browserInput, input, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	output, browserOutput, err := os.Pipe()
	if err != nil {
		return nil, errors.Join(err, browserInput.Close(), input.Close())
	}
	cmd := exec.Command(executable, args...) // #nosec G204 -- executable from the configuration, arguments built by the code
	cmd.ExtraFiles = []*os.File{browserInput, browserOutput}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	stderr := &tailBuffer{}
	cmd.Stderr = stderr
	cmd.WaitDelay = time.Second // child processes keeping the error output open delay Wait at most this long
	err = cmd.Start()
	// The browser has its own copies of these ends; failing to close the parent's changes nothing.
	_ = browserInput.Close()
	_ = browserOutput.Close()
	if err != nil {
		return nil, errors.Join(err, input.Close(), output.Close())
	}
	b := &Browser{cmd: cmd, input: input, output: output, pending: map[int64]chan message{},
		handlers: map[string]func(string, json.RawMessage){}, read: make(chan struct{}), exited: make(chan struct{}), stderr: stderr}
	go func() { _ = cmd.Wait(); close(b.exited) }() // the exit status is read from cmd.ProcessState
	go b.readMessages()
	return b, nil
}

// ExitError returns ErrBrowserExited with the browser's exit status and the end of its error output,
// waiting up to 2 s for the process to exit.
func (b *Browser) ExitError() error {
	select {
	case <-b.exited:
	case <-time.After(2 * time.Second):
		return ErrBrowserExited
	}
	status := b.cmd.ProcessState.String() // set by Wait before exited is closed
	if tail := strings.TrimSpace(b.stderr.String()); tail != "" {
		return fmt.Errorf("%w (%s): %s", ErrBrowserExited, status, lastBytes(tail, exitReasonBytes))
	}
	return fmt.Errorf("%w (%s)", ErrBrowserExited, status)
}

// Stopped is closed when the reader of the browser's messages stopped (the browser ended or closed its pipe).
func (b *Browser) Stopped() <-chan struct{} { return b.read }

// exitReasonBytes bounds the error output in an exit error so that, with the cause prefixes, it fits
// in the 1,024 bytes of the logged cause: the browser usually prints its fatal reason last.
const exitReasonBytes = 768

// lastBytes returns the end of text in at most limit bytes, starting on a rune boundary and marked
// with a leading ellipsis when the start was dropped.
func lastBytes(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	const ellipsis = "…"
	start := len(text) - (limit - len(ellipsis))
	for start < len(text) && !utf8.RuneStart(text[start]) {
		start++
	}
	return ellipsis + text[start:]
}

// readMessages dispatches the browser's messages: responses to their call, events to the handler of
// their session.
func (b *Browser) readMessages() {
	defer close(b.read)
	reader := bufio.NewReaderSize(b.output, 1<<20)
	for {
		data, err := reader.ReadBytes(0)
		if err != nil {
			return
		}
		var received message
		if json.Unmarshal(data[:len(data)-1], &received) != nil {
			continue
		}
		b.mu.Lock()
		if received.ID != 0 {
			if response, ok := b.pending[received.ID]; ok {
				response <- received
				delete(b.pending, received.ID)
			}
		}
		handler := b.handlers[received.SessionID]
		b.mu.Unlock()
		if received.ID == 0 && handler != nil {
			handler(received.Method, received.Params)
		}
	}
}

// On sets the event handler of a session. It runs on the reader goroutine and must not block.
func (b *Browser) On(sessionID string, handler func(method string, params json.RawMessage)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[sessionID] = handler
}

// Call sends method to the browser (sessionID "" for the browser itself) and stores the answer in
// result unless result is nil.
func (b *Browser) Call(ctx context.Context, sessionID, method string, params, result any) error {
	response := make(chan message, 1)
	b.mu.Lock()
	b.nextID++
	id := b.nextID
	b.pending[id] = response
	b.mu.Unlock()
	defer func() {
		b.mu.Lock()
		delete(b.pending, id)
		b.mu.Unlock()
	}()
	request := map[string]any{"id": id, "method": method}
	if params != nil {
		request["params"] = params
	}
	if sessionID != "" {
		request["sessionId"] = sessionID
	}
	data, err := json.Marshal(request)
	if err != nil {
		return err
	}
	b.writeMu.Lock()
	_, err = b.input.Write(append(data, 0))
	b.writeMu.Unlock()
	if err != nil {
		return b.ExitError()
	}
	select {
	case answer := <-response:
		if answer.Error != nil {
			return fmt.Errorf("%s: %s", method, answer.Error.Message)
		}
		if result == nil {
			return nil
		}
		return json.Unmarshal(answer.Result, result)
	case <-b.read:
		return b.ExitError()
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Close ends the browser: it asks it to close, waits up to 5 s, then kills its process group. It
// returns once the process has exited and the reader has stopped.
func (b *Browser) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	_ = b.Call(ctx, "", "Browser.close", nil, nil) // the process group is killed below anyway
	cancel()
	select {
	case <-b.exited:
	case <-time.After(5 * time.Second):
	}
	// Also ends the child processes still running after the browser itself exited.
	// The group may already be gone; the browser has exited either way once b.exited is closed.
	_ = syscall.Kill(-b.cmd.Process.Pid, syscall.SIGKILL)
	<-b.exited
	_ = b.input.Close()
	_ = b.output.Close()
	<-b.read
}

// UserAgentOverride returns the browser's own user agent and client hints without the headless marker.
func UserAgentOverride(product, userAgent, acceptLanguage string) map[string]any {
	fullVersion := strings.TrimPrefix(strings.TrimPrefix(product, "HeadlessChrome/"), "Chrome/")
	major, _, _ := strings.Cut(fullVersion, ".")
	platform, architecture := "Linux x86_64", "x86"
	if runtime.GOARCH == "arm64" {
		platform, architecture = "Linux aarch64", "arm"
	}
	brands := []map[string]string{{"brand": "Chromium", "version": major}, {"brand": "Google Chrome", "version": major}, {"brand": "Not_A Brand", "version": "99"}}
	fullVersions := []map[string]string{{"brand": "Chromium", "version": fullVersion}, {"brand": "Google Chrome", "version": fullVersion}, {"brand": "Not_A Brand", "version": "99.0.0.0"}}
	return map[string]any{
		"userAgent":      strings.Replace(userAgent, "HeadlessChrome/", "Chrome/", 1),
		"acceptLanguage": acceptLanguage,
		"platform":       platform,
		"userAgentMetadata": map[string]any{"brands": brands, "fullVersionList": fullVersions, "fullVersion": fullVersion, "platform": "Linux",
			"platformVersion": "", "architecture": architecture, "model": "", "mobile": false, "bitness": "64"},
	}
}
