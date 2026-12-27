package app

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"uclock/internal/alarm"
	"uclock/internal/sound"
	"uclock/internal/timer"
	"uclock/internal/ui"
)

// Environment variables understood by uclock. Flags take precedence.
const (
	EnvTheme      = "UCLOCK_THEME"
	EnvDuration   = "UCLOCK_DURATION"
	EnvBell       = "UCLOCK_BELL"
	EnvSound      = "UCLOCK_SOUND"
	EnvAlarmSound = "UCLOCK_ALARM_SOUND"
)

// DefaultMinutes is the default study session length.
const DefaultMinutes = 25

// Options is the result of parsing the command line and environment.
type Options struct {
	Theme       ui.ThemeName
	Minutes     int
	Duration    time.Duration
	Bell        bool
	Sound       string
	AlarmSound  string
	AlarmSet    bool
	AlarmHour   int
	AlarmMinute int
	Version     bool
}

const usageText = `uclock - a minimalist terminal clock, study timer and alarm

Usage:
  uclock [flags]

Flags:
  --theme <midnight|teal|luna>  colour theme (default "midnight")
  --duration <minutes>          study session length, 1-999 (default 25)
  --sound <path>                custom audio file for the study timer (empty = bell)
  --alarm-sound <path>          custom audio file for the alarm (empty = bell)
  --alarm <HH:MM>               arm an alarm on startup (24-hour format)
  --bell                        ring the terminal bell when no custom sound is used (default true)
  --no-bell                     do not ring the terminal bell
  --version                     print version and exit
  -h, --help                    show this help

Environment:
  UCLOCK_THEME        default theme: "midnight", "teal" or "luna"
  UCLOCK_DURATION     default session length in minutes (1-999)
  UCLOCK_SOUND        default custom audio file for the study timer
  UCLOCK_ALARM_SOUND  default custom audio file for the alarm
  UCLOCK_BELL         "off", "0" or "false" disables the bell
  NO_COLOR            disable colours (block glyphs are kept in UTF-8 locales)

Keys:
  Menu   1-4 select, up/down or j/k move, enter open, t theme, esc or q quit
  Clock  esc back, t theme, q quit
  Timer  space start/pause, d duration, s sound, r reset, esc back, t theme, q quit
  Alarm  space arm/disarm, e set time, s sound, z snooze (ringing), esc back, t theme, q quit
  Sound  type path, ctrl+p test, ctrl+u clear, enter save, esc cancel
`

// ParseOptions parses command line arguments on top of environment defaults.
// helpOut receives the help text when -h/--help is requested. The returned
// error may be flag.ErrHelp, which callers should treat as a clean exit.
func ParseOptions(args []string, getenv func(string) string, helpOut io.Writer) (Options, error) {
	// Environment defaults are validated first so a typo in a shell profile
	// produces a clear message instead of a silent fallback.
	envTheme := getenv(EnvTheme)
	defaultTheme := ui.ThemeMidnight
	if envTheme != "" {
		theme, ok := ui.ParseTheme(envTheme)
		if !ok {
			return Options{}, fmt.Errorf("invalid %s %q: choose \"midnight\", \"teal\" or \"luna\"", EnvTheme, envTheme)
		}
		defaultTheme = theme
	}

	defaultMinutes := DefaultMinutes
	if raw := strings.TrimSpace(getenv(EnvDuration)); raw != "" {
		minutes, err := strconv.Atoi(raw)
		if err != nil || minutes < timer.MinMinutes || minutes > timer.MaxMinutes {
			return Options{}, fmt.Errorf("invalid %s %q: enter whole minutes between %d and %d", EnvDuration, raw, timer.MinMinutes, timer.MaxMinutes)
		}
		defaultMinutes = minutes
	}

	defaultBell := true
	if raw := strings.TrimSpace(getenv(EnvBell)); raw != "" {
		bell, ok := parseBool(raw)
		if !ok {
			return Options{}, fmt.Errorf("invalid %s %q: use \"on\" or \"off\"", EnvBell, raw)
		}
		defaultBell = bell
	}

	defaultSound := getenv(EnvSound)
	defaultAlarmSound := getenv(EnvAlarmSound)

	fs := flag.NewFlagSet("uclock", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {
		if helpOut != nil {
			fmt.Fprint(helpOut, usageText)
		}
	}

	theme := fs.String("theme", string(defaultTheme), "colour theme")
	minutes := fs.Int("duration", defaultMinutes, "session length in minutes")
	bell := fs.Bool("bell", defaultBell, "ring the bell when the timer finishes")
	noBell := fs.Bool("no-bell", false, "do not ring the bell")
	soundPath := fs.String("sound", defaultSound, "custom audio file for timer")
	alarmSoundPath := fs.String("alarm-sound", defaultAlarmSound, "custom audio file for alarm")
	alarmTime := fs.String("alarm", "", "arm alarm on startup (HH:MM)")
	version := fs.Bool("version", false, "print version and exit")

	if err := fs.Parse(args); err != nil {
		return Options{}, err
	}
	if fs.NArg() > 0 {
		return Options{}, fmt.Errorf("unexpected argument %q", fs.Arg(0))
	}

	chosenTheme, ok := ui.ParseTheme(*theme)
	if !ok {
		return Options{}, fmt.Errorf("unknown theme %q: choose \"midnight\", \"teal\" or \"luna\"", *theme)
	}
	if *minutes < timer.MinMinutes || *minutes > timer.MaxMinutes {
		return Options{}, fmt.Errorf("duration must be between %d and %d minutes", timer.MinMinutes, timer.MaxMinutes)
	}
	if *noBell {
		*bell = false
	}

	resolvedSound, err := sound.ValidatePath(*soundPath)
	if err != nil {
		return Options{}, fmt.Errorf("invalid timer sound %q: %w", *soundPath, err)
	}
	resolvedAlarmSound, err := sound.ValidatePath(*alarmSoundPath)
	if err != nil {
		return Options{}, fmt.Errorf("invalid alarm sound %q: %w", *alarmSoundPath, err)
	}

	var alarmSet bool
	var alarmHour, alarmMinute int
	if strings.TrimSpace(*alarmTime) != "" {
		h, m, err := alarm.ParseTime(*alarmTime)
		if err != nil {
			return Options{}, fmt.Errorf("invalid alarm %q: %w", *alarmTime, err)
		}
		alarmSet = true
		alarmHour = h
		alarmMinute = m
	}

	return Options{
		Theme:       chosenTheme,
		Minutes:     *minutes,
		Duration:    time.Duration(*minutes) * time.Minute,
		Bell:        *bell,
		Sound:       resolvedSound,
		AlarmSound:  resolvedAlarmSound,
		AlarmSet:    alarmSet,
		AlarmHour:   alarmHour,
		AlarmMinute: alarmMinute,
		Version:     *version,
	}, nil
}

// parseBool accepts the usual on/off spellings.
func parseBool(s string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "1", "true", "on", "yes", "y":
		return true, true
	case "0", "false", "off", "no", "n":
		return false, true
	default:
		return false, false
	}
}
