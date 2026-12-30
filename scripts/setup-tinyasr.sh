#!/usr/bin/env bash
# Build the native TinyASR runtime and install its English and VAD models.
set -euo pipefail
dest=${LILT_TINYASR_DIR:-"$HOME/.local/share/lilt/tinyasr"}
dest=$(realpath -m -- "$dest")
source_rev=c2e03f26442ab2e4b9e14c3919a85eede2f86d84
model_rev=0b8ad96c026b90e3d47e20fa2b3d7b0c87a68239
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT

git init -q "$work/src"
git -C "$work/src" remote add origin https://github.com/dkaraush/tinyasr.git
git -C "$work/src" fetch -q --depth=1 --filter=blob:none origin "$source_rev"
git -C "$work/src" checkout -q FETCH_HEAD -- Cargo.toml src LICENSE
cargo rustc --target-dir "$work/target" --offline --release --features c-api --crate-type cdylib --manifest-path "$work/src/Cargo.toml"

cd "$work"
for model in en-ru-uk.tzf silero_vad.onnx; do
    curl --fail --location --silent --show-error --retry 2 --output "$model.gz" \
        "https://huggingface.co/TelegramMessenger/TinyASR/resolve/$model_rev/models/$model.gz"
done
sha256sum -c <<'SUMS'
5215d4e6c90b9c119f1267862d83833ba5b6ea9c28c5df4ebefe4265e26f2f53  en-ru-uk.tzf.gz
4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13  silero_vad.onnx.gz
SUMS
gzip -d en-ru-uk.tzf.gz silero_vad.onnx.gz
install -d "$dest"
install -m 644 en-ru-uk.tzf silero_vad.onnx src/LICENSE "$dest/"
install -m 755 target/release/libtinyasr.so "$dest/libtinyasr.so"
echo "TinyASR installed in $dest"
