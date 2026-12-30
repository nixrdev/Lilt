package audio

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"
)

type Recorder struct{ device string }

func NewRecorder(device string) *Recorder {
	if device == "" {
		device = "default"
	}
	return &Recorder{device: device}
}

// Record writes to a path in the daemon's private temporary directory.
func (r *Recorder) Record(ctx context.Context, released <-chan struct{}, path string) error {
	// Bound the size of the in-memory WAV decoded by TinyASR.
	recording, stop := context.WithCancel(ctx)
	defer stop()
	cmd := exec.CommandContext(recording, "arecord", "-q", "-D", r.device, "-f", "S16_LE",
		"-r", "16000", "-c", "1", "-t", "wav", "-d", "300", path)
	cmd.Stderr = os.Stderr
	// Let arecord finalize the WAV header before Wait returns.
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = time.Second
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("arecord: %w", err)
		}
	case <-released:
		// On release, WaitDelay bounds the time arecord has to finalize its WAV.
		stop()
		<-done
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if time.Since(start) < 500*time.Millisecond {
		return errors.New("hold Ctrl+Alt for at least half a second")
	}
	return validateWav(path)
}

func validateWav(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.Size() <= 44 {
		return errors.New("no audio captured")
	}
	return nil
}
