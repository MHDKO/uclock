package app

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"uclock/internal/alarm"
	"uclock/internal/pomodoro"
	"uclock/internal/sound"
	"uclock/internal/timer"
	"uclock/internal/todo"
	"uclock/internal/ui"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(t time.Time) *fakeClock { return &fakeClock{now: t} }
func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}
func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func keyType(kt tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: kt}
}

func updateModel(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestMenuSixOptions(t *testing.T) {
	m := New(Config{Theme: ui.ThemeMidnight})
	m, _ = updateModel(m, tea.WindowSizeMsg{Width: 90, Height: 28})

	view := m.View()
	for _, want := range []string{"01", "Clock", "02", "Timer", "03", "Pomodoro", "04", "Alarm", "05", "Todo", "06", "Quit", "1-6"} {
		if !strings.Contains(view, want) {
			t.Errorf("menu view missing %q", want)
		}
	}

	// Invalid key shows updated hint.
	m, _ = updateModel(m, keyRunes("x"))
	if !strings.Contains(m.MenuHint(), "1-6") {
		t.Fatalf("unexpected hint: %q", m.MenuHint())
	}

	// 1 -> Clock -> Esc -> Menu
	m, _ = updateModel(m, keyRunes("1"))
	if m.Screen() != ScreenClock {
		t.Fatalf("expected ScreenClock")
	}
	m, _ = updateModel(m, keyType(tea.KeyEsc))
	if m.Screen() != ScreenMenu {
		t.Fatalf("expected ScreenMenu")
	}

	// 2 -> Timer -> Esc -> Menu
	m, _ = updateModel(m, keyRunes("2"))
	if m.Screen() != ScreenTimer {
		t.Fatalf("expected ScreenTimer")
	}
	m, _ = updateModel(m, keyType(tea.KeyEsc))

	// 3 -> Pomodoro (auto-switches to Crimson theme) -> Esc -> Menu
	m, _ = updateModel(m, keyRunes("3"))
	if m.Screen() != ScreenPomodoro || m.Theme() != ui.ThemeCrimson {
		t.Fatalf("expected ScreenPomodoro with ThemeCrimson, got screen=%v theme=%v", m.Screen(), m.Theme())
	}
	m, _ = updateModel(m, keyType(tea.KeyEsc))

	// 4 -> Alarm -> Esc -> Menu
	m, _ = updateModel(m, keyRunes("4"))
	if m.Screen() != ScreenAlarm {
		t.Fatalf("expected ScreenAlarm")
	}
	m, _ = updateModel(m, keyType(tea.KeyEsc))

	// 5 -> Todo (auto-switches to Forest theme) -> Esc -> Menu
	m, _ = updateModel(m, keyRunes("5"))
	if m.Screen() != ScreenTodo || m.Theme() != ui.ThemeForest {
		t.Fatalf("expected ScreenTodo with ThemeForest, got screen=%v theme=%v", m.Screen(), m.Theme())
	}
	m, _ = updateModel(m, keyType(tea.KeyEsc))

	// 6 -> Quit
	_, cmd := updateModel(m, keyRunes("6"))
	if !isQuit(cmd) {
		t.Fatalf("expected 6 to quit")
	}
}

func TestTimerCustomSoundEditorAndPlayback(t *testing.T) {
	dir := t.TempDir()
	// Include 't' and 'q' in filename to confirm global shortcuts don't hijack typing.
	soundFile := filepath.Join(dir, "quiet_tone.oga")
	if err := os.WriteFile(soundFile, []byte("fake"), 0o600); err != nil {
		t.Fatal(err)
	}

	fc := newFakeClock(time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC))
	var played []string
	var bellBuf bytes.Buffer
	player := sound.NewPlayer(
		sound.WithBellOut(&bellBuf),
		sound.WithBellEnabled(true),
		sound.WithLookPath(func(name string) (string, error) { return "/usr/bin/" + name, nil }),
		sound.WithRunCmd(func(_ context.Context, _ string, args []string) error {
			played = append(played, args[len(args)-1])
			return nil
		}),
	)

	m := New(Config{
		Theme:    ui.ThemeMidnight,
		Duration: time.Minute,
		Now:      fc.Now,
		Player:   player,
	})
	m, _ = updateModel(m, keyRunes("2")) // Timer
	m, _ = updateModel(m, keyRunes("s")) // Open sound editor
	if !m.SoundEditing() {
		t.Fatalf("expected SoundEditing=true")
	}

	// Bad path fails validation and stays in editor.
	m, _ = updateModel(m, keyRunes("/no/such/file.oga"))
	m, _ = updateModel(m, keyType(tea.KeyEnter))
	if !m.SoundEditing() || m.soundErr == "" {
		t.Fatalf("expected validation error for missing file")
	}

	// Clear with ctrl+u, type path with 't' and 'q', save with enter.
	m, _ = updateModel(m, keyType(tea.KeyCtrlU))
	for _, r := range soundFile {
		m, _ = updateModel(m, keyRunes(string(r)))
	}
	if m.Screen() != ScreenTimer || !m.SoundEditing() {
		t.Fatalf("typing 't'/'q' inside sound editor should not toggle theme or quit")
	}
	m, _ = updateModel(m, keyType(tea.KeyEnter))
	if m.SoundEditing() {
		t.Fatalf("expected SoundEditing=false after valid save, err=%q", m.soundErr)
	}
	if m.TimerSound() != soundFile {
		t.Fatalf("TimerSound = %q, want %q", m.TimerSound(), soundFile)
	}

	// Start timer, advance to end, trigger timerTickMsg -> plays custom sound.
	m, _ = updateModel(m, keyType(tea.KeySpace))
	fc.Advance(time.Minute)
	var cmd tea.Cmd
	m, cmd = updateModel(m, timerTickMsg{gen: m.timerGen})
	if m.TimerState() != timer.StateFinished {
		t.Fatalf("expected timer finished")
	}
	if cmd == nil {
		t.Fatalf("expected play command on finish")
	}
	msg := cmd()
	m, _ = updateModel(m, msg)
	if len(played) != 1 || played[0] != soundFile {
		t.Fatalf("expected custom sound %q played once, got %v", soundFile, played)
	}
}

