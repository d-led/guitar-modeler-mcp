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

**Harvesting works**: `recipe harvest` reads a preset you already play into an
entry, and `--library` puts your own shelf beside the shipped one. Still open:

- **Nothing third-party.** Everything shipped is ours; no outside collection has
  been studied, and their text is not copied without a licence.
- **The dial travels, the cab does not.** A harvest carries the amp's front panel
  (gain, bass, mid, treble, presence), so re-applying a preset returns the dial as
  well as the shape - a recording still outranks it. The cabinet stays behind and
  the entry says so (`uncertain`).
- **Why the cab cannot travel yet: the catalogs do not agree on what a cab is.**
  The Gigboard catalog has a `speakers` field (1x8 … 4x15) and the THR names its
  own size ("British 4x12", "American 4x10"), so those two could be matched. The
  GP-200's cabs are model codes with no size in sight - `SUP ZEP`, `TWD CP`,
  `DARK LUX`, ninety of them - and a Mooer's are only half readable ("US DLX
  112"). A class would therefore match on some targets and fall back to the first
  cab on others, which is worse than saying plainly that the cab did not travel.
  Doing it properly needs a speaker size per cab model from the device's own
  documentation, for every device that has cabs.
- **More of the vocabulary.** One echo per choice, one room per choice. A player
  who wants "dotted eighth behind a plate, but only on the neck" writes it by
  hand in the intermediate preset.
- **More than one block per kind.** Neither the library nor the configurator
  builds a two-amp or dual-delay chain.

## A bass recipe on a device that does not tag its bass amps

The Gigboard catalog marks its bass amps, so a bass profile drafts for it. The
GP-200, whose 76 amps include `Classic Bass`, `Foxy Bass`, `Mess Bass`, `Mini
Bass` and `Bass Pre`, tags them all as guitar amps, so a bass recipe refuses that
target with "the gp200 catalog has no bassamp block" rather than picking one.
Until the catalog says which are bass, `--amp` is the way through.

## Numbers a device cannot take

A measurement is placed when a knob on the target measures the same thing, and
named when none does - `not_carried` reads "Plate: decay = 1.6 s stays where the
device has it, because no knob there takes it". The forward question ("does this
model's knob take this measurement", answered per device by `convert.Carries`)
exists only for the Gigboard, the GP-200 and the Mooer; for the THR, the Waza Air
and Quad Cortex a draft keeps the catalog's own order, so it may pick a model
whose knob cannot take the measurement when another model's could. The values are
never dropped in silence either way - only chosen less well.

## Legality rules for a chain

**Started, deterministically.** `internal/chain` holds the rules a device plays
by as plain code - one amp, its cab after it, one of each model in a serial chain
- and answers with a named rule, the block and the reason. Reachable as
`gmm validate <preset>` and the `validate_preset` tool, for any format the tool
reads.

Open, and deliberately not built yet:

- **Rules beyond order.** A gate before the amp, a fixed slot per model, an
  effect the device has no knob row for. Each is a rule like the four there are;
  none needs more than the chain in hand.
- **No compiled form.** A ROBDD was the fallback for rules that interact, and
  four independent rules do not. Reach for it when a rule's validity depends on
  another rule's outcome, not before; ADD/SMT only if numbers must be solved
  together (a delay that must fit the tempo *and* the device's range, say).
- **Parallel chains are unjudged.** Two amps in parallel, two cabs in lanes: a
  rig somebody meant, and no rule here knows better.
- **Only the neutral preset is checked.** Whether a *device file* violates the
  device's own fixed chain (the Mooer's nine modules, the GP-200's order) is
  still the encoder's business.
