package ui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// digitRowsLarge is the height of the primary sculpted digital font.
const digitRowsLarge = 5

// digitRowsCompact is the height of the compact half-block digital font.
const digitRowsCompact = 3

// largeUnicodeFont is uclock's original 5-row chamfered digital font.
// Every digit is strictly 6 columns wide; the colon is strictly 2 columns wide.
var largeUnicodeFont = map[rune][]string{
	'0': {"▄████▄", "██  ██", "██  ██", "██  ██", "▀████▀"},
	'1': {"  ▄█  ", " ▀██  ", "  ██  ", "  ██  ", "██████"},
	'2': {"▄████▄", "    ██", " ▄██▀ ", "██    ", "██████"},
	'3': {"▄████▄", "    ██", "  ███ ", "    ██", "▀████▀"},
	'4': {"██  ██", "██  ██", "▀█████", "    ██", "    ██"},
	'5': {"██████", "██    ", "█████▄", "    ██", "▀████▀"},
	'6': {"▄████▄", "██    ", "█████▄", "██  ██", "▀████▀"},
	'7': {"██████", "    ██", "   ██ ", "  ██  ", "  ██  "},
	'8': {"▄████▄", "██  ██", " ████ ", "██  ██", "▀████▀"},
	'9': {"▄████▄", "██  ██", "▀█████", "    ██", "▀████▀"},
	':': {"  ", "▄▄", "  ", "▀▀", "  "},
}

// compactUnicodeFont is a crisp 3-row half-block font for narrow/short terminals.
// Every digit is strictly 3 columns wide; the colon is strictly 1 column wide.
var compactUnicodeFont = map[rune][]string{
	'0': {"█▀█", "█ █", "▀▀▀"},
	'1': {"▀█ ", " █ ", "▀▀▀"},
	'2': {"▀▀█", "█▀▀", "▀▀▀"},
	'3': {"▀▀█", " ▀█", "▀▀▀"},
	'4': {"█ █", "▀▀█", "  ▀"},
	'5': {"█▀▀", "▀▀█", "▀▀▀"},
	'6': {"█▀▀", "█▀█", "▀▀▀"},
	'7': {"▀▀█", "  █", "  ▀"},
	'8': {"█▀█", "█▀█", "▀▀▀"},
	'9': {"█▀█", "▀▀█", "▀▀▀"},
	':': {" ", "▪", " "},
}

// asciiDigitFont is a 5-row ASCII fallback font when Unicode is unavailable.
// Every digit is 5 columns wide; the colon is 1 column wide.
var asciiDigitFont = map[rune][]string{
	'0': {" ### ", "#   #", "#   #", "#   #", " ### "},
	'1': {"  #  ", " ##  ", "  #  ", "  #  ", " ### "},
	'2': {" ### ", "    #", " ### ", "#    ", "#####"},
	'3': {" ### ", "    #", "  ## ", "    #", " ### "},
	'4': {"#   #", "#   #", "#####", "    #", "    #"},
	'5': {"#####", "#    ", "#### ", "    #", "#### "},
	'6': {" ### ", "#    ", "#### ", "#   #", " ### "},
	'7': {"#####", "    #", "   # ", "  #  ", "  #  "},
	'8': {" ### ", "#   #", " ### ", "#   #", " ### "},
	'9': {" ### ", "#   #", " ####", "    #", " ### "},
	':': {" ", "#", " ", "#", " "},
}

// DigitTone selects the semantic colour treatment for digital numerals.
type DigitTone int

const (
	// ToneActive is the crisp primary treatment for running clocks and active timers.
	ToneActive DigitTone = iota
	// TonePaused softens numerals when paused, disarmed, or idle.
	TonePaused
	// TonePlaceholder renders muted ghost numerals for pre-filled inputs.
	TonePlaceholder
	// ToneAlert emphasises finished timers or ringing alarms.
	ToneAlert
)

// Digits renders text using the primary 5-row sculpted digital font.
// ok is false when text contains a character the font cannot draw.
func (s *Styles) Digits(text string, tone DigitTone, cursor bool) (lines []string, ok bool) {
	if s.G.Unicode {
		return s.renderGlyphFont(largeUnicodeFont, digitRowsLarge, "  ", 2, text, tone, cursor)
	}
	return s.renderGlyphFont(asciiDigitFont, digitRowsLarge, " ", 2, text, tone, cursor)
}

