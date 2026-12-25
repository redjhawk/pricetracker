package renewal

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"pricefollower.local/internal/cdp"
	"pricefollower.local/internal/leboncoin"
)

// ChromeDriver starts a headless Chromium over the DevTools pipe.
type ChromeDriver struct {
	Executable func() (string, error) // service passes amazon.FindBrowser
	NoSandbox  bool                   // PRICEFOLLOWER_BROWSER_NO_SANDBOX=true
	Origin     string                 // tests only: scheme+host replacing https://www.leboncoin.fr and accepted by AllowedURL
}

const (
	startURL          = "https://www.leboncoin.fr/"
	navigationTimeout = 45 * time.Second
	// verificationHost is LeBoncoin's verification provider, whose challenge LeBoncoin shows in a frame.
	verificationHost = "captcha-delivery.com"
	// observeScript reads the page without acting on it: its loading state and whether a verification
	// challenge of LeBoncoin's provider (captcha-delivery.com) is displayed.
	observeScript = `(() => {
  const provider = (address) => {
    try {
      const host = new URL(address, location.href).hostname;
      return host === "captcha-delivery.com" || host.endsWith(".captcha-delivery.com");
    } catch (error) {
      return false;
    }
  };
  const addresses = [...document.querySelectorAll("iframe[src], script[src], link[href]")].map((element) => element.src || element.href);
  return {ready: document.readyState, challenge: addresses.some(provider)};
})()`
)

// documentPatterns makes Fetch pause every document request, of the page or of a frame.
var documentPatterns = map[string]any{"patterns": []map[string]string{{"resourceType": "Document"}}}

// chromePage is one running server browser.
type chromePage struct {
	browser  *cdp.Browser
	session  string
	target   string
	origin   string
	startURL string
	done     chan struct{}
	closing  sync.Once

	mu          sync.Mutex
	frame       []byte
	frameNumber int64
	subframes   map[string]bool             // frames with a parent; every other frame is the main frame
	documents   map[string]documentResponse // last Document response by frame
	responded   chan struct{}               // signalled when a Document response is recorded
	documentURL string
	status      int
	buttonDown  bool
}

type documentResponse struct {
	url    string
	status int
}

// Open starts the browser, sets the page up and loads LeBoncoin.
func (d ChromeDriver) Open(ctx context.Context, options OpenOptions) (Page, error) {
	if d.Executable == nil {
		return nil, ErrBrowserStart
	}
	executable, err := d.Executable()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBrowserStart, err)
	}
	width, height := strconv.Itoa(options.Viewport.Width), strconv.Itoa(options.Viewport.Height)
	args := []string{"--headless=new", "--remote-debugging-pipe", "--user-data-dir=" + options.ProfileDir, "--no-first-run", "--no-default-browser-check",
		"--disable-blink-features=AutomationControlled", "--lang=fr-FR", "--window-size=" + width + "," + height}
	if d.NoSandbox {
		args = append(args, "--no-sandbox")
	}
	browser, err := cdp.Launch(executable, args)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBrowserStart, err)
	}
	page := &chromePage{browser: browser, origin: d.Origin, startURL: startURL, done: make(chan struct{}),
		subframes: map[string]bool{}, documents: map[string]documentResponse{}, responded: make(chan struct{}, 1)}
	if d.Origin != "" {
		page.startURL = d.Origin + "/"
	}
	go func() { <-browser.Stopped(); close(page.done) }()
	if err := page.setUp(ctx, options.Viewport); err != nil {
		page.Close()
		return nil, fmt.Errorf("%w: %v", ErrBrowserStart, err)
	}
	if err := page.navigate(ctx); err != nil {
		page.Close()
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	return page, nil
}

