# Lilt

Lilt is a local push-to-talk transcriber for Linux. Run it in a terminal, hold **Ctrl+Alt**, speak in English, and release either modifier. The daemon prints the finished sentence to stdout. Its pipeline ends there.

## Run

Install Go 1.25 or newer and ALSA’s `arecord` (`alsa-utils`). First-time model setup also needs stable Rust, Cargo, Git, curl, gzip, and sha256sum.

```bash
bash scripts/setup-tinyasr.sh
go build -o lilt ./cmd/lilt
./lilt
```

Setup installs the TinyASR library, English-capable model, and voice activity detector. Subsequent launches use the local files offline. Each hold captures up to five minutes of mono audio into a private temporary directory. Lilt deletes the WAV after processing. The system tray shows recording status and provides a Quit action.

To transcribe an existing 16 kHz mono signed 16-bit PCM WAV:

```bash
./lilt --transcribe recording.wav
```

## Devices and permissions

The process running Lilt needs read access to its keyboard under `/dev/input`. If the keyboard belongs to the `input` group, add your account once with `sudo usermod -aG input "$USER"`. Check `id -nG` in the terminal that launches Lilt after logging back in. If your desktop inherited old groups from a persistent systemd user manager, a reboot refreshes them. On systems with util-linux newgrp, `newgrp input -c './lilt'` activates the group for one launch.

| Variable | Default |
|---|---|
| `LILT_DEVICE` | Auto-detected evdev keyboard. Set to a device path to select another keyboard. |
| `LILT_ALSA_DEVICE` | `default`. Use `arecord -L` to list capture choices. |
| `LILT_TINYASR_DIR` | `~/.local/share/lilt/tinyasr`. Set for both setup and daemon when using another directory. |
| `LILT_MODEL` | `en-ru-uk.tzf` in the TinyASR directory. An override must support English. |

## Tests

`go test ./...` runs the hardware-independent suite. Run `bash scripts/test.sh` from a Linux graphical session to build Lilt, record three seconds from your microphone, transcribe that clip, and check daemon startup.

## Optional user service

Install the binary at `/usr/local/bin/lilt`, copy `deploy/lilt.service` to `~/.config/systemd/user/`, then run `systemctl --user daemon-reload` and `systemctl --user enable --now lilt.service`. Under systemd, stdout goes to the user journal, including transcript text. View it with `journalctl --user -u lilt -f`.
