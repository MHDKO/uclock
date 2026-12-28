package ui

// TimerPhase is the visual state of the study timer.
type TimerPhase int

const (
	// PhaseReady: configured, not yet started.
	PhaseReady TimerPhase = iota
	// PhaseRunning: counting down.
	PhaseRunning
	// PhasePaused: frozen, can be resumed.
	PhasePaused
	// PhaseFinished: the countdown reached zero.
	PhaseFinished
)

// TimerView describes everything RenderTimer needs to draw a frame.
type TimerView struct {
	Width, Height int

	// Time is the remaining time formatted as MM:SS.
	Time string
	// Fraction is the portion of the session still remaining, 1 → 0.
	Fraction float64
	Phase    TimerPhase

	// SoundLabel is the short display name of the selected completion sound.
	SoundLabel string

	// TaskTitle is the optional task name when launched from Todo mode.
	TaskTitle string

	Editing   bool
	EditText  string
	EditFresh bool
	EditErr   bool

	Help []HelpKey
}

// RenderTimer draws the redesigned study timer (or its duration editor) inside
// the three-zone instrument frame.
func RenderTimer(s *Styles, v TimerView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)
	availH := stageHeight(height)

	if v.Editing {
		tone := ToneActive
		if v.EditFresh {
			tone = TonePlaceholder
		}
		status := s.Muted.Render("MINUTES (1-999)")
		if v.EditErr {
			status = s.AccentText.Render("ENTER 1-999 MINUTES")
		}
		stage := []Block{
			{Lines: []string{s.Eyebrow.Render("SET STUDY DURATION")}},
			{Lines: s.TimeBlockFit(railW, availH-3, v.EditText, tone, true), Gap: 2},
			{Lines: []string{status}, Gap: 2},
		}
		return s.ComposeFrame(width, height, "DURATION", stage, v.Help)
	}

	tone := ToneActive
	paused := false
	statusLine := s.ModeLabel(s.G.DotOff, "READY", "", false)
	switch v.Phase {
	case PhaseRunning:
		statusLine = s.ModeLabel(s.G.DotOn, "FOCUS", "REMAINING", false)
	case PhasePaused:
		tone = TonePaused
		paused = true
		statusLine = s.ModeLabel(s.G.DotHalf, "PAUSED", "REMAINING", false)
	case PhaseFinished:
		tone = ToneAlert
		statusLine = s.ModeLabel(s.G.DotAlert, "TIME'S UP", "", true)
	}

	digits := s.TimeBlockFit(railW, availH-4, v.Time, tone, false)

	barW := railW - 4
	if barW > 48 {
		barW = 48
	}
	if barW < 12 {
		barW = railW
	}

	soundLabel := v.SoundLabel
	if soundLabel == "" {
		soundLabel = "BELL"
	}
	meta := s.Muted.Render("SOUND") + s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) + s.Secondary.Render(soundLabel)

	stage := []Block{
		{Lines: []string{statusLine}},
		{Lines: digits, Gap: 2},
		{Lines: []string{s.ProgressBar(barW, v.Fraction, paused)}, Gap: 2},
	}
	if v.TaskTitle != "" {
		maxTitle := railW - 8
		if maxTitle < 8 {
			maxTitle = 8
		}
		taskLine := s.Muted.Render("TASK") + s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) +
			s.Primary.Render(tailTruncate(v.TaskTitle, maxTitle, s.G.Unicode))
		stage = append(stage, Block{Lines: []string{taskLine}, Gap: 1})
	}
	stage = append(stage, Block{Lines: []string{meta}, Gap: 1})

	return s.ComposeFrame(width, height, "TIMER", stage, v.Help)
}
