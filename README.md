<div align="center">

# ◎ uclock

**A minimalist terminal clock, study timer, and alarm built with Go, Bubble Tea, and Lip Gloss.**

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Bubble Tea](https://img.shields.io/badge/TUI-Bubble%20Tea-54ACBF?style=flat-square)](https://github.com/charmbracelet/bubbletea)
[![License: MIT](https://img.shields.io/badge/License-MIT-023859?style=flat-square)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Linux-1F2937?style=flat-square&logo=linux&logoColor=white)](https://github.com/charmbracelet/lipgloss)

<br />

<img src="assets/preview-menu.svg" alt="uclock main menu in Midnight Ocean theme" width="682" />

</div>

---

## Overview

`uclock` is a lightweight, keyboard-driven terminal utility designed for quiet focus. It pairs a clean three-zone instrument frame (`◎ uclock` header rail, open focal stage, and subtle keycap footer) with sculpted digital typography, a thin segmented progress indicator, custom audio alerts, and three curated color themes.

## Features

- **Minimalist Main Menu** — Fast number-key navigation (`1–4`) plus arrow/`j`/`k` cursor movement with subtle full-width surface highlighting.
- **Digital Clock** — Local timezone `HH:MM:SS` in sculpted 5-row chamfered typography, automatically scaling down to a 3-row compact font or plain bold type on narrow/short terminals.
- **Drift-Free Study Timer** — 25-minute default countdown (configurable `1–999` minutes inline via `d`), thin segmented progress bar with percentage readout, phase indicators (`READY`, `FOCUS`, `PAUSED`, `TIME'S UP`), and deadline-based accuracy.
- **Wall-Clock Alarm** — 24-hour alarm scheduling (`e`, accepts `HH:MM`, `H:MM`, and `HHMM`) with automatic next-day rollover, background ticking across screens, 5-minute snooze (`z`), and instant dismiss (`Space`/`Enter`).
- **Custom Sound Playback** — Set independent audio files for the Timer and Alarm via the inline editor (`s`), with `Ctrl+P` live test, `Ctrl+U` clear, tilde expansion, quote stripping, and automatic fallback to the terminal bell.
- **Three Built-In Themes** — Cycle between **Midnight Ocean**, **Deep Teal**, and **Luna** anytime with `t`.
- **Reliable & Clean** — Zero background busy loops, graceful alternate-screen restoration on exit or `Ctrl+C`, and automatic subprocess cleanup when stopping audio.

## Themes & Previews

Press `t` anywhere (outside the sound path editor) to switch themes live, or launch directly with `--theme`.

| Theme | Flag | Background | Surface | Primary | Accent | Secondary |
| --- | --- | --- | --- | --- | --- | --- |
| **Midnight Ocean** *(default)* | `--theme midnight` | `#011C40` | `#023859` | `#A7EBF2` | `#54ACBF` | `#26658C` |
| **Deep Teal** *(dark)* | `--theme teal` | `#111827` | `#1F2937` | `#F8FAFC` | `#2DD4BF` | `#0D9488` |
| **Luna** *(light)* | `--theme luna` | `#F2FAFC` | `#A7EBF2` | `#011C40` | `#54ACBF` | `#26658C` |

### Clock — Midnight Ocean

<p align="center">
  <img src="assets/preview-clock.svg" alt="uclock clock mode in Midnight Ocean theme" width="682" />
</p>

### Study Timer — Deep Teal

<p align="center">
  <img src="assets/preview-timer.svg" alt="uclock study timer in Deep Teal theme" width="682" />
</p>

### Alarm — Luna (Light)

<p align="center">
  <img src="assets/preview-alarm.svg" alt="uclock alarm mode in Luna light theme" width="682" />
</p>

## Installation

### Prerequisites

- **Go** `1.21+` (tested with Go `1.27.5`)
- Optional system audio player for custom sounds (automatically detected by extension):
  - `pw-play` (PipeWire) · `paplay` (PulseAudio) · `ffplay` · `mpv` · `aplay` · `ogg123`

### Build from Source

```bash
git clone https://github.com/<your-username>/uclock.git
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
./uclock --duration 45                          # Start timer at 45 minutes
./uclock --sound /path/to/chime.oga             # Custom timer sound
./uclock --alarm 07:30                          # Arm an alarm on startup
./uclock --alarm-sound /path/to/alarm.mp3       # Custom alarm sound
./uclock --no-bell                              # Disable fallback terminal bell
```

### Environment Variables

CLI flags take precedence over environment variables.

| Variable | Description |
| --- | --- |
| `UCLOCK_THEME` | Default theme: `midnight`, `teal`, or `luna` |
| `UCLOCK_DURATION` | Default study timer length in minutes (`1–999`) |
| `UCLOCK_SOUND` | Default custom audio file path for the timer |
| `UCLOCK_ALARM_SOUND` | Default custom audio file path for the alarm |
| `UCLOCK_BELL` | `off`, `0`, or `false` disables the fallback terminal bell |
| `NO_COLOR` | Disables ANSI colors while keeping UTF-8 glyphs |

## Keyboard Shortcuts

| Screen | Controls |
| --- | --- |
| **Main Menu** | `1–4` select · `↑`/`↓` or `j`/`k` move · `Enter` open · `t` cycle theme · `Esc` / `q` quit |
| **Clock** | `Esc` back · `t` cycle theme · `q` quit |
| **Study Timer** | `Space` start/pause/restart · `d` set duration · `s` custom sound · `r` reset · `Esc` back · `t` cycle theme · `q` quit |
| **Alarm** | `Space` arm/disarm · `e` set time · `s` custom sound · `z` snooze 5m (when ringing) · `Esc` back · `t` cycle theme · `q` quit |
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
│   └── preview-timer.svg
├── internal/
│   ├── alarm/                    # Wall-clock alarm state machine & tests
│   ├── app/                      # Root Bubble Tea model, flags, & tests
│   ├── clock/                    # Local time snapshots & second alignment
│   ├── sound/                    # Audio validation, player lookup, & tests
│   ├── timer/                    # Drift-free study countdown timer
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
