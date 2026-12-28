// Package app wires the countdown logic, the alarm, the clock, custom sound
// playback and the rendered screens together into the root Bubble Tea model.
package app

import (
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"uclock/internal/alarm"
	"uclock/internal/clock"
	"uclock/internal/pomodoro"
	"uclock/internal/sound"
	"uclock/internal/timer"
	"uclock/internal/todo"
	"uclock/internal/ui"
)

// Screen identifies the active view.
type Screen int

const (
	// ScreenMenu is the numbered main menu.
	ScreenMenu Screen = iota
	// ScreenClock is the large digital clock.
	ScreenClock
	// ScreenTimer is the study countdown.
	ScreenTimer
	// ScreenPomodoro is the multi-session 25m/5m Pomodoro mode.
	ScreenPomodoro
	// ScreenAlarm is the wall-clock alarm.
	ScreenAlarm
	// ScreenTodo is the priority-sorted task list.
	ScreenTodo
)

// String implements fmt.Stringer.
func (s Screen) String() string {
	switch s {
	case ScreenMenu:
		return "menu"
	case ScreenClock:
		return "clock"
	case ScreenTimer:
		return "timer"
	case ScreenPomodoro:
		return "pomodoro"
	case ScreenAlarm:
		return "alarm"
	case ScreenTodo:
		return "todo"
	default:
		return "unknown"
	}
}

// hintDuration is how long the "not an option" hint stays on screen.
const hintDuration = 2 * time.Second

// menuItems are the numbered entries of the main menu. The order defines the
// index used by the cursor; the numbers are the keys the user presses.
var menuItems = []ui.MenuItem{
	{Number: "1", Label: "Clock", Desc: "Local time & date"},
	{Number: "2", Label: "Timer", Desc: "Study countdown"},
	{Number: "3", Label: "Pomodoro", Desc: "25m focus / 5m rest"},
	{Number: "4", Label: "Alarm", Desc: "Scheduled alert"},
	{Number: "5", Label: "Todo", Desc: "Tasks & priorities"},
	{Number: "6", Label: "Quit", Desc: "Exit uclock"},
}

// Config carries everything the model needs from the outside world.
type Config struct {
	Theme       ui.ThemeName
	Duration    time.Duration
	Sessions    int
	Bell        bool
	Sound       string
	PomoSound   string
	AlarmSound  string
	AlarmSet    bool
	AlarmHour   int
	AlarmMinute int
	TodoPath    string
	Caps        ui.Caps
	Version     string

	// Now is the time source. Defaults to time.Now.
	Now func() time.Time
	// BellOut receives the terminal bell character. Defaults to os.Stdout.
	BellOut io.Writer
	// Player handles custom audio playback. When nil, a default player is created.
	Player *sound.Player
}

// Model is the root Bubble Tea model.
type Model struct {
	cfg Config
	now func() time.Time

	width, height int
	screen        Screen
	theme         ui.ThemeName

	// Main menu state.
	menuCursor int
	menuHint   string
	hintSeq    int

	// Tick chains. Each chain carries the generation it was started with;
	// bumping the generation invalidates any tick still in flight, which
	// guarantees at most one chain per subsystem is ever alive.
	clockGen uint64
	timerGen uint64
	pomoGen  uint64
	alarmGen uint64

	timer  *timer.Timer
	pomo   *pomodoro.Pomodoro
	alarm  *alarm.Alarm
	todos  *todo.List
	player *sound.Player

	timerSound      string
	pomoSound       string
	alarmSound      string
	activeTaskTitle string

	// Timer duration editor state.
	editing   bool
	editBuf   string
	editFresh bool
	editErr   bool

	// Pomodoro session count editor state.
	pomoEditing   bool
	pomoEditBuf   string
	pomoEditFresh bool
	pomoEditErr   bool

	// Alarm time editor state.
	alarmEditing   bool
	alarmEditBuf   string
	alarmEditFresh bool
	alarmEditErr   bool

	// Todo list and editor state.
	todoCursor     int
	todoMode       ui.TodoMode
	todoEditID     int
	todoTitleBuf   string
	todoEditPrio   todo.Priority
	todoEditMins   int
	todoEditErr    string
	todoTimerBuf   string
	todoTimerFresh bool
	todoTimerErr   bool

	// Shared sound file path editor state.
	soundEditing bool
	soundTarget  Screen
	soundBuf     string
	soundErr     string
	soundNotice  string
}

// Messages produced by uclock's own timers and delayed commands.
type (
	clockTickMsg   struct{ gen uint64 }
	timerTickMsg   struct{ gen uint64 }
	pomoTickMsg    struct{ gen uint64 }
	alarmTickMsg   struct{ gen uint64 }
	hintExpiredMsg struct{ seq int }
	soundResultMsg struct {
		preview bool
		err     error
	}
)

// New creates the root model. Zero values in cfg are replaced by sensible
// defaults so the model is convenient to construct in tests.
func New(cfg Config) Model {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.BellOut == nil {
		cfg.BellOut = os.Stdout
	}
	if cfg.Duration <= 0 {
		cfg.Duration = timer.DefaultDuration
	}
	theme, ok := ui.ParseTheme(string(cfg.Theme))
	if !ok {
		theme = ui.ThemeMidnight
	}
	if cfg.Caps == (ui.Caps{}) {
		cfg.Caps = ui.Caps{ProfileName: "none", Unicode: true}
	}

	player := cfg.Player
	if player == nil {
		player = sound.NewPlayer(
			sound.WithBellOut(cfg.BellOut),
			sound.WithBellEnabled(cfg.Bell),
		)
	}

	al := alarm.New(alarm.WithClock(cfg.Now))
	if cfg.AlarmSet {
		_ = al.SetTime(cfg.AlarmHour, cfg.AlarmMinute)
	}

	pomoSound := cfg.PomoSound
	if pomoSound == "" {
		pomoSound = cfg.Sound
	}

	todos := todo.New(
		todo.WithStorePath(cfg.TodoPath),
		todo.WithClock(cfg.Now),
	)
	_ = todos.Load()

	return Model{
		cfg:        cfg,
		now:        cfg.Now,
		screen:     ScreenMenu,
		theme:      theme,
		timer:      timer.New(cfg.Duration, timer.WithClock(cfg.Now)),
		pomo:       pomodoro.New(cfg.Sessions, pomodoro.WithClock(cfg.Now)),
		alarm:      al,
		todos:      todos,
		player:     player,
		timerSound: cfg.Sound,
		pomoSound:  pomoSound,
		alarmSound: cfg.AlarmSound,
	}
}

