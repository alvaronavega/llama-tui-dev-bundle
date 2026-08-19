#!/usr/bin/env bash
set -euo pipefail

# Clona/atualiza o repositório oficial do llama.cpp
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LLAMA_DIR="$ROOT_DIR/third_party/llama.cpp"

echo "[fetch] llama.cpp -> $LLAMA_DIR"

if [[ ! -d "$LLAMA_DIR/.git" ]]; then
  mkdir -p "$(dirname "$LLAMA_DIR")"
  git clone https://github.com/ggerganov/llama.cpp.git "$LLAMA_DIR"
else
  (cd "$LLAMA_DIR" && git pull --ff-only)
fi

echo "[fetch] done"
