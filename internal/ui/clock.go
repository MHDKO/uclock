package ui

// ClockView describes everything RenderClock needs to draw a frame.
type ClockView struct {
	Width, Height int
	// Time is the 24-hour wall-clock time, "HH:MM:SS".
	Time string
	// Date is the long date, e.g. "Sunday, December 27".
	Date string
	// Zone is the local time zone abbreviation, e.g. "UTC" or "+03". Optional.
	Zone string
	Help []HelpKey
}

// RenderClock draws the redesigned clock screen inside the three-zone frame.
func RenderClock(s *Styles, v ClockView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)
	availH := stageHeight(height)

	date := s.Secondary.Render(v.Date)
	if v.Zone != "" {
		date += s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) + s.Muted.Render(v.Zone)
	}

	digits := s.TimeBlockFit(railW, availH-2, v.Time, ToneActive, false)

	stage := make([]Block, 0, 3)
	if height >= 14 {
		stage = append(stage, Block{Lines: []string{s.ModeLabel(s.G.DotOn, "LOCAL TIME", "", false)}})
		stage = append(stage, Block{Lines: digits, Gap: 2})
	} else {
		stage = append(stage, Block{Lines: digits})
	}
	stage = append(stage, Block{Lines: []string{date}, Gap: 2})

	return s.ComposeFrame(width, height, "CLOCK", stage, v.Help)
}