func TestAlarmWorkflow(t *testing.T) {
	dir := t.TempDir()
	alarmFile := filepath.Join(dir, "wake.oga")
	if err := os.WriteFile(alarmFile, []byte("fake"), 0o600); err != nil {
		t.Fatal(err)
	}

	fc := newFakeClock(time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC))
	var played []string
	player := sound.NewPlayer(
		sound.WithLookPath(func(name string) (string, error) { return "/usr/bin/" + name, nil }),
		sound.WithRunCmd(func(_ context.Context, _ string, args []string) error {
			played = append(played, args[len(args)-1])
			return nil
		}),
	)

	m := New(Config{
		Theme:      ui.ThemeMidnight,
		AlarmSound: alarmFile,
		Now:        fc.Now,
		Player:     player,
	})

	// Enter Alarm screen and edit time to 10:02.
	m, _ = updateModel(m, keyRunes("4"))
	m, _ = updateModel(m, keyRunes("e"))
	if !m.AlarmEditing() {
		t.Fatalf("expected AlarmEditing=true")
	}
	for _, r := range "1002" {
		m, _ = updateModel(m, keyRunes(string(r)))
	}
	m, _ = updateModel(m, keyType(tea.KeyEnter))
	if m.AlarmEditing() || m.AlarmState() != alarm.StateArmed {
		t.Fatalf("expected alarm armed after setting 10:02")
	}

	// Return to menu; alarm stays armed in background.
	m, _ = updateModel(m, keyType(tea.KeyEsc))
	if m.Screen() != ScreenMenu {
		t.Fatalf("expected ScreenMenu")
	}

	// Trigger alarm from Menu: should auto-switch to ScreenAlarm and play sound.
	fc.Advance(2 * time.Minute)
	var cmd tea.Cmd
	m, cmd = updateModel(m, alarmTickMsg{gen: m.alarmGen})
	if m.Screen() != ScreenAlarm || m.AlarmState() != alarm.StateRinging {
		t.Fatalf("expected auto-switch to ringing ScreenAlarm, got screen=%v state=%v", m.Screen(), m.AlarmState())
	}
	if cmd != nil {
		res := cmd()
		if batch, ok := res.(tea.BatchMsg); ok {
			for _, sub := range batch {
				if sub != nil {
					if sm, isSound := sub().(soundResultMsg); isSound {
						m, _ = updateModel(m, sm)
					}
				}
			}
		}
	}
	if len(played) != 1 || played[0] != alarmFile {
		t.Fatalf("expected alarm sound %q played, got %v", alarmFile, played)
	}

	// Snooze 5 minutes with 'z'.
	m, _ = updateModel(m, keyRunes("z"))
	if m.AlarmState() != alarm.StateArmed || !m.alarm.IsSnoozed() {
		t.Fatalf("expected alarm snoozed and re-armed")
	}

	// Trigger again and dismiss with Space.
	fc.Advance(5 * time.Minute)
	m, _ = updateModel(m, alarmTickMsg{gen: m.alarmGen})
	if m.AlarmState() != alarm.StateRinging {
		t.Fatalf("expected snoozed alarm to ring")
	}
	m, _ = updateModel(m, keyType(tea.KeySpace))
	if m.AlarmState() != alarm.StateOff {
		t.Fatalf("expected dismissed alarm to be StateOff")
	}
}

