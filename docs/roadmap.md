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



## The values, on every device

The Gigboard now takes a measured time, rate and repeat level: its editor spec
gives each knob's unit, the writer puts a time or rate on the free face of a
synced knob with Sync off, and a level in dB becomes the percentage the knob
means. The other writers do not check units yet, so a draft for a Mooer, GP-200,
THR or Waza Air keeps the catalog's order and quietly loses a dB or Hz value.
What is missing is the same spec table for those devices — which knob takes what,
in which unit — so the chooser can ask them too and the encoder can report what it
cannot place.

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
