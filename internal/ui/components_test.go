package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestParseAndCycleThemes(t *testing.T) {
	cases := []struct {
		in   string
		want ThemeName
		ok   bool
	}{
		{"", ThemeMidnight, true},
		{"default", ThemeMidnight, true},
		{"dark", ThemeMidnight, true},
		{"midnight", ThemeMidnight, true},
		{"midnight-ocean", ThemeMidnight, true},
		{"teal", ThemeTeal, true},
		{"deep-teal", ThemeTeal, true},
		{"luna", ThemeLuna, true},
		{"light", ThemeLuna, true},
		{"crimson", ThemeCrimson, true},
		{"red", ThemeCrimson, true},
		{"pomodoro", ThemeCrimson, true},
		{"forest", ThemeForest, true},
		{"green", ThemeForest, true},
		{"emerald", ThemeForest, true},
		{"todo", ThemeForest, true},
		{"neon", "", false},
	}
	for _, tc := range cases {
		got, ok := ParseTheme(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseTheme(%q) = (%q, %v), want (%q, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}

	if got := ThemeMidnight.Toggle(); got != ThemeTeal {
		t.Fatalf("Midnight -> %q, want teal", got)
	}
	if got := ThemeTeal.Toggle(); got != ThemeLuna {
		t.Fatalf("Teal -> %q, want luna", got)
	}
	if got := ThemeLuna.Toggle(); got != ThemeCrimson {
		t.Fatalf("Luna -> %q, want crimson", got)
	}
	if got := ThemeCrimson.Toggle(); got != ThemeForest {
		t.Fatalf("Crimson -> %q, want forest", got)
	}
	if got := ThemeForest.Toggle(); got != ThemeMidnight {
		t.Fatalf("Forest -> %q, want midnight", got)
	}
}

func TestDigitsAndTimeBlockNoPanic(t *testing.T) {
	inputs := []struct {
		text   string
		cursor bool
		wantOK bool
	}{
		{"17:22:13", false, true},
		{"25:00", false, true},
		{"0", false, true},
		{"25", true, true},
		{"", true, true},
		{"", false, true},
		{"12:34:56", true, true},
		{"BAD!", false, false},
	}

	tones := []DigitTone{ToneActive, TonePaused, TonePlaceholder, ToneAlert}
	glyphSets := []struct {
		name    string
		unicode bool
	}{
		{"unicode", true},
		{"ascii", false},
	}

	for _, gs := range glyphSets {
		s := NewStyles(ThemeFor(ThemeMidnight), GlyphsFor(gs.unicode))
		for _, tone := range tones {
			for _, in := range inputs {
				lines, ok := s.Digits(in.text, tone, in.cursor)
				if ok != in.wantOK {
					t.Errorf("%s tone=%d text=%q cursor=%v: ok=%v want=%v", gs.name, tone, in.text, in.cursor, ok, in.wantOK)
					continue
				}
				if ok && len(lines) != digitRowsLarge {
					t.Errorf("%s tone=%d text=%q cursor=%v: got %d rows want %d", gs.name, tone, in.text, in.cursor, len(lines), digitRowsLarge)
				}

				for _, w := range []int{10, 24, 40, 80, 120} {
					block := s.TimeBlock(w, in.text, tone, in.cursor)
					if len(block) == 0 {
						t.Errorf("%s TimeBlock(%d, %q) returned empty slice", gs.name, w, in.text)
					}
				}
			}
		}
	}
}

func TestProgressBarSegmented(t *testing.T) {
	s := NewStyles(ThemeFor(ThemeTeal), GlyphsFor(true))
	full := ansi.Strip(s.ProgressBar(40, 1.0, false))
	empty := ansi.Strip(s.ProgressBar(40, 0.0, false))
	half := ansi.Strip(s.ProgressBar(40, 0.5, true))

	if !strings.Contains(full, s.G.SegFill) || !strings.Contains(full, "100%") {
		t.Fatalf("full bar unexpected: %q", full)
	}
	if !strings.Contains(empty, s.G.SegEmpty) || !strings.Contains(empty, "0%") {
		t.Fatalf("empty bar unexpected: %q", empty)
	}
	if !strings.Contains(half, s.G.SegFill) || !strings.Contains(half, s.G.SegEmpty) || !strings.Contains(half, "50%") {
		t.Fatalf("half bar unexpected: %q", half)
	}
}

func checkExactFrame(t *testing.T, label string, w, h int, out string) {
	t.Helper()
	if strings.TrimSpace(out) == "" {
		t.Fatalf("%s empty at %dx%d", label, w, h)
	}
	lines := strings.Split(out, "\n")
	if len(lines) != h {
		t.Errorf("%s at %dx%d got %d lines, want %d", label, w, h, len(lines), h)
	}
	for i, line := range lines {
		if lw := ansi.StringWidth(line); lw != w {
			t.Errorf("%s at %dx%d line %d width %d, want %d", label, w, h, i, lw, w)
		}
	}
}

func TestAllScreensBoundsAcrossThemesAndSizes(t *testing.T) {
	themes := []ThemeName{ThemeMidnight, ThemeTeal, ThemeLuna, ThemeCrimson, ThemeForest}
	sizes := []struct{ w, h int }{
		{24, 9},
		{44, 14},
		{80, 24},
		{90, 28},
		{120, 40},
	}

	menuItems := []MenuItem{
		{Number: "1", Label: "Clock", Desc: "Local time & date"},
		{Number: "2", Label: "Timer", Desc: "Study countdown"},
		{Number: "3", Label: "Pomodoro", Desc: "25m focus / 5m rest"},
		{Number: "4", Label: "Alarm", Desc: "Scheduled alert"},
		{Number: "5", Label: "Todo", Desc: "Tasks & priorities"},
		{Number: "6", Label: "Quit", Desc: "Exit uclock"},
	}

	for _, themeName := range themes {
		for _, unicode := range []bool{true, false} {
			s := NewStyles(ThemeFor(themeName), GlyphsFor(unicode))
			for _, sz := range sizes {
				menuOut := RenderMenu(s, MenuView{
					Width:  sz.w,
					Height: sz.h,
					Items:  menuItems,
					Cursor: 0,
					Help: []HelpKey{
						{Key: "1-4", Desc: "select"},
						{Key: s.G.SwapKey, Desc: "move"},
						{Key: "t", Desc: "theme"},
						{Key: "q", Desc: "quit"},
					},
				})
				checkExactFrame(t, "menu/"+string(themeName), sz.w, sz.h, menuOut)

				clockOut := RenderClock(s, ClockView{
					Width:  sz.w,
					Height: sz.h,
					Time:   "17:22:13",
					Date:   "Sunday, December 27",
					Zone:   "TRT",
					Help: []HelpKey{
						{Key: "esc", Desc: "back"},
						{Key: "t", Desc: "theme"},
						{Key: "q", Desc: "quit"},
					},
				})
				checkExactFrame(t, "clock/"+string(themeName), sz.w, sz.h, clockOut)

				for _, ph := range []TimerPhase{PhaseReady, PhaseRunning, PhasePaused, PhaseFinished} {
					out := RenderTimer(s, TimerView{
						Width:      sz.w,
						Height:     sz.h,
						Time:       "25:00",
						Fraction:   0.75,
						Phase:      ph,
						SoundLabel: "bell.oga",
						TaskTitle:  "Read chapter 4",
						Help: []HelpKey{
							{Key: "space", Desc: "start"},
							{Key: "d", Desc: "duration"},
							{Key: "q", Desc: "quit"},
						},
					})
					checkExactFrame(t, "timer/"+string(themeName), sz.w, sz.h, out)
				}

				for _, ph := range []AlarmPhase{AlarmOff, AlarmArmed, AlarmRinging} {
					out := RenderAlarm(s, AlarmView{
						Width:      sz.w,
						Height:     sz.h,
						Time:       "07:30",
						NowTime:    "18:49:10",
						Countdown:  "IN 12H 40M",
						SoundLabel: "alarm.oga",
						Phase:      ph,
						Snoozed:    ph == AlarmArmed,
						Help: []HelpKey{
							{Key: "space", Desc: "arm"},
							{Key: "q", Desc: "quit"},
						},
					})
					checkExactFrame(t, "alarm/"+string(themeName), sz.w, sz.h, out)
				}

				for _, ph := range []PomodoroPhase{PomoIdle, PomoFocus, PomoBreak, PomoPaused, PomoComplete} {
					out := RenderPomodoro(s, PomodoroView{
						Width:             sz.w,
						Height:            sz.h,
						Time:              "25:00",
						Fraction:          0.65,
						Phase:             ph,
						PausedKind:        "FOCUS",
						CurrentSession:    2,
						TotalSessions:     4,
						CompletedSessions: 1,
						SoundLabel:        "bell.oga",
						Help: []HelpKey{
							{Key: "space", Desc: "pause"},
							{Key: "c", Desc: "sessions"},
							{Key: "n", Desc: "skip"},
							{Key: "q", Desc: "quit"},
						},
					})
					checkExactFrame(t, "pomodoro/"+string(themeName), sz.w, sz.h, out)
				}
				pomoLarge := RenderPomodoro(s, PomodoroView{
					Width:             sz.w,
					Height:            sz.h,
					Time:              "05:00",
					Fraction:          1.0,
					Phase:             PomoBreak,
					CurrentSession:    14,
					TotalSessions:     16,
					CompletedSessions: 13,
					SoundLabel:        "BELL",
					Help:              []HelpKey{{Key: "space", Desc: "pause"}, {Key: "q", Desc: "quit"}},
				})
				checkExactFrame(t, "pomodoro-many/"+string(themeName), sz.w, sz.h, pomoLarge)
				pomoEdit := RenderPomodoro(s, PomodoroView{
					Width:        sz.w,
					Height:       sz.h,
					Editing:      true,
					EditText:     "4",
					EditFresh:    true,
					PreviewTotal: "4 × (25M FOCUS + 5M REST) · 2H 00M",
					Help:         []HelpKey{{Key: "enter", Desc: "set"}, {Key: "esc", Desc: "cancel"}},
				})
				checkExactFrame(t, "pomodoro-edit/"+string(themeName), sz.w, sz.h, pomoEdit)

				todoEmpty := RenderTodo(s, TodoView{
					Width:     sz.w,
					Height:    sz.h,
					Mode:      TodoBrowse,
					SortLabel: "IMPORTANCE",
					Help:      []HelpKey{{Key: "a", Desc: "add"}, {Key: "esc", Desc: "back"}},
				})
				checkExactFrame(t, "todo-empty/"+string(themeName), sz.w, sz.h, todoEmpty)

				todoList := RenderTodo(s, TodoView{
					Width:  sz.w,
					Height: sz.h,
					Mode:   TodoBrowse,
					Items: []TodoItem{
						{Title: "Submit architecture report with updated benchmarks", Priority: "HIGH", High: true, Minutes: 45},
						{Title: "Review lecture slides", Priority: "MED", Minutes: 25},
						{Title: "Organize notes", Priority: "LOW", Low: true},
						{Title: "Backup dotfiles", Done: true, Priority: "MED", Minutes: 10},
						{Title: "Task 5", Priority: "LOW", Low: true},
						{Title: "Task 6", Priority: "LOW", Low: true},
						{Title: "Task 7", Priority: "LOW", Low: true},
					},
					Cursor:     3,
					TotalCount: 7,
					DoneCount:  1,
					SortLabel:  "IMPORTANCE",
					Help: []HelpKey{
						{Key: "space", Desc: "check"},
						{Key: "a", Desc: "add"},
						{Key: "p", Desc: "prio"},
						{Key: "f", Desc: "focus"},
						{Key: "q", Desc: "quit"},
					},
				})
				checkExactFrame(t, "todo-list/"+string(themeName), sz.w, sz.h, todoList)

				todoForm := RenderTodo(s, TodoView{
					Width:        sz.w,
					Height:       sz.h,
					Mode:         TodoAdd,
					EditTitle:    "Finish lab report",
					EditPriority: "HIGH",
					EditMinutes:  30,
					EditErr:      "task title cannot be empty",
					Help:         []HelpKey{{Key: "tab", Desc: "priority"}, {Key: "enter", Desc: "save"}},
				})
				checkExactFrame(t, "todo-form/"+string(themeName), sz.w, sz.h, todoForm)

				todoTimer := RenderTodo(s, TodoView{
					Width:          sz.w,
					Height:         sz.h,
					Mode:           TodoSetTimer,
					TimerTaskTitle: "Finish lab report",
					TimerBuf:       "25",
					TimerFresh:     true,
					Help:           []HelpKey{{Key: "enter", Desc: "set"}, {Key: "esc", Desc: "cancel"}},
				})
				checkExactFrame(t, "todo-timer/"+string(themeName), sz.w, sz.h, todoTimer)

				for _, sv := range []SoundView{
					{Title: "TIMER SOUND", Path: ""},
					{Title: "ALARM SOUND", Path: "/very/long/path/to/some/custom/notification/sound/file/bell-chime.mp3"},
					{Title: "TIMER SOUND", Path: "/bad/file.wav", Err: "file not found"},
					{Title: "ALARM SOUND", Path: "/ok/file.oga", Notice: "PLAYED"},
				} {
					sv.Width = sz.w
					sv.Height = sz.h
					sv.Help = []HelpKey{
						{Key: "enter", Desc: "save"},
						{Key: "esc", Desc: "cancel"},
					}
					out := RenderSoundEditor(s, sv)
					checkExactFrame(t, "sound/"+string(themeName), sz.w, sz.h, out)
				}
			}
		}
	}
}
