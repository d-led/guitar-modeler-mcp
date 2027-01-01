#!/usr/bin/env bash
# One command for the whole local check: the fast test suite, the chat's opt-in
# test with a local language model, then the lint suite. Pass --no-lint to run
# only the tests.
#
# Usage: scripts/test.sh            # tests, the language model test, then lint
#        scripts/test.sh --no-lint  # tests only
#
# The language model test lives in smol/ and runs after the fast suite because it
# loads 262 MB of weights. The weights are fetched once into the cache directory;
# CHAT_LLM_DIR puts them somewhere else.
set -euo pipefail

cd "$(dirname "$0")/.."

go test ./...

if [[ -z "${CHAT_LLM_DIR:-}" ]]; then
  if [[ "$(uname -s)" == "Darwin" ]]; then
    CHAT_LLM_DIR="${HOME}/Library/Caches"
  else
    CHAT_LLM_DIR="${XDG_CACHE_HOME:-${HOME}/.cache}"
  fi
  CHAT_LLM_DIR="${CHAT_LLM_DIR}/guitar-modeler-mcp/llm/smollm2-135m-instruct"
fi
(cd smol && CHAT_LLM_DIR="${CHAT_LLM_DIR}" go test ./...)

if [[ "${1:-}" == "--no-lint" ]]; then
  exit 0
fi
bash scripts/lint.sh