// compactDigits renders text using the 3-row compact half-block font.
func (s *Styles) compactDigits(text string, tone DigitTone, cursor bool) (lines []string, ok bool) {
	return s.renderGlyphFont(compactUnicodeFont, digitRowsCompact, " ", 1, text, tone, cursor)
}

func (s *Styles) renderGlyphFont(
	font map[rune][]string,
	rows int,
	gap string,
	cursorWidth int,
	text string,
	tone DigitTone,
	cursor bool,
) ([]string, bool) {
	type glyph struct {
		rows  []string
		colon bool
	}

	glyphs := make([]glyph, 0, len(text))
	for _, r := range text {
		g, found := font[r]
		if !found {
			return nil, false
		}
		glyphs = append(glyphs, glyph{rows: g, colon: r == ':'})
	}

	digitStyle, colonStyle := s.digitStyles(tone)
	cursorChar := s.G.Cursor
	if cursorChar == "" {
		cursorChar = "_"
	}
	cursorBlock := strings.Repeat(cursorChar, cursorWidth)
	gapStyled := s.spaces(len([]rune(gap)))

	lines := make([]string, rows)
	for r := 0; r < rows; r++ {
		var b strings.Builder
		for i, g := range glyphs {
			if i > 0 {
				b.WriteString(gapStyled)
			}
			line := g.rows[r]
			if g.colon {
				b.WriteString(s.renderStyledRun(line, colonStyle))
			} else {
				b.WriteString(s.renderStyledRun(line, digitStyle))
			}
		}
		if cursor {
			if len(glyphs) > 0 {
				b.WriteString(gapStyled)
			}
			b.WriteString(s.Cursor.Render(cursorBlock))
		}
		lines[r] = b.String()
	}
	return lines, true
}

// renderStyledRun paints non-space glyph pixels with style and space cells with
// the canvas background so no unstyled holes appear between strokes.
func (s *Styles) renderStyledRun(row string, style lipgloss.Style) string {
	var b strings.Builder
	var run strings.Builder
	isSpace := false
	hasRun := false

	flush := func() {
		if run.Len() == 0 {
			return
		}
		if isSpace {
			b.WriteString(s.bgFill.Render(run.String()))
		} else {
			b.WriteString(style.Render(run.String()))
		}
		run.Reset()
	}

	for _, ch := range row {
		sp := ch == ' '
		if !hasRun || sp != isSpace {
			flush()
			isSpace = sp
			hasRun = true
		}
		run.WriteRune(ch)
	}
	flush()
	return b.String()
}

func (s *Styles) digitStyles(tone DigitTone) (digit, colon lipgloss.Style) {
	switch tone {
	case TonePaused:
		return s.DigitDim, s.DigitDimCol
	case TonePlaceholder:
		return s.DigitGhost, s.DigitGhost
	case ToneAlert:
		return s.DigitAlert, s.DigitAlertCol
	default:
		return s.Digit, s.DigitColon
	}
}

// TimeBlock returns the largest digital representation of text that fits within
// width, falling back to plain bold text on narrow terminals.
func (s *Styles) TimeBlock(width int, text string, tone DigitTone, cursor bool) []string {
	return s.TimeBlockFit(width, 24, text, tone, cursor)
}

// TimeBlockFit chooses between the 5-row sculpted font, the 3-row compact
// font, and plain bold type based on both width and available stage height.
func (s *Styles) TimeBlockFit(width, availHeight int, text string, tone DigitTone, cursor bool) []string {
	if availHeight >= digitRowsLarge {
		if lines, ok := s.Digits(text, tone, cursor); ok && len(lines) > 0 && ansi.StringWidth(lines[0]) <= width {
			return lines
		}
	}
	if s.G.Unicode && availHeight >= digitRowsCompact {
		if lines, ok := s.compactDigits(text, tone, cursor); ok && len(lines) > 0 && ansi.StringWidth(lines[0]) <= width {
			return lines
		}
	}

	digitStyle, _ := s.digitStyles(tone)
	line := digitStyle.Render(text)
	if cursor {
		line += s.Cursor.Render(s.G.Cursor)
	}
	return []string{line}
}

// Wordmark renders uclock's distinctive brand emblem and lowercase logotype.
func (s *Styles) Wordmark() string {
	return s.WordMark.Render(s.G.Mark) + s.spaces(1) + s.WordText.Render("uclock")
}

