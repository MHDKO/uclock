package ui

import (
	"fmt"

	"github.com/charmbracelet/x/ansi"
)

// MenuItem is one numbered entry of the main menu.
type MenuItem struct {
	// Number is the key the user presses, e.g. "1".
	Number string
	// Label is the name of the destination, e.g. "Clock".
	Label string
	// Desc is an optional short subtitle shown on the right side of the row.
	Desc string
}

// MenuView describes everything RenderMenu needs to draw a frame.
type MenuView struct {
	Width, Height int
	Items         []MenuItem
	// Cursor is the index of the highlighted item; Enter opens it.
	Cursor int
	// Hint is a short, transient message shown under the list (for example
	// after an invalid key press). Empty means no hint.
	Hint string
	Help []HelpKey
}

// RenderMenu draws uclock's redesigned main menu inside the three-zone frame.
// Items sit on a clean architectural column; the active item uses a subtle
// full-width Surface highlight strip with zero decorative borders.
func RenderMenu(s *Styles, v MenuView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)

	listW := railW
	if listW > 46 {
		listW = 46
	}
	if listW < 18 {
		listW = width
	}
	showDesc := listW >= 34

	items := make([]string, len(v.Items))
	for i, it := range v.Items {
		selected := i == v.Cursor
		num := it.Number
		if len(num) == 1 {
			num = "0" + num
		}

		if selected {
			left := s.surfSpaces(1) + s.MenuNumSel.Render(s.G.Marker) + s.surfSpaces(1) +
				s.MenuNumSel.Render(num) + s.surfSpaces(2) + s.MenuRowSel.Render(it.Label)
			right := ""
			if showDesc && it.Desc != "" {
				right = s.MenuDescSel.Render(it.Desc) + s.surfSpaces(1)
			}
			items[i] = padSplitSurf(s, left, right, listW)
		} else {
			left := s.spaces(3) + s.Muted.Render(num) + s.spaces(2) + s.Primary.Render(it.Label)
			right := ""
			if showDesc && it.Desc != "" {
				right = s.Muted.Render(it.Desc) + s.spaces(1)
			}
			items[i] = s.splitLine(left, right, listW)
		}
	}

	eyebrow := s.Eyebrow.Render("SELECT MODE")
	stage := []Block{
		{Lines: []string{eyebrow}},
		{Lines: items, Gap: 1},
	}

	if v.Hint != "" {
		stage = append(stage, Block{Lines: []string{s.AccentText.Render(v.Hint)}, Gap: 2})
	} else if height >= 18 {
		prompt := s.Muted.Render(fmt.Sprintf("PRESS 1-%d OR USE %s", len(v.Items), s.G.SwapKey))
		stage = append(stage, Block{Lines: []string{prompt}, Gap: 2})
	}

	return s.ComposeFrame(width, height, "MAIN", stage, v.Help)
}

func padSplitSurf(s *Styles, left, right string, width int) string {
	lw := ansi.StringWidth(left)
	rw := ansi.StringWidth(right)
	if rw == 0 {
		if lw >= width {
			return ansi.Truncate(left, width, "")
		}
		return left + s.surfSpaces(width-lw)
	}
	gap := width - lw - rw
	if gap < 1 {
		if lw >= width {
			return ansi.Truncate(left, width, "")
		}
		return left + s.surfSpaces(width-lw)
	}
	return left + s.surfSpaces(gap) + right
}

// screenSize applies sensible defaults when the terminal size is not known
// yet (for example on the very first frame).
func screenSize(width, height int) (int, int) {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	return width, height
}