// Init implements tea.Model. If an alarm was armed via CLI flag, start its
// tick chain immediately.
func (m Model) Init() tea.Cmd {
	if m.alarm.State() == alarm.StateArmed {
		return m.nextAlarmTick()
	}
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case clockTickMsg:
		if (m.screen != ScreenClock && m.screen != ScreenAlarm) || msg.gen != m.clockGen {
			return m, nil
		}
		return m, m.nextClockTick()

	case timerTickMsg:
		if msg.gen != m.timerGen || m.timer.State() != timer.StateRunning {
			return m, nil
		}
		if finished := m.timer.Tick(); finished {
			return m, m.playSoundCmd(m.timerSound, false)
		}
		if m.timer.State() == timer.StateRunning {
			return m, m.nextTimerTick()
		}
		return m, nil

	case pomoTickMsg:
		if msg.gen != m.pomoGen || m.pomo.State() != pomodoro.StateRunning {
			return m, nil
		}
		res := m.pomo.Tick()
		if res.Completed {
			m.pomoGen++
			return m, m.playSoundCmd(m.pomoSound, false)
		}
		if res.StepFinished {
			return m, tea.Batch(m.nextPomoTick(), m.playSoundCmd(m.pomoSound, false))
		}
		if m.pomo.State() == pomodoro.StateRunning {
			return m, m.nextPomoTick()
		}
		return m, nil

	case alarmTickMsg:
		if msg.gen != m.alarmGen || m.alarm.State() != alarm.StateArmed {
			return m, nil
		}
		if triggered := m.alarm.Tick(); triggered {
			m.alarmGen++
			m.screen = ScreenAlarm
			m.menuHint = ""
			m.resetEditor()
			m.resetPomoEditor()
			m.resetAlarmEditor()
			m.resetSoundEditor()
			m.clockGen++
			return m, tea.Batch(m.nextClockTick(), m.playSoundCmd(m.alarmSound, false))
		}
		if m.alarm.State() == alarm.StateArmed {
			return m, m.nextAlarmTick()
		}
		return m, nil

	case soundResultMsg:
		if msg.preview && m.soundEditing {
			if msg.err != nil {
				m.soundNotice = msg.err.Error()
			} else {
				m.soundNotice = "PLAYED"
			}
		}
		return m, nil

	case hintExpiredMsg:
		if msg.seq == m.hintSeq {
			m.menuHint = ""
		}
		return m, nil
	}
	return m, nil
}

// handleKey routes a key press. Ctrl+C quits from every screen. While editing
// a sound path, all printable keys (including 't' and 'q') go directly into
// the path input.
func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		m.player.Stop()
		return m, tea.Quit
	}

	if m.soundEditing {
		return m.handleSoundEditorKey(msg)
	}
	if m.screen == ScreenTodo && (m.todoMode == ui.TodoAdd || m.todoMode == ui.TodoEdit) {
		return m.handleTodoFormKey(msg)
	}

	if key == "t" {
		m.theme = m.theme.Toggle()
		return m, nil
	}

	switch m.screen {
	case ScreenClock:
		return m.handleClockKey(key)
	case ScreenTimer:
		return m.handleTimerKey(msg, key)
	case ScreenPomodoro:
		return m.handlePomodoroKey(msg, key)
	case ScreenAlarm:
		return m.handleAlarmKey(msg, key)
	case ScreenTodo:
		return m.handleTodoKey(key)
	default:
		return m.handleMenuKey(msg, key)
	}
}

// handleMenuKey implements the numbered menu.
func (m Model) handleMenuKey(msg tea.KeyMsg, key string) (tea.Model, tea.Cmd) {
	switch key {
	case "q", "esc":
		m.player.Stop()
		return m, tea.Quit
	case "1":
		return m.activate(0)
	case "2":
		return m.activate(1)
	case "3":
		return m.activate(2)
	case "4":
		return m.activate(3)
	case "5":
		return m.activate(4)
	case "6":
		return m.activate(5)
	case "up", "k":
		m.menuCursor = (m.menuCursor + len(menuItems) - 1) % len(menuItems)
		return m, nil
	case "down", "j":
		m.menuCursor = (m.menuCursor + 1) % len(menuItems)
		return m, nil
	case "enter":
		return m.activate(m.menuCursor)
	}

	if msg.Type == tea.KeyRunes && len(msg.Runes) > 0 && !msg.Alt {
		m.hintSeq++
		m.menuHint = fmt.Sprintf("'%c' is not an option - press 1-6", msg.Runes[0])
		seq := m.hintSeq
		return m, tea.Tick(hintDuration, func(time.Time) tea.Msg { return hintExpiredMsg{seq: seq} })
	}
	return m, nil
}

