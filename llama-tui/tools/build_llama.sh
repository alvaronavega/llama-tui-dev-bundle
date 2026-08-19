#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LLAMA_DIR="$ROOT_DIR/third_party/llama.cpp"

if [[ ! -d "$LLAMA_DIR" ]]; then
  echo "[build] llama.cpp not found. Run: ./tools/fetch_llama.sh" >&2
  exit 1
fi

echo "[build] building llama.cpp in $LLAMA_DIR"

# Build default targets (llama-cli / llama-server etc. depend on repo version)
# Using release flags when available. make is the primary build system in llama.cpp.
(cd "$LLAMA_DIR" && make -j"$(nproc)")

echo "[build] done"
