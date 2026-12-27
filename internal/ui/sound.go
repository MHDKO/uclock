package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// SoundView describes everything RenderSoundEditor needs to draw a frame.
type SoundView struct {
	Width, Height int
	// Title is the mode label text, e.g. "TIMER SOUND" or "ALARM SOUND".
	Title  string
	Path   string
	Err    string
	Notice string
	Help   []HelpKey
}

// RenderSoundEditor draws the shared custom sound file path editor inside the
// three-zone frame using a subtle Surface-tinted borderless input bar.
func RenderSoundEditor(s *Styles, v SoundView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)

	title := v.Title
	if title == "" {
		title = "SOUND"
	}

	inputW := railW
	if inputW > 56 {
		inputW = 56
	}
	if inputW < 14 {
		inputW = width
	}
	innerW := inputW - 4
	if innerW < 8 {
		innerW = 8
	}

	var inner string
	if v.Path == "" {
		inner = s.InputPlaceholder.Render("default terminal bell") + s.surfSpaces(1) + s.InputCursor.Render(s.G.Cursor)
	} else {
		display := tailTruncate(v.Path, innerW-1, s.G.Unicode)
		inner = s.InputBar.Render(display) + s.InputCursor.Render(s.G.Cursor)
	}

	content := s.surfSpaces(1) + inner
	if pad := inputW - ansi.StringWidth(content); pad > 0 {
		content += s.surfSpaces(pad)
	} else if pad < 0 {
		content = ansi.Truncate(content, inputW, "")
	}

	status := s.Muted.Render("AUDIO FILE PATH  " + s.G.Dot + "  EMPTY USES BELL")
	if v.Err != "" {
		status = s.AccentText.Render(strings.ToUpper(v.Err))
	} else if v.Notice != "" {
		status = s.PrimaryBold.Render(strings.ToUpper(v.Notice))
	}

	stage := []Block{
		{Lines: []string{s.Eyebrow.Render("CUSTOM AUDIO FILE")}},
		{Lines: []string{content}, Gap: 2},
		{Lines: []string{status}, Gap: 2},
	}

	return s.ComposeFrame(width, height, title, stage, v.Help)
}

func tailTruncate(text string, maxRunes int, unicode bool) string {
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	ellipsis := "..."
	if unicode {
		ellipsis = "…"
	}
	eLen := len([]rune(ellipsis))
	if maxRunes <= eLen {
		return string(runes[len(runes)-maxRunes:])
	}
	return ellipsis + string(runes[len(runes)-(maxRunes-eLen):])
}
