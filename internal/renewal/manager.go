// Package renewal runs the server browser that renews a LeBoncoin session (issue #419).
package renewal

import (
	"context"
	"errors"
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
)

// Manager owns the renewals of every owner.
type Manager struct{}

// NewManager returns a manager. Not implemented yet.
func NewManager(driver Driver, save SaveFunc, timing Timing) *Manager { return &Manager{} }

func (m *Manager) Start(owner int64, viewport Viewport) Status { return Status{} }

func (m *Manager) Status(owner int64, id string) (Status, error) { return Status{}, ErrNotFound }

func (m *Manager) Frame(owner int64, id string) ([]byte, error) { return nil, ErrNotFound }

func (m *Manager) Input(owner int64, id string, events []InputEvent) error { return ErrNotFound }

func (m *Manager) Cancel(owner int64, id string) error { return ErrNotFound }

func (m *Manager) CancelOwner(owner int64) {}

func (m *Manager) Close() {}
