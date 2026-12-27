// Package clock turns a point in time into the strings shown by the clock
// screen and works out when the next wall-clock second begins.
package clock

import "time"

// Snapshot is an immutable view of the clock at one instant.
type Snapshot struct {
	// Time is the local wall-clock time in 24-hour HH:MM:SS form.
	Time string
	// Date is the local date, e.g. "Sunday, December 27".
	Date string
	// Zone is the local time zone abbreviation, e.g. "UTC" or "CET".
	Zone string
}

// At takes a snapshot of t in whatever location it carries. Callers pass
// time.Now so the system's local time zone is honoured.
func At(t time.Time) Snapshot {
	return Snapshot{
		Time: t.Format("15:04:05"),
		Date: t.Format("Monday, January 2"),
		Zone: t.Format("MST"),
	}
}

// UntilNextSecond reports how long to wait from t until the next wall-clock
// second begins. The result is always in (0, time.Second].
func UntilNextSecond(t time.Time) time.Duration {
	ns := t.Nanosecond()
	if ns == 0 {
		return time.Second
	}
	return time.Second - time.Duration(ns)
}
