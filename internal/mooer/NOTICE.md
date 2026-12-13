# Mooer backend: data sources, attribution and scope

The Mooer backends in this directory are original Go code. They exist so a
guitarist can move a tone they made on one device they own to another device
they own, and understand what a preset contains. Nothing from a vendor's
software ships here: no editor code, no artwork, no documentation, and no
firmware.

## Where the facts came from

### GE150 Pro / GE150 Pro Li, GE150 and GE200 (`ge200.go`, `ge150.go`, `catalog.go`, `preset.go`, `ge200codec.go`)

- **Model lists and the "inspired by" column** are the vendor's owner's manuals'.
  The GE150 Pro / Pro Li manual (Annex 1, "AMPplifier modules"), the GE150 manual
  and the GE150 Max manual print the same 55 amplifiers, 26 cabinets and 151
  effects with the same "based on" text, so the three units of the family share
  one set of tables. The impulse-response slots the manuals keep behind the
  factory cabinets are named too, so that a preset selecting one reads back: ten
  on the GE200 and the GE150 Pro / Pro Li, whose manual puts them at CAB 27 to 36
  and shows them "EMPTY" until a file is imported, and 26 on the classic GE150,
  whose manual offers "26 user slots to load in your favorite 3rd party IR
  files". They are storage, not models, and sit outside the manuals' counts. The counts and the order of every module's list were
  cross-checked against the model tables the vendor's GE200 editor (Mooer Studio
  GE200 2.0.3) carries in its own binary, and against the GE150 Edit app's
  `preset.json`: a preset stores an index, so the order is the part that makes an
  index mean anything. A few labels follow the editor's spelling, which is the
  device's own (`J800`, `MTL ZONE`, `JET-FLANGER`).
- **What was corrected, and why.** An earlier table for the Pro carried 55 names
  of its own ("Deluxe Vib", "Brit 800", "Match DC30") with 13 FX types and 12
  drives. None of them appears in any manual, and the counts contradict the
  manual's own (8 FX, 20 drives, 151 effects in all), so the Pro now reads the
  family's tables and only its `.mo` layout is its own.
- **The `.mo` record layout** was reverse-engineered from single-preset files the
  devices themselves export, cross-checked against community converters. The
  checksum rule (the u16 sum of bytes 0x200..0x7FF) is verified against two real
  exports, and the cab block's MIC and TUBE knobs are selectors over the editor's
  own lists (ten microphones, four tube types).
- **Gain characters** (`character.go`) are the manuals' own, not an inference from
  the sound: the amp table gives each model a clean (CL), overdrive (OD) or
  distortion (DS) channel, and the manual's starting settings group the
  single-channel models by what they are played for (Jazz 120 and 65 US TW under
  clean, 65 US DX and UK 30 OD under edge of breakup, J800, PLX 100, HWT 103 and
  CITRUS 50 under classic rock, POWERBELL DS, TRI REC DS, PV 5050 DS and
  EV 5050 DS under metal, MARK V DS and SLOW 100 DS under lead). The same
  groupings were cross-checked against a published summary of that manual's
  tables (tonelify.com/gear/mooer-ge200, whose sources list the Mooer GE200
  owner's manual). Models neither source places are listed as unread rather than
  guessed. The GE100 Pro's spellings of the models the two families share are
  kept beside the family's, because each device is read back under its own names.
- **The GE100 Pro's gain characters** come from its own manual (MOOER, *GE100 Pro
  & GE100 Pro Li Owner's Manual* V02 2026.09.09): every row of the AMP table reads
  "Based on the clean/drive/overdrive/crunch/lead/distortion preamp channel of
  ...", and the model names carry the same channel (CL, OD, CR, DS, or CH1 to CH
  3). The table keeps the mapping only - which channel each model is - and its
  prose is not reproduced. A model the manual names without a channel (a one-voice
  amp) and the bass preamps stay unread.
- **The MOD module's knob names** (`modlabels.go`) are the names the GE200 shows
  for each modulation model, taken as facts from the label tables in its firmware
  as documented by the free *ge200-editor* project (MIT, `ge200/params.py`); none
  of that project's code is used. The manuals print the modulation models and a
  one-line description each but no knob names, which is why this one table needed
  another source. Every Mooer model this tool writes lists the same nineteen
  modulation models in the same order, so one table serves them; the GE100 Pro's
  eight extra models are left to its own generated table. What the mapping changes
  is which byte a knob is: a flanger's third slot is its feedback, a chorus keeps
  its depth in the fourth, and the slots a model does not use are no longer
  reported as `Param4` and `Param5`.
