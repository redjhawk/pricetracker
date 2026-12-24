package renewal

import (
	"context"
	"sync"
	"testing"
	"time"
)

// challengePage is a server browser that always shows a verification challenge.
type challengePage struct {
	once sync.Once
	done chan struct{}
}

func (p *challengePage) Observe(context.Context) (Observation, error) {
	return Observation{URL: "https://www.leboncoin.fr/", Status: 200, Loaded: true, Challenge: true}, nil
}
func (p *challengePage) Frame() ([]byte, int64)                  { return []byte{0xff, 0xd8, 0xff, 0xd9}, 1 }
func (p *challengePage) Input(context.Context, InputEvent) error { return nil }
func (p *challengePage) Done() <-chan struct{}                   { return p.done }
func (p *challengePage) Close()                                  { p.once.Do(func() { close(p.done) }) }

type challengeDriver struct{}

func (challengeDriver) Open(context.Context, OpenOptions) (Page, error) {
	return &challengePage{done: make(chan struct{})}, nil
}

// manualClock is a clock the test moves.
type manualClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *manualClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *manualClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func noSave(context.Context, int64, string) error { return nil }

// TC-025
func TestRenewalLimit_TC025_DefaultIsAtLeastFiveMinutes(t *testing.T) {
	clock := &manualClock{now: time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)}
	manager := NewManager(challengeDriver{}, noSave, Timing{Now: clock.Now, Poll: time.Hour})
	defer manager.Close()
	started := manager.Start(0, Viewport{Width: 1024, Height: 700})
	if started.RemainingSeconds != 600 {
		t.Fatalf("remaining seconds at the start with the default limit: %d, want 600", started.RemainingSeconds)
	}
}

func TestRenewalLimit_TC025_RemainingTimeDecreasesWithTheClock(t *testing.T) {
	clock := &manualClock{now: time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)}
	manager := NewManager(challengeDriver{}, noSave, Timing{Limit: 5 * time.Minute, Abandon: time.Hour, Poll: time.Hour, Now: clock.Now})
	defer manager.Close()
	started := manager.Start(0, Viewport{Width: 1024, Height: 700})
	first, err := manager.Status(0, started.ID)
	if err != nil || first.RemainingSeconds != 300 {
		t.Fatalf("first status %+v %v, want 300 seconds left", first, err)
	}
	clock.advance(60 * time.Second)
	later, err := manager.Status(0, started.ID)
	if err != nil || later.RemainingSeconds != 240 {
		t.Fatalf("status after 60 s %+v %v, want 240 seconds left", later, err)
	}
}

func TestRenewalLimit_TC025_DefaultConstantIsAtLeastFiveMinutes(t *testing.T) {
	if DefaultLimit < 5*time.Minute {
		t.Fatalf("DefaultLimit %s, want at least 5 minutes", DefaultLimit)
	}
}
