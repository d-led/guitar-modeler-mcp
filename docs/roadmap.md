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
terminal the questions are gum menus when gum is installed; without gum the same
questions come from a built-in wizard — arrow keys, enter, or the number beside
an option; from a pipe the wizard reads numbered answers; and the flags answer
every question, so the pipeline runs unattended.

**Harvesting works**: `recipe harvest` reads a preset you already play into an
entry, and `--library` puts your own shelf beside the shipped one.

**The harvest is neutral** (2026-12-08). Every block keeps the model it came from
and the hardware that model stands for (`name`, `ref`), so an entry is an identity
plus the values, not one device's vocabulary. The gain class is read from the
catalog's tags, the model's own name or description, the hardware it stands for,
and then the catalogs of every other device - a GP-200 `Dark DLX` is clean because
a THR-II `CLEAN CLASSIC` models the same amp - and no preset is refused for want
of a tag. A harvested entry therefore crosses to any device: the draft offers the
model that stands for the same hardware, says whether that is the same hardware or
only the nearest by make, reads an amp's own gain knob when nothing states a class,
and searches a tag-silent catalog by the class its hardware is known to have (the
GP-200 answers a high-gain word with its JCM800). Drafting and writing now agree on
the unit (`ge200`, not the family `mooer`), and the whole shelf is proved against
every device: five fixtures across six devices, plus write-and-read-back on the
five devices that take a file.

**What came from outside, and on what terms** (2026-11-28). The rule is that a
source is studied, its facts become our own table, and its text or bytes are
not copied unless the licence allows it. Four things have been read that way: the
Quad Cortex `ModelRepo.xml`, whose facts `scripts/extract-qc-catalog.py` turns
into `internal/qc/catalog_data.go` (the XML itself is not kept); the community FX
list the crate already credits; the Mooer test captures that carry their own
`ATTRIBUTION.md`; and the EGFxSet corpus, CC-BY-4.0, which decides the gain
classes and the delay and room readers (`scripts/audio-corpus.sh` fetches it and
writes its citation into the gitignored folder - the audio is analysis input and
is never committed). `EGFXSET_DIR=.audio-samples/egfxset go test ./internal/recipe/ -run Corpus`
checks those thresholds against it. A source that states no licence is not
studied at all.

**How a take's gain class is read** (2026-12-08). Not from richness: on the
corpus a clean Stratocaster and a driven one overlap there, because a bright
clean take is richer than a dark distorted one. The harmonic slope does separate
them (clean above -12 dB/octave, edge to -16, crunch to -20, high gain below),
and a crest factor inside 4 dB overrides the slope upwards when the take is
plainly squashed. Measured on the corpus, nine clean clips in ten must read clean
and 95 % of the RAT2 clips must read driven (the bounds the tests hold), an
overdrive reads below a distortion, and a clean take reports no delay while a
tape echo set to 500 ms reads inside +-50 %. Two things a single sustained note
cannot show: a repeat window without a note-off, and a room time without a decay
to fit - so a corpus check asks for a proportion over clips, never one exact
number.

Still open:

- **The dial and the cabinet both travel.** A harvest carries the amp's front
  panel (gain, bass, mid, treble, presence) and the cabinet's speaker
  configuration, so re-applying a preset returns the dial and the kind of speaker
  it was played through - a recording still outranks the dial.
