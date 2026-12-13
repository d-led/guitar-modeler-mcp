#!/usr/bin/env bash
# Build the non-default chat binary and put its encoder on disk.
#
# `go build .` builds the light chat; the smarter one is its own module with a
# ~90 MB transformer behind it. This script builds it into dist/, then asks the
# binary to fetch and convert the model, so the first sentence a person says does
# not wait for a download.
#
# Usage:
#   scripts/build-smarter.sh              # build + encoder ready to chat offline
#   scripts/build-smarter.sh --no-model   # build only, leave the download to the first run
#
# Both steps are idempotent: the binary is rebuilt only when the module changed,
# and -download reuses an encoder that is already converted. The encoder goes where
# the binary looks for it: GUITAR_MODELER_MODELS, else the user's cache directory
# (~/Library/Caches/guitar-modeler-mcp/models on macOS, ~/.cache/... on Linux).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BIN="${ROOT}/dist/guitar-modeler-smarter"

echo "building $BIN"
(cd "$ROOT/smarter" && go build -o "$BIN" .)

if [[ "${1:-}" == "--no-model" ]]; then
  exit 0
fi

echo "checking the encoder"
"$BIN" -download
echo "done: $BIN"