// ModeLabel renders a compact horological status indicator without a heavy pill box.
func (s *Styles) ModeLabel(icon, label, detail string, alert bool) string {
	iconStyle := s.AccentText
	labelStyle := s.PrimaryBold
	if icon == s.G.DotOff {
		iconStyle = s.Muted
		labelStyle = s.Secondary
	} else if icon == s.G.DotHalf {
		iconStyle = s.SecondaryBold
		labelStyle = s.SecondaryBold
	}
	if alert {
		iconStyle = s.AccentText
		labelStyle = s.AccentText
	}

	out := iconStyle.Render(icon) + s.spaces(2) + labelStyle.Render(strings.ToUpper(label))
	if detail != "" {
		out += s.spaces(2) + s.Muted.Render(s.G.Dot) + s.spaces(2) + s.Secondary.Render(strings.ToUpper(detail))
	}
	return out
}

// Badge renders a compact uppercase section/mode label (kept for compatibility).
func (s *Styles) Badge(text string) string {
	return s.ModeLabel(s.G.DotOn, text, "", false)
}

// ProgressBar renders a thin, segmented progress indicator with an optional
// percentage readout. remaining is the fraction still to go (1 = full, 0 = empty).
func (s *Styles) ProgressBar(width int, remaining float64, paused bool) string {
	if width < 6 {
		width = 6
	}
	if math.IsNaN(remaining) || remaining < 0 {
		remaining = 0
	}
	if remaining > 1 {
		remaining = 1
	}

	showPct := width >= 26
	barBudget := width
	pctText := ""
	if showPct {
		pct := int(math.Round(remaining * 100))
		pctText = fmt.Sprintf("%3d%%", pct)
		barBudget -= 2 + len(pctText)
	}

	const segCells = 3
	segs := (barBudget + 1) / (segCells + 1)
	if segs > 12 {
		segs = 12
	}
	if segs < 4 {
		segs = 4
	}
	totalSub := segs * segCells
	filledSub := int(math.Ceil(remaining*float64(totalSub) - 1e-9))
	if filledSub < 0 {
		filledSub = 0
	}
	if filledSub > totalSub {
		filledSub = totalSub
	}

	fillStyle := s.SegFill
	if paused {
		fillStyle = s.SegPaused
	}

	var b strings.Builder
	for i := 0; i < segs; i++ {
		if i > 0 {
			b.WriteString(s.spaces(1))
		}
		segStart := i * segCells
		filledInSeg := filledSub - segStart
		if filledInSeg < 0 {
			filledInSeg = 0
		}
		if filledInSeg > segCells {
			filledInSeg = segCells
		}
		emptyInSeg := segCells - filledInSeg
		if filledInSeg > 0 {
			b.WriteString(fillStyle.Render(strings.Repeat(s.G.SegFill, filledInSeg)))
		}
		if emptyInSeg > 0 {
			b.WriteString(s.SegEmpty.Render(strings.Repeat(s.G.SegEmpty, emptyInSeg)))
		}
	}

	if showPct {
		b.WriteString(s.spaces(2))
		b.WriteString(s.Muted.Render(pctText))
	}
	return b.String()
}

// HelpKey is one keycap + action label in the bottom navigation area.
type HelpKey struct {
	Key  string
	Desc string
}

