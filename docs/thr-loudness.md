# A THR tone's loudness

Moved here from the agent guide, which keeps only the rule: a THR tone's loudness
is built *inside* the tone, and the three traps below are what make a preset
sound quiet next to the unit's own patches.

**A THR tone's loudness is the amp's Drive and Master plus the compressor's
Level: the `.thrl6p` has no output level at all.** The front panel's GUITAR
OUTPUT knob (the app's Guitar Vol) is device state outside the file and the
same for every preset, so it cannot explain a preset sounding quiet next to the
others — the level must be built *inside* the tone. Three traps, in the order
they bite:

1. **The app compressor eats level.** RedComp is Dyna-Comp style: Sustain
   squashes harder *and* drops the output, so a high-Sustain/low-Level
   compressor sounds squashed, not loud, and loses against an uncompressed
   patch. Keep **Sustain low (≈35)** and win the level back with **Level
   (≈90)** — never raise Sustain for punch.
2. **Drive below noon starves the amp model** (43 is below noon; 60 is still
   clean on a bass voice and adds real level). Carry the source's gain number
   across and you inherit its level — the Waza Air's `FLAT` gain 42 is a
   full-range voice's setting, not a bass amp's.
3. **A dropped source block has nowhere to land.** A port cannot carry the
   source's drive/boost pedals at all (the THR-II has no pre-amp slot), so a
   block that carried level and low end has to be re-expressed: the Waza bass
   tone's loudness came from its `CLEAN BOOST` (bottom +23, level 75), and with
   it gone the Drive/Master/compressor have to make that up.

The verified loud bass recipe (user-approved on a THR10II): **BASS CLASSIC,
Drive 60, Master 100, Bass 80 / Mid 44 / Treble 78** (the Claypool "W" rebuilt
on the three bands), **compressor on at Sustain 35 / Level 90**, cabinet
**American 4x12** — there is no bass cab in the 16 (4x10 and Yamaha 2x12 are the
alternatives; `SpkSimType 16`, the writer's default, is *no* cab sim and the
rawest of all). For comparison, the user's own long-standing bass patch
(`internal/thr/testdata/bassd dled.thrl6p`) is BASS BOUTIQUE, gain 77, master
100, compressor on sustain 37 / level 51, no cabinet — same lesson, low Sustain,
level from the amp.

If a THR tone is still quiet next to the unit's own patches, test in this order:
compressor **off** (if the level jumps, the comp is the thief) → gate off (a gate
closing early reads as quiet) → another cabinet. Do not chase it with
Bass/Treble: those add harshness, not level.
