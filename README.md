<div align="center">

# ◎ uclock

**A minimalist terminal clock, study timer, Pomodoro runner, alarm, and todo list built with Go, Bubble Tea, and Lip Gloss.**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Bubble Tea](https://img.shields.io/badge/TUI-Bubble%20Tea-54ACBF?style=flat-square)](https://github.com/charmbracelet/bubbletea)
[![License: MIT](https://img.shields.io/badge/License-MIT-023859?style=flat-square)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Linux-1F2937?style=flat-square&logo=linux&logoColor=white)](https://github.com/charmbracelet/lipgloss)

<br />

<img src="assets/preview-menu.svg" alt="uclock main menu in Midnight Ocean theme" width="682" />

</div>

---

## Overview

`uclock` is a lightweight, keyboard-driven terminal utility designed for quiet focus. It pairs a clean three-zone instrument frame (`◎ uclock` header rail, open focal stage, and subtle keycap footer) with sculpted digital typography, a thin segmented progress indicator, custom audio alerts, priority-sorted tasks, and five curated color themes.

## Features

- **Minimalist Main Menu** — Fast number-key navigation (`1–6`) plus arrow/`j`/`k` cursor movement with subtle full-width surface highlighting.
- **Digital Clock** — Local timezone `HH:MM:SS` in sculpted 5-row chamfered typography, automatically scaling down to a 3-row compact font or plain bold type on narrow/short terminals.
- **Drift-Free Study Timer** — 25-minute default countdown (configurable `1–999` minutes inline via `d`), thin segmented progress bar with percentage readout, phase indicators (`READY`, `FOCUS`, `PAUSED`, `TIME'S UP`), and deadline-based accuracy.
- **Pomodoro Mode** — Choose `1–24` sessions (`c`) to automatically generate alternating **25-minute focus** and **5-minute rest** intervals, with session progress dots (`● ○ ○ ○`), live total-time preview while editing, step skipping (`n`), custom transition sound (`s`), and automatic switching to the **Crimson** red theme (still freely changeable with `t`).
- **Wall-Clock Alarm** — 24-hour alarm scheduling (`e`, accepts `HH:MM`, `H:MM`, and `HHMM`) with automatic next-day rollover, background ticking across screens, 5-minute snooze (`z`), and instant dismiss (`Space`/`Enter`).
- **Priority-Sorted Todo List** — Checkboxes (`Space`), add (`a`), edit (`e`), delete (`x`), priority levels (`HIGH` / `MED` / `LOW`, cycle with `p`), automatic importance sorting (incomplete first → `HIGH → MED → LOW` → oldest first, toggle with `o`), optional per-task timer duration (`d`), one-key launch into Study Timer (`f` / `Enter`), atomic JSON persistence (`~/.config/uclock/todos.json` or `$XDG_CONFIG_HOME/uclock/todos.json`), and automatic switching to the **Forest** green theme (still freely changeable with `t`).
- **Custom Sound Playback** — Set independent audio files for Timer, Pomodoro, and Alarm via the inline editor (`s`), with `Ctrl+P` live test, `Ctrl+U` clear, tilde expansion, quote stripping, and automatic fallback to the terminal bell.
- **Five Built-In Themes** — Cycle between **Midnight Ocean**, **Deep Teal**, **Luna**, **Crimson**, and **Forest** anytime with `t`.
- **Reliable & Clean** — Zero background busy loops, graceful alternate-screen restoration on exit or `Ctrl+C`, and automatic subprocess cleanup when stopping audio.

## Themes & Previews

Press `t` anywhere (outside text input forms) to cycle themes live, or launch directly with `--theme`. Entering **Pomodoro** automatically switches to **Crimson** and entering **Todo** automatically switches to **Forest**; you can still press `t` to pick any other theme.

| Theme | Flag | Background | Surface | Primary | Accent | Secondary |
| --- | --- | --- | --- | --- | --- | --- |
| **Midnight Ocean** *(default)* | `--theme midnight` | `#011C40` | `#023859` | `#A7EBF2` | `#54ACBF` | `#26658C` |
| **Deep Teal** *(dark)* | `--theme teal` | `#111827` | `#1F2937` | `#F8FAFC` | `#2DD4BF` | `#0D9488` |
| **Luna** *(light)* | `--theme luna` | `#F2FAFC` | `#A7EBF2` | `#011C40` | `#54ACBF` | `#26658C` |
| **Crimson** *(Pomodoro default)* | `--theme crimson` | `#1A080C` | `#331018` | `#FFF1F2` | `#F43F5E` | `#E07A8B` |
| **Forest** *(Todo default)* | `--theme forest` | `#071A10` | `#0F3320` | `#ECFDF5` | `#22C55E` | `#6EE7B7` |

### Clock — Midnight Ocean

<p align="center">
  <img src="assets/preview-clock.svg" alt="uclock clock mode in Midnight Ocean theme" width="682" />
</p>

### Study Timer — Deep Teal

<p align="center">
  <img src="assets/preview-timer.svg" alt="uclock study timer in Deep Teal theme" width="682" />
</p>

### Pomodoro — Crimson

<p align="center">
  <img src="assets/preview-pomodoro.svg" alt="uclock pomodoro mode in Crimson theme" width="682" />
</p>

### Alarm — Luna (Light)

<p align="center">
  <img src="assets/preview-alarm.svg" alt="uclock alarm mode in Luna light theme" width="682" />
</p>

### Todo List — Forest

<p align="center">
  <img src="assets/preview-todo.svg" alt="uclock todo list in Forest theme" width="682" />
</p>

## Installation

### Prerequisites

- **Go** `1.21+` (tested with Go `1.27.5`)
- Optional system audio player for custom sounds (automatically detected by extension):
  - `pw-play` (PipeWire) · `paplay` (PulseAudio) · `ffplay` · `mpv` · `aplay` · `ogg123`

### Build from Source

```bash
git clone https://github.com/MHDKO/uclock.git
cd uclock
go build -o uclock .
./uclock
```

Or using `make`:

```bash
make build   # build ./uclock
make run     # build and run
make install # install into $GOBIN / ~/go/bin
```

## Usage

```bash
./uclock                                        # Midnight Ocean (default)
./uclock --theme teal                           # Deep Teal dark theme
./uclock --theme luna                           # Luna light theme
./uclock --theme crimson                        # Crimson red theme
./uclock --theme forest                         # Forest green theme
./uclock --duration 45                          # Start timer at 45 minutes
./uclock --sessions 6                           # Set Pomodoro to 6 sessions (25m/5m)
./uclock --sound /path/to/chime.oga             # Custom timer & Pomodoro sound
./uclock --alarm 07:30                          # Arm an alarm on startup
./uclock --alarm-sound /path/to/alarm.mp3       # Custom alarm sound
./uclock --no-bell                              # Disable fallback terminal bell
```

### Environment Variables

CLI flags take precedence over environment variables.

| Variable | Description |
| --- | --- |
| `UCLOCK_THEME` | Default theme: `midnight`, `teal`, `luna`, `crimson`, or `forest` |
| `UCLOCK_DURATION` | Default study timer length in minutes (`1–999`) |
| `UCLOCK_SESSIONS` | Default Pomodoro session count (`1–24`) |
| `UCLOCK_SOUND` | Default custom audio file path for Timer and Pomodoro |
| `UCLOCK_ALARM_SOUND` | Default custom audio file path for Alarm |
| `UCLOCK_BELL` | `off`, `0`, or `false` disables the fallback terminal bell |
| `XDG_CONFIG_HOME` | Base directory for saved tasks (`$XDG_CONFIG_HOME/uclock/todos.json`) |
| `NO_COLOR` | Disables ANSI colors while keeping UTF-8 glyphs |

## Keyboard Shortcuts

| Screen | Controls |
| --- | --- |
| **Main Menu** | `1–6` select · `↑`/`↓` or `j`/`k` move · `Enter` open · `t` cycle theme · `Esc` / `q` quit |
| **Clock** | `Esc` back · `t` cycle theme · `q` quit |
| **Study Timer** | `Space` start/pause/restart · `d` set duration · `s` custom sound · `r` reset · `Esc` back · `t` cycle theme · `q` quit |
| **Pomodoro** | `Space` start/pause/restart · `c` set sessions (`1–24`) · `n` skip step · `s` custom sound · `r` reset · `Esc` back · `t` cycle theme · `q` quit |
| **Alarm** | `Space` arm/disarm · `e` set time · `s` custom sound · `z` snooze 5m (when ringing) · `Esc` back · `t` cycle theme · `q` quit |
| **Todo List** | `Space` check · `a` add · `e` edit · `x` delete · `p` cycle priority · `o` toggle sort · `d` set task timer · `f` / `Enter` focus in Timer · `Esc` back · `q` quit |
| **Todo Add/Edit Form** | Type title · `Tab` cycle priority · `↑`/`↓` adjust timer ±5m · `Ctrl+U` clear · `Enter` save · `Esc` cancel |
| **Sound Editor** | Type or paste path · `Ctrl+P` test sound · `Ctrl+U` clear · `Enter` save · `Esc` cancel |

`Ctrl+C` exits gracefully from any screen and stops active audio playback.

## Project Structure

```text
uclock/
├── .github/workflows/ci.yml      # GitHub Actions CI (vet, race test, build)
├── assets/                       # Generated SVG terminal previews
│   ├── preview-alarm.svg
│   ├── preview-clock.svg
│   ├── preview-menu.svg
│   ├── preview-pomodoro.svg
│   ├── preview-timer.svg
│   └── preview-todo.svg
├── internal/
│   ├── alarm/                    # Wall-clock alarm state machine & tests
│   ├── app/                      # Root Bubble Tea model, flags, & tests
│   ├── clock/                    # Local time snapshots & second alignment
│   ├── pomodoro/                 # Multi-session 25m/5m Pomodoro runner & tests
│   ├── sound/                    # Audio validation, player lookup, & tests
│   ├── timer/                    # Drift-free study countdown timer
│   ├── todo/                     # Priority-sorted task list, JSON store, & tests
│   └── ui/                       # Semantic themes, typography, frame, & views
├── .gitignore
├── LICENSE
├── Makefile
├── README.md
├── go.mod
├── go.sum
└── main.go
```

## Development & Testing

```bash
make vet     # go vet ./...
make test    # go test -race ./...
make build   # go build -o uclock .
make clean   # remove compiled binary
```

## Contributing

Contributions, bug reports, and theme suggestions are welcome. Feel free to open an issue or submit a pull request.

## License

Released under the [MIT License](LICENSE).