// setUp opens the page with the browser's own user agent, the viewport, the navigation policy, the
// window and download refusals, and the screencast.
func (p *chromePage) setUp(ctx context.Context, viewport Viewport) error {
	var version struct {
		Product   string `json:"product"`
		UserAgent string `json:"userAgent"`
	}
	if err := p.browser.Call(ctx, "", "Browser.getVersion", nil, &version); err != nil {
		return err
	}
	if err := p.browser.Call(ctx, "", "Browser.setDownloadBehavior", map[string]any{"behavior": "deny"}, nil); err != nil {
		return err
	}
	var target struct {
		TargetID string `json:"targetId"`
	}
	if err := p.browser.Call(ctx, "", "Target.createTarget", map[string]any{"url": "about:blank"}, &target); err != nil {
		return err
	}
	p.target = target.TargetID
	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := p.browser.Call(ctx, "", "Target.attachToTarget", map[string]any{"targetId": p.target, "flatten": true}, &attached); err != nil {
		return err
	}
	p.session = attached.SessionID
	p.browser.On("", p.browserEvent)
	p.browser.On(p.session, p.pageEvent)
	calls := []struct {
		session, method string
		params          any
	}{
		{"", "Target.setDiscoverTargets", map[string]any{"discover": true}},
		{p.session, "Network.enable", nil},
		{p.session, "Page.enable", nil},
		{p.session, "Emulation.setUserAgentOverride", cdp.UserAgentOverride(version.Product, version.UserAgent, "fr-FR,fr")},
		{p.session, "Emulation.setDeviceMetricsOverride", map[string]any{"width": viewport.Width, "height": viewport.Height, "deviceScaleFactor": 1, "mobile": false}},
		{p.session, "Fetch.enable", documentPatterns},
		{p.session, "Target.setAutoAttach", autoAttach},
		{p.session, "Page.startScreencast", map[string]any{"format": "jpeg", "quality": 60, "maxWidth": viewport.Width, "maxHeight": viewport.Height, "everyNthFrame": 1}},
	}
	for _, call := range calls {
		if err := p.browser.Call(ctx, call.session, call.method, call.params, nil); err != nil {
			return err
		}
	}
	return nil
}

// autoAttach pauses every new target (frame in its own process, worker, window) until it is set up.
var autoAttach = map[string]any{"autoAttach": true, "waitForDebuggerOnStart": true, "flatten": true}

// navigate loads the start page and waits for the main frame's Document response (any status).
func (p *chromePage) navigate(ctx context.Context) error {
	loadContext, cancel := context.WithTimeout(ctx, navigationTimeout)
	defer cancel()
	var navigation struct {
		FrameID   string `json:"frameId"`
		ErrorText string `json:"errorText"`
	}
	if err := p.browser.Call(loadContext, p.session, "Page.navigate", map[string]any{"url": p.startURL}, &navigation); err != nil {
		return err
	}
	if navigation.ErrorText != "" {
		return errors.New(navigation.ErrorText)
	}
	for {
		p.mu.Lock()
		_, found := p.documents[navigation.FrameID]
		p.mu.Unlock()
		if found {
			return nil
		}
		select {
		case <-p.responded:
		case <-p.done:
			return ErrBrowserLost
		case <-loadContext.Done():
			return errors.New("no answer from LeBoncoin")
		}
	}
}

// browserEvent closes every other page target (window.open, target=_blank) of the browser.
func (p *chromePage) browserEvent(method string, params json.RawMessage) {
	if method != "Target.targetCreated" {
		return
	}
	var event struct {
		TargetInfo struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfo"`
	}
	if json.Unmarshal(params, &event) == nil && event.TargetInfo.Type == "page" && event.TargetInfo.TargetID != p.target {
		p.closeTarget(event.TargetInfo.TargetID)
	}
}

// pageEvent handles the page's events on the reader goroutine: calls go to their own goroutine.
func (p *chromePage) pageEvent(method string, params json.RawMessage) {
	switch method {
	case "Fetch.requestPaused":
		p.requestPaused(p.session, false, params)
	case "Page.frameAttached":
		var event struct {
			FrameID       string `json:"frameId"`
			ParentFrameID string `json:"parentFrameId"`
		}
		if json.Unmarshal(params, &event) == nil && event.ParentFrameID != "" {
			p.mu.Lock()
			p.subframes[event.FrameID] = true
			p.mu.Unlock()
		}
	case "Network.responseReceived":
		p.responseReceived(params)
	case "Page.screencastFrame":
		p.screencastFrame(params)
	case "Page.javascriptDialogOpening":
		go p.call("Page.handleJavaScriptDialog", map[string]any{"accept": false})
	case "Target.attachedToTarget":
		p.attachedToTarget(params)
	}
}

// frameEvent handles the events of a frame running in its own process (an out-of-process iframe):
// every frame there is a sub-frame of the page.
func (p *chromePage) frameEvent(session string) func(string, json.RawMessage) {
	return func(method string, params json.RawMessage) {
		switch method {
		case "Fetch.requestPaused":
			p.requestPaused(session, true, params)
		case "Target.attachedToTarget":
			p.attachedToTarget(params)
		}
	}
}

