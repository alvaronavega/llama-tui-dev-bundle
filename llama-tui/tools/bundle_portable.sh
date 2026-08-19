#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="$ROOT_DIR/dist/llama-tui-portable"

echo "[bundle] preparing portable bundle directory at $DIST_DIR"
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR/bin"
mkdir -p "$DIST_DIR/tools"

echo "[bundle] building llama-tui binary"
go build -o "$DIST_DIR/llama-tui" ./cmd

echo "[bundle] copying llama.cpp binaries"
if [[ -f "$ROOT_DIR/third_party/llama.cpp/llama-server" ]]; then
  cp "$ROOT_DIR/third_party/llama.cpp/llama-server" "$DIST_DIR/bin/"
fi
if [[ -f "$ROOT_DIR/third_party/llama.cpp/llama-cli" ]]; then
  cp "$ROOT_DIR/third_party/llama.cpp/llama-cli" "$DIST_DIR/bin/"
fi
# Copy DLLs or .so if present
for libfile in llama.dll ggml.dll ggml-base.dll ggml-cpu.dll; do
  if [[ -f "$ROOT_DIR/third_party/llama.cpp/$libfile" ]]; then
    cp "$ROOT_DIR/third_party/llama.cpp/$libfile" "$DIST_DIR/bin/"
  fi
done

echo "[bundle] copying helper scripts and docs"
cp "$ROOT_DIR/tools/env.cmd" "$DIST_DIR/tools/" || true
cp "$ROOT_DIR/tools/env.sh" "$DIST_DIR/tools/" || true
cp "$ROOT_DIR/README.md" "$DIST_DIR/"

echo "[bundle] portable bundle created successfully at $DIST_DIR"
