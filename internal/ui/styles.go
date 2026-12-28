// Package ui holds every pure rendering concern of uclock: semantic colour
// themes, sculpted digital typography, thin segmented progress indicators, the
// three-zone instrument frame, and the layout of each screen.
//
// Nothing in this package keeps state or knows about Bubble Tea. Screens are
// described by small view structs and returned as strings, which keeps them
// trivial to unit test and lets the application decide when to redraw.
package ui

import (
	"io"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// ThemeName identifies one of the built-in colour themes.
type ThemeName string

const (
	// ThemeMidnight is the default dark theme (Midnight Ocean).
	ThemeMidnight ThemeName = "midnight"
	// ThemeTeal is the alternative dark theme (Deep Teal).
	ThemeTeal ThemeName = "teal"
	// ThemeLuna is the light theme (Luna).
	ThemeLuna ThemeName = "luna"
	// ThemeCrimson is the deep burgundy-crimson red theme (default for Pomodoro).
	ThemeCrimson ThemeName = "crimson"
	// ThemeForest is the deep forest-green theme (default for Todo).
	ThemeForest ThemeName = "forest"
)

// ParseTheme maps user input (flag or environment variable) to a ThemeName.
// The empty string selects the default theme (Midnight Ocean).
func ParseTheme(s string) (ThemeName, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "default", "dark", "midnight", "midnight-ocean", "midnight_ocean":
		return ThemeMidnight, true
	case "teal", "deep-teal", "deep_teal":
		return ThemeTeal, true
	case "luna", "light":
		return ThemeLuna, true
	case "crimson", "red", "pomodoro":
		return ThemeCrimson, true
	case "forest", "green", "emerald", "todo":
		return ThemeForest, true
	default:
		return "", false
	}
}

// Toggle cycles through the built-in themes:
// Midnight Ocean → Deep Teal → Luna → Crimson → Forest → Midnight Ocean.
func (n ThemeName) Toggle() ThemeName {
	switch n {
	case ThemeMidnight:
		return ThemeTeal
	case ThemeTeal:
		return ThemeLuna
	case ThemeLuna:
		return ThemeCrimson
	case ThemeCrimson:
		return ThemeForest
	default:
		return ThemeMidnight
	}
}

// Label returns the full display name of the theme.
func (n ThemeName) Label() string {
	switch n {
	case ThemeTeal:
		return "deep teal"
	case ThemeLuna:
		return "luna"
	case ThemeCrimson:
		return "crimson"
	case ThemeForest:
		return "forest"
	default:
		return "midnight ocean"
	}
}

// ShortLabel returns a compact uppercase label for narrow headers.
func (n ThemeName) ShortLabel() string {
	switch n {
	case ThemeTeal:
		return "DEEP TEAL"
	case ThemeLuna:
		return "LUNA"
	case ThemeCrimson:
		return "CRIMSON"
	case ThemeForest:
		return "FOREST"
	default:
		return "MIDNIGHT"
	}
}

// Theme defines semantic colour tokens for a complete uclock palette.
// Every token is a hex string; Lip Gloss degrades them automatically when
// running on lower-colour terminals.
type Theme struct {
	Name  ThemeName
	Title string

	Background string // full-screen canvas
	Surface    string // elevated subtle strip / keycap / input fill
	Border     string // hairline rules and subtle dividers

	Primary    string // main readable text and active digits
	Heading    string // wordmark and section headings
	Secondary  string // metadata, dates, descriptions
	Muted      string // quiet labels, unfocused elements
	Accent     string // key highlight marks, cursor, colon
	AccentText string // high-contrast accent text (safe on Background)

	TrackEmpty string // unfilled segmented progress cells
	KeyFg      string // keycap foreground
	KeyBg      string // keycap background
}

