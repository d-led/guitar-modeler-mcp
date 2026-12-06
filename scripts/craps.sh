#!/usr/bin/env bash
# CRAP report (complexity × coverage) for every Go function, using go-crap.
#
#   scripts/craps.sh                 # report the worst offenders, exit 0
#   scripts/craps.sh --gate          # exit 1 when any function exceeds the threshold
#   scripts/craps.sh --top 20        # show the 20 worst (default 15)
#   scripts/craps.sh --threshold 10  # threshold (default 10, or $CRAP_THRESHOLD)
#
# The threshold is the ub-mode goal: every function under CRAP 10. The gate is
# opt-in because the repository already carries debt above it; use the report
# to pick the next function to split or test.
#
# Duplication is checked by scripts/lint.sh with jscpd (see .jscpd.json).
set -euo pipefail
cd "$(dirname "$0")/.."

threshold="${CRAP_THRESHOLD:-10}"
top=15
gate=0
while [[ $# -gt 0 ]]; do
	case "$1" in
	--gate)
		gate=1
		;;
	--top)
		top="$2"
		shift
		;;
	--threshold)
		threshold="$2"
		shift
		;;
	-h | --help)
		sed -n '2,13p' "$0"
		exit 0
		;;
	*)
		echo "unknown argument: $1" >&2
		exit 2
		;;
	esac
	shift
done

if ! command -v go-crap >/dev/null 2>&1; then
	echo "installing go-crap…"
	go install github.com/padiazg/go-crap@v0.5.1
	export PATH="$(go env GOPATH)/bin:$PATH"
fi

args=(scan ./... --threshold "$threshold" --top "$top" --format table --no-progress --exclude '\.pb\.go$')
if ((gate)); then
	args+=(--fail-above)
fi
go-crap "${args[@]}"