// activate opens the menu entry at index:
// 0 Clock, 1 Timer, 2 Pomodoro, 3 Alarm, 4 Todo, 5 Quit.
func (m Model) activate(index int) (tea.Model, tea.Cmd) {
	switch index {
	case 0:
		m.screen = ScreenClock
		m.menuHint = ""
		m.clockGen++
		return m, m.nextClockTick()
	case 1:
		m.screen = ScreenTimer
		m.menuHint = ""
		m.resetEditor()
		m.resetSoundEditor()
		return m, nil
	case 2:
		m.screen = ScreenPomodoro
		m.theme = ui.ThemeCrimson
		m.menuHint = ""
		m.resetPomoEditor()
		m.resetSoundEditor()
		return m, nil
	case 3:
		m.screen = ScreenAlarm
		m.menuHint = ""
		m.resetAlarmEditor()
		m.resetSoundEditor()
		m.clockGen++
		return m, m.nextClockTick()
	case 4:
		m.screen = ScreenTodo
		m.theme = ui.ThemeForest
		m.menuHint = ""
		m.resetTodoEditor()
		m.resetSoundEditor()
		m.clampTodoCursor()
		return m, nil
	default:
		m.player.Stop()
		return m, tea.Quit
	}
}

func (m Model) handleClockKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		return m.goMenu()
	case "q":
		m.player.Stop()
		return m, tea.Quit
	}
	return m, nil
}

// handleTimerKey handles keys on the timer screen. A running countdown keeps
// ticking while the user visits other screens, so Esc only hides the timer.
func (m Model) handleTimerKey(msg tea.KeyMsg, key string) (tea.Model, tea.Cmd) {
	if m.editing {
		return m.handleEditorKey(key)
	}

	switch key {
	case "esc":
		return m.goMenu()
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case " ":
		return m.toggleTimer()
	case "r":
		m.player.Stop()
		m.timerGen++
		m.timer.Reset()
		return m, nil
	case "d":
		m.startEditor()
		return m, nil
	case "s":
		m.startSoundEditor(ScreenTimer, m.timerSound)
		return m, nil
	}
	return m, nil
}

// toggleTimer starts, pauses or resumes the countdown. Starting a finished
// timer stops any ringing sound and begins a fresh session.
func (m Model) toggleTimer() (tea.Model, tea.Cmd) {
	m.timerGen++

	if m.timer.State() == timer.StateRunning {
		m.timer.Pause()
		if m.timer.State() == timer.StateFinished {
			return m, m.playSoundCmd(m.timerSound, false)
		}
		return m, nil
	}

	if m.timer.State() == timer.StateFinished {
		m.player.Stop()
	}
	m.timer.Start()
	return m, m.nextTimerTick()
}

// startEditor opens the duration input pre-filled with the current length.
func (m *Model) startEditor() {
	m.editing = true
	m.editBuf = strconv.Itoa(int(math.Round(m.timer.Duration().Minutes())))
	m.editFresh = true
	m.editErr = false
}

func (m *Model) resetEditor() {
	m.editing = false
	m.editBuf = ""
	m.editFresh = false
	m.editErr = false
}

// handleEditorKey handles input while the duration field is open.
func (m Model) handleEditorKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.resetEditor()
		return m, nil
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case "enter":
		d, err := timer.ParseMinutes(m.editBuf)
		if err != nil {
			m.editErr = true
			m.editFresh = false
			return m, nil
		}
		m.player.Stop()
		m.timerGen++
		m.timer.SetDuration(d)
		m.activeTaskTitle = ""
		m.resetEditor()
		return m, nil
	case "backspace", "ctrl+h":
		if n := len(m.editBuf); n > 0 {
			m.editBuf = m.editBuf[:n-1]
		}
		m.editFresh = false
		m.editErr = false
		return m, nil
	}

	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		if m.editFresh {
			m.editBuf = ""
			m.editFresh = false
		}
		if len(m.editBuf) < 3 {
			m.editBuf += key
		}
		m.editErr = false
	}
	return m, nil
}

// handlePomodoroKey handles keys on the Pomodoro screen. A running Pomodoro
// keeps ticking in the background when the user returns to the main menu.
func (m Model) handlePomodoroKey(msg tea.KeyMsg, key string) (tea.Model, tea.Cmd) {
	if m.pomoEditing {
		return m.handlePomoEditorKey(key)
	}

	switch key {
	case "esc":
		return m.goMenu()
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case " ":
		return m.togglePomodoro()
	case "n":
		m.player.Stop()
		m.pomoGen++
		m.pomo.Skip()
		if m.pomo.State() == pomodoro.StateRunning {
			return m, m.nextPomoTick()
		}
		return m, nil
	case "r":
		m.player.Stop()
		m.pomoGen++
		m.pomo.Reset()
		return m, nil
	case "c":
		m.startPomoEditor()
		return m, nil
	case "s":
		m.startSoundEditor(ScreenPomodoro, m.pomoSound)
		return m, nil
	}
	return m, nil
}

func (m Model) togglePomodoro() (tea.Model, tea.Cmd) {
	m.pomoGen++
	if m.pomo.State() == pomodoro.StateRunning {
		res := m.pomo.Pause()
		if res.Completed {
			return m, m.playSoundCmd(m.pomoSound, false)
		}
		if res.StepFinished {
			return m, tea.Batch(m.nextPomoTick(), m.playSoundCmd(m.pomoSound, false))
		}
		return m, nil
	}

	if m.pomo.State() == pomodoro.StateComplete {
		m.player.Stop()
	}
	m.pomo.Start()
	return m, m.nextPomoTick()
}

func (m *Model) startPomoEditor() {
	m.pomoEditing = true
	m.pomoEditBuf = strconv.Itoa(m.pomo.Sessions())
	m.pomoEditFresh = true
	m.pomoEditErr = false
}

func (m *Model) resetPomoEditor() {
	m.pomoEditing = false
	m.pomoEditBuf = ""
	m.pomoEditFresh = false
	m.pomoEditErr = false
}

