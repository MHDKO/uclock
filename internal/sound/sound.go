// Package sound validates custom audio file paths and plays them using
// available system audio tools, falling back to the terminal bell when no
// player is installed or playback fails.
package sound

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// ErrNoPlayer is returned when a custom sound file is requested but no
// compatible system audio player is available.
var ErrNoPlayer = errors.New("no system audio player found")

// ValidatePath normalises and checks a user-supplied audio file path.
// An empty string (after trimming) returns "", nil to select the default bell.
func ValidatePath(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			s = strings.TrimSpace(s[1 : len(s)-1])
		}
	}
	if s == "" {
		return "", nil
	}

	if s == "~" || strings.HasPrefix(s, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", errors.New("cannot expand home directory")
		}
		if s == "~" {
			s = home
		} else {
			s = filepath.Join(home, s[2:])
		}
	}

	info, err := os.Stat(s)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("file not found")
		}
		return "", errors.New("cannot access file")
	}
	if info.IsDir() {
		return "", errors.New("path is a directory")
	}
	return s, nil
}

// Label returns a short display label for a sound path.
func Label(path string) string {
	if strings.TrimSpace(path) == "" {
		return "BELL"
	}
	return filepath.Base(path)
}

// ResolvePlayer picks the first available system audio player appropriate for
// path's file extension.
func ResolvePlayer(path string, lookPath func(string) (string, error)) (bin string, args []string, ok bool) {
	if lookPath == nil {
		lookPath = exec.LookPath
	}
	ext := strings.ToLower(filepath.Ext(path))

	var candidates []string
	switch ext {
	case ".mp3", ".m4a", ".aac", ".opus", ".webm", ".wma":
		candidates = []string{"ffplay", "mpv", "pw-play", "paplay"}
	case ".ogg", ".oga":
		candidates = []string{"pw-play", "paplay", "ffplay", "mpv", "ogg123"}
	case ".wav":
		candidates = []string{"pw-play", "paplay", "aplay", "ffplay", "mpv"}
	default:
		candidates = []string{"pw-play", "paplay", "ffplay", "mpv"}
	}

	for _, name := range candidates {
		resolved, err := lookPath(name)
		if err != nil || resolved == "" {
			continue
		}
		return resolved, playerArgs(name, path), true
	}
	return "", nil, false
}

func playerArgs(name, path string) []string {
	switch name {
	case "ffplay":
		return []string{"-nodisp", "-autoexit", "-loglevel", "quiet", path}
	case "mpv":
		return []string{"--no-video", "--really-quiet", path}
	case "aplay", "ogg123":
		return []string{"-q", path}
	default: // pw-play, paplay
		return []string{path}
	}
}

// Option customises a Player.
type Option func(*Player)

// WithBellOut sets the writer used for the terminal bell character.
func WithBellOut(w io.Writer) Option {
	return func(p *Player) {
		p.bellOut = w
	}
}

// WithBellEnabled controls whether the fallback terminal bell is emitted.
func WithBellEnabled(enabled bool) Option {
	return func(p *Player) {
		p.bellEnabled = enabled
	}
}

// WithLookPath overrides exec.LookPath (useful in tests).
func WithLookPath(fn func(string) (string, error)) Option {
	return func(p *Player) {
		if fn != nil {
			p.lookPath = fn
		}
	}
}

// WithRunCmd overrides audio subprocess execution (useful in tests).
func WithRunCmd(fn func(ctx context.Context, bin string, args []string) error) Option {
	return func(p *Player) {
		if fn != nil {
			p.runCmd = fn
		}
	}
}

// Player plays custom sound files or falls back to the terminal bell.
// It is safe for concurrent use.
type Player struct {
	mu          sync.Mutex
	bellOut     io.Writer
	bellEnabled bool
	lookPath    func(string) (string, error)
	runCmd      func(ctx context.Context, bin string, args []string) error
	cancel      context.CancelFunc
	playSeq     uint64
}

// NewPlayer builds a Player with sensible defaults.
func NewPlayer(opts ...Option) *Player {
	p := &Player{
		bellOut:     os.Stdout,
		bellEnabled: true,
		lookPath:    exec.LookPath,
		runCmd:      defaultRunCmd,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

func defaultRunCmd(ctx context.Context, bin string, args []string) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Stdin = nil
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	return cmd.Run()
}

// Play stops any currently playing sound, then plays path or rings the bell
// when path is empty. If no player is found or playback fails, the bell is
// rung as a fallback and the error is returned.
func (p *Player) Play(path string) error {
	p.Stop()

	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		p.ringBell()
		return nil
	}

	bin, args, ok := ResolvePlayer(trimmed, p.lookPath)
	if !ok {
		p.ringBell()
		return ErrNoPlayer
	}

	ctx, cancel := context.WithCancel(context.Background())
	p.mu.Lock()
	p.playSeq++
	seq := p.playSeq
	p.cancel = cancel
	p.mu.Unlock()

	err := p.runCmd(ctx, bin, args)
	canceled := ctx.Err() != nil

	p.mu.Lock()
	if p.playSeq == seq {
		p.cancel = nil
	}
	p.mu.Unlock()
	cancel()

	if err != nil {
		if canceled {
			return nil
		}
		p.ringBell()
		return err
	}
	return nil
}

// Stop cancels any currently playing sound.
func (p *Player) Stop() {
	p.mu.Lock()
	cancel := p.cancel
	p.cancel = nil
	p.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (p *Player) ringBell() {
	p.mu.Lock()
	enabled := p.bellEnabled
	out := p.bellOut
	p.mu.Unlock()
	if enabled && out != nil {
		_, _ = io.WriteString(out, "\a")
	}
}
