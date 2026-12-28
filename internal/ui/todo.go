package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// TodoMode selects which sub-view RenderTodo renders.
type TodoMode int

const (
	// TodoBrowse shows the scrollable priority-sorted task list.
	TodoBrowse TodoMode = iota
	// TodoAdd opens the new task form.
	TodoAdd
	// TodoEdit opens the edit task form.
	TodoEdit
	// TodoSetTimer opens the sculpted-digit task timer duration editor.
	TodoSetTimer
)

// TodoItem is the display model for one task row.
type TodoItem struct {
	Title    string
	Done     bool
	Priority string // "HIGH", "MED", "LOW"
	High     bool
	Low      bool
	Minutes  int // 0 = no attached timer
}

// TodoView describes everything RenderTodo needs to draw a frame.
type TodoView struct {
	Width, Height int
	Mode          TodoMode

	Items      []TodoItem
	Cursor     int
	TotalCount int
	DoneCount  int
	SortLabel  string

	// Form state for TodoAdd / TodoEdit.
	EditTitle    string
	EditPriority string
	EditMinutes  int
	EditErr      string

	// Timer editor state for TodoSetTimer.
	TimerTaskTitle string
	TimerBuf       string
	TimerFresh     bool
	TimerErr       bool

	Help []HelpKey
}

// RenderTodo draws the Todo list screen (or its add/edit/timer editors) inside
// uclock's three-zone instrument frame.
func RenderTodo(s *Styles, v TodoView) string {
	width, height := screenSize(v.Width, v.Height)
	railW := railWidth(width)
	availH := stageHeight(height)

	switch v.Mode {
	case TodoAdd, TodoEdit:
		return renderTodoForm(s, width, height, railW, v)
	case TodoSetTimer:
		return renderTodoTimer(s, width, height, railW, availH, v)
	default:
		return renderTodoBrowse(s, width, height, railW, availH, v)
	}
}

func renderTodoForm(s *Styles, width, height, railW int, v TodoView) string {
	modeTitle := "NEW TASK"
	if v.Mode == TodoEdit {
		modeTitle = "EDIT TASK"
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
	if v.EditTitle == "" {
		inner = s.InputPlaceholder.Render("type task title") + s.surfSpaces(1) + s.InputCursor.Render(s.G.Cursor)
	} else {
		display := tailTruncate(v.EditTitle, innerW-1, s.G.Unicode)
		inner = s.InputBar.Render(display) + s.InputCursor.Render(s.G.Cursor)
	}

	bar := s.surfSpaces(1) + inner
	if pad := inputW - ansi.StringWidth(bar); pad > 0 {
		bar += s.surfSpaces(pad)
	} else if pad < 0 {
		bar = ansi.Truncate(bar, inputW, "")
	}

	prio := strings.ToUpper(v.EditPriority)
	if prio == "" {
		prio = "MED"
	}
	prioStyle := s.SecondaryBold
	switch prio {
	case "HIGH":
		prioStyle = s.AccentText
	case "LOW":
		prioStyle = s.Muted
	}

	timerText := "NONE"
	if v.EditMinutes > 0 {
		timerText = fmt.Sprintf("%dM", v.EditMinutes)
	}

	meta := s.Muted.Render("PRIORITY") + s.spaces(2) + prioStyle.Render(prio) +
		s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) +
		s.Muted.Render("TIMER") + s.spaces(2) + s.Secondary.Render(timerText)

	stage := []Block{
		{Lines: []string{s.Eyebrow.Render(modeTitle)}},
		{Lines: []string{bar}, Gap: 2},
		{Lines: []string{meta}, Gap: 2},
	}
	if v.EditErr != "" {
		stage = append(stage, Block{Lines: []string{s.AccentText.Render(strings.ToUpper(v.EditErr))}, Gap: 1})
	}

	return s.ComposeFrame(width, height, modeTitle, stage, v.Help)
}

func renderTodoTimer(s *Styles, width, height, railW, availH int, v TodoView) string {
	tone := ToneActive
	if v.TimerFresh {
		tone = TonePlaceholder
	}
	status := s.Muted.Render("MINUTES (0 = NONE, 1-999)")
	if v.TimerErr {
		status = s.AccentText.Render("ENTER 0-999 MINUTES")
	}

	stage := []Block{
		{Lines: []string{s.Eyebrow.Render("SET TASK TIMER")}},
	}
	if v.TimerTaskTitle != "" && availH >= 9 {
		maxLen := railW - 4
		if maxLen < 10 {
			maxLen = 10
		}
		stage = append(stage, Block{Lines: []string{s.Secondary.Render(tailTruncate(v.TimerTaskTitle, maxLen, s.G.Unicode))}, Gap: 1})
	}
	stage = append(stage,
		Block{Lines: s.TimeBlockFit(railW, availH-4, v.TimerBuf, tone, true), Gap: 2},
		Block{Lines: []string{status}, Gap: 2},
	)

	return s.ComposeFrame(width, height, "TASK TIMER", stage, v.Help)
}