func (m Model) handlePomoEditorKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.resetPomoEditor()
		return m, nil
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case "enter":
		n, err := pomodoro.ParseSessions(m.pomoEditBuf)
		if err != nil {
			m.pomoEditErr = true
			m.pomoEditFresh = false
			return m, nil
		}
		m.player.Stop()
		m.pomoGen++
		_ = m.pomo.SetSessions(n)
		m.resetPomoEditor()
		return m, nil
	case "backspace", "ctrl+h":
		if n := len(m.pomoEditBuf); n > 0 {
			m.pomoEditBuf = m.pomoEditBuf[:n-1]
		}
		m.pomoEditFresh = false
		m.pomoEditErr = false
		return m, nil
	}

	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		if m.pomoEditFresh {
			m.pomoEditBuf = ""
			m.pomoEditFresh = false
		}
		if len(m.pomoEditBuf) < 2 {
			m.pomoEditBuf += key
		}
		m.pomoEditErr = false
	}
	return m, nil
}

// handleAlarmKey handles keys on the alarm screen.
func (m Model) handleAlarmKey(msg tea.KeyMsg, key string) (tea.Model, tea.Cmd) {
	if m.alarmEditing {
		return m.handleAlarmEditorKey(key)
	}

	if m.alarm.State() == alarm.StateRinging {
		switch key {
		case " ", "enter":
			m.player.Stop()
			m.alarm.Dismiss()
			m.alarmGen++
			return m, nil
		case "z":
			m.player.Stop()
			m.alarm.Snooze(alarm.DefaultSnooze)
			m.alarmGen++
			return m, m.nextAlarmTick()
		case "esc":
			m.player.Stop()
			m.alarm.Dismiss()
			m.alarmGen++
			return m.goMenu()
		case "q":
			m.player.Stop()
			return m, tea.Quit
		}
		return m, nil
	}

	switch key {
	case "esc":
		return m.goMenu()
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case " ":
		state := m.alarm.Toggle()
		m.alarmGen++
		if state == alarm.StateArmed {
			return m, m.nextAlarmTick()
		}
		return m, nil
	case "e":
		m.startAlarmEditor()
		return m, nil
	case "s":
		m.startSoundEditor(ScreenAlarm, m.alarmSound)
		return m, nil
	}
	return m, nil
}

func (m *Model) startAlarmEditor() {
	m.alarmEditing = true
	m.alarmEditBuf = m.alarm.TargetString()
	m.alarmEditFresh = true
	m.alarmEditErr = false
}

func (m *Model) resetAlarmEditor() {
	m.alarmEditing = false
	m.alarmEditBuf = ""
	m.alarmEditFresh = false
	m.alarmEditErr = false
}

func (m Model) handleAlarmEditorKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.resetAlarmEditor()
		return m, nil
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case "enter":
		h, min, err := alarm.ParseTime(m.alarmEditBuf)
		if err != nil {
			m.alarmEditErr = true
			m.alarmEditFresh = false
			return m, nil
		}
		_ = m.alarm.SetTime(h, min)
		m.alarmGen++
		m.resetAlarmEditor()
		return m, m.nextAlarmTick()
	case "backspace", "ctrl+h":
		if n := len(m.alarmEditBuf); n > 0 {
			m.alarmEditBuf = m.alarmEditBuf[:n-1]
		}
		m.alarmEditFresh = false
		m.alarmEditErr = false
		return m, nil
	}

	if len(key) == 1 && ((key[0] >= '0' && key[0] <= '9') || key[0] == ':') {
		if m.alarmEditFresh {
			m.alarmEditBuf = ""
			m.alarmEditFresh = false
		}
		if len(m.alarmEditBuf) < 5 {
			m.alarmEditBuf += key
		}
		m.alarmEditErr = false
	}
	return m, nil
}

func (m *Model) startSoundEditor(target Screen, current string) {
	m.soundEditing = true
	m.soundTarget = target
	m.soundBuf = current
	m.soundErr = ""
	m.soundNotice = ""
}

func (m *Model) resetSoundEditor() {
	m.soundEditing = false
	m.soundBuf = ""
	m.soundErr = ""
	m.soundNotice = ""
}

func (m Model) handleSoundEditorKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.player.Stop()
		m.resetSoundEditor()
		return m, nil
	case tea.KeyEnter:
		resolved, err := sound.ValidatePath(m.soundBuf)
		if err != nil {
			m.soundErr = err.Error()
			m.soundNotice = ""
			return m, nil
		}
		m.player.Stop()
		switch m.soundTarget {
		case ScreenAlarm:
			m.alarmSound = resolved
		case ScreenPomodoro:
			m.pomoSound = resolved
		default:
			m.timerSound = resolved
		}
		m.resetSoundEditor()
		return m, nil
	case tea.KeyCtrlP:
		resolved, err := sound.ValidatePath(m.soundBuf)
		if err != nil {
			m.soundErr = err.Error()
			m.soundNotice = ""
			return m, nil
		}
		m.soundErr = ""
		m.soundNotice = "TESTING..."
		return m, m.playSoundCmd(resolved, true)
	case tea.KeyCtrlU:
		m.soundBuf = ""
		m.soundErr = ""
		m.soundNotice = ""
		return m, nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		if len(m.soundBuf) > 0 {
			runes := []rune(m.soundBuf)
			m.soundBuf = string(runes[:len(runes)-1])
		}
		m.soundErr = ""
		m.soundNotice = ""
		return m, nil
	case tea.KeySpace:
		m.soundBuf += " "
		m.soundErr = ""
		m.soundNotice = ""
		return m, nil
	case tea.KeyRunes:
		if len(msg.Runes) > 0 && !msg.Alt {
			m.soundBuf += string(msg.Runes)
			m.soundErr = ""
			m.soundNotice = ""
		}
		return m, nil
	}
	return m, nil
}

