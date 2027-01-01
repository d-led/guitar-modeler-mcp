#!/usr/bin/env bash
# Fetch the small language model the opt-in chat test hears.
#
# `smol/` runs SmolLM2-135M-Instruct (Apache-2.0) in Go, so the chat's tests can
# hear sentences a real language model wrote in proper English. Those tests skip
# unless CHAT_LLM_DIR points at a directory holding config.json, tokenizer.json
# and model.safetensors; this script fills it.
#
# The three files are pinned to one revision of the model and fetched once: a
# file already there with the right size (and checksum, where the model pins
# one) is kept, so running the script again downloads nothing.
#
# Usage:
#   scripts/build-chat-llm.sh
#   CHAT_LLM_DIR=/some/dir scripts/build-chat-llm.sh   # somewhere else
set -euo pipefail

MODEL="HuggingFaceTB/SmolLM2-135M-Instruct"
REVISION="12fd25f77366fa6b3b4b768ec3050bf629380bac"
MODEL_SHA256="5af571cbf074e6d21a03528d2330792e532ca608f24ac70a143f6b369968ab8c"
BASE="https://huggingface.co/${MODEL}/resolve/${REVISION}"

# The cache directory the tests default to is the one Go's os.UserCacheDir()
# names on this platform.
cache_dir() {
  if [[ "$(uname -s)" == "Darwin" ]]; then
    echo "${HOME}/Library/Caches"
  else
    echo "${XDG_CACHE_HOME:-${HOME}/.cache}"
  fi
}

DIR="${CHAT_LLM_DIR:-$(cache_dir)/guitar-modeler-mcp/llm/smollm2-135m-instruct}"

file_size() { wc -c < "$1" | tr -d ' '; }

file_sha256() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

# fetch <name> <bytes> [sha256]
fetch() {
  local name="$1" bytes="$2" sha="${3:-}"
  local path="${DIR}/${name}"

  if [[ -f "$path" && "$(file_size "$path")" == "$bytes" ]]; then
    echo "have ${name}"
    return 0
  fi

  echo "fetching ${name}"
  curl -fsSL --retry 3 --retry-delay 2 -o "${path}.part" "${BASE}/${name}"
  if [[ -n "$sha" && "$(file_sha256 "${path}.part")" != "$sha" ]]; then
    echo "error: ${name} does not match the pinned checksum" >&2
    rm -f "${path}.part"
    exit 1
  fi
  mv "${path}.part" "$path"
}

mkdir -p "$DIR"
fetch config.json 861
fetch tokenizer.json 2104556
fetch model.safetensors 269060552 "$MODEL_SHA256"

echo "model ready in ${DIR}"
echo "run the tests with: CHAT_LLM_DIR=${DIR} go test ./...   # in smol/"
