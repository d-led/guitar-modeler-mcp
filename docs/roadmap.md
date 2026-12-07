# Roadmap

Planned work that is **not yet implemented**. Anything described as implemented
in the [README](../README.md) or the [Quad Cortex page](quad-cortex.md) is done.

Cross-device mapping is finished: every whole-preset pair of the Gigboard, Mooer,
GP-200, THR and Waza Air runs through the neutral preset, writing the target's own
file plus a report of what did not travel, and block-level porting
(`map_ingredients`) takes every device the tool lists, on both sides. Two tests hold that claim in place:
`TestEveryDevicePairConverts` walks the whole matrix — every source against every
writable target, the Quad Cortex included as a source — and reads each written
file back with the target's own decoder, and
`TestMapIngredientsTakesEveryDeviceOnBothSides` ports each device's amp out and a
Gigboard amp in.

Two things are deliberately not done, and are not roadmap items:

- **A Quad Cortex preset as a target.** The unit takes presets through Cortex
  Cloud sync, not a file, so the only honest output there is the setup card plus
  `.pb` that `qc_design` already writes. A `.pb` can still be read out (the
  unit's serial unlocks it), so blocks leave the platform.
- **Uploading a designed preset to the Quad Cortex** — see
  [Getting presets onto the unit](quad-cortex.md#getting-presets-onto-the-unit).



## A searchable recipe library and a configurator

**Done** — an own, versioned library of starting points
(`internal/recipes`, six entries, each with where its numbers come from), reached
as `gmm recipe list|show|apply` and one MCP tool with three actions; and
`gmm configure`, which asks for a gain character, a space and an echo in the
words a player uses and calculates the milliseconds and seconds itself. Inside a
terminal the questions are gum menus; with gum absent the flags answer them, so
the pipeline runs unattended.

Still open:

- **Harvested recipes.** Everything in the library is ours. Nothing reads a
  recipe out of an existing preset as a reusable entry, and no third-party
  collection has been studied; their text is not copied without a licence.
- **More of the vocabulary.** One echo per choice, one room per choice. A player
  who wants "dotted eighth behind a plate, but only on the neck" writes it by
  hand in the intermediate preset.
- **More than one block per kind.** Neither the library nor the configurator
  builds a two-amp or dual-delay chain.

## Legality rules for a chain

Whether a chain is playable is checked by hand today: a cab after the amp, a gate
before it, one block per slot on a fixed-chain device. Planned: deterministic
rules in code first, then — only if interactions between them become the
bottleneck — a compiled form (ROBDD, then ADD/SMT if numeric constraints must be
solved together) so "is this chain legal, and why not" is a query rather than a
review.
