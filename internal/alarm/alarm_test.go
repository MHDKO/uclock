package alarm

import (
	"testing"
	"time"
)

type fakeClock struct {
	now time.Time
}

func (f *fakeClock) Now() time.Time        { return f.now }
func (f *fakeClock) Advance(d time.Duration) { f.now = f.now.Add(d) }

func TestParseTime(t *testing.T) {
	valid := []struct {
		in   string
		h, m int
	}{
		{"07:30", 7, 30},
		{"7:05", 7, 5},
		{"00:00", 0, 0},
		{"23:59", 23, 59},
		{"0730", 7, 30},
		{"1915", 19, 15},
		{" 08:15 ", 8, 15},
	}
	for _, tc := range valid {
		h, m, err := ParseTime(tc.in)
		if err != nil {
			t.Errorf("ParseTime(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if h != tc.h || m != tc.m {
			t.Errorf("ParseTime(%q) = %02d:%02d, want %02d:%02d", tc.in, h, m, tc.h, tc.m)
		}
	}

	invalid := []string{"", "24:00", "12:60", "7:5", "123", "12345", "aa:bb", "12:30:00", "-1:00"}
	for _, in := range invalid {
		if _, _, err := ParseTime(in); err == nil {
			t.Errorf("ParseTime(%q) expected error, got nil", in)
		}
	}
}

func TestAlarmRolloverAndTriggerOnce(t *testing.T) {
	fc := &fakeClock{now: time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)}
	a := New(WithClock(fc.Now))

	if a.State() != StateOff {
		t.Fatalf("expected StateOff initially")
	}

	// Same day later.
	if err := a.SetTime(10, 30); err != nil {
		t.Fatal(err)
	}
	if a.State() != StateArmed {
		t.Fatalf("expected StateArmed")
	}
	if got := a.Remaining(); got != 30*time.Minute {
		t.Fatalf("expected 30m remaining, got %v", got)
	}

	// Advance past target; Tick returns true strictly once.
	fc.Advance(30 * time.Minute)
	if !a.Tick() {
		t.Fatalf("expected first Tick() at target to return true")
	}
	if a.State() != StateRinging {
		t.Fatalf("expected StateRinging, got %v", a.State())
	}
	if a.Tick() {
		t.Fatalf("expected second Tick() to return false")
	}

	// Earlier time rolls over to tomorrow.
	a.Dismiss()
	if a.State() != StateOff {
		t.Fatalf("expected StateOff after Dismiss")
	}
	if err := a.SetTime(9, 0); err != nil {
		t.Fatal(err)
	}
	want := 22*time.Hour + 30*time.Minute
	if got := a.Remaining(); got != want {
		t.Fatalf("expected tomorrow rollover %v, got %v", want, got)
	}
}

func TestAlarmToggleAndSnooze(t *testing.T) {
	fc := &fakeClock{now: time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)}
	a := New(WithClock(fc.Now))

	if s := a.Toggle(); s != StateArmed {
		t.Fatalf("expected Toggle() to arm, got %v", s)
	}
	if s := a.Toggle(); s != StateOff {
		t.Fatalf("expected second Toggle() to disarm, got %v", s)
	}

	a.Snooze(DefaultSnooze)
	if a.State() != StateArmed || !a.IsSnoozed() {
		t.Fatalf("expected snoozed armed state")
	}
	if got := a.TargetString(); got != "10:05" {
		t.Fatalf("expected snooze target 10:05, got %s", got)
	}
	fc.Advance(5 * time.Minute)
	if !a.Tick() || a.State() != StateRinging {
		t.Fatalf("expected snoozed alarm to ring after 5m")
	}
}

func TestFormatCountdown(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{-time.Second, "IN 0S"},
		{45 * time.Second, "IN 45S"},
		{2*time.Minute + 5*time.Second, "IN 2M 05S"},
		{3*time.Hour + 12*time.Minute, "IN 3H 12M"},
	}
	for _, tc := range cases {
		if got := FormatCountdown(tc.d); got != tc.want {
			t.Errorf("FormatCountdown(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
}