var midnightTheme = Theme{
	Name:       ThemeMidnight,
	Title:      "Midnight Ocean",
	Background: "#011C40",
	Surface:    "#023859",
	Border:     "#023859",
	Primary:    "#A7EBF2",
	Heading:    "#A7EBF2",
	Secondary:  "#54ACBF",
	Muted:      "#26658C",
	Accent:     "#54ACBF",
	AccentText: "#54ACBF",
	TrackEmpty: "#023859",
	KeyFg:      "#A7EBF2",
	KeyBg:      "#023859",
}

var tealTheme = Theme{
	Name:       ThemeTeal,
	Title:      "Deep Teal",
	Background: "#111827",
	Surface:    "#1F2937",
	Border:     "#0F766E",
	Primary:    "#F8FAFC",
	Heading:    "#F8FAFC",
	Secondary:  "#0D9488",
	Muted:      "#0F766E",
	Accent:     "#2DD4BF",
	AccentText: "#2DD4BF",
	TrackEmpty: "#1F2937",
	KeyFg:      "#F8FAFC",
	KeyBg:      "#1F2937",
}

var lunaTheme = Theme{
	Name:       ThemeLuna,
	Title:      "Luna",
	Background: "#F2FAFC",
	Surface:    "#A7EBF2",
	Border:     "#023859",
	Primary:    "#011C40",
	Heading:    "#023859",
	Secondary:  "#26658C",
	Muted:      "#26658C",
	Accent:     "#54ACBF",
	AccentText: "#023859",
	TrackEmpty: "#A7EBF2",
	KeyFg:      "#011C40",
	KeyBg:      "#A7EBF2",
}

var crimsonTheme = Theme{
	Name:       ThemeCrimson,
	Title:      "Crimson",
	Background: "#1A080C",
	Surface:    "#331018",
	Border:     "#5C1D2A",
	Primary:    "#FFF1F2",
	Heading:    "#FFF1F2",
	Secondary:  "#E07A8B",
	Muted:      "#8C3B4B",
	Accent:     "#F43F5E",
	AccentText: "#FB7185",
	TrackEmpty: "#331018",
	KeyFg:      "#FFF1F2",
	KeyBg:      "#331018",
}

var forestTheme = Theme{
	Name:       ThemeForest,
	Title:      "Forest",
	Background: "#071A10",
	Surface:    "#0F3320",
	Border:     "#1B5235",
	Primary:    "#ECFDF5",
	Heading:    "#ECFDF5",
	Secondary:  "#6EE7B7",
	Muted:      "#2D7A52",
	Accent:     "#22C55E",
	AccentText: "#4ADE80",
	TrackEmpty: "#0F3320",
	KeyFg:      "#ECFDF5",
	KeyBg:      "#0F3320",
}

// ThemeFor returns the Theme matching name, defaulting to Midnight Ocean.
func ThemeFor(name ThemeName) Theme {
	switch name {
	case ThemeTeal:
		return tealTheme
	case ThemeLuna:
		return lunaTheme
	case ThemeCrimson:
		return crimsonTheme
	case ThemeForest:
		return forestTheme
	default:
		return midnightTheme
	}
}

// Glyphs bundles every decorative character uclock draws. When Unicode is
// false an ASCII-only set is used for minimal terminals.
type Glyphs struct {
	Unicode bool

	Mark     string // brand emblem in the wordmark
	Rule     string // hairline horizontal divider
	SegFill  string // filled progress segment cell
	SegEmpty string // empty progress segment cell
	Dot      string // subtle inline separator
	DotOn    string // active / armed / running indicator
	DotOff   string // idle / off indicator
	DotHalf  string // paused / snoozed indicator
	DotAlert string // finished / ringing indicator
	Marker   string // selected menu row marker
	Cursor   string // inline text/digit editor cursor
	SwapKey  string // key hint for moving the menu selection
	CheckOn  string // completed task checkbox
	CheckOff string // incomplete task checkbox
}