// goMenu returns to the main menu, invalidating any pending clock tick and
// closing open editors. Running timers and armed alarms keep ticking.
func (m *Model) resetTodoEditor() {
	m.todoMode = ui.TodoBrowse
	m.todoEditID = 0
	m.todoTitleBuf = ""
	m.todoEditPrio = todo.PriorityMedium
	m.todoEditMins = 0
	m.todoEditErr = ""
	m.todoTimerBuf = ""
	m.todoTimerFresh = false
	m.todoTimerErr = false
}

func (m *Model) clampTodoCursor() {
	n := len(m.todos.Items())
	if n == 0 {
		m.todoCursor = 0
		return
	}
	if m.todoCursor >= n {
		m.todoCursor = n - 1
	}
	if m.todoCursor < 0 {
		m.todoCursor = 0
	}
}

func (m *Model) selectTodoByID(id int) {
	items := m.todos.Items()
	for i, it := range items {
		if it.ID == id {
			m.todoCursor = i
			return
		}
	}
	m.clampTodoCursor()
}

func (m Model) handleTodoKey(key string) (tea.Model, tea.Cmd) {
	if m.todoMode == ui.TodoSetTimer {
		return m.handleTodoTimerKey(key)
	}

	items := m.todos.Items()
	switch key {
	case "esc":
		return m.goMenu()
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case "up", "k":
		if len(items) > 0 && m.todoCursor > 0 {
			m.todoCursor--
		}
		return m, nil
	case "down", "j":
		if len(items) > 0 && m.todoCursor < len(items)-1 {
			m.todoCursor++
		}
		return m, nil
	case "a":
		m.todoMode = ui.TodoAdd
		m.todoEditID = 0
		m.todoTitleBuf = ""
		m.todoEditPrio = todo.PriorityMedium
		m.todoEditMins = 0
		m.todoEditErr = ""
		return m, nil
	case "o":
		var keepID int
		if m.todoCursor >= 0 && m.todoCursor < len(items) {
			keepID = items[m.todoCursor].ID
		}
		m.todos.ToggleSort()
		_ = m.todos.Save()
		if keepID > 0 {
			m.selectTodoByID(keepID)
		}
		return m, nil
	}

	if len(items) == 0 || m.todoCursor < 0 || m.todoCursor >= len(items) {
		return m, nil
	}
	cur := items[m.todoCursor]

	switch key {
	case " ":
		m.todos.Toggle(cur.ID)
		_ = m.todos.Save()
		m.selectTodoByID(cur.ID)
		return m, nil
	case "e":
		m.todoMode = ui.TodoEdit
		m.todoEditID = cur.ID
		m.todoTitleBuf = cur.Title
		m.todoEditPrio = cur.Priority
		m.todoEditMins = cur.Minutes
		m.todoEditErr = ""
		return m, nil
	case "x", "delete", "backspace":
		m.todos.Delete(cur.ID)
		_ = m.todos.Save()
		m.clampTodoCursor()
		return m, nil
	case "p":
		m.todos.CyclePriority(cur.ID)
		_ = m.todos.Save()
		m.selectTodoByID(cur.ID)
		return m, nil
	case "d":
		m.todoMode = ui.TodoSetTimer
		m.todoEditID = cur.ID
		m.todoTitleBuf = cur.Title
		m.todoTimerBuf = strconv.Itoa(cur.Minutes)
		m.todoTimerFresh = true
		m.todoTimerErr = false
		return m, nil
	case "f", "enter":
		m.player.Stop()
		m.timerGen++
		if cur.Minutes > 0 {
			m.timer.SetDuration(time.Duration(cur.Minutes) * time.Minute)
		} else {
			m.timer.Reset()
		}
		m.activeTaskTitle = cur.Title
		m.timer.Start()
		m.screen = ScreenTimer
		m.resetEditor()
		m.resetSoundEditor()
		return m, m.nextTimerTick()
	}
	return m, nil
}

func (m Model) handleTodoFormKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		m.resetTodoEditor()
		return m, nil
	case tea.KeyTab:
		m.todoEditPrio = m.todoEditPrio.Next()
		return m, nil
	case tea.KeyUp:
		m.todoEditMins += 5
		if m.todoEditMins > 995 {
			m.todoEditMins = 995
		}
		return m, nil
	case tea.KeyDown:
		m.todoEditMins -= 5
		if m.todoEditMins < 0 {
			m.todoEditMins = 0
		}
		return m, nil
	case tea.KeyCtrlU:
		m.todoTitleBuf = ""
		m.todoEditErr = ""
		return m, nil
	case tea.KeyBackspace, tea.KeyCtrlH:
		if len(m.todoTitleBuf) > 0 {
			runes := []rune(m.todoTitleBuf)
			m.todoTitleBuf = string(runes[:len(runes)-1])
		}
		m.todoEditErr = ""
		return m, nil
	case tea.KeyEnter:
		if m.todoMode == ui.TodoAdd {
			created, err := m.todos.Add(m.todoTitleBuf, m.todoEditPrio, m.todoEditMins)
			if err != nil {
				m.todoEditErr = err.Error()
				return m, nil
			}
			_ = m.todos.Save()
			m.resetTodoEditor()
			m.selectTodoByID(created.ID)
			return m, nil
		}
		id := m.todoEditID
		if err := m.todos.Edit(id, m.todoTitleBuf, m.todoEditPrio, m.todoEditMins); err != nil {
			m.todoEditErr = err.Error()
			return m, nil
		}
		_ = m.todos.Save()
		m.resetTodoEditor()
		m.selectTodoByID(id)
		return m, nil
	case tea.KeySpace:
		m.todoTitleBuf += " "
		m.todoEditErr = ""
		return m, nil
	case tea.KeyRunes:
		if len(msg.Runes) > 0 && !msg.Alt {
			m.todoTitleBuf += string(msg.Runes)
			m.todoEditErr = ""
		}
		return m, nil
	}
	return m, nil
}

