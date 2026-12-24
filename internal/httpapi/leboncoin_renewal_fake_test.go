package httpapi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"pricefollower.local/internal/renewal"
)

// Fake LeBoncoin site and fake server browser of issue #419. The site serves one page whose kind the test
// sets; each page sets a datadome cookie. The fake browser fetches the page with its own cookie jar, reports
// what it sees, records the input it receives, and solves the challenge when the operator clicks it.

const renewedCookie = "renewed-cookie-VALUE"

// fakeSite is the fake LeBoncoin site.
type fakeSite struct {
	server     *httptest.Server
	mu         sync.Mutex
	page       string // normal, challenge or block
	afterClick string // page shown after a click on the challenge; "" = unchanged
	cookies    []string
}

func newFakeSite(t *testing.T, page string) *fakeSite {
	t.Helper()
	site := &fakeSite{page: page}
	site.server = httptest.NewServer(http.HandlerFunc(site.serve))
	t.Cleanup(site.server.Close)
	return site
}

func (s *fakeSite) serve(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cookie, err := r.Cookie("datadome"); err == nil {
		s.cookies = append(s.cookies, cookie.Value)
	}
	if r.URL.Path == "/click" {
		if s.page == "challenge" && s.afterClick != "" {
			s.page = s.afterClick
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	switch s.page {
	case "normal":
		http.SetCookie(w, &http.Cookie{Name: "datadome", Value: renewedCookie, Path: "/"})
		fmt.Fprint(w, `<html><body><h1>Annonces</h1></body></html>`)
	case "challenge":
		http.SetCookie(w, &http.Cookie{Name: "datadome", Value: "challenge-cookie-1", Path: "/"})
		fmt.Fprint(w, `<html><body><iframe src="https://geo.captcha-delivery.com/captcha/?initialCid=x"></iframe></body></html>`)
	case "block":
		http.SetCookie(w, &http.Cookie{Name: "datadome", Value: "block-cookie-1", Path: "/"})
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `<html><body>Vous avez été bloqué</body></html>`)
	}
}

func (s *fakeSite) show(page, afterClick string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.page, s.afterClick = page, afterClick
}

func (s *fakeSite) receivedCookies() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.cookies...)
}

// fakeDriver starts fake server browsers on the fake site.
type fakeDriver struct {
	site    *fakeSite
	mu      sync.Mutex
	openErr error         // returned by Open when set
	gate    chan struct{} // when set, Open waits until it is closed
	pages   []*fakePage
	opens   []renewal.OpenOptions
	// profileFilesAtOpen is the number of entries of each profile directory when its browser started.
	profileFilesAtOpen []int
	maxRunning         int
}

func (d *fakeDriver) Open(ctx context.Context, options renewal.OpenOptions) (renewal.Page, error) {
	d.mu.Lock()
	gate := d.gate
	d.mu.Unlock()
	if gate != nil {
		select {
		case <-gate:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	entries, _ := os.ReadDir(options.ProfileDir)
	d.mu.Lock()
	d.opens = append(d.opens, options)
	d.profileFilesAtOpen = append(d.profileFilesAtOpen, len(entries))
	openErr := d.openErr
	d.mu.Unlock()
	if openErr != nil {
		return nil, openErr
	}
	// A real browser writes its profile, cookies included.
	if err := os.WriteFile(filepath.Join(options.ProfileDir, "Cookies"), []byte("profile data"), 0o600); err != nil {
		return nil, fmt.Errorf("%w: %v", renewal.ErrBrowserStart, err)
	}
	jar, _ := cookiejar.New(nil)
	page := &fakePage{site: d.site, client: &http.Client{Jar: jar, Transport: &http.Transport{}}, done: make(chan struct{}), frame: 1}
	if _, err := page.load(ctx); err != nil {
		return nil, fmt.Errorf("%w: %v", renewal.ErrUnreachable, err)
	}
	d.mu.Lock()
	d.pages = append(d.pages, page)
	running := 0
	for _, existing := range d.pages {
		if !existing.isClosed() {
			running++
		}
	}
	if running > d.maxRunning {
		d.maxRunning = running
	}
	d.mu.Unlock()
	return page, nil
}

func (d *fakeDriver) setGate(gate chan struct{}) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.gate = gate
}

func (d *fakeDriver) setOpenError(err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.openErr = err
}

func (d *fakeDriver) startCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.opens)
}

func (d *fakeDriver) page(index int) *fakePage {
	d.mu.Lock()
	defer d.mu.Unlock()
	if index >= len(d.pages) {
		return nil
	}
	return d.pages[index]
}

func (d *fakeDriver) profile(index int) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.opens[index].ProfileDir
}

func (d *fakeDriver) mostRunning() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.maxRunning
}

// fakePage is one fake server browser.
type fakePage struct {
	site   *fakeSite
	client *http.Client
	mu     sync.Mutex
	events []renewal.InputEvent
	frame  int64
	closed bool
	killed bool
	done   chan struct{}
	once   sync.Once
}

func (p *fakePage) load(ctx context.Context) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, p.site.server.URL+"/", nil)
	if err != nil {
		return nil, err
	}
	response, err := p.client.Do(request)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func (p *fakePage) Observe(ctx context.Context) (renewal.Observation, error) {
	if p.isClosed() {
		return renewal.Observation{}, renewal.ErrBrowserLost
	}
	response, err := p.load(ctx)
	if err != nil {
		return renewal.Observation{}, err
	}
	body, _ := io.ReadAll(response.Body)
	response.Body.Close()
	observation := renewal.Observation{URL: "https://www.leboncoin.fr/", Status: response.StatusCode, Loaded: true,
		Challenge: strings.Contains(string(body), "captcha-delivery.com") || response.StatusCode == 403 || response.StatusCode == 429}
	address, _ := url.Parse(p.site.server.URL)
	for _, cookie := range p.client.Jar.Cookies(address) {
		if cookie.Name == "datadome" {
			observation.Cookie = cookie.Value
		}
	}
	return observation, nil
}

func (p *fakePage) Frame() ([]byte, int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return []byte{0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0xff, 0xd9}, p.frame
}

func (p *fakePage) Input(ctx context.Context, event renewal.InputEvent) error {
	if p.isClosed() {
		return renewal.ErrBrowserLost
	}
	p.mu.Lock()
	p.events = append(p.events, event)
	p.frame++
	p.mu.Unlock()
	if event.Type == "mouse" && event.Action == "up" {
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.site.server.URL+"/click", nil)
		if err != nil {
			return err
		}
		response, err := p.client.Do(request)
		if err != nil {
			return err
		}
		response.Body.Close()
	}
	return nil
}

func (p *fakePage) Done() <-chan struct{} { return p.done }

func (p *fakePage) Close() {
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	p.once.Do(func() { close(p.done) })
}

// kill simulates the browser process killed: it ends without Close.
func (p *fakePage) kill() {
	p.mu.Lock()
	p.killed = true
	p.mu.Unlock()
	p.once.Do(func() { close(p.done) })
}

func (p *fakePage) isClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed || p.killed
}

func (p *fakePage) closedByServer() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

func (p *fakePage) receivedEvents() []renewal.InputEvent {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]renewal.InputEvent(nil), p.events...)
}
