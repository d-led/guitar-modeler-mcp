#!/usr/bin/env bash
# Download the EGFxSet corpus (CC-BY-4.0) into a gitignored folder so
# internal/audio can be checked against real pedals instead of our own takes.
#
#   scripts/audio-corpus.sh RAT Clean
#   EGFXSET_DIR=.audio-samples/egfxset go test ./internal/audio/ -run Corpus
#
# The audio is never committed. Each effect is ~450 MB, so only the ones named
# are fetched; with no arguments nothing is downloaded and the folder is left
# as it is.
set -euo pipefail
cd "$(dirname "$0")/.."

dir="${EGFXSET_DIR:-.audio-samples/egfxset}"
record="7044411"
base="https://zenodo.org/records/$record/files"
mkdir -p "$dir"

fetch() {
	local url="$1" name="$2"
	if [[ -s "$dir/$name" ]]; then
		return
	fi
	echo "downloading $name"
	curl -fsSL --retry 2 -o "$dir/$name.part" "$url"
	mv "$dir/$name.part" "$dir/$name"
}

fetch "$base/egfxset_metadata.csv" "egfxset_metadata.csv"

for effect in "$@"; do
	fetch "$base/$effect.zip" "$effect.zip"
	if [[ ! -d "$dir/$effect" ]]; then
		echo "extracting $effect"
		unzip -q -o "$dir/$effect.zip" -d "$dir"
	fi
done

cat >"$dir/ATTRIBUTION.txt" <<'EOF'
EGFxSet — Roman, Pedroza & Meza, ISMIR 2022. Licensed CC-BY-4.0.
Recordings: https://egfxset.github.io/ · Data: https://zenodo.org/records/7044411
Downloaded by scripts/audio-corpus.sh. The audio is not committed to this
repository; it is analysis input only.
EOF

cat >"$dir/README.txt" <<'EOF'
Every note of a standard-tuning Stratocaster through real effect hardware.
Layout: <Effect>/<Pickup>/<string>-<fret>.wav, 48 kHz 24-bit mono, 5 s.
String 1 is the high E. egfxset_metadata.csv holds the knob settings.
EOF
