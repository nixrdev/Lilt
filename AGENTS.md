<!-- SPECKIT START -->
For additional context about technologies to be used, project structure,
shell commands, and other important information, read the current plan
<!-- SPECKIT END -->

# AGENTS.md — Lilt

## Build and test

```bash
go build -o lilt ./cmd/lilt
go test ./...
bash scripts/test.sh
```

The unit suite runs without hardware or model files. The integration script needs a graphical Linux session, a readable keyboard, a microphone, and installed TinyASR assets. The standalone WAV diagnostic is `./lilt --transcribe recording.wav`.

## Dictation pipeline

- `cmd/lilt` owns the resident TinyASR model and processes one push-to-talk recording at a time.
- `internal/hotkey` reads Linux evdev events. Holding Ctrl+Alt starts a recording. Releasing either modifier ends the hold.
- `internal/audio` captures 16 kHz mono PCM with ALSA’s `arecord`. Each recording owns a temporary WAV until transcription finishes.
- `internal/stt` loads the English decoder locally and assembles words and punctuation from TinyASR.
- The pipeline ends when the daemon prints the recognized sentence to stdout.
- `internal/tray` displays recording and transcription status and provides Quit.

## Runtime

Use `bash scripts/setup-tinyasr.sh` to install the native library, model, and VAD. Select a keyboard with `LILT_DEVICE`, a microphone with `LILT_ALSA_DEVICE`, and alternate ASR assets with `LILT_TINYASR_DIR` or `LILT_MODEL`. See README.md for defaults and installation of the graphical systemd user unit in `deploy/lilt.service`.
