package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/nixrdev/Lilt/internal/audio"
	"github.com/nixrdev/Lilt/internal/hotkey"
	"github.com/nixrdev/Lilt/internal/stt"
	"github.com/nixrdev/Lilt/internal/tray"
)

func main() {
	wav := flag.String("transcribe", "", "print the transcript of a 16 kHz mono PCM WAV and exit")
	flag.Parse()
	if err := run(*wav); err != nil {
		log.Fatal(err)
	}
}

func run(wav string) error {
	model, err := stt.Open()
	if err != nil {
		return err
	}
	defer model.Close()
	if wav != "" {
		text, err := model.Transcribe(wav)
		if err == nil {
			fmt.Println(text)
		}
		return err
	}

	// arecord may recreate its output file. Keep it inside a 0700 directory.
	dir, err := os.MkdirTemp("", "lilt-dictation-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "speech.wav")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	status := tray.New()
	status.Idle()
	go status.Run(stop)
	recorder := audio.NewRecorder(os.Getenv("LILT_ALSA_DEVICE"))

	holds := make(chan hotkey.Hold)
	listenerDone := make(chan error, 1)
	go func() { listenerDone <- hotkey.Listen(ctx, os.Getenv("LILT_DEVICE"), holds) }()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-listenerDone:
			return err
		case released := <-holds:
			if err := dictate(ctx, released, path, recorder, model, status); err != nil && ctx.Err() == nil {
				log.Print(err)
				status.Error(err.Error())
			}
		}
	}
}

func dictate(ctx context.Context, released hotkey.Hold, path string, recorder *audio.Recorder, model *stt.TinyASR, status *tray.Tray) error {
	defer func() {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			log.Printf("[audio] Remove recording: %v", err)
		}
	}()
	status.Recording()
	if err := recorder.Record(ctx, released, path); err != nil {
		return fmt.Errorf("Recording stopped: %w", err)
	}
	status.Transcribing()
	text, err := model.Transcribe(path)
	if err != nil {
		return fmt.Errorf("Transcription failed: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if text != "" {
		fmt.Println(text)
	}
	status.Idle()
	return nil
}