func (m Model) handleTodoTimerKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc":
		m.resetTodoEditor()
		return m, nil
	case "q":
		m.player.Stop()
		return m, tea.Quit
	case "enter":
		mins, err := todo.ParseTaskMinutes(m.todoTimerBuf)
		if err != nil {
			m.todoTimerErr = true
			m.todoTimerFresh = false
			return m, nil
		}
		_ = m.todos.SetMinutes(m.todoEditID, mins)
		_ = m.todos.Save()
		id := m.todoEditID
		m.resetTodoEditor()
		m.selectTodoByID(id)
		return m, nil
	case "backspace", "ctrl+h":
		if n := len(m.todoTimerBuf); n > 0 {
			m.todoTimerBuf = m.todoTimerBuf[:n-1]
		}
		m.todoTimerFresh = false
		m.todoTimerErr = false
		return m, nil
	}

	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		if m.todoTimerFresh {
			m.todoTimerBuf = ""
			m.todoTimerFresh = false
		}
		if len(m.todoTimerBuf) < 3 {
			m.todoTimerBuf += key
		}
		m.todoTimerErr = false
	}
	return m, nil
}

func (m Model) goMenu() (tea.Model, tea.Cmd) {
	m.screen = ScreenMenu
	m.clockGen++
	m.resetEditor()
	m.resetPomoEditor()
	m.resetAlarmEditor()
	m.resetTodoEditor()
	m.resetSoundEditor()
	return m, nil
}

func (m Model) nextClockTick() tea.Cmd {
	gen := m.clockGen
	delay := clock.UntilNextSecond(m.now())
	return tea.Tick(delay, func(time.Time) tea.Msg { return clockTickMsg{gen: gen} })
}

func (m Model) nextTimerTick() tea.Cmd {
	gen := m.timerGen
	return tea.Tick(timer.TickInterval, func(time.Time) tea.Msg { return timerTickMsg{gen: gen} })
}

func (m Model) nextPomoTick() tea.Cmd {
	gen := m.pomoGen
	return tea.Tick(pomodoro.TickInterval, func(time.Time) tea.Msg { return pomoTickMsg{gen: gen} })
}

func (m Model) nextAlarmTick() tea.Cmd {
	gen := m.alarmGen
	return tea.Tick(alarm.TickInterval, func(time.Time) tea.Msg { return alarmTickMsg{gen: gen} })
}

func (m Model) playSoundCmd(path string, preview bool) tea.Cmd {
	player := m.player
	return func() tea.Msg {
		err := player.Play(path)
		return soundResultMsg{preview: preview, err: err}
	}
}

// View implements tea.Model by rendering the active screen.
func (m Model) View() string {
	s := ui.NewStyles(ui.ThemeFor(m.theme), ui.GlyphsFor(m.cfg.Caps.Unicode))

	if m.soundEditing {
		title := "TIMER SOUND"
		switch m.soundTarget {
		case ScreenAlarm:
			title = "ALARM SOUND"
		case ScreenPomodoro:
			title = "POMODORO SOUND"
		}
		return ui.RenderSoundEditor(s, ui.SoundView{
			Width:  m.width,
			Height: m.height,
			Title:  title,
			Path:   m.soundBuf,
			Err:    m.soundErr,
			Notice: m.soundNotice,
			Help: []ui.HelpKey{
				{Key: "ctrl+p", Desc: "test"},
				{Key: "ctrl+u", Desc: "clear"},
				{Key: "enter", Desc: "save"},
				{Key: "esc", Desc: "cancel"},
			},
		})
	}

	switch m.screen {
	case ScreenClock:
		return m.viewClock(s)
	case ScreenTimer:
		return m.viewTimer(s)
	case ScreenPomodoro:
		return m.viewPomodoro(s)
	case ScreenAlarm:
		return m.viewAlarm(s)
	case ScreenTodo:
		return m.viewTodo(s)
	default:
		return m.viewMenu(s)
	}
}

func (m Model) viewMenu(s *ui.Styles) string {
	return ui.RenderMenu(s, ui.MenuView{
		Width:  m.width,
		Height: m.height,
		Items:  menuItems,
		Cursor: m.menuCursor,
		Hint:   m.menuHint,
		Help: []ui.HelpKey{
			{Key: "1-6", Desc: "select"},
			{Key: s.G.SwapKey, Desc: "move"},
			{Key: "enter", Desc: "open"},
			{Key: "t", Desc: "theme"},
			{Key: "q", Desc: "quit"},
		},
	})
}

func (m Model) viewClock(s *ui.Styles) string {
	snap := clock.At(m.now())
	return ui.RenderClock(s, ui.ClockView{
		Width:  m.width,
		Height: m.height,
		Time:   snap.Time,
		Date:   snap.Date,
		Zone:   snap.Zone,
		Help: []ui.HelpKey{
			{Key: "esc", Desc: "back"},
			{Key: "t", Desc: "theme"},
			{Key: "q", Desc: "quit"},
		},
	})
}

