#!/usr/bin/env bash
# One command for the whole local check: the test suite plus the lint suite,
# which is what CI's checks job runs. Pass --no-lint to run only the tests.
#
# Usage: scripts/test.sh            # tests, then lint
#        scripts/test.sh --no-lint  # tests only
set -euo pipefail

cd "$(dirname "$0")/.."

go test ./...

if [[ "${1:-}" == "--no-lint" ]]; then
  exit 0
fi
bash scripts/lint.sh
