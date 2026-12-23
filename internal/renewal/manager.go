// Package renewal runs the server browser that renews a LeBoncoin session (issue #419).
package renewal

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"math"
	"os"
	"strings"
	"sync"
	"time"
)

// Viewport is the size in CSS pixels of the server browser's page.
type Viewport struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Driver starts server browsers. Tests replace it with a fake that browses a fake LeBoncoin site.
type Driver interface {
	// Open starts a browser with the profile directory, loads the start page, and returns when the first
	// document was answered. Errors wrap ErrBrowserStart (cannot start) or ErrUnreachable (no answer).
	Open(ctx context.Context, options OpenOptions) (Page, error)
}

// OpenOptions are the settings of one server browser.
type OpenOptions struct {
	ProfileDir string // empty, created by the manager, removed by the manager
	Viewport   Viewport
}

// Page is one running server browser.
type Page interface {
	Observe(ctx context.Context) (Observation, error)  // ErrBrowserLost when the browser is gone
	Frame() (jpeg []byte, number int64)                // latest frame; number 0 = none yet
	Input(ctx context.Context, event InputEvent) error // relays one validated event
	Done() <-chan struct{}                             // closed when the browser ended on its own
	Close()                                            // ends the browser and its processes; idempotent; returns when ended
}

// Observation is what the watch loop reads from the page.
type Observation struct {
	URL       string // main frame URL
	Status    int    // HTTP status of the main document
	Loaded    bool   // the main document finished loading
	Challenge bool   // a verification challenge is displayed, or the status is 403 or 429 (block page)
	Cookie    string // applicable datadome value, "" when none, several different ones or invalid
}

// InputEvent is one operator input relayed to the page.
type InputEvent struct {
	Type   string `json:"type"`             // mouse, key or text
	Action string `json:"action,omitempty"` // mouse: down, up, move or wheel
	X      int    `json:"x,omitempty"`
	Y      int    `json:"y,omitempty"`
	DeltaX int    `json:"deltaX,omitempty"`
	DeltaY int    `json:"deltaY,omitempty"`
	Key    string `json:"key,omitempty"`
	Text   string `json:"text,omitempty"`
}

// Status is the renewal object of the API.
type Status struct {
	ID               string   `json:"id"`
	State            string   `json:"state"`
	Cause            *string  `json:"cause"`
	Message          *string  `json:"message"`
	RemainingSeconds int      `json:"remainingSeconds"`
	Frame            int64    `json:"frame"`
	Viewport         Viewport `json:"viewport"`
}

var (
	ErrBrowserStart = errors.New("the server browser could not start")
	ErrUnreachable  = errors.New("LeBoncoin could not be reached")
	ErrBrowserLost  = errors.New("the server browser stopped")
	ErrNotFound     = errors.New("the renewal was not found")
	ErrNotRunning   = errors.New("the renewal is not running")
)

// SaveFunc stores a renewed session for an owner; the service supplies it.
type SaveFunc func(ctx context.Context, owner int64, value string) error

// Timing holds the durations tests shorten. Zero values mean the defaults.
type Timing struct {
	Limit   time.Duration
	Abandon time.Duration
	Poll    time.Duration
	Retain  time.Duration
	Now     func() time.Time
}

const (
	DefaultLimit   = 10 * time.Minute
	DefaultAbandon = 30 * time.Second
	DefaultPoll    = 500 * time.Millisecond
	DefaultRetain  = 10 * time.Minute
	// settle is the number of consecutive qualifying observations with the same cookie before saving.
	settle = 2
)

// States and causes of the API.
const (
	stateStarting  = "starting"
	stateRunning   = "running"
	stateRenewed   = "renewed"
	stateCancelled = "cancelled"
	stateFailed    = "failed"

	causeBrowserStart     = "browser_start"
	causeUnreachable      = "unreachable"
	causeBrowserLost      = "browser_lost"
	causeTimeLimit        = "time_limit"
	causeSaveFailed       = "save_failed"
	causeStartedElsewhere = "started_elsewhere"
)

