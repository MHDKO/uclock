// Package pomodoro implements a configurable multi-session Pomodoro schedule
// (25-minute focus intervals paired with 5-minute rest intervals).
//
// Like internal/timer and internal/alarm, it is free of UI concerns and safe
// for concurrent use.
package pomodoro

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// FocusDuration is the default length of each focus interval.
	FocusDuration = 25 * time.Minute
	// BreakDuration is the default length of each rest interval.
	BreakDuration = 5 * time.Minute
	// DefaultSessions is the default number of focus+rest session pairs.
	DefaultSessions = 4
	// MinSessions and MaxSessions bound user-configured session counts.
	MinSessions = 1
	MaxSessions = 24
	// TickInterval is how often the UI nudges a running Pomodoro timer.
	TickInterval = 250 * time.Millisecond
)

// ErrInvalidSessions is returned when a session count is outside [MinSessions, MaxSessions].
var ErrInvalidSessions = errors.New("sessions must be between 1 and 24")

// StepKind identifies whether a schedule step is a focus or rest interval.
type StepKind int

const (
	KindFocus StepKind = iota
	KindBreak
)

// String implements fmt.Stringer.
func (k StepKind) String() string {
	if k == KindBreak {
		return "rest"
	}
	return "focus"
}

// Step represents a single interval in the Pomodoro schedule.
type Step struct {
	Kind     StepKind
	Session  int // 1-based session number
	Duration time.Duration
}

// State describes the lifecycle of a Pomodoro runner.
type State int

const (
	StateIdle State = iota
	StateRunning
	StatePaused
	StateComplete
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
	case StateComplete:
		return "complete"
	default:
		return "unknown"
	}
}

// TickResult reports whether a step or the entire schedule ended on a Tick.
type TickResult struct {
	StepFinished bool
	Completed    bool
	FinishedKind StepKind
}

// ParseSessions validates a user-entered session count string (1–24).
func ParseSessions(input string) (int, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return 0, ErrInvalidSessions
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, ErrInvalidSessions
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < MinSessions || n > MaxSessions {
		return 0, ErrInvalidSessions
	}
	return n, nil
}

// FormatTotalDuration renders the total duration for n focus+rest sessions.
func FormatTotalDuration(sessions int, focus, brk time.Duration) string {
	if sessions < 0 {
		sessions = 0
	}
	total := time.Duration(sessions) * (focus + brk)
	mins := int(total / time.Minute)
	if mins >= 60 {
		return fmt.Sprintf("%dH %02dM", mins/60, mins%60)
	}
	return fmt.Sprintf("%dM", mins)
}

// Option customises a Pomodoro created with New.
type Option func(*Pomodoro)

// WithClock overrides the time source (used in tests).
func WithClock(now func() time.Time) Option {
	return func(p *Pomodoro) {
		if now != nil {
			p.now = now
		}
	}
}

// WithDurations overrides the focus and rest interval lengths (used in tests).
func WithDurations(focus, brk time.Duration) Option {
	return func(p *Pomodoro) {
		if focus > 0 {
			p.focusDur = focus
		}
		if brk > 0 {
			p.breakDur = brk
		}
	}
}

// Pomodoro executes an alternating sequence of focus and rest steps driven by
// an absolute deadline so ticks never accumulate drift.
type Pomodoro struct {
	mu        sync.Mutex
	now       func() time.Time
	focusDur  time.Duration
	breakDur  time.Duration
	sessions  int
	steps     []Step
	stepIdx   int
	remaining time.Duration
	state     State
	deadline  time.Time
}

// New constructs a Pomodoro runner for sessions focus+rest pairs.
// Out-of-range values fall back to DefaultSessions.
func New(sessions int, opts ...Option) *Pomodoro {
	if sessions < MinSessions || sessions > MaxSessions {
		sessions = DefaultSessions
	}
	p := &Pomodoro{
		now:      time.Now,
		focusDur: FocusDuration,
		breakDur: BreakDuration,
		sessions: sessions,
		state:    StateIdle,
	}
	for _, opt := range opts {
		opt(p)
	}
	p.rebuildLocked()
	return p
}

func (p *Pomodoro) rebuildLocked() {
	steps := make([]Step, 0, p.sessions*2)
	for i := 1; i <= p.sessions; i++ {
		steps = append(steps, Step{Kind: KindFocus, Session: i, Duration: p.focusDur})
		steps = append(steps, Step{Kind: KindBreak, Session: i, Duration: p.breakDur})
	}
	p.steps = steps
	p.stepIdx = 0
	p.remaining = steps[0].Duration
	p.state = StateIdle
	p.deadline = time.Time{}
}

// Sessions returns the configured number of focus+rest sessions.
func (p *Pomodoro) Sessions() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.sessions
}

