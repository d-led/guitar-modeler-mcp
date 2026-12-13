# Roadmap

Where each piece of planned work stands, and the record of what settled it.
Anything described as implemented in the [README](../README.md) or the
[Quad Cortex page](quad-cortex.md) is done; a section below states what is
deliberately not built or still blocked on evidence.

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
(`internal/recipes`, ten entries, each with where its numbers come from), reached
as `guitar-modeler-mcp recipe list|search|show|apply` and one MCP tool with five
actions; and `guitar-modeler-mcp configure`, which asks for a gain character, a
space and an echo in the
words a player uses and calculates the milliseconds and seconds itself. Inside a
terminal the questions are gum menus when gum is installed; without gum the same
questions come from a built-in wizard — arrow keys, enter, or the number beside
an option; from a pipe the wizard reads numbered answers; and the flags answer
every question, so the pipeline runs unattended.

**The shelf is searched by an idea** (2026-12-11). A recipe carries `keywords`
(the words a player types when they do not know what it is called: "ping pong",
"slapback", "swell") and `when` (one sentence on reaching for it), and
`recipe search` ranks the entries by where each word hits — its own name before a
keyword, a keyword before a tag, a note last — saying which words each entry
answered and naming the words no recipe knows. Matching is at the start of a
word, so `slap` finds *Rockabilly Slapback* and `ping` does not find a note about
damping.

**A contribution is a file** (2026-12-11). The shelf is one JSON file per idea in
`internal/recipes/data/`, so two people adding a recipe never edit the same
lines, and a personal shelf beside it is the same format. `docs/recipes.md` says
how to add one; the build holds a contribution to what makes it usable: a note on
where its numbers come from, keywords that each find it, no two shipped files
naming the same recipe, and — the compatibility claim — every shipped entry
drafted on **every device that takes a preset file**, as a playable chain, with
the file each device writes read back by that device's own decoder
(`TestEveryRecipeInTheShelfReachesEveryDevice`).

**An idea travels by naming hardware or numbers** (2026-12-11). An effect
ingredient names the hardware it stands for (`name`, `ref`), and the draft now
prefers the model that stands for it when two models hold the same measured
values — a model that holds *more* of the numbers still wins, so naming hardware
never costs a measurement. That is what lets one recipe say "repeats that answer
each other across the field" and be drafted as the GP-200's `Ping Pong` and the
Mooer family's `PINGPONG` without naming either.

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

**Settled:**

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
  that parser, the cabinets this tool models state their speakers: Gigboard
  15/15, THR 16/16, the Mooer family 26/26 on each of the three GE150 models,
  GP-200 59/59 and the GE100 Pro 67/67 - its five code-named cabinets read from
  the manual's own CAB table, which states the configuration for each
  (`EAGLE P412` is an ENGL Pro XXL 4x12, `AMPOG B118` an Ampeg B18 1x18). The
  GP-200's three blank descriptions are filled from the community FX list the
  crate already credits (`US STO` is a 1x12, `Bellman 2` a 4x10, `Workman 2` a
  4x10 bass cabinet), so the one documented exception is `Dark Twin`, read from
  the Gigboard's model of the same cabinet (2x12) because the community list
  describes it as the amp. A model code alone is not a claim, which is why
  `J-120` and `MKBASS212` still state nothing. The ten acoustic instrument simulations and the user-IR slots are not
  cabinets and carry no class. The slots themselves have names where the manual gives them: ten on the
  GE200 and on the GE150 Pro / Pro Li (CAB 27 to 36), 26 on the classic GE150,
  and twenty on the GE100 Pro (positions 68 to 87), all behind the factory
  cabinets.
  A test holds this: a named cabinet either states its speakers or is listed as a
  documented exception.
- **A cabinet that states nothing** is read from a catalog that models the same
  cabinet, and a device that carries it under the same name keeps it; when nobody
  states it, the target's first cabinet stands in and the note says so
  (`Uncertain` on the harvested entry).