// messages are the fixed texts of the API contract by cause.
var messages = map[string]string{
	causeBrowserStart:     "The server could not start a browser for the renewal. Try again later, or paste a session in Settings (for example one captured with the desktop helper).",
	causeUnreachable:      "LeBoncoin could not be reached from the server. Try again later, or paste a session in Settings (for example one captured with the desktop helper).",
	causeBrowserLost:      "The server browser stopped unexpectedly. Try again, or paste a session in Settings (for example one captured with the desktop helper).",
	causeTimeLimit:        "The time limit of 10 minutes was reached before LeBoncoin gave a session. Start a renewal again, or paste a session in Settings (for example one captured with the desktop helper).",
	causeSaveFailed:       "The session could not be saved. Try again, or paste a session in Settings (for example one captured with the desktop helper).",
	causeStartedElsewhere: "A renewal was started elsewhere, for example in another tab or on another device. This one ended and saved nothing.",
}

// Manager owns the renewals of every owner.
type Manager struct {
	driver  Driver
	save    SaveFunc
	timing  Timing
	mu      sync.Mutex
	byID    map[string]*session
	active  map[int64]*session // the starting or running renewal of each owner
	workers sync.WaitGroup
}

// session is one renewal. Fields after inputMu are guarded by the manager's mu.
type session struct {
	id        string
	owner     int64
	viewport  Viewport
	startedAt time.Time
	ctx       context.Context
	cancel    context.CancelFunc
	stop      chan struct{} // closed by finish
	closed    chan struct{} // closed once the browser ended and the profile is removed
	inputMu   sync.Mutex    // one input batch at a time

	state    string
	cause    string
	saving   bool // the session is being saved: its outcome alone decides the final state
	lastSeen time.Time
	endedAt  time.Time
	page     Page
}

// NewManager returns a manager.
func NewManager(driver Driver, save SaveFunc, timing Timing) *Manager {
	if timing.Limit <= 0 {
		timing.Limit = DefaultLimit
	}
	if timing.Abandon <= 0 {
		timing.Abandon = DefaultAbandon
	}
	if timing.Poll <= 0 {
		timing.Poll = DefaultPoll
	}
	if timing.Retain <= 0 {
		timing.Retain = DefaultRetain
	}
	if timing.Now == nil {
		timing.Now = time.Now
	}
	return &Manager{driver: driver, save: save, timing: timing, byID: map[string]*session{}, active: map[int64]*session{}}
}

// Start begins a renewal for owner. A running renewal of the owner ends with started_elsewhere, and the
// new browser starts only once the earlier one is gone.
func (m *Manager) Start(owner int64, viewport Viewport) Status {
	now := m.timing.Now()
	ctx, cancel := context.WithCancel(context.Background())
	r := &session{id: newRenewalID(), owner: owner, viewport: viewport, startedAt: now, ctx: ctx, cancel: cancel,
		stop: make(chan struct{}), closed: make(chan struct{}), state: stateStarting, lastSeen: now}
	m.mu.Lock()
	for id, existing := range m.byID {
		if existing.owner == owner && existing.final() {
			delete(m.byID, id)
		}
	}
	var previous <-chan struct{}
	if earlier := m.active[owner]; earlier != nil {
		m.interruptLocked(earlier, stateFailed, causeStartedElsewhere)
		previous = earlier.closed
	}
	m.byID[r.id] = r
	m.active[owner] = r
	status := m.statusLocked(r, now)
	m.workers.Add(1)
	m.mu.Unlock()
	go m.run(r, previous)
	return status
}

// Status returns the renewal and counts as a heartbeat.
func (m *Manager) Status(owner int64, id string) (Status, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, now, err := m.seenLocked(owner, id)
	if err != nil {
		return Status{}, err
	}
	return m.statusLocked(r, now), nil
}

// Frame returns the latest frame of a running renewal and counts as a heartbeat.
func (m *Manager) Frame(owner int64, id string) ([]byte, error) {
	m.mu.Lock()
	r, _, err := m.seenLocked(owner, id)
	if err != nil {
		m.mu.Unlock()
		return nil, err
	}
	page := r.page
	running := r.state == stateRunning
	m.mu.Unlock()
	if !running || page == nil {
		return nil, ErrNotRunning
	}
	jpeg, number := page.Frame()
	if number == 0 {
		return nil, ErrNotRunning
	}
	return jpeg, nil
}