// SetSessions validates n, rebuilds the schedule, and resets to Idle.
func (p *Pomodoro) SetSessions(n int) error {
	if n < MinSessions || n > MaxSessions {
		return ErrInvalidSessions
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sessions = n
	p.rebuildLocked()
	return nil
}

// State returns the current lifecycle state.
func (p *Pomodoro) State() State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state
}

// Steps returns a copy of the generated schedule steps.
func (p *Pomodoro) Steps() []Step {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Step, len(p.steps))
	copy(out, p.steps)
	return out
}

// StepIndex returns the 0-based active step index.
func (p *Pomodoro) StepIndex() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.stepIdx
}

// TotalSteps returns the total number of focus + rest steps.
func (p *Pomodoro) TotalSteps() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.steps)
}

// CurrentStep returns the active step (or the last step when complete).
func (p *Pomodoro) CurrentStep() Step {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.steps) == 0 {
		return Step{Kind: KindFocus, Session: 1, Duration: p.focusDur}
	}
	if p.stepIdx >= len(p.steps) {
		return p.steps[len(p.steps)-1]
	}
	return p.steps[p.stepIdx]
}

// CompletedSessions returns the number of finished focus+rest pairs.
func (p *Pomodoro) CompletedSessions() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state == StateComplete {
		return p.sessions
	}
	return p.stepIdx / 2
}

// Remaining returns the exact remaining duration of the active step.
func (p *Pomodoro) Remaining() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.remainingLocked()
}

func (p *Pomodoro) remainingLocked() time.Duration {
	if p.state == StateComplete {
		return 0
	}
	if p.state != StateRunning {
		return p.remaining
	}
	rem := p.deadline.Sub(p.now())
	if rem < 0 {
		return 0
	}
	maxDur := p.steps[p.stepIdx].Duration
	if rem > maxDur {
		return maxDur
	}
	return rem
}

// Fraction returns the remaining fraction of the active step in [0.0, 1.0].
func (p *Pomodoro) Fraction() float64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state == StateComplete || len(p.steps) == 0 {
		return 0
	}
	dur := p.steps[p.stepIdx].Duration
	if dur <= 0 {
		return 0
	}
	f := float64(p.remainingLocked()) / float64(dur)
	if f < 0 {
		return 0
	}
	if f > 1 {
		return 1
	}
	return f
}

// Start begins or resumes the schedule. Starting from StateComplete restarts
// from session 1 focus.
func (p *Pomodoro) Start() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch p.state {
	case StateRunning:
		return true
	case StateComplete:
		p.stepIdx = 0
		p.remaining = p.steps[0].Duration
		p.deadline = p.now().Add(p.remaining)
		p.state = StateRunning
		return true
	default:
		p.deadline = p.now().Add(p.remaining)
		p.state = StateRunning
		return true
	}
}

// Pause freezes a running countdown. If the active step's deadline already
// passed, it advances/completes via Tick semantics and returns that TickResult.
func (p *Pomodoro) Pause() TickResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state != StateRunning {
		return TickResult{}
	}
	rem := p.remainingLocked()
	if rem <= 0 {
		return p.advanceLocked()
	}
	p.remaining = rem
	p.state = StatePaused
	return TickResult{}
}

// Reset restores session 1 focus in StateIdle.
func (p *Pomodoro) Reset() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.stepIdx = 0
	p.remaining = p.steps[0].Duration
	p.state = StateIdle
	p.deadline = time.Time{}
}

// Skip advances immediately to the next step (or marks complete after the
// final rest step). Returns true if the step or state changed.
func (p *Pomodoro) Skip() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state == StateComplete {
		return false
	}
	if p.stepIdx+1 >= len(p.steps) {
		p.remaining = 0
		p.deadline = time.Time{}
		p.state = StateComplete
		return true
	}
	p.stepIdx++
	p.remaining = p.steps[p.stepIdx].Duration
	if p.state == StateRunning {
		p.deadline = p.now().Add(p.remaining)
	}
	return true
}

// Tick evaluates the running deadline and advances to the next step or
// StateComplete when expired.
func (p *Pomodoro) Tick() TickResult {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.state != StateRunning {
		return TickResult{}
	}
	if p.remainingLocked() > 0 {
		p.remaining = p.remainingLocked()
		return TickResult{}
	}
	return p.advanceLocked()
}

func (p *Pomodoro) advanceLocked() TickResult {
	finishedKind := p.steps[p.stepIdx].Kind
	if p.stepIdx+1 < len(p.steps) {
		p.stepIdx++
		p.remaining = p.steps[p.stepIdx].Duration
		p.deadline = p.now().Add(p.remaining)
		p.state = StateRunning
		return TickResult{
			StepFinished: true,
			Completed:    false,
			FinishedKind: finishedKind,
		}
	}
	p.remaining = 0
	p.deadline = time.Time{}
	p.state = StateComplete
	return TickResult{
		StepFinished: true,
		Completed:    true,
		FinishedKind: finishedKind,
	}
}
