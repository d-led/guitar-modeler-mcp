# THR knobs: what each effect can be told

The knob set belongs to the **model**, not to the effect family. The list below
is the one THR Remote itself ships — `effect.models`, `echo.models`,
`reverb.models` and `comp.models` in the app bundle — so it describes the knobs
the app shows and the values the `.thrl6p` stores, not a family average.

| Block | Model | Knobs (THR Remote's names) |
|---|---|---|
| EFFECT | CHORUS | Speed, Depth, Pre-Delay, Feedback, Mix |
| EFFECT | FLANGER | Speed, Depth, Mix |
| EFFECT | PHASER | Speed, Feedback, Mix |
| EFFECT | TREMOLO | Speed, Depth, Mix |
| ECHO | Tape Echo | Time (ms), Feedback, Bass, Treble, Mix |
| ECHO | Digital Delay | Time (ms), Feedback, Bass, Treble, Mix |
| REVERB | Spring | Reverb (the length; the file calls it `Time`), Tone, Mix |
| REVERB | Hall, Plate, Room | Decay, Pre-Delay (ms), Tone, Mix |
| COMPRESSOR | RedComp | Sustain, Level |
| NOISE GATE | noiseGate | Threshold, Decay |

Two consequences:

- **No THR effect has a Level.** The wet amount of a reverb or a delay is Mix.
  A Level knob on the card would be a value the preset file cannot store, and a
  mapped one vanishes without a word.
- A model without a knob refuses it. A flanger has no Feedback, a phaser has no
  Depth, and the spring has no Pre-Delay. The card prints only the chosen
  model's knobs, and a module that is switched off prints none.

## Clock positions are a convention, not a unit

Guitar guides and forum posts quote knobs in clock positions. Convert once, and
say that you converted:

| Clock | 7:00 | 9:30 | 10:00 | 12:00 | 1:00 | 1:30 | 2:30 | 3:00 | 5:00 |
|---|---|---|---|---|---|---|---|---|---|
| 0-100 | 0 | 25 | 30 | 50 | 60 | 65 | 75 | 80 | 100 |

The mapping assumes 7 o'clock at zero and 5 o'clock at full, which is how the
THR's pots are laid out; a source that means something else (a fader at 0 dB) is
not a clock position and must not be converted as one.

## Level is inside the tone, and no tool measures it

The `.thrl6p` carries no output level: loudness is the amp's **Drive** and
**Master** plus the compressor's **Level**. `thr_read_preset` reports those
three with what sits at the file's ceiling and what is starving the model —
read it before reaching for a knob. Nothing in this repository estimates
a THR preset's level (`estimate_rig_level` reads a `.rig`), so a claim that a
THR knob change raises or lowers the level is a mechanism, not a measurement.
Master 100 and the compressor's Level 100 are the file's ceiling; after that the
only lever is Drive, at the price of a grittier clean. The traps and the
verified bass recipe are in [thr-loudness.md](thr-loudness.md).
