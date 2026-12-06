#!/usr/bin/env bash
# Download two open-licensed guitar samples into a gitignored folder, estimate
# the analysis cost, then analyse each one. The audio is never committed: it
# stays under .audio-samples/ and carries an attribution file.
set -euo pipefail
cd "$(dirname "$0")/.."

dir="${AUDIO_SAMPLES_DIR:-.audio-samples}"
max_seconds="${AUDIO_MAX_SECONDS:-60}"
mkdir -p "$dir"

download() {
	local url="$1" name="$2"
	if [[ -f "$dir/$name" ]]; then
		return
	fi
	echo "downloading $name"
	curl -fsSL --retry 2 -o "$dir/$name.part" "$url"
	mv "$dir/$name.part" "$dir/$name"
}

download \
	"https://upload.wikimedia.org/wikipedia/commons/9/91/Electric_guitar_lick_in_the_style_of_Chuck_Berry.wav" \
	"chuck-berry-lick.wav"
download \
	"https://upload.wikimedia.org/wikipedia/commons/3/32/Shred.wav" \
	"shred.wav"
download \
	"https://upload.wikimedia.org/wikipedia/commons/f/fe/IbanezAS50_mastil_humbucker_esmuc.flac" \
	"ibanez-neck-humbucker.flac"
download \
	"https://upload.wikimedia.org/wikipedia/commons/b/b6/IbanezAS50_mig_singlesingle_esmuc.flac" \
	"ibanez-middle-single.flac"
download \
	"https://upload.wikimedia.org/wikipedia/commons/a/a1/IbanezAS50_pont_humbucker_esmuc.flac" \
	"ibanez-bridge-humbucker.flac"

cat >"$dir/ATTRIBUTION.txt" <<'EOF'
Samples downloaded by scripts/audio-samples.sh. They are not committed.

chuck-berry-lick.wav
  "Electric guitar lick in the style of Chuck Berry" by Include.aliment
  https://commons.wikimedia.org/wiki/File:Electric_guitar_lick_in_the_style_of_Chuck_Berry.wav
  CC BY-SA 4.0, 5.6 s

shred.wav
  "Shred" by Styroks
  https://commons.wikimedia.org/wiki/File:Shred.wav
  CC BY-SA 4.0, 13.7 s

The capture chain of both samples is unknown, so they are analysed without a
declared input kind. They are smoke tests for the analyser, not training data.

ibanez-*.flac
  Ibanez AS 50 improvisations by Escola Superior de Música de Catalunya
  https://commons.wikimedia.org/wiki/File:IbanezAS50_mastil_humbucker_esmuc.flac
  https://commons.wikimedia.org/wiki/File:IbanezAS50_mig_singlesingle_esmuc.flac
  https://commons.wikimedia.org/wiki/File:IbanezAS50_pont_humbucker_esmuc.flac
  CC BY-SA 4.0, 13-16 s, labelled neck / middle / bridge pickup

These are polyphonic improvisations, so pitch and pickup may stay unmeasured;
they exercise FLAC decoding and the analyser's refusal to guess.
EOF

bin="$dir/guitar-modeler-mcp"
echo "building analyzer"
go build -o "$bin" .

for sample in "$dir"/*.wav "$dir"/*.flac; do
	[[ -f "$sample" ]] || continue
	name="$(basename "$sample")"
	echo
	echo "== $name"
	echo "estimate:"
	"$bin" analyze "$sample" --estimate-only
	echo "analysis:"
	"$bin" analyze "$sample" --note "open-licensed sample, capture chain unknown" \
		--max-seconds "$max_seconds" >"$dir/$name.profile.json"

	if command -v python3 >/dev/null 2>&1; then
		python3 - "$dir/$name.profile.json" <<'PY'
import json
import sys

profile = json.load(open(sys.argv[1]))


def value(section, key):
    entry = section.get(key) or {}
    if not entry.get("confidence"):
        return "-"
    return f"{entry['value']:.3g}"


instrument = profile["instrument"]
pickup = profile["pickup"]
print(
    f"  class={instrument['class']}"
    f" f0={value(instrument, 'f0_median_hz')} Hz"
    f" pickup={pickup['position']}"
    f" rho={value(pickup, 'ratio')}"
    f" richness={value(profile['gain'], 'harmonic_richness_db')} dB"
    f" attack={value(profile['dynamics'], 'attack_ms')} ms"
    f" delay={value(profile['fx'], 'delay_ms')} ms"
    f" hum={value(pickup, 'hum_db')} dB"
    f" mic={value(profile['tone'], 'mic_distance_m')} m"
    f" width(l/m/h)={value(profile['stereo'], 'low_width_db')}"
    f"/{value(profile['stereo'], 'mid_width_db')}"
    f"/{value(profile['stereo'], 'high_width_db')} dB"
)
if profile.get("uncertain"):
    print("  uncertain:", ", ".join(profile["uncertain"]))
PY
	else
		echo "  wrote $dir/$name.profile.json"
	fi
done

echo
echo "profiles: $dir/*.profile.json"