func (m Model) viewTimer(s *ui.Styles) string {
	if m.editing {
		return ui.RenderTimer(s, ui.TimerView{
			Width:     m.width,
			Height:    m.height,
			Editing:   true,
			EditText:  m.editBuf,
			EditFresh: m.editFresh,
			EditErr:   m.editErr,
			Help: []ui.HelpKey{
				{Key: "enter", Desc: "set"},
				{Key: "esc", Desc: "cancel"},
				{Key: "t", Desc: "theme"},
				{Key: "q", Desc: "quit"},
			},
		})
	}

	state := m.timer.State()
	phase := ui.PhaseReady
	spaceDesc := "start"
	switch state {
	case timer.StateRunning:
		phase, spaceDesc = ui.PhaseRunning, "pause"
	case timer.StatePaused:
		phase, spaceDesc = ui.PhasePaused, "resume"
	case timer.StateFinished:
		phase, spaceDesc = ui.PhaseFinished, "restart"
	}

	return ui.RenderTimer(s, ui.TimerView{
		Width:      m.width,
		Height:     m.height,
		Time:       timer.FormatRemaining(m.timer.Remaining()),
		Fraction:   m.timer.Fraction(),
		Phase:      phase,
		SoundLabel: sound.Label(m.timerSound),
		TaskTitle:  m.activeTaskTitle,
		Help: []ui.HelpKey{
			{Key: "space", Desc: spaceDesc},
			{Key: "d", Desc: "duration"},
			{Key: "s", Desc: "sound"},
			{Key: "r", Desc: "reset"},
			{Key: "esc", Desc: "back"},
			{Key: "t", Desc: "theme"},
			{Key: "q", Desc: "quit"},
		},
	})
}

func (m Model) viewPomodoro(s *ui.Styles) string {
	if m.pomoEditing {
		preview := ""
		if n, err := pomodoro.ParseSessions(m.pomoEditBuf); err == nil {
			total := pomodoro.FormatTotalDuration(n, pomodoro.FocusDuration, pomodoro.BreakDuration)
			preview = fmt.Sprintf("%d × (25M FOCUS + 5M REST)  %s  %s", n, s.G.Dot, total)
		}
		return ui.RenderPomodoro(s, ui.PomodoroView{
			Width:        m.width,
			Height:       m.height,
			Editing:      true,
			EditText:     m.pomoEditBuf,
			EditFresh:    m.pomoEditFresh,
			EditErr:      m.pomoEditErr,
			PreviewTotal: preview,
			Help: []ui.HelpKey{
				{Key: "enter", Desc: "set"},
				{Key: "esc", Desc: "cancel"},
				{Key: "t", Desc: "theme"},
				{Key: "q", Desc: "quit"},
			},
		})
	}

	state := m.pomo.State()
	step := m.pomo.CurrentStep()
	phase := ui.PomoIdle
	pausedKind := ""
	spaceDesc := "start"

	switch state {
	case pomodoro.StateRunning:
		spaceDesc = "pause"
		if step.Kind == pomodoro.KindBreak {
			phase = ui.PomoBreak
		} else {
			phase = ui.PomoFocus
		}
	case pomodoro.StatePaused:
		spaceDesc = "resume"
		phase = ui.PomoPaused
		if step.Kind == pomodoro.KindBreak {
			pausedKind = "REST"
		} else {
			pausedKind = "FOCUS"
		}
	case pomodoro.StateComplete:
		spaceDesc = "restart"
		phase = ui.PomoComplete
	}

	return ui.RenderPomodoro(s, ui.PomodoroView{
		Width:             m.width,
		Height:            m.height,
		Time:              timer.FormatRemaining(m.pomo.Remaining()),
		Fraction:          m.pomo.Fraction(),
		Phase:             phase,
		PausedKind:        pausedKind,
		CurrentSession:    step.Session,
		TotalSessions:     m.pomo.Sessions(),
		CompletedSessions: m.pomo.CompletedSessions(),
		SoundLabel:        sound.Label(m.pomoSound),
		Help: []ui.HelpKey{
			{Key: "space", Desc: spaceDesc},
			{Key: "c", Desc: "sessions"},
			{Key: "n", Desc: "skip"},
			{Key: "s", Desc: "sound"},
			{Key: "r", Desc: "reset"},
			{Key: "t", Desc: "theme"},
			{Key: "esc", Desc: "back"},
			{Key: "q", Desc: "quit"},
		},
	})
}

func (m Model) viewAlarm(s *ui.Styles) string {
	if m.alarmEditing {
		return ui.RenderAlarm(s, ui.AlarmView{
			Width:     m.width,
			Height:    m.height,
			Editing:   true,
			EditText:  m.alarmEditBuf,
			EditFresh: m.alarmEditFresh,
			EditErr:   m.alarmEditErr,
			Help: []ui.HelpKey{
				{Key: "enter", Desc: "set"},
				{Key: "esc", Desc: "cancel"},
				{Key: "t", Desc: "theme"},
				{Key: "q", Desc: "quit"},
			},
		})
	}

	snap := clock.At(m.now())
	state := m.alarm.State()
	phase := ui.AlarmOff
	var countdown string
	var help []ui.HelpKey

	switch state {
	case alarm.StateArmed:
		phase = ui.AlarmArmed
		countdown = alarm.FormatCountdown(m.alarm.Remaining())
		help = []ui.HelpKey{
			{Key: "space", Desc: "disarm"},
			{Key: "e", Desc: "set time"},
			{Key: "s", Desc: "sound"},
			{Key: "esc", Desc: "back"},
			{Key: "t", Desc: "theme"},
			{Key: "q", Desc: "quit"},
		}
	case alarm.StateRinging:
		phase = ui.AlarmRinging
		help = []ui.HelpKey{
			{Key: "space", Desc: "dismiss"},
			{Key: "z", Desc: "snooze 5m"},
			{Key: "esc", Desc: "back"},
			{Key: "q", Desc: "quit"},
		}
	default:
		help = []ui.HelpKey{
			{Key: "space", Desc: "arm"},
			{Key: "e", Desc: "set time"},
			{Key: "s", Desc: "sound"},
			{Key: "esc", Desc: "back"},
			{Key: "t", Desc: "theme"},
			{Key: "q", Desc: "quit"},
		}
	}

	return ui.RenderAlarm(s, ui.AlarmView{
		Width:      m.width,
		Height:     m.height,
		Time:       m.alarm.TargetString(),
		NowTime:    snap.Time,
		Countdown:  countdown,
		SoundLabel: sound.Label(m.alarmSound),
		Phase:      phase,
		Snoozed:    m.alarm.IsSnoozed(),
		Help:       help,
	})
}

