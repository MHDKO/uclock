package ui

// AlarmPhase is the visual state of the alarm screen.
type AlarmPhase int

const (
	// AlarmOff means the alarm is disarmed.
	AlarmOff AlarmPhase = iota
	// AlarmArmed means the alarm is scheduled and waiting.
	AlarmArmed
	// AlarmRinging means the alarm is actively ringing.
	AlarmRinging
)

// AlarmView describes everything RenderAlarm needs to draw a frame.
type AlarmView struct {
	Width, Height int

	// Time is the alarm time formatted as "HH:MM".
	Time string
	// NowTime is the current wall-clock time formatted as "HH:MM:SS".
	NowTime string
	// Countdown is the formatted remaining time while armed, e.g. "IN 2H 15M".
	Countdown string
	// SoundLabel is the short display name of the selected alarm sound.
	SoundLabel string

	Phase   AlarmPhase
	Snoozed bool

	Editing   bool
	EditText  string
	EditFresh bool
	EditErr   bool

	Help []HelpKey
}

// RenderAlarm draws the redesigned alarm screen (or its inline 24-hour time
// editor) inside the three-zone instrument frame.
func RenderAlarm(s *Styles, v AlarmView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)
	availH := stageHeight(height)

	if v.Editing {
		tone := ToneActive
		if v.EditFresh {
			tone = TonePlaceholder
		}
		status := s.Muted.Render("24-HOUR TIME (HH:MM)")
		if v.EditErr {
			status = s.AccentText.Render("ENTER VALID TIME (00:00-23:59)")
		}
		stage := []Block{
			{Lines: []string{s.Eyebrow.Render("SET ALARM TIME")}},
			{Lines: s.TimeBlockFit(railW, availH-3, v.EditText, tone, true), Gap: 2},
			{Lines: []string{status}, Gap: 2},
		}
		return s.ComposeFrame(width, height, "SET ALARM", stage, v.Help)
	}

	mode := "ALARM"
	tone := ToneActive
	var statusLine string

	switch v.Phase {
	case AlarmRinging:
		mode = "RINGING"
		tone = ToneAlert
		statusLine = s.ModeLabel(s.G.DotAlert, "ALARM RINGING", "", true)
	case AlarmArmed:
		if v.Snoozed {
			statusLine = s.ModeLabel(s.G.DotHalf, "SNOOZED", v.Countdown, false)
		} else {
			statusLine = s.ModeLabel(s.G.DotOn, "ARMED", v.Countdown, false)
		}
	default:
		tone = TonePaused
		statusLine = s.ModeLabel(s.G.DotOff, "OFF", "", false)
	}

	digits := s.TimeBlockFit(railW, availH-3, v.Time, tone, false)

	soundLabel := v.SoundLabel
	if soundLabel == "" {
		soundLabel = "BELL"
	}

	var meta string
	if v.NowTime != "" {
		meta = s.Muted.Render("NOW") + s.spaces(2) + s.Secondary.Render(v.NowTime) +
			s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) +
			s.Muted.Render("SOUND") + s.spaces(2) + s.Secondary.Render(soundLabel)
	} else {
		meta = s.Muted.Render("SOUND") + s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) + s.Secondary.Render(soundLabel)
	}

	stage := []Block{
		{Lines: []string{statusLine}},
		{Lines: digits, Gap: 2},
		{Lines: []string{meta}, Gap: 2},
	}

	return s.ComposeFrame(width, height, mode, stage, v.Help)
}
