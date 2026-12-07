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



## Sketching: choose a model that can take the measurement

`sketch_preset` picks the catalog's first model that carries the ingredient's
tag. On the Gigboard that can be a tempo-synced module whose time knob lists note
divisions, so a measured delay time has no knob to land on: the converter reports
`AIR Delay: delay = 320 ms, and no knob on it takes that` and the module plays its
own default. What is missing is a per-device capability query — which knobs take a
time in milliseconds, which a level in decibels — so the sketch can prefer a model
that can express what was measured. The Gigboard's modspec overlay already has
these units; the other devices need theirs before the rule can be uniform.

## A searchable recipe library and a configurator

The recipe the analysis produces is device-independent and carries its
measurements as numbers, but nothing harvests recipes into a library, and nothing
lets a person pick one without an agent. Planned: an own, versioned library
(gain class, amp and cab tags, ordered effects with canonical parameters,
provenance), `recipe_list` / `recipe_show` / `recipe apply`, and a `gmm configure`
TUI on gum with a flags fallback. Third-party recipe collections may be studied
for structure; their text is not copied without a licence.

## Legality rules for a chain

Whether a chain is playable is checked by hand today: a cab after the amp, a gate
before it, one block per slot on a fixed-chain device. Planned: deterministic
rules in code first, then — only if interactions between them become the
bottleneck — a compiled form (ROBDD, then ADD/SMT if numeric constraints must be
solved together) so "is this chain legal, and why not" is a query rather than a
review.