func TestParseOptionsAlarmAndSounds(t *testing.T) {
	dir := t.TempDir()
	f1 := filepath.Join(dir, "t.wav")
	f2 := filepath.Join(dir, "a.oga")
	if err := os.WriteFile(f1, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	env := map[string]string{
		EnvSound:      f1,
		EnvAlarmSound: f2,
	}
	opts, err := ParseOptions([]string{"--alarm", "07:30"}, func(k string) string { return env[k] }, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.Sound != f1 || opts.AlarmSound != f2 {
		t.Fatalf("sounds mismatch: timer=%q alarm=%q", opts.Sound, opts.AlarmSound)
	}
	if !opts.AlarmSet || opts.AlarmHour != 7 || opts.AlarmMinute != 30 {
		t.Fatalf("alarm mismatch: set=%v %02d:%02d", opts.AlarmSet, opts.AlarmHour, opts.AlarmMinute)
	}

	if _, err := ParseOptions([]string{"--alarm", "25:99"}, func(string) string { return "" }, nil); err == nil {
		t.Fatalf("expected error for invalid --alarm")
	}
	if _, err := ParseOptions([]string{"--sound", filepath.Join(dir, "missing.mp3")}, func(string) string { return "" }, nil); err == nil {
		t.Fatalf("expected error for missing --sound file")
	}

	for _, name := range []string{"midnight", "teal", "luna", "crimson", "forest"} {
		got, err := ParseOptions([]string{"--theme", name}, func(string) string { return "" }, nil)
		if err != nil {
			t.Fatalf("ParseOptions(--theme %s) unexpected error: %v", name, err)
		}
		if string(got.Theme) != name {
			t.Fatalf("ParseOptions(--theme %s) got %q", name, got.Theme)
		}
	}

	got, err := ParseOptions([]string{"--sessions", "6"}, func(string) string { return "" }, nil)
	if err != nil || got.Sessions != 6 {
		t.Fatalf("ParseOptions(--sessions 6) = (%d, %v)", got.Sessions, err)
	}
	if _, err := ParseOptions([]string{"--sessions", "0"}, func(string) string { return "" }, nil); err == nil {
		t.Fatalf("expected error for --sessions 0")
	}
}

func TestThemeCycling(t *testing.T) {
	m := New(Config{Theme: ui.ThemeMidnight})
	if m.Theme() != ui.ThemeMidnight {
		t.Fatalf("expected initial ThemeMidnight, got %q", m.Theme())
	}
	m, _ = updateModel(m, keyRunes("t"))
	if m.Theme() != ui.ThemeTeal {
		t.Fatalf("expected ThemeTeal after 1st toggle, got %q", m.Theme())
	}
	m, _ = updateModel(m, keyRunes("t"))
	if m.Theme() != ui.ThemeLuna {
		t.Fatalf("expected ThemeLuna after 2nd toggle, got %q", m.Theme())
	}
	m, _ = updateModel(m, keyRunes("t"))
	if m.Theme() != ui.ThemeCrimson {
		t.Fatalf("expected ThemeCrimson after 3rd toggle, got %q", m.Theme())
	}
	m, _ = updateModel(m, keyRunes("t"))
	if m.Theme() != ui.ThemeForest {
		t.Fatalf("expected ThemeForest after 4th toggle, got %q", m.Theme())
	}
	m, _ = updateModel(m, keyRunes("t"))
	if m.Theme() != ui.ThemeMidnight {
		t.Fatalf("expected ThemeMidnight after 5th toggle, got %q", m.Theme())
	}
}

func TestPomodoroAutoCrimsonAndWorkflow(t *testing.T) {
	fc := newFakeClock(time.Date(2026, 12, 27, 22, 0, 0, 0, time.UTC))
	var bellBuf bytes.Buffer
	m := New(Config{
		Theme:   ui.ThemeTeal,
		Now:     fc.Now,
		Bell:    true,
		BellOut: &bellBuf,
	})

	// Selecting Pomodoro auto-switches to Crimson theme.
	m, _ = updateModel(m, keyRunes("3"))
	if m.Screen() != ScreenPomodoro || m.Theme() != ui.ThemeCrimson {
		t.Fatalf("expected auto-switch to ThemeCrimson, got %v", m.Theme())
	}

	// Theme remains changeable inside Pomodoro.
	m, _ = updateModel(m, keyRunes("t"))
	if m.Theme() != ui.ThemeForest {
		t.Fatalf("expected ThemeForest after pressing t in Pomodoro, got %v", m.Theme())
	}

	// Configure 2 sessions via 'c'.
	m, _ = updateModel(m, keyRunes("c"))
	if !m.PomodoroEditing() {
		t.Fatalf("expected PomodoroEditing=true")
	}
	m, _ = updateModel(m, keyRunes("2"))
	m, _ = updateModel(m, keyType(tea.KeyEnter))
	if m.PomodoroEditing() || m.PomodoroSessions() != 2 {
		t.Fatalf("expected 2 sessions configured, editing=%v sessions=%d", m.PomodoroEditing(), m.PomodoroSessions())
	}

	// Start, finish focus 1 -> transitions to 5m rest and rings bell.
	m, _ = updateModel(m, keyType(tea.KeySpace))
	if m.PomodoroState() != pomodoro.StateRunning {
		t.Fatalf("expected running pomodoro")
	}
	fc.Advance(pomodoro.FocusDuration)
	var cmd tea.Cmd
	m, cmd = updateModel(m, pomoTickMsg{gen: m.pomoGen})
	if m.PomodoroStep().Kind != pomodoro.KindBreak || m.PomodoroStep().Session != 1 {
		t.Fatalf("expected transition to session 1 rest, got %+v", m.PomodoroStep())
	}
	if cmd == nil {
		t.Fatalf("expected sound + next tick cmd")
	}

	// Skip to session 2 focus via 'n'.
	m, _ = updateModel(m, keyRunes("n"))
	if m.PomodoroStep().Kind != pomodoro.KindFocus || m.PomodoroStep().Session != 2 {
		t.Fatalf("expected skip to session 2 focus, got %+v", m.PomodoroStep())
	}

	// Finish focus 2 & rest 2 -> complete.
	fc.Advance(pomodoro.FocusDuration)
	m, _ = updateModel(m, pomoTickMsg{gen: m.pomoGen})
	fc.Advance(pomodoro.BreakDuration)
	m, _ = updateModel(m, pomoTickMsg{gen: m.pomoGen})
	if m.PomodoroState() != pomodoro.StateComplete {
		t.Fatalf("expected StateComplete, got %v", m.PomodoroState())
	}
}

func TestTodoWorkflowAndTaskTimer(t *testing.T) {
	store := filepath.Join(t.TempDir(), "todos.json")
	m := New(Config{
		Theme:    ui.ThemeMidnight,
		TodoPath: store,
	})
	m, _ = updateModel(m, keyRunes("5")) // Todo (auto-switches to Forest)
	if m.Theme() != ui.ThemeForest {
		t.Fatalf("expected auto-switch to ThemeForest, got %q", m.Theme())
	}
	m, _ = updateModel(m, keyRunes("t")) // Theme remains changeable
	if m.Theme() != ui.ThemeMidnight {
		t.Fatalf("expected ThemeMidnight after pressing t in Todo, got %q", m.Theme())
	}

	// Add task containing 't' and 'q' to ensure form captures them safely.
	m, _ = updateModel(m, keyRunes("a"))
	if m.TodoMode() != ui.TodoAdd {
		t.Fatalf("expected TodoAdd")
	}
	for _, r := range "Quiet study" {
		m, _ = updateModel(m, keyRunes(string(r)))
	}
	if m.Screen() != ScreenTodo || m.TodoMode() != ui.TodoAdd {
		t.Fatalf("typing 't'/'q' in todo form should not trigger theme/quit")
	}
	m, _ = updateModel(m, keyType(tea.KeyEnter))

	// Add second task with HIGH priority and 15m timer.
	m, _ = updateModel(m, keyRunes("a"))
	for _, r := range "Write essay" {
		m, _ = updateModel(m, keyRunes(string(r)))
	}
	m, _ = updateModel(m, keyType(tea.KeyTab)) // MED -> HIGH
	m, _ = updateModel(m, keyType(tea.KeyUp))  // 5m
	m, _ = updateModel(m, keyType(tea.KeyUp))  // 10m
	m, _ = updateModel(m, keyType(tea.KeyUp))  // 15m
	m, _ = updateModel(m, keyType(tea.KeyEnter))

	// Verify HIGH task sorted first.
	items := m.Todos().Items()
	if len(items) != 2 || items[0].Title != "Write essay" || items[0].Priority != todo.PriorityHigh || items[0].Minutes != 15 {
		t.Fatalf("unexpected sorted items: %+v", items)
	}

	// Edit task timer with 'd' -> 35m.
	m, _ = updateModel(m, keyRunes("d"))
	if m.TodoMode() != ui.TodoSetTimer {
		t.Fatalf("expected TodoSetTimer")
	}
	m, _ = updateModel(m, keyRunes("3"))
	m, _ = updateModel(m, keyRunes("5"))
	m, _ = updateModel(m, keyType(tea.KeyEnter))
	if got := m.Todos().Items()[0].Minutes; got != 35 {
		t.Fatalf("expected 35m task timer, got %d", got)
	}

	// Launch Study Timer from selected task via 'f'.
	m, _ = updateModel(m, keyRunes("f"))
	if m.Screen() != ScreenTimer || m.ActiveTaskTitle() != "Write essay" || m.TimerState() != timer.StateRunning {
		t.Fatalf("expected running timer for 'Write essay', got screen=%v task=%q state=%v", m.Screen(), m.ActiveTaskTitle(), m.TimerState())
	}
	if m.timer.Duration() != 35*time.Minute {
		t.Fatalf("expected 35m timer duration, got %v", m.timer.Duration())
	}

	// Go back to Todo, toggle checkbox, verify moved after incomplete task.
	m, _ = updateModel(m, keyType(tea.KeyEsc))
	m, _ = updateModel(m, keyRunes("5"))
	m, _ = updateModel(m, keyType(tea.KeySpace))
	items = m.Todos().Items()
	if items[0].Title != "Quiet study" || !items[1].Done {
		t.Fatalf("expected completed task moved last, got %+v", items)
	}

	// Delete selected task and verify sort toggle.
	m, _ = updateModel(m, keyRunes("x"))
	total, _ := m.Todos().Counts()
	if total != 1 {
		t.Fatalf("expected 1 remaining task after delete, got %d", total)
	}
	m, _ = updateModel(m, keyRunes("o"))
	if m.Todos().SortMode() != todo.SortCreated {
		t.Fatalf("expected SortCreated after 'o'")
	}
}