func renderTodoBrowse(s *Styles, width, height, railW, availH int, v TodoView) string {
	sortLabel := v.SortLabel
	if sortLabel == "" {
		sortLabel = "IMPORTANCE"
	}

	var statusLine string
	if v.TotalCount == 0 {
		statusLine = s.ModeLabel(s.G.DotOff, "NO TASKS", "", false)
	} else {
		detail := fmt.Sprintf("%d DONE  %s  SORT: %s", v.DoneCount, s.G.Dot, sortLabel)
		statusLine = s.ModeLabel(s.G.DotOn, fmt.Sprintf("%d TASKS", v.TotalCount), detail, false)
	}

	if len(v.Items) == 0 {
		stage := []Block{
			{Lines: []string{statusLine}},
			{Lines: []string{s.Muted.Render("PRESS A TO ADD YOUR FIRST TASK")}, Gap: 2},
		}
		return s.ComposeFrame(width, height, "TODO", stage, v.Help)
	}

	listW := railW
	if listW > 64 {
		listW = 64
	}
	if listW < 24 {
		listW = width
	}

	maxVisible := availH - 4
	if maxVisible < 1 {
		maxVisible = 1
	}

	cursor := v.Cursor
	if cursor < 0 {
		cursor = 0
	}
	if cursor >= len(v.Items) {
		cursor = len(v.Items) - 1
	}

	start := 0
	if len(v.Items) > maxVisible {
		start = cursor - maxVisible/2
		if start < 0 {
			start = 0
		}
		if start+maxVisible > len(v.Items) {
			start = len(v.Items) - maxVisible
		}
	}
	end := start + maxVisible
	if end > len(v.Items) {
		end = len(v.Items)
	}

	showPrio := listW >= 32
	rows := make([]string, 0, end-start)
	for i := start; i < end; i++ {
		rows = append(rows, renderTodoRow(s, v.Items[i], i == cursor, listW, showPrio))
	}

	stage := []Block{
		{Lines: []string{statusLine}},
		{Lines: rows, Gap: 2},
	}

	above := start
	below := len(v.Items) - end
	if (above > 0 || below > 0) && availH >= len(rows)+5 {
		var parts []string
		if above > 0 {
			parts = append(parts, fmt.Sprintf("↑ %d MORE", above))
		}
		if below > 0 {
			parts = append(parts, fmt.Sprintf("↓ %d MORE", below))
		}
		if !s.G.Unicode {
			for i := range parts {
				parts[i] = strings.ReplaceAll(parts[i], "↑", "+")
				parts[i] = strings.ReplaceAll(parts[i], "↓", "+")
			}
		}
		stage = append(stage, Block{Lines: []string{s.Muted.Render(strings.Join(parts, "  "+s.G.Dot+"  "))}, Gap: 1})
	}

	return s.ComposeFrame(width, height, "TODO", stage, v.Help)
}

func renderTodoRow(s *Styles, it TodoItem, selected bool, width int, showPrio bool) string {
	check := s.G.CheckOff
	if it.Done {
		check = s.G.CheckOn
	}

	prioText := fmt.Sprintf("%-4s", strings.ToUpper(it.Priority))
	rightText := ""
	if it.Minutes > 0 {
		rightText = fmt.Sprintf("%dm", it.Minutes)
	}

	if selected {
		marker := s.surfSpaces(1) + s.MenuNumSel.Render(s.G.Marker) + s.surfSpaces(1)
		checkStyle := s.MenuRowSel
		if it.Done {
			checkStyle = s.MenuDescSel
		}
		prefix := marker + checkStyle.Render(check) + s.surfSpaces(1)
		if showPrio {
			pStyle := s.MenuDescSel
			if it.High && !it.Done {
				pStyle = s.MenuNumSel
			}
			prefix += pStyle.Render(prioText) + s.surfSpaces(1)
		}

		right := ""
		if rightText != "" {
			right = s.MenuNumSel.Render(rightText) + s.surfSpaces(1)
		}

		titleBudget := width - ansi.StringWidth(prefix) - ansi.StringWidth(right) - 1
		if titleBudget < 4 {
			titleBudget = 4
		}
		title := truncateTitle(it.Title, titleBudget, s.G.Unicode)
		titleStyle := s.MenuRowSel
		if it.Done {
			titleStyle = s.MenuDescSel
		}
		left := prefix + titleStyle.Render(title)
		return padSplitSurf(s, left, right, width)
	}

	marker := s.spaces(3)
	checkStyle := s.Secondary
	if it.Done {
		checkStyle = s.Muted
	}
	prefix := marker + checkStyle.Render(check) + s.spaces(1)
	if showPrio {
		pStyle := s.SecondaryBold
		if it.Done || it.Low {
			pStyle = s.Muted
		} else if it.High {
			pStyle = s.AccentText
		}
		prefix += pStyle.Render(prioText) + s.spaces(1)
	}

	right := ""
	if rightText != "" {
		tStyle := s.Secondary
		if it.Done {
			tStyle = s.Muted
		}
		right = tStyle.Render(rightText) + s.spaces(1)
	}

	titleBudget := width - ansi.StringWidth(prefix) - ansi.StringWidth(right) - 1
	if titleBudget < 4 {
		titleBudget = 4
	}
	title := truncateTitle(it.Title, titleBudget, s.G.Unicode)
	titleStyle := s.Primary
	if it.Done {
		titleStyle = s.Muted
	}
	left := prefix + titleStyle.Render(title)
	return s.splitLine(left, right, width)
}

func truncateTitle(text string, maxRunes int, unicode bool) string {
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
		return string(runes[:maxRunes])
	}
	return string(runes[:maxRunes-eLen]) + ellipsis
}
