// Package alarm implements the wall-clock alarm used by uclock.
//
// Like internal/timer, it is free of any terminal or UI concerns and is safe
// for concurrent use.
package alarm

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
	// DefaultHour and DefaultMinute are the initial configured alarm time.
	DefaultHour   = 7
	DefaultMinute = 0

	// DefaultSnooze is the snooze duration.
	DefaultSnooze = 5 * time.Minute

	// TickInterval is how often the UI checks an armed alarm.
	TickInterval = 500 * time.Millisecond
)

// ErrInvalidTime is returned when a time string is not a valid 24-hour HH:MM value.
var ErrInvalidTime = errors.New("enter a valid 24-hour time (HH:MM)")

// State describes the lifecycle of an Alarm.
type State int

const (
	// StateOff means the alarm is disarmed.
	StateOff State = iota
	// StateArmed means the alarm is waiting for its target time.
	StateArmed
	// StateRinging means the alarm has fired and awaits dismiss or snooze.
	StateRinging
)

// String implements fmt.Stringer.
func (s State) String() string {
	switch s {
	case StateOff:
		return "off"
	case StateArmed:
		return "armed"
	case StateRinging:
		return "ringing"
	default:
		return "unknown"
	}
}

// ParseTime parses a 24-hour time string. Accepted formats are "HH:MM",
// "H:MM", and 4-digit "HHMM".
func ParseTime(input string) (hour, minute int, err error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, 0, ErrInvalidTime
	}

	var hStr, mStr string
	if strings.Contains(s, ":") {
		parts := strings.Split(s, ":")
		if len(parts) != 2 || len(parts[0]) < 1 || len(parts[0]) > 2 || len(parts[1]) != 2 {
			return 0, 0, ErrInvalidTime
		}
		hStr, mStr = parts[0], parts[1]
	} else if len(s) == 4 {
		hStr, mStr = s[:2], s[2:]
	} else {
		return 0, 0, ErrInvalidTime
	}

	if !isDigits(hStr) || !isDigits(mStr) {
		return 0, 0, ErrInvalidTime
	}
	h, err1 := strconv.Atoi(hStr)
	m, err2 := strconv.Atoi(mStr)
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, ErrInvalidTime
	}
	return h, m, nil
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// FormatTime renders hour and minute in 24-hour HH:MM form.
func FormatTime(hour, minute int) string {
	return fmt.Sprintf("%02d:%02d", hour, minute)
}

// FormatCountdown renders the time remaining until an armed alarm rings.
func FormatCountdown(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	total := int(math.Ceil(d.Seconds()))
	if total >= 3600 {
		h := total / 3600
		m := (total % 3600) / 60
		return fmt.Sprintf("IN %dH %02dM", h, m)
	}
	if total >= 60 {
		m := total / 60
		s := total % 60
		return fmt.Sprintf("IN %dM %02dS", m, s)
	}
	return fmt.Sprintf("IN %dS", total)
}

// Option customises an Alarm created with New.
type Option func(*Alarm)

// WithClock overrides the time source (used in tests).
func WithClock(now func() time.Time) Option {
	return func(a *Alarm) {
		if now != nil {
			a.now = now
		}
	}
}

// Alarm tracks a daily-next-occurrence wall-clock alarm.
// It is safe for concurrent use.
type Alarm struct {
	mu      sync.Mutex
	now     func() time.Time
	hour    int
	minute  int
	state   State
	target  time.Time
	snoozed bool
}

// New creates an Alarm defaulting to 07:00 in StateOff.
func New(opts ...Option) *Alarm {
	a := &Alarm{
		now:    time.Now,
		hour:   DefaultHour,
		minute: DefaultMinute,
		state:  StateOff,
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// State reports the current alarm state.
func (a *Alarm) State() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.state
}

// IsSnoozed reports whether the currently armed or ringing target is a snooze.
func (a *Alarm) IsSnoozed() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snoozed
}

// ConfiguredTime returns the configured hour and minute.
func (a *Alarm) ConfiguredTime() (int, int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.hour, a.minute
}

// TargetString returns the active target time (including snooze) when armed or
// ringing, or the configured alarm time when off.
func (a *Alarm) TargetString() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if (a.state == StateArmed || a.state == StateRinging) && !a.target.IsZero() {
		return a.target.Format("15:04")
	}
	return FormatTime(a.hour, a.minute)
}

// Remaining returns the duration until an armed alarm rings, or 0 otherwise.
func (a *Alarm) Remaining() time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != StateArmed || a.target.IsZero() {
		return 0
	}
	rem := a.target.Sub(a.now())
	if rem < 0 {
		return 0
	}
	return rem
}

// SetTime validates and sets the alarm time, arming it for the next occurrence.
func (a *Alarm) SetTime(hour, minute int) error {
	if hour < 0 || hour > 23 || minute < 0 || minute > 59 {
		return ErrInvalidTime
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.hour = hour
	a.minute = minute
	a.snoozed = false
	a.target = nextOccurrence(a.now(), hour, minute)
	a.state = StateArmed
	return nil
}

// Arm schedules the next occurrence of the configured alarm time.
func (a *Alarm) Arm() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.snoozed = false
	a.target = nextOccurrence(a.now(), a.hour, a.minute)
	a.state = StateArmed
}

// Disarm turns the alarm off.
func (a *Alarm) Disarm() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.state = StateOff
	a.snoozed = false
	a.target = time.Time{}
}

// Dismiss silences a ringing alarm and turns it off.
func (a *Alarm) Dismiss() {
	a.Disarm()
}

// Toggle arms an off alarm or disarms/dismisses an armed or ringing alarm.
func (a *Alarm) Toggle() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state == StateOff {
		a.snoozed = false
		a.target = nextOccurrence(a.now(), a.hour, a.minute)
		a.state = StateArmed
		return a.state
	}
	a.state = StateOff
	a.snoozed = false
	a.target = time.Time{}
	return a.state
}

// Snooze reschedules the alarm to ring again after d (defaulting to DefaultSnooze).
func (a *Alarm) Snooze(d time.Duration) {
	if d <= 0 {
		d = DefaultSnooze
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.target = a.now().Add(d)
	a.snoozed = true
	a.state = StateArmed
}

// Tick checks whether an armed alarm has reached its target time.
// It returns true strictly once on the transition to StateRinging.
func (a *Alarm) Tick() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.state != StateArmed || a.target.IsZero() {
		return false
	}
	if !a.now().Before(a.target) {
		a.state = StateRinging
		return true
	}
	return false
}

func nextOccurrence(now time.Time, hour, minute int) time.Time {
	loc := now.Location()
	candidate := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, loc)
	if !candidate.After(now) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate
}