// HelpBar renders consistent, understated keycap hints. It fits on a single
// line when possible, chooses a balanced two-line split when wider than width,
// and falls back to greedy wrapping on very narrow terminals.
func (s *Styles) HelpBar(keys []HelpKey, width int) []string {
	if len(keys) == 0 {
		return []string{""}
	}
	if width < 1 {
		width = 1
	}

	type item struct {
		plainWidth int
		styled     string
	}
	items := make([]item, 0, len(keys))
	for _, k := range keys {
		capText := " " + k.Key + " "
		plain := capText
		styled := s.KeyCap.Render(capText)
		if k.Desc != "" {
			plain += " " + k.Desc
			styled += s.spaces(1) + s.HelpDesc.Render(k.Desc)
		}
		items = append(items, item{
			plainWidth: ansi.StringWidth(plain),
			styled:     styled,
		})
	}

	sepPlain := "  " + s.G.Dot + " "
	sepWidth := ansi.StringWidth(sepPlain)
	sepStyled := s.spaces(2) + s.HelpSep.Render(s.G.Dot) + s.spaces(1)

	rowWidth := func(start, end int) int {
		w := 0
		for i := start; i < end; i++ {
			if i > start {
				w += sepWidth
			}
			w += items[i].plainWidth
		}
		return w
	}
	joinRow := func(start, end int) string {
		var b strings.Builder
		for i := start; i < end; i++ {
			if i > start {
				b.WriteString(sepStyled)
			}
			b.WriteString(items[i].styled)
		}
		return b.String()
	}

	if rowWidth(0, len(items)) <= width {
		return []string{joinRow(0, len(items))}
	}

	// Balanced two-line split prevents awkward single-item orphan rows.
	if len(items) >= 2 {
		bestSplit := -1
		bestDiff := 1 << 30
		for split := 1; split < len(items); split++ {
			w1 := rowWidth(0, split)
			w2 := rowWidth(split, len(items))
			if w1 <= width && w2 <= width {
				diff := w1 - w2
				if diff < 0 {
					diff = -diff
				}
				if diff < bestDiff {
					bestDiff = diff
					bestSplit = split
				}
			}
		}
		if bestSplit > 0 {
			return []string{joinRow(0, bestSplit), joinRow(bestSplit, len(items))}
		}
	}

	var rows []string
	curStart := 0
	curWidth := 0
	for i, it := range items {
		if i == curStart {
			curWidth = it.plainWidth
			continue
		}
		if curWidth+sepWidth+it.plainWidth <= width {
			curWidth += sepWidth + it.plainWidth
		} else {
			rows = append(rows, joinRow(curStart, i))
			curStart = i
			curWidth = it.plainWidth
		}
	}
	rows = append(rows, joinRow(curStart, len(items)))
	return rows
}

// Block is one vertical section inside a frame or stage.
type Block struct {
	Lines []string
	Gap   int
}

// ComposeFrame draws uclock's distinctive three-zone layout:
//  1. Top rail: ◎ uclock wordmark on the left, mode · theme on the right.
//  2. Focal stage: vertically centred between top and bottom hairline rules.
//  3. Bottom rail: hairline rule and keycap navigation bar.
//
// On short or narrow terminals, outer margins and hairline rules gracefully
// collapse so content remains legible without clipping.
func (s *Styles) ComposeFrame(width, height int, mode string, stage []Block, help []HelpKey) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	railW := width - 4
	if railW > 70 {
		railW = 70
	}
	if railW < 20 {
		railW = width
	}

	showRules := height >= 16 && railW >= 24
	showHeader := height >= 10
	outerPad := 0
	if height >= 20 {
		outerPad = 1
	}

	var headerLine string
	if showHeader {
		left := s.Wordmark()
		rightText := strings.ToUpper(mode)
		fullRight := strings.ToUpper(mode) + " " + s.G.Dot + " " + strings.ToUpper(s.Theme.Title)
		shortRight := strings.ToUpper(mode) + " " + s.G.Dot + " " + s.Theme.Name.ShortLabel()

		leftW := ansi.StringWidth(left)
		var right string
		switch {
		case leftW+2+ansi.StringWidth(fullRight) <= railW:
			right = s.HeaderMeta.Render(strings.ToUpper(mode)) +
				s.spaces(1) + s.Muted.Render(s.G.Dot) + s.spaces(1) +
				s.Muted.Render(strings.ToUpper(s.Theme.Title))
		case leftW+2+ansi.StringWidth(shortRight) <= railW:
			right = s.HeaderMeta.Render(strings.ToUpper(mode)) +
				s.spaces(1) + s.Muted.Render(s.G.Dot) + s.spaces(1) +
				s.Muted.Render(s.Theme.Name.ShortLabel())
		case leftW+2+ansi.StringWidth(rightText) <= railW:
			right = s.HeaderMeta.Render(rightText)
		}

		headerLine = s.splitLine(left, right, railW)
	}

	helpLines := s.HelpBar(help, railW)
	ruleLine := s.Rule.Render(strings.Repeat(s.G.Rule, railW))

	var topChrome []string
	for i := 0; i < outerPad; i++ {
		topChrome = append(topChrome, "")
	}
	if showHeader {
		topChrome = append(topChrome, headerLine)
		if showRules {
			topChrome = append(topChrome, ruleLine)
		}
	}

	var botChrome []string
	if showRules {
		botChrome = append(botChrome, ruleLine)
	}
	botChrome = append(botChrome, helpLines...)
	for i := 0; i < outerPad; i++ {
		botChrome = append(botChrome, "")
	}

	stageHeight := height - len(topChrome) - len(botChrome)
	if stageHeight < 1 {
		// Ultra-short terminal fallback: drop chrome so stage stays visible.
		return s.Compose(width, height, stage...)
	}

	stageLines := s.layoutBlocks(stageHeight, stage)
	stageTop := (stageHeight - len(stageLines)) / 2

	var out strings.Builder
	out.Grow(width * height * 2)

	writeRow := func(row int, line string) {
		if row > 0 {
			out.WriteByte('\n')
		}
		out.WriteString(s.centerLine(line, width))
	}

	row := 0
	for _, l := range topChrome {
		writeRow(row, l)
		row++
	}
	for i := 0; i < stageHeight; i++ {
		idx := i - stageTop
		if idx < 0 || idx >= len(stageLines) {
			writeRow(row, "")
		} else {
			writeRow(row, stageLines[idx])
		}
		row++
	}
	for _, l := range botChrome {
		writeRow(row, l)
		row++
	}
	return out.String()
}

