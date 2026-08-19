#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
GO_ROOT="$ROOT_DIR/go"

export GOROOT="$GO_ROOT"
export PATH="$GO_ROOT/bin:$PATH"

echo "[env] GOROOT=$GOROOT"
echo "[env] PATH updated for portable Go toolchain"
