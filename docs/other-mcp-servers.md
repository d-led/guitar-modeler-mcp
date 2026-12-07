# Working with other MCP servers

This tool measures a take, designs a preset and moves presets between the devices
it supports. Some jobs around that loop belong to other MCP servers. This page
records which ones were actually tried, what they returned on our own sample
files, and where each one fits — so the handoff in the
[agent guide](https://github.com/d-led/guitar-modeler-mcp/blob/main/internal/docs/agent-guide.md)
rests on evidence rather than on a server's own description.

Probed 2026-12-07 on macOS, against `.audio-samples/ibanez-bridge-humbucker.flac`
and `.audio-samples/shred.wav`.

## Tried here, and what came back

### `mshark1/audio-mcp` — MIT, Python, `uvx audio-mcp`, no keys, runs locally

Started over stdio with `uvx` and answered in seconds. Its `audio_analyze` on the
Ibanez bridge-humbucker DI reported peak −4.79 dBFS, true peak −4.79 dBTP, RMS
−30.42 dBFS, LUFS −29.6, crest factor 25.62 dB, a −57 dBFS noise floor, a 1178 Hz
spectral centroid, an 85% rolloff at 1482 Hz and tempo 119 BPM, plus one issue
line: **"Almost no content above 13.0 kHz; could be a low-bitrate or upsampled
source."**

That issue line is the reason to run it before anything else: it says whether the
reference can support high-band measurements at all. `audio_view` wrote a
spectrogram PNG (396 KB) for a vision-capable model. `audio_compare` returned a
metric table with a `change` per field and a plain-language summary — run on a
file against itself it reported "No large differences in level, length,
brightness or band balance", i.e. a null test.

**Numbering trap, measured.** The same DI file through three analyzers:

| Quantity | Ours | `audio-mcp` | `audio-analyzer-rs` |
|---|---|---|---|
| spectral flatness | 0.00097 | 0.021 | 0.0267 |
| LUFS integrated | −29.60 | −29.6 | −26.6 |
| true peak | −4.79 dBTP | −4.79 dBTP | −4.8 dBTP |
| loudness range | 3.55 LU (EBU) | `lufs_momentary_max` −22.45 | LRA 3.6 LU |
| crest factor | not reported | 25.62 dB | 25.6 dB |
| centroid | not reported | 1178 Hz | 1030 Hz |
| usable bandwidth | 9.48 kHz | not reported | not reported |
| dynamics | `loudness_range_db` 19.39 | — | loudness range 33.3 dB |

Same-looking names, different definitions. Ours is the **power-domain**
flatness over 100 Hz–10 kHz; √0.00097 = 0.031, which lands in their
magnitude-domain range, so the gap is a convention (power vs magnitude, band
limits), not a disagreement about the sound. The loudness rows agree because
all three gate and weight the same way: our −29.60 LUFS, −4.79 dBTP and
3.55 LU land on `audio-mcp`'s −29.6 and on `audio-analyzer-rs`'s −4.8 dBTP and
3.6 LU. The one remaining 3 LU gap is **channel count**, not disagreement: the
file is mono, ours and `audio-mcp`'s count it as one channel, and
`audio-analyzer-rs`'s −26.6 is what the same content reads folded to two
identical channels — feeding our own tool the dual-mono copy gives −26.59.
`audio-mcp`'s momentary maximum and their crest factor are still not our
fields: re-measure the file with the tool whose vocabulary you will use.

**Fits:** the verdict on provenance — its "almost no content above 13.0 kHz"
line names a lossy or upsampled source, where ours only measures the edge
(`tone.usable_bandwidth_hz`, 15.2 kHz on a codec-capped 44.1 kHz lesson take) —
and the spectrogram for a model that can see one. Levels, loudness and the null
test are measured here now, so nothing about the tone itself needs this server.

### `JuzzyDee/audio-analyzer-rs` — MIT, Rust, built from source in 25 s

**Run here:** clone, `cargo build --release`, then `./target/release/cli <file>`
and `./target/release/cli compare a b`. It decodes without FFmpeg or Python and
analyses a 15 s file in about 50 ms. On our DI it reported spectral centroid
1030 Hz, bandwidth 1595 Hz, rolloff 1677 Hz, seven producer-band energies as
RMS, spectral contrast 10–40 dB per band, crest factor 25.6 dB, LRA 3.6 LU,
LUFS −26.6, true peak −4.8 dBTP, tempo stability 0.861, percussive ratio 0.212
and section boundaries; its `compare` printed a side-by-side table with a
`~same` verdict per metric and the streaming-target gain (Spotify −14 LUFS: up
12.6 dB).

**Fits:** spectral contrast (peak-minus-valley per band, which neither this tool
nor `audio-mcp` reports), section boundaries, and the per-frame phase time series
that shows *where* a stereo image collapses. Its "streaming target: up 12.6 dB"
is a subtraction you can now do from two of our own numbers. Its key detection
named "B major" on a blues lick — another reason to keep pitch-class verdicts
out of a device design.

### `tolutronics/audio-processing-mcp` — MIT, Python, Demucs

Read, **not run**: it installs Torch and downloads Demucs weights. It exposes
`generate_stems`, `isolate_instrument` (with `htdemucs_6s`: vocals, drums, bass,
piano, guitar, other), `split_stems`, `create_loop`, `analyze_audio`,
`separate_vocal_ranges`, `extract_vocal_harmonies`.

**Fits:** one job only, but it is the one this tool cannot do — turning a full
mix into a guitar stem, so that `analyze_audio` here has a single instrument to
measure. Its own `analyze_audio` output (tempo, key, centroid, rolloff, RMS) is
coarser than our profile and does not need to be used.

### Two local stem separators, read for the same job

Both run Demucs on your own machine, so the audio is not uploaded; both were
read, **not run** here.

- **`stemdeckapp/stemdeck`** (StemDeck) — free, and it splits a song into
  vocals, drums, bass, guitar, piano and other with `htdemucs_6s`, plus separate
  lead and backing vocals except on Intel Macs. macOS (Apple Silicon and Intel),
  Windows, Linux and Docker; a desktop app, a web server and a phone view over
  your own Wi-Fi. It is a practice studio around the separation (mixer, speed,
  key, loop, click, karaoke, performance video) and also reports key, tempo,
  loudness and sections.
  **The one interface an agent can drive:** `POST /api/jobs` takes a file
  (multipart) or a URL plus the stems you want and returns a job id,
  `GET /api/jobs/{id}` polls it, and
  `GET /api/jobs/{id}/stems/{name}.wav` streams the stem as WAV. Its own API
  page says those endpoints are *not* a stable public interface and can change
  between releases, so treat them as a local convenience, not a contract.
  Licence: **AGPL-3.0-only** from 0.21.0 (releases up to 0.20.0 were
  Apache-2.0). That matters if we ever host it for other people; it does not
  affect this repository, which calls it as a program.
- **`CarlGao4/Demucs-Gui`** (a Qt GUI over Demucs) — GPL-3.0, binaries for
  Windows, Linux and macOS 10.15+, CPU or Apple MPS. It loads `htdemucs` by
  default and any model you point it at, and its mixer adds a *minus stem*
  output (the mix with one stem removed), `segment`/`overlap`/`shifts` controls
  and FFmpeg encoders, plus a batch queue. Its own usage notes say a HDemucs
  model is about ten times **slower** on macOS via MPS than on the CPU, so pick
  the CPU device there. It has no CLI of its own: the scriptable engine is
  `demucs` itself, which is what both tools wrap.

**Fits:** the same job as the MCP server above, with a machine interface
(StemDeck) or for a person at the desk (Demucs-Gui). Two caveats carry over
from the measurement side. A separated guitar stem is **not a DI**: it already
contains the amp, the cabinet and bleed from the other stems, so read
`uncertain` on it and trust the tone balance more than the pickup or the
fingerprint fields. And it is the *expensive* isolation: when the guitars are
panned and the rest is centred, `channel: "side"` (L−R) already isolates them
exactly, for free — on our own test track it took the 63 Hz band from −9.5 dB to
−28 dB with one flag.

**Measured, once it was run.** `htdemucs_6s --two-stems=guitar` on the same
30 s window took about 23 s of CPU for 30 s of audio on this Mac, and the stem
it produced read **31.6 dB** of harmonic richness where the same window of a
hand-separated stem of the same performance reads **10.3 dB**. Separation
artefacts land in the harmonics, so a demucs guitar stem is good for the shape
of the tone and not for the gain character: over it, every gain recipe comes out
one class too hot. Prefer a stem the player has, then `side`, then a separator —
and when only a separator is available, read `gap_level_db`, the bands and the
cabinet cut-offs rather than the richness.

### `chrissdks/ToneMakerMCP` — TypeScript, needs a TONE3000 secret key

Read, **not run** (no key). Tools: `search_tone3000`, `get_tone3000_tone`,
`search_tone3000_cabs`, `search_amplitube_gear`, `recommend_tone_chain`,
`compare_tones`, `troubleshoot_tone`, `get_user_tone_profile`,
`save_user_tone_profile`, `open_tone_explorer`. Its README states plainly that it
**"does not listen to audio, match recordings, control a DAW, or generate preset
files"**, and that preset generation was removed in 0.3.0.

**Fits:** choosing a capture or a piece of gear (TONE3000 `.nam`, AmpliTube
catalog). That is a different decision from a device preset: bring the gear it
names back here as the amp/cab/fx description, and let `search_catalog`,
`map_ingredients` and the device's design tool do the rest.

### `daverage/tonesearch` — PolyForm Noncommercial, Python/Flask, needs a key and an AI provider

Read, **not run** (no key; licence is non-commercial). Its MCP tools are
`web_research`, `search_packs`, `lookup`, `list_pack_models`, `download_link`,
`save_gear`, `rate_result`, plus a hosted endpoint. It researches the tone in
plain words and ranks TONE3000 packs.

**Fits:** the same capture-choice job as ToneMakerMCP, from a web-research angle.
Note the licence before depending on it in any commercial setting.

### `SoundCraft` DAW MCP server — the edit-and-bounce half

Already documented in the `soundcraft-daw` skill: import, edit, automate, bounce.
It has no loudness meter of its own, which is why the loop is: measure here,
edit there, bounce, measure here again.

## What this means for a mapping or a design

1. **Provenance first.** Ask `audio-mcp`'s `audio_analyze` whether the reference
   is lossy or upsampled, and read `tone.usable_bandwidth_hz` here — a low-bitrate
   file has no honest high end, so cab and mic-distance measurements from it are
   noise. A 64 kbps copy of our own sample also quadrupled the measured attack
   and destroyed the comb behind `mic_distance_m`, so prefer the best copy that
   exists, not the one that is easiest to download.
2. **One instrument.** If the reference is a mix, take a guitar stem out first,
   then `analyze_audio` here.
3. **One vocabulary.** All tone numbers that end up in a recipe or a design come
   from this tool's profile, not from a foreign analyzer.
4. **Compare with a null test.** `compare_audio` (CLI `compare`) answers whether
   a reamp or a bounce differs by more than level, and names the entries that
   moved; this tool's profile says what a difference is musically. A foreign
   server's compare is a different vocabulary — keep the numbers here.
5. **Captures are not presets.** A `.nam` capture is chosen by a TONE3000 server;
   a device preset is written here. The recipe's `kind` + tags is the handoff.
6. **Levels are ours too.** `loudness.integrated_lufs` and
   `loudness.true_peak_dbtp` answer whether a take is hot and whether it will
   clip once normalised, so a bounce or a streaming target no longer needs
   another analyzer. Keep them out of the preset: they are delivery levels
   against full scale, not amp gain.

## Why our numbers are not theirs

Measured on one DI file, our `spectral_flatness` is 0.00097 where `audio-mcp`
reports 0.021 and `audio-analyzer-rs` 0.0267 - ours is the power-domain figure over
100 Hz-10 kHz and √0.00097 = 0.031 lands in their magnitude-domain range, so the
gap is a convention. Those two also report LUFS −29.6 and −26.6 for the same file,
three units apart, because one decodes to mono and the other sums stereo. Our
`dynamics.loudness_range_db` (19.39 dB) is not their `crest_factor_db` (25.62 dB),
and their band energies are RMS while ours are dB relative.

Never convert a foreign number into ours: re-measure the file with the tool whose
vocabulary you will use, and keep every number that reaches a recipe or a design in
this tool's units. Unmeasured entries stay unmeasured rather than guessed.
