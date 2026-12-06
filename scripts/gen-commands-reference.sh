#!/usr/bin/env bash
# Regenerate docs/commands_reference.md from the Cobra command tree and the
# tools the MCP server registers, and refresh the command map in README.md.
#
# Usage: bash scripts/gen-commands-reference.sh
set -euo pipefail

cd "$(dirname "$0")/.."

go run ./scripts/gendocs

echo "wrote docs/commands_reference.md and the README command map"