- **Where the speaker configuration comes from.** Not from a new table: the
  catalogs already state it, and `cookbook.CabClass` reads it from the text the
  device's own documentation gives - the Gigboard's `speakers` field, a THR name
  ("British 4x12"), a GP-200 description (`SUP ZEP` is "Supro® 1x6" cabinet"), a
  Mooer reference ("Fender Deluxe Reverb 1x12") or a Mooer code that is one
  (`CITRUS 412` is a 4x12, while `J-120` is only a model number). Measured with
  that parser, the cabinets this tool models nearly all state their speakers:
  Gigboard 15/15, THR 16/16, the Mooer family 26/26 on each of the three GE150
  models, GP-200 59/59 and the GE100 Pro 62 of its 67. What states nothing is
  named as a documented exception: the GE100 Pro's five bare model codes its
  manual never expands (`EAGLE P412`, `AMPOG SV115`), the GP-200's three blanks
  (`US STO`, `Bellman 2`, `Workman 2`, from the community FX list the crate
  already credits) and `Dark Twin`, read from the Gigboard's model of the same
  cabinet (2x12) because the community list describes it as the amp. A model
  code is not a claim, so none of them is read as one. The ten acoustic
  instrument simulations and the user-IR slots are not cabinets and carry no
  class. The slots themselves have names where the manual gives them: ten on the
  GE200 and on the GE150 Pro / Pro Li (CAB 27 to 36), 26 on the classic GE150, all
  behind the factory cabinets. The GE100 Pro's own slots stay unnamed: its manual
  carries the model lists in a subset font whose letters come out of the PDF as
  other characters, and its product page says only that the block takes
  third-party IR files, so a preset on one of those slots reads back as a cabinet
  nobody can name.
  A test holds this: a named cabinet either states its speakers or is listed as a
  documented exception.
- **A cabinet that states nothing** is read from a catalog that models the same
  cabinet, and a device that carries it under the same name keeps it; when nobody
  states it, the target's first cabinet stands in and the note says so
  (`Uncertain` on the harvested entry).
- **More of the vocabulary.** One echo per choice, one room per choice. A player
  who wants "dotted eighth behind a plate, but only on the neck" writes it by
  hand in the intermediate preset.
- **More than one block per kind.** Neither the library nor the configurator
  builds a two-amp or dual-delay chain.
- **A gain class per model, where the catalog states none.** Both manuals settle
  it. The GP-200's effect list names every amp's category - Clean, Drive, Hi Gain,
  Bass, Acoustic - so `internal/gp200/amp_types.go` carries that table (64 guitar
  amps, 5 bass, 2 acoustic preamps, and the five NAM slots that have no category),
  and the vendor's own word now outranks a class borrowed from another catalog.
  Drive is crunch; Bass and Acoustic are not guitar gain stages and carry no class.
  The GE100 Pro's amp table names each model's channel in prose (clean, drive,
  overdrive, crunch, lead, distortion) and its names carry the same markers, so
  `mooer.character.go` now classes 58 of its 72 amps; the rest are one-voice models
  the manual names only, or bass preamps, and stay listed as unread. The GE150 Pro /
  Pro Li, the GE150 and the GE150 Max print the same 55 amps with the same channels
  in their manuals, so those three units share one set of tables and the GE150 Pro
  is classed from its own manual too: 46 of 55, with the nine the manuals place
  nowhere (single-voice models and the three acoustic simulators) listed as unread.
  A hardware that arrives as two classed channels stays unread when a query names
  only the amplifier - the Triple Rectifier is a clean and a distortion model - and
  a name that says no channel keeps no class rather than taking the row the catalog
  lists first. A Mooer amp that stands for a bass amplifier carries the bass kind
  (six bass preamps on the GE100 Pro), so a bass recipe drafts there instead of
  being refused; the GE150 family lists no bass amplifier at all, and a bass tone
  there stands a guitar amp in and says so.

## A bass recipe on a device that does not tag its bass amps

The Gigboard catalog marks its bass amps, and the THR's `BASS` selector group
says it; the GP-200's own list gives each amp a model name and the hardware it
stands for and no field that says guitar or bass, so a bass preset used to be
refused for that device. The text says it: five models are called "… Bass" and
one stands for a "bass amp", while the two Bassman models are guitar amps whose
maker's name only starts with the word, so the match is a whole word. A bass
recording now drafts onto the GP-200 with one of those five (`Classic Bass`), and
`--amp` still overrides the choice.

## Numbers a device cannot take

A measurement is placed when a knob on the target measures the same thing, and
named when none does - `not_carried` reads "Plate: decay = 1.6 s stays where the
device has it, because no knob there takes it". The forward question ("does this
model's knob take this measurement", answered per device by `convert.Carries`) is
answered for every unit that takes a preset file: the Gigboard and the GP-200 read
it from their own knob tables, the Mooer from the model's module, and the THR and
the Waza Air from the block a model belongs to, because neither Yamaha nor Boss
publishes the knobs of each of its effect programs. So a measured repeat lands on
the THR's echo and not on a modulation program, and on the Waza Air's delay and not
on its reverb, whose time counts seconds. The Quad Cortex answers nothing: it takes
presets through Cortex Cloud, not a file, so no draft is written there. The values
are never dropped in silence either way - only chosen less well. The Gigboard and
the GP-200 now say which knob declined and why: "A-Chorus: rate = 0 Hz stays where
the device has it, because its Rate knob takes 0.1 to 10 Hz", or that the knob is
measured in another unit or offers a fixed list of settings, rather than claiming
there is no such knob. The THR and the Waza Air say it too: the THR's reverb
reports "Plate: decay = 1.6 s stays where the device has it, because its Decay
knob is a percentage, not seconds", and the Air no longer calls a value copied by
a block that never reads it.

**The Mooer's MOD slots have no names** (found 2026-12-08). Its catalog names each
model's knobs ("FLANGER: Rate, Mix, Feedback"), but the module's fields are
`Rate`, `Level`, `Depth`, `Param4`, `Param5`, so a flanger's Feedback has no field
to land on and a measured resonance is reported and dropped: "no knob on FLANGER
takes the measured resonance (50 %), so it stays where the device has it". Every
other measured value reaches the unit (a THR delay's 391 ms / -9.37 dB / -12.77 dB
lines up on the GE150's delay). Closing it means a per-model slot alias - the
catalog's nth knob onto the module's nth field - which has to be confirmed against
the unit before it is written, because a wrong alias writes the wrong knob rather
than nothing.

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