// Compose stacks blocks centred in a width×height canvas painted with the theme
// background. Kept for compact/minimal layouts and tests.
func (s *Styles) Compose(width, height int, blocks ...Block) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}

	lines := s.layoutBlocks(height, blocks)
	var out strings.Builder
	out.Grow(width * height * 2)
	top := (height - len(lines)) / 2
	for row := 0; row < height; row++ {
		if row > 0 {
			out.WriteByte('\n')
		}
		idx := row - top
		if idx < 0 || idx >= len(lines) {
			out.WriteString(s.spaces(width))
			continue
		}
		out.WriteString(s.centerLine(lines[idx], width))
	}
	return out.String()
}

func (s *Styles) layoutBlocks(maxHeight int, blocks []Block) []string {
	content := 0
	gaps := make([]int, len(blocks))
	for i, b := range blocks {
		content += len(b.Lines)
		if i > 0 && b.Gap > 0 {
			gaps[i] = b.Gap
		}
	}

	total := content
	for _, g := range gaps {
		total += g
	}
	for total > maxHeight {
		idx, largest := -1, 0
		for i, g := range gaps {
			if g > largest {
				idx, largest = i, g
			}
		}
		if idx < 0 {
			break
		}
		gaps[idx]--
		total--
	}

	lines := make([]string, 0, total)
	for i, b := range blocks {
		for j := 0; j < gaps[i]; j++ {
			lines = append(lines, "")
		}
		lines = append(lines, b.Lines...)
	}
	if len(lines) > maxHeight {
		lines = lines[:maxHeight]
	}
	return lines
}

// splitLine joins left and right elements across exactly width cells.
func (s *Styles) splitLine(left, right string, width int) string {
	lw := ansi.StringWidth(left)
	rw := ansi.StringWidth(right)
	if rw == 0 {
		if lw >= width {
			return ansi.Truncate(left, width, "")
		}
		return left + s.spaces(width-lw)
	}
	gap := width - lw - rw
	if gap < 1 {
		return ansi.Truncate(left, width, "")
	}
	return left + s.spaces(gap) + right
}

// centerLine pads a rendered line with background-coloured spaces so that it
// occupies exactly width cells. Lines wider than width are truncated.
func (s *Styles) centerLine(line string, width int) string {
	w := ansi.StringWidth(line)
	if w > width {
		line = ansi.Truncate(line, width, "")
		w = ansi.StringWidth(line)
	}
	if w == 0 {
		return s.spaces(width)
	}
	left := (width - w) / 2
	right := width - w - left
	return s.spaces(left) + line + s.spaces(right)
}

// railWidth computes the shared content rail width for a terminal width.
func railWidth(width int) int {
	w := width - 4
	if w > 70 {
		w = 70
	}
	if w < 20 {
		return width
	}
	return w
}

// stageHeight estimates the vertical space left for focal stage content.
func stageHeight(height int) int {
	if height >= 20 {
		return height - 6
	}
	if height >= 16 {
		return height - 4
	}
	if height >= 10 {
		return height - 2
	}
	return height
}

// spaces returns n background-coloured spaces.
func (s *Styles) spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return s.bgFill.Render(strings.Repeat(" ", n))
}

func (s *Styles) surfSpaces(n int) string {
	if n <= 0 {
		return ""
	}
	return s.surfFill.Render(strings.Repeat(" ", n))
}
