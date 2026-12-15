---
name: validate-preset
description: "Interactive validation of a guitar-modeler-mcp preset on real hardware, run from the mempalace validation plan: the player deploys the preset to the unit (THR-II, Gigboard, Mooer, GP-200) and, when asked, records a short take with asak from the unit's own audio interface; the agent measures the take, compares every claim the preset makes to what the unit played, checks the screen with the player, and files the result in mempalace under the plan's own check IDs. Use when a user wants to validate a preset, a mapping, a cab, a level, a reverb length or a gain character on their hardware, or to run the roadmap's recording protocol."
---

# Validate a preset on the unit — a loop with the player

The agent cannot record: `asak` is a TUI and someone has to hold a guitar. So the
work is a loop — the agent deploys the preset and **asks for a take**, the player
records, the agent measures and reports. `asak` does the recording because it is
one command to install (`brew install asak`) and it shows which input is live
before the player commits to a take.

## The loop, turn by turn

1. **Agent — write down the claims.** `read` the preset (and `recipe harvest`
   for the class it is filed under). If the preset does not exist yet, make it
   first (`thr card`, `design`, `map`).
2. **Agent — hand over the deployment.** Say exactly where the file goes and
   what to load: the `.thrl6p` into THR Remote for the THR-II, the `.rig` on the
   Gigboard's file manager, the `.mo` into a GE100 Pro slot (bank + position).
   Say what to leave alone: guitar volume and tone at 10, the unit's GUITAR knob
   at a position the player reports back — it is a global gain the tool cannot
   see.
3. **Agent — ask for the take** in one short message. Give the phrase, the
   length and the silence, e.g.:
   > When the preset is loaded, open a terminal in `~/src/validation/<preset>`
   > and run `asak`. Home → Record, make sure the input is the Yamaha THR-II
   > (not the MacBook microphone — the level line under the list shows which one
   > hears the room), sample rate 48 kHz, 32-bit float. Play the phrase for about
   > 2 s, stop, and stay silent for 4 s so the tail is exposed. `Enter` saves;
   > tell me the file name and which pickup you played.
4. **Player — deploys, records, answers** with the take's file name (asak names
   it by timestamp, in the directory it was launched from), the pickup, and the
   GUITAR knob position.
5. **Agent — measures and compares.** `analyze --describe` first, then
   `--input amp --pickup <pickup> --recipe`, then the full profile. Read
   `uncertain` and `fx.unmeasured` before believing anything. For the checks a
   take cannot do (the screen), ask the player what the unit shows.
6. **Agent — files it** in mempalace (below) and reports one line per check:
   `matches`, `differs`, or `cannot be checked by a take`. A claim that differs is
   a finding, not yet a bug — a compressor adds harmonics, a hot pickup lifts a
   clean channel into edge. A number that is wrong against the unit's *screen*
   is a defect: write it on `docs/roadmap.md` with the take's name and the two
   values.
7. **A second take of the same thing** (A2) proves the capture did not move:
   `compare A.wav A2.wav --input amp` — `same: true` means only the level moved.
   Anything in `differing` means the pair says nothing about level.

## asak, in the player's words

- `brew install asak` (or the release installer / `cargo install --locked asak`).
- `asak` opens the home menu; choose **record**. The name defaults to a
  timestamp ending in `.wav`; `↓` walks input, sample rate and bit depth, `←`/`→`
  change them; `Enter` starts; `Space` pauses and resumes; `Enter` saves into the
  directory it was launched from; `Esc` discards.
- The input list lives under **settings → recording**; `r` rescans after
  plugging in; the level under the list shows what the selected input hears. A
  laptop microphone is the other device in that list and sounds thin and roomless.
- 32-bit float at the interface's own rate (48 kHz) is what to pick.

## The checks — the mempalace plan

The validation plan is a mempalace drawer, not a file in this repo: wing
`guitar_modeler_mcp`, room `plans`, main plan
`drawer_guitar_modeler_mcp_plans_2f866d2b7e7a9b108a521ee3`, with addenda beside
it (search the room for `validation plan`). Its check IDs are used here:

| unit | screen checks (the player reads the unit) | take checks (the agent measures) |
|---|---|---|
| HeadRush Gigboard | G1 chain order and on/off, G2 model names, G3 knob values | G4 loudness vs a factory preset |
| Yamaha THR-II 10 | T1 amp/cab/name, T2 reverb shows only that model's knobs, T3 Gain/Master/Bass/Mid/Treble | T4 loudness vs a factory preset |
| Mooer GE100 Pro | M1 names and on/off, M2 knob percentages, M3 unmapped blocks really absent | M4 loudness vs a factory preset |

The plan's order is **write → load → read the screen → listen**. Before a
session, read the plan; after it, write the result as a drawer in the same wing
and room — dated, with the unit, the preset file, the take's file name, the
pickup and the GUITAR knob position, then one line per check ID. A correction is
a new addendum drawer naming the one it corrects, never an edit of the old one.
If mempalace is unavailable in the session, say so and leave the report in the
take's folder; do not imply it was filed.

The reverb/room protocol in the plan (takes A/A2, B/C, D–G — drawer
`drawer_guitar_modeler_mcp_plans_e284639dd79c6e5cc3316c71`) is parked: the
two 2026-12-15 THR-II USB takes settled it as far as a take can — the reverb
off stops dead onto the floor, and Hall at decay 100 / mix 50 is still 20 dB
above the floor 17 s after the mute and 0.4 dB/s by trend, so a 20 s take cannot
hold a fit and `fx.reverb_rt60_s` now comes back named unmeasured. Do not spend
more takes on room time until a setting is asked for that a take can hold.

