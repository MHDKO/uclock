// Command uclock is a minimalist terminal clock and study timer.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"uclock/internal/app"
	"uclock/internal/todo"
	"uclock/internal/ui"
)

// version can be overridden at build time:
//
//	go build -ldflags "-X main.version=1.2.3" -o uclock .
var version = "1.0.0"

func main() {
	os.Exit(run(os.Args[1:]))
}

// run keeps main tiny and returns the process exit code: 0 on success, 2 for
// bad usage and 1 when the terminal UI cannot be started.
func run(args []string) int {
	opts, err := app.ParseOptions(args, os.Getenv, os.Stdout)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "uclock: %v\nRun 'uclock --help' for usage.\n", err)
		return 2
	}
	if opts.Version {
		fmt.Printf("uclock %s\n", version)
		return 0
	}

	// Detect what the terminal can display before any style is built. Lip
	// Gloss then degrades the theme's hex colours to the detected profile and
	// drops colours entirely when NO_COLOR is set or the terminal has none.
	caps := ui.DetectCaps(os.Stdout, os.Getenv)
	lipgloss.SetColorProfile(caps.Profile)

	model := app.New(app.Config{
		Theme:       opts.Theme,
		Duration:    opts.Duration,
		Sessions:    opts.Sessions,
		Bell:        opts.Bell,
		Sound:       opts.Sound,
		AlarmSound:  opts.AlarmSound,
		AlarmSet:    opts.AlarmSet,
		AlarmHour:   opts.AlarmHour,
		AlarmMinute: opts.AlarmMinute,
		TodoPath:    todo.DefaultStorePath(),
		Caps:        caps,
		Version:     version,
	})
	defer model.StopSound()

	// The alternate screen gives a clean canvas and Bubble Tea restores the
	// previous terminal contents and cursor on exit, including on Ctrl+C.
	p := tea.NewProgram(model, tea.WithAltScreen(), tea.WithFPS(30))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "uclock: %v\n", err)
		return 1
	}
	return 0
}