- **One echo and one room, one effect of each kind.** Neither the library nor
  the configurator builds a two-amp or dual-delay chain, because most targets
  have exactly one block of each, and the build refuses a shipped entry that
  names two effects of one kind ([how a recipe is added](recipes.md#adding-one)).
  The configurator asks for one gain, one space and one echo; a panning delay is
  one *model* that pans its repeats (`PINGPONG`, `Ping Pong`), not two delays
  placed left and right; and a player who wants "dotted eighth behind a plate,
  but only on the neck" writes it by hand in the intermediate preset. The
  devices are not equal here: the Gigboard's eleven chain slots are free and
  take a second delay (and its reader now reads both copies back with their own
  values), while every other writer has one slot per block and reports the
  second as *not placed* rather than dropping it. The registry says which is
  which (`Info.FixedChain`), and the `one-of-each` rule speaks only for the
  fixed ones - a second delay on the Gigboard is a rig a player meant.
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
  Pro Li, the GE150 and the GE150 Max print the same 55 amps with the same "based
  on" text, so the three units share one model list - and the GE200 ships that same
  list, which is where the channels come from: its manual's amp table prints each
  model's channel and its starting settings group the single-voice models. The
  class table therefore answers for the family, which is why
  `TestEveryAmpOfATranscribedManualIsDecided` names only the GE200 and the GE100 Pro
  as transcribed; with it 45 of the family's 55 are placed, and the ten it places
  nowhere (seven single-voice models and the three acoustic simulators) stay listed
  as unread.
  A hardware that arrives as two classed channels stays unread when a query names
  only the amplifier - the Triple Rectifier is a clean and a distortion model - and
  a name that says no channel keeps no class rather than taking the row the catalog
  lists first. A Mooer amp that stands for a bass amplifier carries the bass kind
  (six bass preamps on the GE100 Pro), so a bass recipe drafts there instead of
  being refused; the GE150 family lists no bass amplifier at all, and a bass tone
  there stands a guitar amp in and says so.

Still open, and not planned until a corpus exists:

- **A fitted mapping instead of written rules.** Naming an amp, a cabinet and the
  numbers could be learned from labelled audio+preset pairs - a take and the
  preset it was played through - rather than from the rules the draft applies.
  The recordings this project has carry no preset (the EGFxSet corpus supplies
  gain-class and effect thresholds, not device settings), so the rule-based
  draft, the harvest and the class tables are the deliberate alternative.
  Revisit only with a labelled corpus in hand.

## A bass recipe on a device that does not tag its bass amps

The Gigboard catalog marks its bass amps, and the THR's `BASS` selector group
says it; the GP-200's own list gives each amp a model name and the hardware it
stands for and no field that says guitar or bass, so a bass preset used to be
refused for that device. The text says it: five models are called "… Bass" and
one stands for a "bass amp", while the two Bassman models are guitar amps whose
maker's name only starts with the word, so the match is a whole word. A bass
recording now drafts onto the GP-200 with one of those five (`Classic Bass`), and
`--amp` still overrides the choice.

## A cabinet is replaced by its speakers

A whole-preset conversion scored cabinets by kind, tags and hardware, and a
cabinet's tags are what its name mentions: a Gigboard `1x8 Custom` (a
Champ-style combo) was drafted onto a Mooer **4x10 bass** cabinet, because the
target's 1x12 was named after an amp carrying a reverb tag and so shared one tag
fewer with the source. Cabinets are now graded by their configuration first — the
same box, then the same speaker size (a 12" stays a 12"), then the same number of
speakers — and the name and hardware only refine a tie. The same rig now reaches
`US DLX 112`, a 1x12 guitar cab, and the plan says what moved: *"the speaker
configuration moved: 1x8 became 1x12"*. A conversion that changes the speakers is
still a conversion, but it is no longer silent about the one thing a cabinet is.

## A preset moves between two models of one family

The four Mooer models are four different lists — and the classic GE150 writes a
JSON record where the others write the binary one — so a preset made on one is a
preset a person can want on another. `map` refused any pair of one family, while
the MCP tool did not, so the two surfaces disagreed about what was supported. Both
now take a family pair when `--model` (`target_model`) names where it goes, and
refuse it with that flag named when it does not: without a model there is nothing
to move to. A GE200 preset now lands on a GE150 Pro with every block kept.

A same-family map writes the source's own extension, so a preset named after its
file would be re-encoded over the preset it read. That write is refused and the
file is put back byte for byte: a conversion is not allowed to replace what it was
given, and the refusal names `--out` as where to write instead.

**A selector travels where the lists are shared.** A delay's subdivision, a cab
mic, a tube type are indices into a device's own list, so they were always
reported as "stays where the device has it" rather than copied — even onto the
same model. The plan now says whether the two devices count the same catalogues
(they do within a family), and there a selector travels as the entry it names.
Across devices it is named for what it is — *an index names an entry in the source
device's own list* — instead of claiming the target has no such knob, which it
does.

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

**The Mooer's MOD slots have names now** (found 2026-12-08, closed 2026-12-11). Its
catalog named each model's knobs ("FLANGER: Rate, Mix, Feedback") while the module
stored five unnamed slots, so a flanger's Feedback had no field to land on and a
measured resonance was reported and dropped: "no knob on FLANGER takes the measured
resonance (50 %), so it stays where the device has it". The manuals print the
modulation models and one description each but no knob names, so the names come
from the label tables in the GE200's own firmware, as documented by the free
*ge200-editor* project (MIT, facts only - see `internal/mooer/NOTICE.md`). Every
Mooer model this tool writes lists the same nineteen modulation models in the same
order, so `internal/mooer/modlabels.go` serves them all: a flanger's slots are
Rate / Mix / Feedback, a chorus keeps its depth in the fourth, a slow gear is Rise
/ Level, and the slots a model does not use are no longer reported as `Param4` and
`Param5`. A measured resonance now reaches the flanger's feedback, and a preset
reads back with the knobs the device shows.

**The delay module names each model's knobs, and reads its slots where the device
stores them** (2026-12-13). A delay shows level, feedback, time and the note
division; DYNAMIC adds its threshold as the fifth knob, so the catalogue now says
`Thres` there instead of `Param5`, and the four-knob models no longer report two
slots nobody set. The GE200's record after type and switch is level, feedback, a
placeholder (the time is the wide value at 0x35E), the note division, the threshold
and the second head's division — the byte after the placeholder (p3), not the last,
which is where the converter this code first followed read it. Two real exports carry
different divisions there (1/4 in one, 1/8 in the other) while their last byte keeps
the same default, and a community live-frame capture and the firmware's value
handlers say the same. The DUAL DELAY keeps the generic names: its fifth and sixth
knobs are the second head's time and division on the GE150 family, while the GE200
keeps that time outside the module, so one list of names cannot be true on both
devices until each layout is modelled apart.

Left open: whether the GE200's delay list has nine models or eight. The printed
manual lists nine (DIGITAL, ANALOG, DYNAMIC, REAL, TAPE, MOD, REVERSE, DUAL DELAY,
PINGPONG) and one community extractor counts nine, while the vendor editor's table
this catalogue follows has eight, and the firmware numbers its delay models with
DYNAMIC and TWO-HEAD eighth and ninth — as if the list included a model the editor
does not show. A real export whose delay is not DIGITAL settles it; until then the
labels are keyed by model name, never by index.

## Legality rules for a chain

**Started, deterministically.** `internal/chain` holds the rules a device plays
by as plain code - one amp, its cab after it, one of each model on a device whose
chain has one slot per block - and answers with a named rule, the block and the
reason. Reachable as `guitar-modeler-mcp validate <preset>` and the `validate_preset` tool, for
any format the tool reads.

**The shape of a device is a rule's input, not the chain's.** "One of each model"
is true of a fixed chain and false of the Gigboard, whose eleven chain slots take
the same model twice - a rig a player meant. The registry says which is which
(`Info.FixedChain`), the rule asks it (`chain.Options`), and the writer reports a
block a taken slot could not hold. Two of the three "rules beyond order" this page
used to promise came out differently when they were built:

- **A gate before the amp is not a rule.** It fails on the Mooer family, whose
  fixed chain puts its noise gate *after* the cab (fx, od, amp, cab, ns, eq, mod,
  delay, reverb), so a device-neutral version would fire on every Mooer preset
  that uses one. Where a gate belongs is the device's business, and a rule has to
  be true of every device it speaks for.
- **An effect the device has no knob row for** is not a chain question either: it
  is answered per device by the value report (`convert.Carries`, `WhyNotKnob`,
  the `not placed` lines), which says whether the knob exists and what it
  measures.

Still open, and deliberately not built yet:

- **No compiled form.** A ROBDD was the fallback for rules that interact, and the
  rules there are do not. Reach for it when a rule's validity depends on another
  rule's outcome, not before; ADD/SMT only if numbers must be solved together (a
  delay that must fit the tempo *and* the device's range, say).
- **Parallel chains are unjudged.** Two amps in parallel, two cabs in lanes: a
  rig somebody meant, and no rule here knows better.
- **A device file's own order is not re-judged.** A decoder reads a Mooer file
  into the Mooer's module order and a GP-200 file into its eleven blocks, so the
  chain a device file decodes to is the device's own by construction; a neutral
  preset is what the rules judge.
