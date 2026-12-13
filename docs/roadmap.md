# Roadmap

Open work only: what is still to be built and can be built now. What is already
built is described in the [README](../README.md), [recipes](recipes.md),
[Quad Cortex](quad-cortex.md) and [CLI reference](cli.md).

## What a .mo record holds for a dual delay

The classic GE150 names both heads of its dual delay - Time A, Sub A, Time B, Sub B -
because its own app's `preset.json` says so, and the six slots it stores are enough
for them. A `.mo` record (GE150 Pro / Pro Li, GE200) keeps one time field outside the
module at 0x35E and names nothing for the model's fifth slot, so its dual delay
reads `Param5`/`Param6` and a second head's time has nowhere to land. A `.mo` preset
whose dual delay has two different times settles which slot holds the second one;
until then that slot stays unnamed.

## The GE200's delay list: eight models or nine

The printed manual lists nine (DIGITAL, ANALOG, DYNAMIC, REAL, TAPE, MOD, REVERSE,
DUAL DELAY, PINGPONG) and one community extractor counts nine; the vendor editor's
table this catalogue follows has eight, and the firmware numbers DYNAMIC eighth and
TWO-HEAD ninth, as if a model the editor does not show were in the list. A real
export whose delay model is not DIGITAL settles it. Until then the labels stay
keyed by model name, never by index.

## Parallel chains are not judged

`validate` knows one amp, its cab after it, and one of each model on a device whose
chain has one slot per block. Two amps in parallel and two cabs in lanes - a rig a
Gigboard player means - pass without a verdict. The rules such a rig needs are
still to be written: a split before the lanes and a merge after them, a cab after
each amp, and what a lane may hold.
