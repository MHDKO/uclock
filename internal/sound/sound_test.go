package sound

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidatePath(t *testing.T) {
	dir := t.TempDir()
	audioFile := filepath.Join(dir, "chime.oga")
	if err := os.WriteFile(audioFile, []byte("fake"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{"empty", "", "", false},
		{"whitespace", "   ", "", false},
		{"valid file", audioFile, audioFile, false},
		{"double quoted", `"` + audioFile + `"`, audioFile, false},
		{"single quoted", `'` + audioFile + `'`, audioFile, false},
		{"directory", dir, "", true},
		{"missing file", filepath.Join(dir, "nope.wav"), "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidatePath(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ValidatePath(%q) expected error, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidatePath(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ValidatePath(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestLabel(t *testing.T) {
	if got := Label(""); got != "BELL" {
		t.Fatalf("Label(\"\") = %q, want BELL", got)
	}
	if got := Label("   "); got != "BELL" {
		t.Fatalf("Label(\"   \") = %q, want BELL", got)
	}
	if got := Label("/usr/share/sounds/bell.oga"); got != "bell.oga" {
		t.Fatalf("Label(path) = %q, want bell.oga", got)
	}
}

func TestResolvePlayerOrdering(t *testing.T) {
	allAvailable := func(name string) (string, error) {
		return "/usr/bin/" + name, nil
	}

	bin, args, ok := ResolvePlayer("alarm.mp3", allAvailable)
	if !ok || filepath.Base(bin) != "ffplay" || len(args) != 5 {
		t.Fatalf("mp3: got (%q, %v, %v), want ffplay", bin, args, ok)
	}

	bin, args, ok = ResolvePlayer("alarm.oga", allAvailable)
	if !ok || filepath.Base(bin) != "pw-play" || len(args) != 1 {
		t.Fatalf("oga: got (%q, %v, %v), want pw-play", bin, args, ok)
	}

	bin, args, ok = ResolvePlayer("alarm.wav", allAvailable)
	if !ok || filepath.Base(bin) != "pw-play" || len(args) != 1 {
		t.Fatalf("wav: got (%q, %v, %v), want pw-play", bin, args, ok)
	}

	onlyAplay := func(name string) (string, error) {
		if name == "aplay" {
			return "/usr/bin/aplay", nil
		}
		return "", errors.New("not found")
	}
	bin, args, ok = ResolvePlayer("alarm.wav", onlyAplay)
	if !ok || filepath.Base(bin) != "aplay" || args[0] != "-q" {
		t.Fatalf("wav aplay fallback: got (%q, %v, %v)", bin, args, ok)
	}

	none := func(string) (string, error) { return "", errors.New("not found") }
	if _, _, ok := ResolvePlayer("alarm.mp3", none); ok {
		t.Fatalf("expected ok=false when no player exists")
	}
}

func TestPlayerPlayAndFallback(t *testing.T) {
	var bellBuf bytes.Buffer
	p := NewPlayer(WithBellOut(&bellBuf), WithBellEnabled(true))
	if err := p.Play(""); err != nil {
		t.Fatalf("Play(\"\") returned error: %v", err)
	}
	if bellBuf.String() != "\a" {
		t.Fatalf("expected single bell, got %q", bellBuf.String())
	}

	// Missing player falls back to bell and returns ErrNoPlayer.
	bellBuf.Reset()
	noPlayer := NewPlayer(
		WithBellOut(&bellBuf),
		WithBellEnabled(true),
		WithLookPath(func(string) (string, error) { return "", errors.New("missing") }),
	)
	if err := noPlayer.Play("/tmp/sound.mp3"); !errors.Is(err, ErrNoPlayer) {
		t.Fatalf("expected ErrNoPlayer, got %v", err)
	}
	if bellBuf.String() != "\a" {
		t.Fatalf("expected fallback bell on ErrNoPlayer, got %q", bellBuf.String())
	}

	// Playback error falls back to bell and propagates error.
	bellBuf.Reset()
	boom := errors.New("decode failed")
	failPlayer := NewPlayer(
		WithBellOut(&bellBuf),
		WithBellEnabled(true),
		WithLookPath(func(name string) (string, error) { return "/usr/bin/" + name, nil }),
		WithRunCmd(func(context.Context, string, []string) error { return boom }),
	)
	if err := failPlayer.Play("/tmp/sound.oga"); !errors.Is(err, boom) {
		t.Fatalf("expected boom error, got %v", err)
	}
	if bellBuf.String() != "\a" {
		t.Fatalf("expected fallback bell on playback error, got %q", bellBuf.String())
	}

	// Successful custom sound does not ring bell.
	bellBuf.Reset()
	var gotBin string
	okPlayer := NewPlayer(
		WithBellOut(&bellBuf),
		WithBellEnabled(true),
		WithLookPath(func(name string) (string, error) { return "/usr/bin/" + name, nil }),
		WithRunCmd(func(_ context.Context, bin string, _ []string) error {
			gotBin = bin
			return nil
		}),
	)
	if err := okPlayer.Play("/tmp/sound.oga"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(gotBin, "pw-play") {
		t.Fatalf("expected pw-play, got %q", gotBin)
	}
	if bellBuf.Len() != 0 {
		t.Fatalf("expected no bell when custom sound succeeds")
	}
}

func TestPlayerStopCancels(t *testing.T) {
	started := make(chan struct{})
	done := make(chan error, 1)
	var bellBuf bytes.Buffer

	p := NewPlayer(
		WithBellOut(&bellBuf),
		WithBellEnabled(true),
		WithLookPath(func(name string) (string, error) { return "/usr/bin/" + name, nil }),
		WithRunCmd(func(ctx context.Context, _ string, _ []string) error {
			close(started)
			<-ctx.Done()
			return ctx.Err()
		}),
	)

	go func() {
		done <- p.Play("/tmp/long.oga")
	}()

	<-started
	p.Stop()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("expected nil on Stop(), got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Play did not stop promptly after Stop()")
	}
	if bellBuf.Len() != 0 {
		t.Fatalf("expected no bell on cancellation")
	}
}
