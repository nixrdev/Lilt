#!/usr/bin/env bash
# Run from a graphical login with a microphone and keyboard available.
set -euo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
go test ./...
go build -o lilt ./cmd/lilt

dir=$(mktemp -d)
wav="$dir/speech.wav"
trap 'rm -rf -- "$dir"' EXIT
echo "Speak a short sentence during the next three seconds."
arecord -q -D "${LILT_ALSA_DEVICE:-default}" -f S16_LE -r 16000 -c 1 -t wav -d 3 "$wav"
result=$(./lilt --transcribe "$wav")
if [[ -z $result ]]; then
    echo "TinyASR detected no speech. Check the microphone and try again." >&2
    exit 1
fi
printf 'Recognized %s\n' "$result"

# Exercise the same evdev startup checks as a normal launch.
status=0
timeout 5 ./lilt || status=$?
if [[ $status != 124 ]]; then
    echo "Lilt exited during the startup check (status $status)." >&2
    exit 1
fi
echo "Run ./lilt and hold Ctrl+Alt to print live transcripts."
