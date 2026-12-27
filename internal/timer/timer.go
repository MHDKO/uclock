// Package timer implements the study countdown used by uclock.
//
// The package is deliberately free of any terminal or UI concerns. A Timer is
// a small state machine (idle → running ⇄ paused → finished) that derives the
// remaining time from an absolute deadline, so a late or early tick never
// causes the countdown to drift.
package timer

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultDuration is the length of a study session when the user has not
	// configured anything else.
	DefaultDuration = 25 * time.Minute

	// MinMinutes and MaxMinutes bound a user-configured session length.
	MinMinutes = 1
	MaxMinutes = 999

	// TickInterval is how often the UI should nudge a running timer. The
	// countdown is recomputed from the deadline on every tick, so the interval
	// only affects how quickly a finished session is noticed; the displayed
	// time still changes exactly once per second.
	TickInterval = 250 * time.Millisecond
)

// ErrInvalidDuration is returned by ParseMinutes for any input that does not
// describe a whole number of minutes between MinMinutes and MaxMinutes.
var ErrInvalidDuration = errors.New("duration must be between 1 and 999 minutes")

// State describes where a Timer is in its lifecycle.
type State int

const (
	// StateIdle means the timer is configured but not counting down.
	StateIdle State = iota
	// StateRunning means the timer is actively counting down.
	StateRunning
	// StatePaused means the countdown is frozen and can be resumed.
	StatePaused
	// StateFinished means the countdown reached zero.
	StateFinished
)

// String implements fmt.Stringer.
func (s State) String() string {
	switch s {
	case StateIdle:
		return "idle"
	case StateRunning:
		return "running"
	case StatePaused:
		return "paused"
	case StateFinished:
		return "finished"
	default:
		return "unknown"
	}
}

// ParseMinutes converts user input such as "45" into a session duration.
// Only plain, unsigned decimal numbers are accepted.
func ParseMinutes(input string) (time.Duration, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, ErrInvalidDuration
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, ErrInvalidDuration
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < MinMinutes || n > MaxMinutes {
		return 0, ErrInvalidDuration
	}
	return time.Duration(n) * time.Minute, nil
}

// FormatRemaining renders a remaining duration as MM:SS (or MMM:SS for
// sessions longer than 99 minutes). Partial seconds round up so the display
// reads "25:00" at the start of a session and only reaches "00:00" when the
// countdown has truly expired.
func FormatRemaining(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(math.Ceil(d.Seconds()))
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

// Option customises a Timer created with New.
type Option func(*Timer)

// WithClock replaces the time source. It exists mainly so tests can drive the
// countdown deterministically.
func WithClock(now func() time.Time) Option {
	return func(t *Timer) {
		if now != nil {
			t.now = now
		}
	}
}

// Timer is a drift-free countdown. It is safe for concurrent use.
type Timer struct {
	mu        sync.Mutex
	now       func() time.Time
	duration  time.Duration
	remaining time.Duration
	state     State
	deadline  time.Time // valid while state == StateRunning
}

// New returns an idle timer for the given duration. Non-positive durations
// fall back to DefaultDuration.
func New(d time.Duration, opts ...Option) *Timer {
	if d <= 0 {
		d = DefaultDuration
	}
	t := &Timer{
		now:       time.Now,
		duration:  d,
		remaining: d,
		state:     StateIdle,
	}
	for _, opt := range opts {
		opt(t)
	}
	return t
}

// State reports the current lifecycle state.
func (t *Timer) State() State {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.state
}

// Duration reports the configured session length.
func (t *Timer) Duration() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.duration
}

// Remaining reports how much time is left. While the timer is running the
// value is computed from the current clock, so it is always up to date even
// between ticks.
func (t *Timer) Remaining() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.remainingLocked()
}

func (t *Timer) remainingLocked() time.Duration {
	if t.state != StateRunning {
		return t.remaining
	}
	rem := t.deadline.Sub(t.now())
	if rem < 0 {
		rem = 0
	}
	if rem > t.duration {
		rem = t.duration
	}
	return rem
}

// Fraction reports the portion of the session that is still remaining, from
// 1 at the very start to 0 once the timer has finished.
func (t *Timer) Fraction() float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.duration <= 0 {
		return 0
	}
	f := float64(t.remainingLocked()) / float64(t.duration)
	if f < 0 {
		f = 0
	}
	if f > 1 {
		f = 1
	}
	return f
}

// Start begins (or resumes) the countdown. Starting a finished timer starts a
// fresh session with the configured duration. It reports whether the timer is
// now running.
func (t *Timer) Start() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.startLocked()
}

func (t *Timer) startLocked() bool {
	switch t.state {
	case StateRunning:
		return true
	case StateIdle, StatePaused:
		t.deadline = t.now().Add(t.remaining)
	case StateFinished:
		t.remaining = t.duration
		t.deadline = t.now().Add(t.duration)
	}
	t.state = StateRunning
	return true
}

// Pause freezes a running countdown, preserving the remaining time. If the
// deadline has already passed the timer finishes instead. Pausing an idle,
// paused or finished timer is a no-op.
func (t *Timer) Pause() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state != StateRunning {
		return
	}
	t.remaining = t.remainingLocked()
	if t.remaining <= 0 {
		t.remaining = 0
		t.state = StateFinished
		return
	}
	t.state = StatePaused
}

// Toggle pauses a running timer and starts an idle, paused or finished one.
func (t *Timer) Toggle() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state == StateRunning {
		t.remaining = t.remainingLocked()
		if t.remaining <= 0 {
			t.remaining = 0
			t.state = StateFinished
			return
		}
		t.state = StatePaused
		return
	}
	t.startLocked()
}

// Reset stops the countdown and restores the configured duration.
func (t *Timer) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.remaining = t.duration
	t.state = StateIdle
	t.deadline = time.Time{}
}

// SetDuration replaces the configured session length and resets the timer.
// Non-positive durations are rejected and leave the timer untouched.
func (t *Timer) SetDuration(d time.Duration) {
	if d <= 0 {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.duration = d
	t.remaining = d
	t.state = StateIdle
	t.deadline = time.Time{}
}

// Tick advances the countdown to the current clock. It reports true exactly
// once per session: on the tick that moves the timer to StateFinished.
func (t *Timer) Tick() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.state != StateRunning {
		return false
	}
	rem := t.remainingLocked()
	if rem <= 0 {
		t.remaining = 0
		t.state = StateFinished
		return true
	}
	t.remaining = rem
	return false
}
