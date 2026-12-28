package pomodoro

import (
	"testing"
	"time"
)

type fakeClock struct {
	now time.Time
}

func (f *fakeClock) Now() time.Time        { return f.now }
func (f *fakeClock) Advance(d time.Duration) { f.now = f.now.Add(d) }

func TestScheduleGeneration(t *testing.T) {
	for _, n := range []int{1, 3, 4} {
		p := New(n)
		steps := p.Steps()
		if len(steps) != 2*n {
			t.Fatalf("sessions=%d: got %d steps, want %d", n, len(steps), 2*n)
		}
		for i := 0; i < n; i++ {
			f := steps[2*i]
			b := steps[2*i+1]
			if f.Kind != KindFocus || f.Session != i+1 || f.Duration != FocusDuration {
				t.Errorf("session %d focus step wrong: %+v", i+1, f)
			}
			if b.Kind != KindBreak || b.Session != i+1 || b.Duration != BreakDuration {
				t.Errorf("session %d break step wrong: %+v", i+1, b)
			}
		}
	}
}

func TestCountdownAndAutoTransitions(t *testing.T) {
	fc := &fakeClock{now: time.Date(2026, 12, 27, 22, 0, 0, 0, time.UTC)}
	p := New(2, WithClock(fc.Now))

	p.Start()
	if p.CurrentStep().Kind != KindFocus || p.CurrentStep().Session != 1 {
		t.Fatalf("expected session 1 focus")
	}

	// Irregular advance totaling 25m -> transitions to session 1 rest.
	fc.Advance(10*time.Minute + 700*time.Millisecond)
	if res := p.Tick(); res.StepFinished || res.Completed {
		t.Fatalf("should not finish early: %+v", res)
	}
	fc.Advance(14*time.Minute + 59*time.Second + 300*time.Millisecond)
	res := p.Tick()
	if !res.StepFinished || res.Completed || res.FinishedKind != KindFocus {
		t.Fatalf("expected focus finish transitioning to rest, got %+v", res)
	}
	if p.CurrentStep().Kind != KindBreak || p.CurrentStep().Session != 1 || p.Remaining() != BreakDuration {
		t.Fatalf("expected session 1 rest (5m), got %+v rem=%v", p.CurrentStep(), p.Remaining())
	}

	// Finish rest 1 -> session 2 focus.
	fc.Advance(BreakDuration)
	res = p.Tick()
	if !res.StepFinished || res.Completed || res.FinishedKind != KindBreak {
		t.Fatalf("expected break finish, got %+v", res)
	}
	if p.CurrentStep().Kind != KindFocus || p.CurrentStep().Session != 2 || p.CompletedSessions() != 1 {
		t.Fatalf("expected session 2 focus, completed=1, got %+v completed=%d", p.CurrentStep(), p.CompletedSessions())
	}

	// Finish focus 2 -> rest 2.
	fc.Advance(FocusDuration)
	p.Tick()

	// Finish rest 2 -> Complete.
	fc.Advance(BreakDuration)
	res = p.Tick()
	if !res.StepFinished || !res.Completed || res.FinishedKind != KindBreak {
		t.Fatalf("expected schedule complete, got %+v", res)
	}
	if p.State() != StateComplete || p.CompletedSessions() != 2 || p.Remaining() != 0 {
		t.Fatalf("unexpected complete state: state=%v completed=%d rem=%v", p.State(), p.CompletedSessions(), p.Remaining())
	}

	// Extra tick does nothing.
	if res := p.Tick(); res.StepFinished || res.Completed {
		t.Fatalf("expected no-op tick after complete, got %+v", res)
	}
}

func TestPauseResumeSkipReset(t *testing.T) {
	fc := &fakeClock{now: time.Date(2026, 12, 27, 22, 0, 0, 0, time.UTC)}
	p := New(2, WithClock(fc.Now))

	p.Start()
	fc.Advance(5 * time.Minute)
	p.Pause()
	if p.State() != StatePaused || p.Remaining() != 20*time.Minute {
		t.Fatalf("pause failed: state=%v rem=%v", p.State(), p.Remaining())
	}

	fc.Advance(time.Hour)
	if p.Remaining() != 20*time.Minute {
		t.Fatalf("remaining changed while paused: %v", p.Remaining())
	}

	p.Start()
	fc.Advance(5 * time.Minute)
	if p.Remaining() != 15*time.Minute {
		t.Fatalf("resume drift: %v", p.Remaining())
	}

	// Skip while running jumps to rest 1 with fresh 5m deadline.
	if !p.Skip() || p.CurrentStep().Kind != KindBreak || p.Remaining() != BreakDuration || p.State() != StateRunning {
		t.Fatalf("skip failed: %+v rem=%v state=%v", p.CurrentStep(), p.Remaining(), p.State())
	}

	// Skip remaining steps to complete.
	p.Skip() // focus 2
	p.Skip() // rest 2
	p.Skip() // complete
	if p.State() != StateComplete {
		t.Fatalf("expected StateComplete after final skip, got %v", p.State())
	}
	if p.Skip() {
		t.Fatalf("expected Skip() on complete to return false")
	}

	p.Reset()
	if p.State() != StateIdle || p.StepIndex() != 0 || p.Remaining() != FocusDuration {
		t.Fatalf("reset failed: state=%v idx=%d rem=%v", p.State(), p.StepIndex(), p.Remaining())
	}
}

func TestParseAndSetSessions(t *testing.T) {
	for _, raw := range []string{"", "0", "-1", "25", "abc", "2.5"} {
		if _, err := ParseSessions(raw); err == nil {
			t.Errorf("ParseSessions(%q) expected error", raw)
		}
	}
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"1", 1},
		{" 4 ", 4},
		{"24", 24},
	} {
		got, err := ParseSessions(tc.raw)
		if err != nil || got != tc.want {
			t.Errorf("ParseSessions(%q) = (%d, %v), want (%d, nil)", tc.raw, got, err, tc.want)
		}
	}

	p := New(4)
	if err := p.SetSessions(0); err == nil {
		t.Fatalf("expected error for SetSessions(0)")
	}
	if err := p.SetSessions(6); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Sessions() != 6 || p.TotalSteps() != 12 {
		t.Fatalf("SetSessions(6): sessions=%d totalSteps=%d", p.Sessions(), p.TotalSteps())
	}

	if got := FormatTotalDuration(4, FocusDuration, BreakDuration); got != "2H 00M" {
		t.Fatalf("FormatTotalDuration(4) = %q, want 2H 00M", got)
	}
	if got := FormatTotalDuration(1, FocusDuration, BreakDuration); got != "30M" {
		t.Fatalf("FormatTotalDuration(1) = %q, want 30M", got)
	}
}