// requestPaused fails a document request leaving the allowed sites, so the other site receives nothing,
// and continues the others. The main frame stays on LeBoncoin; a sub-frame may also show the
// verification provider's content. inFrame marks a request of an out-of-process iframe's session.
func (p *chromePage) requestPaused(session string, inFrame bool, params json.RawMessage) {
	var event struct {
		RequestID string `json:"requestId"`
		FrameID   string `json:"frameId"`
		Request   struct {
			URL string `json:"url"`
		} `json:"request"`
	}
	if json.Unmarshal(params, &event) != nil {
		return
	}
	allowed := AllowedURL(event.Request.URL, p.origin)
	if !allowed && (inFrame || !p.mainFrame(event.FrameID)) {
		allowed = verificationURL(event.Request.URL)
	}
	method, call := "Fetch.continueRequest", map[string]any{"requestId": event.RequestID}
	if !allowed {
		method, call["errorReason"] = "Fetch.failRequest", "BlockedByClient"
	}
	go p.callOn(session, method, call)
}

// verificationURL reports whether raw is an https page of the verification provider or a subdomain of it.
func verificationURL(raw string) bool {
	address, err := url.Parse(raw)
	if err != nil || address.User != nil || address.Scheme != "https" || (address.Port() != "" && address.Port() != "443") {
		return false
	}
	host := strings.ToLower(address.Hostname())
	return host == verificationHost || strings.HasSuffix(host, "."+verificationHost)
}

func (p *chromePage) responseReceived(params json.RawMessage) {
	var event struct {
		Type     string `json:"type"`
		FrameID  string `json:"frameId"`
		Response struct {
			URL    string `json:"url"`
			Status int    `json:"status"`
		} `json:"response"`
	}
	if json.Unmarshal(params, &event) != nil || event.Type != "Document" || !p.mainFrame(event.FrameID) {
		return
	}
	p.mu.Lock()
	p.documents[event.FrameID] = documentResponse{url: event.Response.URL, status: event.Response.Status}
	p.documentURL, p.status = event.Response.URL, event.Response.Status
	p.mu.Unlock()
	select {
	case p.responded <- struct{}{}:
	default:
	}
}

func (p *chromePage) screencastFrame(params json.RawMessage) {
	var event struct {
		Data      string `json:"data"`
		SessionID int64  `json:"sessionId"`
	}
	if json.Unmarshal(params, &event) != nil {
		return
	}
	if data, err := base64.StdEncoding.DecodeString(event.Data); err == nil {
		p.mu.Lock()
		p.frame = data
		p.frameNumber++
		p.mu.Unlock()
	}
	go p.call("Page.screencastFrameAck", map[string]any{"sessionId": event.SessionID})
}

// attachedToTarget closes a new window before it runs. A frame in its own process gets the same
// document policy before it runs; other targets (workers) just run.
func (p *chromePage) attachedToTarget(params json.RawMessage) {
	var event struct {
		SessionID  string `json:"sessionId"`
		TargetInfo struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
		} `json:"targetInfo"`
	}
	if json.Unmarshal(params, &event) != nil {
		return
	}
	if event.TargetInfo.Type == "page" {
		p.closeTarget(event.TargetInfo.TargetID)
		return
	}
	frame := event.TargetInfo.Type == "iframe"
	if frame {
		p.browser.On(event.SessionID, p.frameEvent(event.SessionID))
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if frame {
			// Without its policy the frame must not run: it would navigate freely.
			if p.browser.Call(ctx, event.SessionID, "Fetch.enable", documentPatterns, nil) != nil ||
				p.browser.Call(ctx, event.SessionID, "Target.setAutoAttach", autoAttach, nil) != nil {
				return
			}
		}
		_ = p.browser.Call(ctx, event.SessionID, "Runtime.runIfWaitingForDebugger", nil, nil)
	}()
}

func (p *chromePage) closeTarget(targetID string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = p.browser.Call(ctx, "", "Target.closeTarget", map[string]any{"targetId": targetID}, nil)
	}()
}

// call sends a page command whose answer does not matter (the browser may be closing).
func (p *chromePage) call(method string, params any) {
	p.callOn(p.session, method, params)
}

// callOn sends a command of session whose answer does not matter.
func (p *chromePage) callOn(session, method string, params any) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = p.browser.Call(ctx, session, method, params, nil)
}

func (p *chromePage) mainFrame(frameID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.subframes[frameID]
}