// StopSound stops any active custom audio playback.
func (m Model) StopSound() {
	if m.player != nil {
		m.player.Stop()
	}
}

// Screen reports the active view.
func (m Model) Screen() Screen { return m.screen }

// Theme reports the active theme.
func (m Model) Theme() ui.ThemeName { return m.theme }

// TimerState reports the state of the study timer.
func (m Model) TimerState() timer.State { return m.timer.State() }

// Remaining reports how much time is left on the study timer.
func (m Model) Remaining() time.Duration { return m.timer.Remaining() }

// AlarmState reports the state of the alarm.
func (m Model) AlarmState() alarm.State { return m.alarm.State() }

// TimerSound reports the configured custom sound path for the study timer.
func (m Model) TimerSound() string { return m.timerSound }

// AlarmSound reports the configured custom sound path for the alarm.
func (m Model) AlarmSound() string { return m.alarmSound }

// MenuCursor reports the index of the highlighted menu entry.
func (m Model) MenuCursor() int { return m.menuCursor }

// MenuHint reports the transient hint currently shown under the menu prompt.
func (m Model) MenuHint() string { return m.menuHint }

// Editing reports whether the timer duration field is open.
func (m Model) Editing() bool { return m.editing }

// PomodoroState reports the current Pomodoro runner state.
func (m Model) PomodoroState() pomodoro.State { return m.pomo.State() }

// PomodoroSessions reports the configured Pomodoro session count.
func (m Model) PomodoroSessions() int { return m.pomo.Sessions() }

// PomodoroStep returns the active Pomodoro step.
func (m Model) PomodoroStep() pomodoro.Step { return m.pomo.CurrentStep() }

// PomodoroSound reports the configured custom sound path for Pomodoro.
func (m Model) PomodoroSound() string { return m.pomoSound }

// PomodoroEditing reports whether the Pomodoro session editor is open.
func (m Model) PomodoroEditing() bool { return m.pomoEditing }

func (m Model) viewTodo(s *ui.Styles) string {
	switch m.todoMode {
	case ui.TodoAdd, ui.TodoEdit:
		return ui.RenderTodo(s, ui.TodoView{
			Width:        m.width,
			Height:       m.height,
			Mode:         m.todoMode,
			EditTitle:    m.todoTitleBuf,
			EditPriority: m.todoEditPrio.String(),
			EditMinutes:  m.todoEditMins,
			EditErr:      m.todoEditErr,
			Help: []ui.HelpKey{
				{Key: "tab", Desc: "priority"},
				{Key: "↑↓", Desc: "±5m timer"},
				{Key: "enter", Desc: "save"},
				{Key: "esc", Desc: "cancel"},
			},
		})
	case ui.TodoSetTimer:
		return ui.RenderTodo(s, ui.TodoView{
			Width:          m.width,
			Height:         m.height,
			Mode:           ui.TodoSetTimer,
			TimerTaskTitle: m.todoTitleBuf,
			TimerBuf:       m.todoTimerBuf,
			TimerFresh:     m.todoTimerFresh,
			TimerErr:       m.todoTimerErr,
			Help: []ui.HelpKey{
				{Key: "enter", Desc: "set"},
				{Key: "esc", Desc: "cancel"},
				{Key: "q", Desc: "quit"},
			},
		})
	default:
		tasks := m.todos.Items()
		items := make([]ui.TodoItem, len(tasks))
		for i, t := range tasks {
			items[i] = ui.TodoItem{
				Title:    t.Title,
				Done:     t.Done,
				Priority: t.Priority.String(),
				High:     t.Priority == todo.PriorityHigh,
				Low:      t.Priority == todo.PriorityLow,
				Minutes:  t.Minutes,
			}
		}
		total, done := m.todos.Counts()
		help := []ui.HelpKey{
			{Key: "a", Desc: "add"},
			{Key: "esc", Desc: "back"},
			{Key: "t", Desc: "theme"},
			{Key: "q", Desc: "quit"},
		}
		if len(items) > 0 {
			help = []ui.HelpKey{
				{Key: "space", Desc: "check"},
				{Key: "a", Desc: "add"},
				{Key: "e", Desc: "edit"},
				{Key: "x", Desc: "del"},
				{Key: "p", Desc: "prio"},
				{Key: "o", Desc: "sort"},
				{Key: "d", Desc: "timer"},
				{Key: "f", Desc: "focus"},
				{Key: "esc", Desc: "back"},
				{Key: "q", Desc: "quit"},
			}
		}
		return ui.RenderTodo(s, ui.TodoView{
			Width:      m.width,
			Height:     m.height,
			Mode:       ui.TodoBrowse,
			Items:      items,
			Cursor:     m.todoCursor,
			TotalCount: total,
			DoneCount:  done,
			SortLabel:  m.todos.SortMode().String(),
			Help:       help,
		})
	}
}

// Todos returns the underlying task list.
func (m Model) Todos() *todo.List { return m.todos }

// TodoCursor returns the active cursor index on the Todo screen.
func (m Model) TodoCursor() int { return m.todoCursor }

// TodoMode returns the current Todo sub-view mode.
func (m Model) TodoMode() ui.TodoMode { return m.todoMode }

// ActiveTaskTitle returns the task title currently linked to the Study Timer.
func (m Model) ActiveTaskTitle() string { return m.activeTaskTitle }

// AlarmEditing reports whether the alarm time field is open.
func (m Model) AlarmEditing() bool { return m.alarmEditing }

// SoundEditing reports whether the sound path editor is open.
func (m Model) SoundEditing() bool { return m.soundEditing }