## What to validate first: amp, cabinet, drive

These are what a listener hears, and they are what a take can pin. Work in this
order:

1. **Amp ladder** (a unit with amp voices — THR-II or any modeler). One riff,
the same way each time, on a clean voice, a crunch voice and a lead voice, in
one session. The claim: `gain_class` climbs clean → edge/crunch → highgain and
does not step back. The screen names the voice.
2. **Cab pair** (same amp, same riff, one session). Cab on vs bypass
(`SpkSimType` 16 on the THR) — or the two cabinets in question. The claim:
`tone.cab_low_cut_hz` and `usable_bandwidth_hz` move. Which cabinet it is stays
a screen check where the unit names voicings.
3. **Drive pair** (a unit that has drives: Gigboard, GE100 Pro, GP-200). Same
amp and riff, drive off vs on. The claim: `gain_class` one band up, harmonic
richness up, crest down. Which pedal it is is the screen and the ear.

The playing stays the session's own phrase and gesture — nothing about the
recording procedure changes. What the player plays decides what the tool can
say: a strummed chord has no single pitch, and the harmonic measures (richness,
slope, odd/even, and with them `gain_class`) are read against whatever f0 the
track settled on. On the 2026-12-15 ladder takes the pitch confidence was
0.04–0.58 and the harmonic measures still came back confidence 1: a chord's
class is not evidence. ask for a single note (one string, plucked twice) when
the claim is the gain character.

Every number a check rests on comes from this project's own `analyze` /
`compare` / `describe`. If a reading the session needs has no field there, add
the field to the analyzer (with its test) — do not compute it outside the tool
and quote it as if the tool said it.

## What a take checks, and what it cannot

| the preset says | measured by | when it cannot be checked |
|---|---|---|
| amp gain character (clean → high gain) | `analyze --recipe`, `gain_class`, richness/slope/odd-even | a chord or a window under ~2 s reads with confidence 0; playing without dynamics reads as edge |
| cabinet present vs bypassed | `analyze`, `tone.cab_low_cut_hz`, `usable_bandwidth_hz` | the two takes were not the same riff, pickup and session |
| drive/distortion clipping as claimed | `gain_class` one band up, richness up, crest down | a drive barely on: the class stays in the same band |
| reverb length | `analyze`, `fx.reverb_rt60_s` | no exposed note-off, or a tail longer than the take (`fx.unmeasured` names it) |
| echo time | `analyze`, `fx.delay_ms` | the notes run together (`fx.unmeasured` says so) |
| compression | `analyze`, `dynamics.decay_db_s`, `loudness.range_lu` | the take has one dynamic level |
| level (G4/T4/M4) | `analyze`, `loudness.integrated_lufs` | **never across takes** — one capture is one fixed gain |
| which model, which cabinet, which pedal, knob positions | **nothing a take can say** | the screen is the check: compare it to `read` |

## Measuring

```bash
guitar-modeler-mcp read "<preset>"                                   # the claims
guitar-modeler-mcp recipe harvest "<preset>"                         # the class it is filed under
guitar-modeler-mcp analyze "<take>.wav" --describe                   # shape: where the notes are
guitar-modeler-mcp analyze "<take>.wav" --input amp --pickup neck --recipe
guitar-modeler-mcp analyze "<take>.wav" --input amp --pickup neck    # every number
guitar-modeler-mcp compare "<a>.wav" "<b>.wav" --input amp           # did the capture move?
```

`read` covers every format: `.rig`, `.mo` (`-d mooer`), `.thrl6p`, `.tsl`
(`-d wazaair`).

## Worked example — Cory Wong Clean v2 on the THR-II 10

Claims (`read` of `Cory Wong Clean v2.thrl6p`): Compressor Sustain 32 / Level
100, amp CLEAN CLASSIC (Gain 40, Master 100, Bass 55, Mid 32, Treble 62), cab
American 2x12, Spring reverb Decay 30 / Tone 55 / Mix 20; `recipe harvest` files
it as `clean`.

A take recorded on the THR-II 10 over USB, 5.9 s, neck pickup:

| check | claim | measurement | |
|---|---|---|---|
| gain class | `clean` | `gain_class: edge`, harmonic richness 4.1 dB | differs — comp and playing can lift a clean amp into edge; not yet a defect |
| reverb | Spring, Decay 30 / Mix 20 | `reverb_rt60_s 1.04 s` (gap bed, confidence 0.88) | measured; no reference for "Decay 30 = ? s" yet |
| echo | none in the preset | `fx.delay_ms` unmeasured, `uncertain: fx.delay_ms` | says so itself |
| T4 level | — | `integrated_lufs -20.18`, `true_peak_dbtp -6.13` | this take only; a comparison needs the same session |
| T1–T3 screen | model names, cab, knobs | — | the player reads the unit; no take involved |

## Notes that keep a session usable

- One preset per take, one phrase per preset; do not touch the unit between
  takes of the same pair.
- Never move the interface or change the GUITAR knob mid-session; ask for its
  position and put it in the report.
- `analyze --estimate-only` first when a take is long; `--start`/`--duration`
  window a phrase out of a longer take, and name the window with the number.
- A device whose catalog names no hardware (the THR calls its cabinets by voicing,
  "American 2x12") cannot be checked for a cab by any take: that stays a screen
  check.
- What the plan cannot establish stays said: a take says the tool's claim matches
  the unit's sound on this guitar and this phrase; it does not say the tone is
  good, and a rule measured on one amp model is not a rule for the rest.