// GlyphsFor returns the decorative character set for the given capability.
func GlyphsFor(unicode bool) Glyphs {
	if unicode {
		return Glyphs{
			Unicode:  true,
			Mark:     "◎",
			Rule:     "─",
			SegFill:  "━",
			SegEmpty: "─",
			Dot:      "·",
			DotOn:    "●",
			DotOff:   "○",
			DotHalf:  "◐",
			DotAlert: "◈",
			Marker:   "▸",
			Cursor:   "┃",
			SwapKey:  "↑↓",
			CheckOn:  "☑",
			CheckOff: "☐",
		}
	}
	return Glyphs{
		Unicode:  false,
		Mark:     "o",
		Rule:     "-",
		SegFill:  "=",
		SegEmpty: "-",
		Dot:      ".",
		DotOn:    "*",
		DotOff:   "o",
		DotHalf:  "~",
		DotAlert: "!",
		Marker:   ">",
		Cursor:   "_",
		SwapKey:  "j/k",
		CheckOn:  "[x]",
		CheckOff: "[ ]",
	}
}

// Caps describes what the attached terminal can display.
type Caps struct {
	// Profile is the colour capability Lip Gloss should render for.
	Profile termenv.Profile
	// ProfileName is a short label such as "truecolor" or "256".
	ProfileName string
	// Unicode reports whether block/box-drawing characters can be used.
	Unicode bool
	// Color reports whether any colour at all will be emitted.
	Color bool
}

var envKeys = []string{
	"NO_COLOR", "CLICOLOR", "CLICOLOR_FORCE", "FORCE_COLOR",
	"TERM", "COLORTERM", "TERM_PROGRAM", "GOOGLE_CLOUD_SHELL", "TMUX",
}

// DetectCaps inspects the environment and output stream to decide which
// colours and glyphs uclock may use. out may be nil.
func DetectCaps(out io.Writer, getenv func(string) string) Caps {
	env := make([]string, 0, len(envKeys))
	for _, k := range envKeys {
		if v := getenv(k); v != "" {
			env = append(env, k+"="+v)
		}
	}

	var cp colorprofile.Profile
	if out == nil {
		cp = colorprofile.Env(env)
	} else {
		cp = colorprofile.Detect(out, env)
	}

	profile, name := toTermenv(cp)
	return Caps{
		Profile:     profile,
		ProfileName: name,
		Unicode:     unicodeLocale(getenv),
		Color:       profile != termenv.Ascii,
	}
}

func toTermenv(p colorprofile.Profile) (termenv.Profile, string) {
	switch p {
	case colorprofile.TrueColor:
		return termenv.TrueColor, "truecolor"
	case colorprofile.ANSI256:
		return termenv.ANSI256, "256"
	case colorprofile.ANSI:
		return termenv.ANSI, "16"
	default:
		return termenv.Ascii, "none"
	}
}

func unicodeLocale(getenv func(string) string) bool {
	locale := ""
	for _, k := range []string{"LC_ALL", "LC_CTYPE", "LANG"} {
		if v := getenv(k); v != "" {
			locale = v
			break
		}
	}
	if locale == "" {
		return true
	}
	lower := strings.ToLower(locale)
	return strings.Contains(lower, "utf-8") || strings.Contains(lower, "utf8")
}

