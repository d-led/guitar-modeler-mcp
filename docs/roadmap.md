# Roadmap

Open work only: what is still to be built and can be built now. What is already
built is described in the [README](../README.md), [recipes](recipes.md),
[Quad Cortex](quad-cortex.md) and [CLI reference](cli.md).

## The Mooer delay module, per layout

The GE150 family stores DUAL DELAY's second head as the module's fifth and sixth
slots - its time and its division - while the GE200 keeps that time outside the
module, at its own address, and carries only the second division. One list of knob
names cannot be true on both devices. Model the delay module once per layout, so
each device names its own slots and no device reports a slot it does not have.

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
