package ui

import (
	"fmt"
	"strings"
)

// PomodoroPhase is the visual state of the Pomodoro screen.
type PomodoroPhase int

const (
	// PomoIdle means the schedule is ready to start on session 1 focus.
	PomoIdle PomodoroPhase = iota
	// PomoFocus means a 25-minute focus interval is running.
	PomoFocus
	// PomoBreak means a 5-minute rest interval is running.
	PomoBreak
	// PomoPaused means the active interval is paused.
	PomoPaused
	// PomoComplete means every scheduled session has finished.
	PomoComplete
)

// PomodoroView describes everything RenderPomodoro needs to draw a frame.
type PomodoroView struct {
	Width, Height int

	// Time is the remaining time of the active step formatted as "MM:SS".
	Time string
	// Fraction is the portion of the active step remaining, 1 → 0.
	Fraction float64
	Phase    PomodoroPhase
	// PausedKind is "FOCUS" or "REST" when Phase == PomoPaused.
	PausedKind string

	CurrentSession    int
	TotalSessions     int
	CompletedSessions int

	SoundLabel string

	Editing      bool
	EditText     string
	EditFresh    bool
	EditErr      bool
	PreviewTotal string

	Help []HelpKey
}

// RenderPomodoro draws the Pomodoro screen (or its session-count editor) inside
// uclock's three-zone instrument frame.
func RenderPomodoro(s *Styles, v PomodoroView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)
	availH := stageHeight(height)

	if v.Editing {
		tone := ToneActive
		if v.EditFresh {
			tone = TonePlaceholder
		}
		status := s.Muted.Render("SESSIONS (1-24)  " + s.G.Dot + "  25M FOCUS + 5M REST")
		if v.EditErr {
			status = s.AccentText.Render("ENTER 1-24 SESSIONS")
		} else if v.PreviewTotal != "" {
			status = s.Secondary.Render(v.PreviewTotal)
		}
		stage := []Block{
			{Lines: []string{s.Eyebrow.Render("SET POMODORO SESSIONS")}},
			{Lines: s.TimeBlockFit(railW, availH-3, v.EditText, tone, true), Gap: 2},
			{Lines: []string{status}, Gap: 2},
		}
		return s.ComposeFrame(width, height, "SESSIONS", stage, v.Help)
	}

	total := v.TotalSessions
	if total < 1 {
		total = 1
	}
	cur := v.CurrentSession
	if cur < 1 {
		cur = 1
	}
	if cur > total {
		cur = total
	}

	tone := ToneActive
	paused := false
	sessionDetail := fmt.Sprintf("SESSION %d OF %d", cur, total)
	var statusLine string

	switch v.Phase {
	case PomoFocus:
		statusLine = s.ModeLabel(s.G.DotOn, "FOCUS", sessionDetail, false)
	case PomoBreak:
		statusLine = s.ModeLabel(s.G.DotOn, "REST", sessionDetail, false)
	case PomoPaused:
		tone = TonePaused
		paused = true
		kind := strings.ToUpper(v.PausedKind)
		if kind == "" {
			kind = "FOCUS"
		}
		statusLine = s.ModeLabel(s.G.DotHalf, "PAUSED", fmt.Sprintf("%s %d OF %d", kind, cur, total), false)
	case PomoComplete:
		tone = ToneAlert
		statusLine = s.ModeLabel(s.G.DotAlert, "ALL SESSIONS COMPLETE", "", true)
	default:
		statusLine = s.ModeLabel(s.G.DotOff, "FOCUS", sessionDetail, false)
	}

	digits := s.TimeBlockFit(railW, availH-5, v.Time, tone, false)

	barW := railW - 4
	if barW > 48 {
		barW = 48
	}
	if barW < 12 {
		barW = railW
	}

	dotsLine := s.sessionDots(v)

	soundLabel := v.SoundLabel
	if soundLabel == "" {
		soundLabel = "BELL"
	}
	meta := s.Muted.Render("25M / 5M") +
		s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) +
		s.Muted.Render("SOUND") + s.spaces(2) + s.Secondary.Render(soundLabel)

	stage := []Block{
		{Lines: []string{statusLine}},
		{Lines: digits, Gap: 2},
		{Lines: []string{s.ProgressBar(barW, v.Fraction, paused)}, Gap: 2},
		{Lines: []string{dotsLine}, Gap: 1},
	}
	if height >= 16 {
		stage = append(stage, Block{Lines: []string{meta}, Gap: 1})
	}

	return s.ComposeFrame(width, height, "POMODORO", stage, v.Help)
}

func (s *Styles) sessionDots(v PomodoroView) string {
	total := v.TotalSessions
	if total < 1 {
		total = 1
	}
	if total > 12 {
		return s.Muted.Render("SESSIONS") + s.spaces(2) +
			s.Secondary.Render(fmt.Sprintf("%d / %d", v.CompletedSessions, total))
	}

	var b strings.Builder
	for i := 1; i <= total; i++ {
		if i > 1 {
			b.WriteString(s.spaces(2))
		}
		switch {
		case v.Phase == PomoComplete || i <= v.CompletedSessions:
			b.WriteString(s.AccentText.Render(s.G.DotOn))
		case i == v.CurrentSession:
			if v.Phase == PomoPaused {
				b.WriteString(s.SecondaryBold.Render(s.G.DotHalf))
			} else if v.Phase == PomoIdle {
				b.WriteString(s.PrimaryBold.Render(s.G.DotOff))
			} else {
				b.WriteString(s.PrimaryBold.Render(s.G.DotOn))
			}
		default:
			b.WriteString(s.Muted.Render(s.G.DotOff))
		}
	}
	return b.String()
}