// Input relays validated events in order to a running renewal and counts as a heartbeat.
func (m *Manager) Input(owner int64, id string, events []InputEvent) error {
	m.mu.Lock()
	r, _, err := m.seenLocked(owner, id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	page := r.page
	running := r.state == stateRunning
	m.mu.Unlock()
	if !running || page == nil {
		return ErrNotRunning
	}
	r.inputMu.Lock()
	defer r.inputMu.Unlock()
	for _, event := range events {
		if err := page.Input(r.ctx, event); err != nil {
			return ErrNotRunning
		}
	}
	return nil
}

// Cancel ends the renewal as cancelled; a renewal that already ended, or is saving, keeps its outcome.
func (m *Manager) Cancel(owner int64, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, _, err := m.findLocked(owner, id)
	if err != nil {
		return err
	}
	m.interruptLocked(r, stateCancelled, "")
	return nil
}

// CancelOwner ends the owner's running renewal (logout).
func (m *Manager) CancelOwner(owner int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r := m.active[owner]; r != nil {
		m.interruptLocked(r, stateCancelled, "")
	}
}

// Close ends every renewal and waits until their browsers ended and profiles are removed. A renewal
// that is saving finishes its save first.
func (m *Manager) Close() {
	m.mu.Lock()
	for _, r := range m.active {
		m.interruptLocked(r, stateCancelled, "")
	}
	m.mu.Unlock()
	m.workers.Wait()
}

// findLocked returns the owner's renewal id; foreign, unknown and expired ids are ErrNotFound.
func (m *Manager) findLocked(owner int64, id string) (*session, time.Time, error) {
	now := m.timing.Now()
	r := m.byID[id]
	if r == nil || r.owner != owner {
		return nil, now, ErrNotFound
	}
	if r.final() && now.Sub(r.endedAt) > m.timing.Retain {
		delete(m.byID, id)
		return nil, now, ErrNotFound
	}
	return r, now, nil
}

// seenLocked is findLocked that also records the heartbeat.
func (m *Manager) seenLocked(owner int64, id string) (*session, time.Time, error) {
	r, now, err := m.findLocked(owner, id)
	if err == nil {
		r.lastSeen = now
	}
	return r, now, err
}

func (m *Manager) statusLocked(r *session, now time.Time) Status {
	status := Status{ID: r.id, State: r.state, Viewport: r.viewport}
	if r.state == stateFailed {
		cause, message := r.cause, messages[r.cause]
		status.Cause, status.Message = &cause, &message
	}
	if !r.final() {
		remaining := m.timing.Limit - now.Sub(r.startedAt)
		status.RemainingSeconds = max(0, int(math.Ceil(remaining.Seconds())))
	}
	if r.state == stateRunning && r.page != nil {
		_, status.Frame = r.page.Frame()
	}
	return status
}

// interruptLocked ends the renewal from outside its goroutine (cancel, logout, another start, shutdown).
// A renewal that is saving is already decided: the save's outcome is its final state.
func (m *Manager) interruptLocked(r *session, state, cause string) {
	if r.saving {
		return
	}
	m.finishLocked(r, state, cause)
}

// finishLocked records the final state once and stops the renewal's goroutine, which ends the browser.
func (m *Manager) finishLocked(r *session, state, cause string) bool {
	if r.final() {
		return false
	}
	r.state, r.cause, r.endedAt = state, cause, m.timing.Now()
	if m.active[r.owner] == r {
		delete(m.active, r.owner)
	}
	close(r.stop)
	r.cancel()
	log.Print(strings.TrimSpace("leboncoin session renewal ended: " + state + " " + cause))
	return true
}

func (m *Manager) finish(r *session, state, cause string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.finishLocked(r, state, cause)
}

func (r *session) final() bool {
	return r.state == stateRenewed || r.state == stateCancelled || r.state == stateFailed
}

// run starts the browser, watches the page until the renewal ends, then ends the browser and removes
// its profile.
func (m *Manager) run(r *session, previous <-chan struct{}) {
	defer m.workers.Done()
	defer close(r.closed)
	if previous != nil {
		select {
		case <-previous:
		case <-r.stop:
			return
		}
	}
	profile, err := os.MkdirTemp("", "pricefollower-renewal-")
	if err != nil {
		m.finish(r, stateFailed, causeBrowserStart)
		return
	}
	defer removeProfile(profile)
	page, ok := m.open(r, profile)
	if !ok {
		return
	}
	defer page.Close()
	m.watch(r, page)
}

// open starts the browser and marks the renewal running; false when it ended meanwhile or failed.
func (m *Manager) open(r *session, profile string) (Page, bool) {
	openContext, cancel := context.WithTimeout(r.ctx, m.timing.Limit)
	defer cancel()
	page, err := m.driver.Open(openContext, OpenOptions{ProfileDir: profile, Viewport: r.viewport})
	if err != nil {
		switch {
		case r.ctx.Err() != nil: // ended meanwhile
		case openContext.Err() != nil:
			m.finish(r, stateFailed, causeTimeLimit)
		case errors.Is(err, ErrUnreachable):
			m.finish(r, stateFailed, causeUnreachable)
		default:
			m.finish(r, stateFailed, causeBrowserStart)
		}
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.final() {
		page.Close()
		return nil, false
	}
	r.page, r.state = page, stateRunning
	return page, true
}

// watch observes the page every Poll until the renewal ends, and saves the cookie once LeBoncoin shows
// its normal content with the same cookie in settle consecutive observations.
func (m *Manager) watch(r *session, page Page) {
	ticker := time.NewTicker(m.timing.Poll)
	defer ticker.Stop()
	count, last := 0, ""
	for {
		select {
		case <-r.stop:
			return
		case <-page.Done():
			m.finish(r, stateFailed, causeBrowserLost)
			return
		case <-ticker.C:
		}
		if cause, ended := m.expired(r); ended {
			state := stateFailed
			if cause == "" {
				state = stateCancelled
			}
			m.finish(r, state, cause)
			return
		}
		observation, err := page.Observe(r.ctx)
		if errors.Is(err, ErrBrowserLost) {
			m.finish(r, stateFailed, causeBrowserLost)
			return
		}
		if err != nil {
			continue
		}
		if !qualifies(observation) {
			count, last = 0, ""
			continue
		}
		if observation.Cookie != last {
			count, last = 0, observation.Cookie
		}
		count++
		if count >= settle {
			m.store(r, observation.Cookie)
			return
		}
	}
}

// expired reports the time limit (cause time_limit) or the abandonment (cause "").
func (m *Manager) expired(r *session) (string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.timing.Now()
	if now.Sub(r.startedAt) >= m.timing.Limit {
		return causeTimeLimit, true
	}
	if now.Sub(r.lastSeen) > m.timing.Abandon {
		return "", true
	}
	return "", false
}

// beginSave marks the renewal as saving; false when it already ended.
func (m *Manager) beginSave(r *session) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.final() {
		return false
	}
	r.saving = true
	return true
}

// store saves the cookie value; it is passed on and never kept. Once saving starts, cancelling the
// renewal neither interrupts the save nor changes its recorded outcome.
func (m *Manager) store(r *session, value string) {
	if !m.beginSave(r) {
		return
	}
	if err := m.save(context.WithoutCancel(r.ctx), r.owner, value); err != nil {
		log.Print("the renewed LeBoncoin session could not be saved")
		m.finish(r, stateFailed, causeSaveFailed)
		return
	}
	m.finish(r, stateRenewed, "")
}

// qualifies reports whether LeBoncoin shows its normal content with a cookie.
func qualifies(observation Observation) bool {
	return observation.Loaded && !observation.Challenge && observation.Status >= 200 && observation.Status < 300 &&
		AllowedURL(observation.URL, "") && observation.Cookie != ""
}

func removeProfile(profile string) {
	if err := os.RemoveAll(profile); err != nil {
		log.Print("the temporary profile of a LeBoncoin session renewal could not be removed")
	}
}

func newRenewalID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes) // crypto/rand.Read never fails on supported platforms
	return hex.EncodeToString(bytes)
}