// Observe reads the page state and the applicable datadome cookie.
func (p *chromePage) Observe(ctx context.Context) (Observation, error) {
	var evaluation struct {
		Result struct {
			Value struct {
				Ready     string `json:"ready"`
				Challenge bool   `json:"challenge"`
			} `json:"value"`
		} `json:"result"`
	}
	if err := p.browser.Call(ctx, p.session, "Runtime.evaluate", map[string]any{"expression": observeScript, "returnByValue": true}, &evaluation); err != nil {
		return Observation{}, p.pageError(err)
	}
	var cookies struct {
		Cookies []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"cookies"`
	}
	if err := p.browser.Call(ctx, p.session, "Network.getCookies", map[string]any{"urls": []string{p.startURL}}, &cookies); err != nil {
		return Observation{}, p.pageError(err)
	}
	values := map[string]bool{}
	for _, cookie := range cookies.Cookies {
		if cookie.Name == "datadome" {
			values[cookie.Value] = true
		}
	}
	p.mu.Lock()
	observation := Observation{URL: p.documentURL, Status: p.status, Loaded: evaluation.Result.Value.Ready == "complete"}
	p.mu.Unlock()
	observation.Challenge = evaluation.Result.Value.Challenge || observation.Status == 403 || observation.Status == 429
	if len(values) == 1 {
		for value := range values {
			if leboncoin.ValidSessionValue(value) {
				observation.Cookie = value
			}
		}
	}
	return observation, nil
}

// pageError reports a browser that ended as ErrBrowserLost.
func (p *chromePage) pageError(err error) error {
	select {
	case <-p.done:
		return ErrBrowserLost
	default:
	}
	if errors.Is(err, cdp.ErrBrowserExited) {
		return ErrBrowserLost
	}
	return err
}

func (p *chromePage) Frame() ([]byte, int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.frame, p.frameNumber
}

// keyCodes are the code and Windows virtual key code of each relayed key.
var keyCodes = map[string]struct {
	code    string
	virtual int
}{
	"Enter": {"Enter", 13}, "Backspace": {"Backspace", 8}, "Delete": {"Delete", 46},
	"ArrowLeft": {"ArrowLeft", 37}, "ArrowUp": {"ArrowUp", 38}, "ArrowRight": {"ArrowRight", 39}, "ArrowDown": {"ArrowDown", 40},
	"Home": {"Home", 36}, "End": {"End", 35}, "PageUp": {"PageUp", 33}, "PageDown": {"PageDown", 34},
}

// Input relays one operator event to the page as DevTools input.
func (p *chromePage) Input(ctx context.Context, event InputEvent) error {
	for _, call := range p.inputCalls(event) {
		if err := p.browser.Call(ctx, p.session, call.method, call.params, nil); err != nil {
			return p.pageError(err)
		}
	}
	return nil
}

type inputCall struct {
	method string
	params map[string]any
}

func (p *chromePage) inputCalls(event InputEvent) []inputCall {
	switch event.Type {
	case "mouse":
		return []inputCall{{"Input.dispatchMouseEvent", p.mouseParams(event)}}
	case "key":
		key := keyCodes[event.Key]
		down := map[string]any{"type": "rawKeyDown", "key": event.Key, "code": key.code, "windowsVirtualKeyCode": key.virtual}
		if event.Key == "Enter" {
			down["type"], down["text"] = "keyDown", "\r"
		}
		up := map[string]any{"type": "keyUp", "key": event.Key, "code": key.code, "windowsVirtualKeyCode": key.virtual}
		return []inputCall{{"Input.dispatchKeyEvent", down}, {"Input.dispatchKeyEvent", up}}
	case "text":
		return []inputCall{{"Input.insertText", map[string]any{"text": event.Text}}}
	}
	return nil
}

func (p *chromePage) mouseParams(event InputEvent) map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	params := map[string]any{"x": event.X, "y": event.Y}
	switch event.Action {
	case "down":
		p.buttonDown = true
		params["type"], params["button"], params["buttons"], params["clickCount"] = "mousePressed", "left", 1, 1
	case "up":
		p.buttonDown = false
		params["type"], params["button"], params["buttons"], params["clickCount"] = "mouseReleased", "left", 0, 1
	case "move":
		params["type"], params["button"], params["buttons"] = "mouseMoved", "none", 0
		if p.buttonDown {
			params["button"], params["buttons"] = "left", 1
		}
	case "wheel":
		params["type"], params["deltaX"], params["deltaY"] = "mouseWheel", event.DeltaX, event.DeltaY
	}
	return params
}

func (p *chromePage) Done() <-chan struct{} { return p.done }

// Close ends the browser and its processes; it returns once they ended.
func (p *chromePage) Close() {
	p.closing.Do(p.browser.Close)
}