- **The delay module's knob names** (`delayKnobLabels`) follow the device's own
  per-type lists: the GE150 Edit app's `preset.json` carries one knob list per
  delay type, and the GE100 Pro editor's catalogue states the same names (level,
  feedback, time and the note division, plus THRES on the dynamic delay). The
  GE200's record after type and switch is level, feedback, a placeholder (the time
  is the 16-bit value at 0x35E), the note division at +5, the dynamic delay's
  threshold at +6 and the two-head delay's second division at +7. Two real exports
  carry 1/4 and 1/8 in the +5 byte while +7 keeps its default; the device's own
  live frame orders the same fields, and the firmware's value handlers name the
  bytes (0x59 SUB A, 0x5A THRES, 0x5B SUB B), as documented by the free
  *ge200-editor* project (MIT, <https://github.com/atahan26/ge200-editor>,
  `ge200/params.py`; facts only). A community
  converter (sonnm's `mooer.php`) reads the last byte as SUB-D - that byte is the
  two-head division, so following it would give every preset the same division.
- **The delay list has nine models, not eight.** The same firmware table numbers
  them to nine - plain models 1 to 7, DYNAMIC eighth, TWO-HEAD ninth - while the
  vendor editor it was first read from shows eight and leaves MOD out. The
  family's manual prints nine and the classic GE150's own app lists nine with MOD
  at index 4, so `mooerEffects["delay"]` carries all nine and a preset's DYNAMIC
  or two-head delay now stores the index the device loads.
- **The two-head delay's second time** is a wide field of its own, not a module
  byte: the editor's `ge200/preset.py` puts `delay_time` at record offset 350
  (file 0x35E) and `delay_time_b` at 352 (file 0x360), and its `params.py` says
  the firmware copies the second one into the model's TIME B. Both are written and
  read; a model without a second head leaves the second field at zero, which is
  what the editor leaves in a field a preset does not use.
- **Fixtures**: two community presets, described in `testdata/ATTRIBUTION.md`.

### GE100 Pro (`ge100pro.go`, `ge100procodec.go`, `ge100pro_catalog_data.go`)

- **The `.mo` format** was worked out from the behaviour of *Mooer Studio For
  GE100 Pro*, the vendor's own editor: an exported preset is a dump of the frames
  the device hands the editor over USB, and an import replays them. The layout is
  documented in `internal/mooer/ge100procodec.go` in our own words; the Go
  reader and writer are independent implementations, not derived code.
- **Model lists and knob labels** (`ge100pro_catalog_data.go`) are generated by
  `scripts/extract-ge100pro-catalog.cjs` from the model tables the editor ships
  in its own bundle. A preset stores a model *index*, so the order of these
  tables is what makes an index mean anything - without them a name cannot be
  turned into a number the device loads. What is reproduced is interface data:
  model names, the short knob labels shown on screen, and the hardware reference
  the editor records for each model. Neither the editor's code nor its assets are
  copied.
- **The delay module's knobs per model** (`ge100ProDelayKnobs`) follow the same
  table: the editor prints each delay model's knob names in order, so a knob's place
  in that list is its wire order. Four names are shared by every model; the dynamic
  delay adds THRES, the dual delay adds TIME B and SUB B, and SWEEP, VINTAGE and
  GALAXY add their own pair. That is how a preset carries the second head's time on
  this device. The wire order beyond the four shared knobs is read from the editor's
  list, not from an export of that model - the optional
  `MOOER_GE100PRO_EXPORT` test is where to confirm it against a file the unit wrote.
- **The modulation module's knobs per model** work the same way and from the same
  table (`ge100ProModKnobs`, `ge100ProModLabels`): the catalogue's count decides how
  many sliders a model has - three for most, four for a chorus, five for a modern
  flanger, an octave or a panner - and its names decide what each slider is called,
  so a tremolo's second knob reads as its Intensity and not as the shared table's
  Level. A test holds every model of both modules to the count its catalogue names.
- **The fx module's knobs per model** (`ge100ProFXKnobs`, `ge100ProFXLabels`) follow
  the same rule, including the compressor that shows six sliders: the shared preset
  carries six fx slots so that count fits, and the .mo records carry the first four,
  which is every fx slider their own models show.
- **Presets**: the writer synthesises the two-frame dump the device expects from
  the documented layout. It does not embed a vendor, factory or third-party
  preset; the committed fixture is this project's own reference tone.
- **Cabinets** (`ge100pro.go`, `ge100ProCabHints`): the editor records no
  hardware behind a cab, so the reference comes from the manual's own CAB table
  (MOOER, *GE100 Pro & GE100 Pro Li Owner's Manual* V02 2026.09.09, section 7).
  Only its facts are kept, in our own words - how many speakers of what size
  behind the five models whose own name is a model code (`EAGLE P412` is
  "ENGL Pro XXL 4x12", `AMPOG B118` "Ampeg B18 1x18", `CALI PH810` "Mesa
  Boogie PowerHouse 8x10") - because a speaker configuration is what a draft
  travels on. The same table states that positions 68 to 87 are empty slots for
  GIR or third-party IR files, which is why the catalog names `IR-1` to `IR-20`
  after the 67 factory cabinets.
- **Verifying against hardware**: the reader can be checked against a preset
  exported from a device the developer owns, by setting `MOOER_GE100PRO_EXPORT`
  (see `testdata/ATTRIBUTION.md`). No such export is redistributed here.

## Scope and limits

- **Interoperability only.** The purpose is reading and writing preset files for
  hardware the user already owns, and porting tones between such devices. No
  copy protection, licence check, firmware or account mechanism is touched or
  bypassed; nothing here defeats a technical protection measure.
- **No affiliation.** This project is not affiliated with, endorsed by or
  sponsored by Mooer Audio or any other brand mentioned. Product names, model
  names and trademarks belong to their respective owners and are used only to
  describe what a preset contains ("modelled after ..."), never to imply
  endorsement.
- **Taking it down is easy.** If a rights holder objects to any table or fixture
  in this directory, delete the generated data file (or the fixture) and
  regenerate/remove the affected feature; the code is written so the data it
  needs is confined to those files.
- **No vendor EULA was found to cite.** As of this writing neither
  mooeraudio.com nor the editor app bundle publishes a licence agreement or terms
  of use, so the contractual position could not be checked against a document.
  Anyone redistributing this project commercially should satisfy themselves on
  that point for their jurisdiction.