// Styles is the pre-built set of Lip Gloss styles derived from semantic Theme
// tokens. Every style paints either Background or Surface so no cell leaves a
// terminal-default colour gap on dark or light themes.
type Styles struct {
	Theme    Theme
	G        Glyphs
	bgFill   lipgloss.Style
	surfFill lipgloss.Style

	WordMark   lipgloss.Style
	WordText   lipgloss.Style
	HeaderMeta lipgloss.Style
	Rule       lipgloss.Style

	Eyebrow       lipgloss.Style
	Primary       lipgloss.Style
	PrimaryBold   lipgloss.Style
	Secondary     lipgloss.Style
	SecondaryBold lipgloss.Style
	Muted         lipgloss.Style
	Accent        lipgloss.Style
	AccentBold    lipgloss.Style
	AccentText    lipgloss.Style

	MenuRowBg   lipgloss.Style
	MenuRowSel  lipgloss.Style
	MenuNumSel  lipgloss.Style
	MenuDescSel lipgloss.Style

	Digit         lipgloss.Style
	DigitColon    lipgloss.Style
	DigitDim      lipgloss.Style
	DigitDimCol   lipgloss.Style
	DigitGhost    lipgloss.Style
	DigitAlert    lipgloss.Style
	DigitAlertCol lipgloss.Style
	Cursor        lipgloss.Style

	SegFill   lipgloss.Style
	SegPaused lipgloss.Style
	SegEmpty  lipgloss.Style

	KeyCap   lipgloss.Style
	HelpDesc lipgloss.Style
	HelpSep  lipgloss.Style

	InputBar         lipgloss.Style
	InputPlaceholder lipgloss.Style
	InputCursor      lipgloss.Style
}

// NewStyles builds the style set for a theme and glyph set.
func NewStyles(theme Theme, glyphs Glyphs) *Styles {
	bgCol := lipgloss.Color(theme.Background)
	surfCol := lipgloss.Color(theme.Surface)

	bg := lipgloss.NewStyle().Background(bgCol)
	surf := lipgloss.NewStyle().Background(surfCol)

	fg := func(color string) lipgloss.Style {
		return lipgloss.NewStyle().Background(bgCol).Foreground(lipgloss.Color(color))
	}
	fgSurf := func(color string) lipgloss.Style {
		return lipgloss.NewStyle().Background(surfCol).Foreground(lipgloss.Color(color))
	}
	bold := func(color string) lipgloss.Style {
		return fg(color).Bold(true)
	}
	boldSurf := func(color string) lipgloss.Style {
		return fgSurf(color).Bold(true)
	}

	return &Styles{
		Theme:    theme,
		G:        glyphs,
		bgFill:   bg,
		surfFill: surf,

		WordMark:   bold(theme.AccentText),
		WordText:   bold(theme.Heading),
		HeaderMeta: fg(theme.Secondary),
		Rule:       fg(theme.Border),

		Eyebrow:       bold(theme.Secondary),
		Primary:       fg(theme.Primary),
		PrimaryBold:   bold(theme.Primary),
		Secondary:     fg(theme.Secondary),
		SecondaryBold: bold(theme.Secondary),
		Muted:         fg(theme.Muted),
		Accent:        fg(theme.Accent),
		AccentBold:    bold(theme.Accent),
		AccentText:    bold(theme.AccentText),

		MenuRowBg:   surf,
		MenuRowSel:  boldSurf(theme.Primary),
		MenuNumSel:  boldSurf(theme.AccentText),
		MenuDescSel: fgSurf(theme.Secondary),

		Digit:         bold(theme.Primary),
		DigitColon:    bold(theme.AccentText),
		DigitDim:      bold(theme.Secondary),
		DigitDimCol:   bold(theme.Muted),
		DigitGhost:    bold(theme.Muted),
		DigitAlert:    bold(theme.AccentText),
		DigitAlertCol: bold(theme.Primary),
		Cursor:        bold(theme.AccentText),

		SegFill:   fg(theme.Accent),
		SegPaused: fg(theme.Secondary),
		SegEmpty:  fg(theme.TrackEmpty),

		KeyCap: lipgloss.NewStyle().
			Background(lipgloss.Color(theme.KeyBg)).
			Foreground(lipgloss.Color(theme.KeyFg)).
			Bold(true),
		HelpDesc: fg(theme.Secondary),
		HelpSep:  fg(theme.Muted),

		InputBar:         boldSurf(theme.Primary),
		InputPlaceholder: fgSurf(theme.Muted),
		InputCursor:      boldSurf(theme.AccentText),
	}
}
