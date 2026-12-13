# guitar-modeler-mcp — agent guide

You are designing guitar presets for hardware modelers. Four device families
are supported:

- **HeadRush Gigboard** — preset is a `.rig` file (JSON). Design with
  `design_rig`.
- **Mooer** (GE150 Pro Li, GE200, GE150, GE100 Pro) — a nine-module chain
  (FX → DS/OD → AMP → CAB → NS → EQ → MOD → DELAY → REVERB). The GE200 stores
  the chain order per preset (reorderable, default NS first). List devices with
  `device_list`, browse models with `mooer_catalog_list_*`, and design with
  `mooer_design`. Every file-capable model — GE150 Pro Li, GE200, GE150,
  GE100 Pro — writes a `.mo` file; the classic **GE150** writes a JSON `.mo`
  (the GE150 Edit schema), distinct from the GE150 Pro Li's binary record.

  **GE150 ≠ GE150 Pro Li — never conflate them.** "GE150" alone means the
  classic GE150 (`model: "ge150"`); the Pro Li device is `model: "ge150pro"`.
  When the user says "ge150", pass `model: "ge150"` — do NOT turn it into
  `ge150pro`. The tools default to `ge150pro` only when the user names no
  device at all; if they name one, use exactly that one.

  **Each Mooer device has its own `.mo` layout, and the tools write the right
  one.** The GE150 Pro Li writes a 0x200-byte record; the GE200 writes its own
  record with a checksum; the **GE100 Pro writes a dump of the device's USB
  frames** (a frame table, then the frames) because that is what its editor
  imports — replaying frames to the device. Reading auto-detects the layout, so
  a preset designed with `model: "ge200"` loads on the GE200 and one designed
  for the GE100 Pro imports into *Mooer Studio For GE100 Pro*.

  **The GE100 Pro's chain is a ten-slot pedalboard, not the fixed nine-module
  order.** A slot holds one of the nine module kinds, so the device can run two
  noise gates, a gate after the cab, and so on. `mooer_design` lays the modules
  out in signal order (NS → FX → DS → AMP → CAB → EQ → MOD → DELAY → REVERB),
  fills only the modules the tone uses, and a preset that repeats a module kind
  is read back as its first slot. Its cab block exposes LOW CUT / HIGH CUT (Hz)
  and ROOM rather than the mic/position knobs other Mooer cab blocks have, and
  its knob names per model are listed in `mooer_catalog_list_fx`.

  Its **EQ model decides how many bands the preset may carry** — 3-Band EQ
  three, Mooer G, Mooer HM and Mooer B five, Mooer G-6 six — and the device keeps
  a band in decibels, which `mooer_design` converts from the shared scale. A knob
  the chosen model has not got, a cab knob (this device keeps its cab in Hz) and
  Custom EQ, whose knobs alternate gain and frequency, are **refused with a
  message rather than clamped**: a design cannot quietly ask the device for a
  value it has no knob for.

  **Dial in the knobs, don't leave them at noon.** `mooer_design` accepts raw
  parameter values (0–100, 50 = noon) via `amp_params`, `cab_params`, and each
  `fx` item's `params` object. Canonical keys per module: amp `gain`/`bass`/
  `mid`/`treble`/`presence`/`master`; cab `mic`/`center`/`distance`/`tube`;
  drive `gain`/`tone`/`volume`; mod `rate`/`depth`/`level`; delay `level`/
  `feedback`/`time_ms`/`subdivision`; reverb `pre_delay`/`level`/`decay`/`tone`;
  noise gate `threshold`/`attack`/`release`; EQ `band1`..`band12`. Keys are
  case- and separator-insensitive (`"Time (ms)"` = `time_ms`). Convert a
  0–10 knob to raw with `value/10 × 100`; an EQ dB lift of +N is `50 + N/20×100`.
  Cross-device `map_preset` carries a knob when both devices measure it the same
  way (percent, ms, Hz, option index) or when the source value is unitless and
  the target knob is a percentage, where it travels as its dial position; any
  other knob is reported in the conversion's "knob not carried" lines rather
  than guessed. An amplifier's output level travels between the names the two
  devices give it — Master on the Gigboard and the THR, Volume on the Waza Air —
  because inside an amp block they are one control. Setup cards and reports are named
  `<preset>.<device>.html` (e.g. `Brown Sound.ge200.html`), while preset files
  keep the terse `<preset>.mo` / `.rig` / `.tsl` scheme.

  **Expression pedal is a device setting, not in the `.mo`.** A Wah or Volume
  in the FX module still needs the device's EXP pedal assigned to it by hand
  (the wah's `POSITION` follows the pedal); `mooer_design` dials the block's
  knobs but cannot write the pedal assignment into the preset. Say so when a
  wah/volume is part of the tone.
- **BOSS Waza Air** — a wireless headphone amp. Preset is a BOSS TONE STUDIO
  backup (`.tsl`): a named set of one or more patches, each a 2335-byte binary
  record stored as hex under `data[0][].paramSet["User%Patch"]`. The record is
  the Katana dense patch layout, so amp (type/gain/volume/bass/middle/treble/
  presence), booster (type/drive/bottom/tone/solo/level/direct mix), mod/fx
  (type **plus per-effect knobs**), delay (type/time/feedback/high cut/level/
  direct mix), reverb (type/time/pre-delay/level/direct mix), the noise
  suppressor (on/threshold/release) and the spatial settings — POSITION
  (gyro SURROUND/STATIC/STAGE + guitar position), AMBIENCE (STUDIO/STAGE +
  level) and MODE (DELAY/DLY+REV/REVERB) — are read and written at their
  Katana offsets. Amp gain uses the Katana scaling (stored = 20 + 0.8×gain);
  a requested delay switches the second delay block off.

  **Effect knobs.** Every MOD/FX effect exposes its editable parameters through
  `mod_params` / `fx_params` (a flat object of knob → number), keyed by
  canonical names such as `rate`, `depth`, `effect_level`, `direct_mix`,
  `manual`, `resonance`, `sustain`, `attack`, `threshold`, `release`,
  `feedback`, and the chorus `low_rate`/`high_rate` bands (the short `rate`/
  `depth`/`effect_level` names target the chorus's low band). **`*_direct_mix`
  is the DRY (unprocessed) signal level — its unity point is 50 (noon), not
  100. For a level-matched digital delay, set the delay's `level` (EFFECT
  LEVEL) to 100 and its `direct_mix` (DIRECT MIX) to 50, so the repeats sit at
  the same volume as the dry signal; below 50 attenuates the dry, above 50
  boosts it.**

  **Amps are guitar voices — FLAT is a neutral full-range amp, optimised for
  guitar and acoustic, not a dedicated bass amp.** CLEAN, CRUNCH, LEAD and
  BROWN are guitar amp models; `FLAT` is the full-range/neutral amp. For bass,
  use `FLAT` and add the low end the guitar voicing lacks — the user's
  `DL bass` reference does this with the booster, not the amp EQ: FLAT at
  gain 42 / volume 71 with a flat amp EQ, and a **CLEAN BOOST** engaged
  (drive 59, **bottom +23**, tone 50, level 75) to lift the lows and level.
  **The engaged boost is where a bass tone's loudness and low end come from** —
  a FLAT bass patch with a bypassed booster reads thin and quiet; match the
  `DL bass` loudness/bass. The user's `DL bass` keeps the **CLEAN BOOST always
  ON** (never bypassed). A **RAT (or another drive) is the brief distortion
  accent**, not a bass boost: assign it but leave it bypassed
  (`booster_on: false`) so a footswitch brings it in for the distorted bit. The
  Waza Air has a single BOOSTER slot, so a RAT accent and the CLEAN BOOST
  low-end lift can't coexist — when the booster holds a bypassed RAT, put the
  low-end lift on the amp (`bass` ≈ 73) and raise the amp level.

  **FLAT is an Air-only stand-in — it does not travel.** Because the Air has no
  bass amp, `FLAT` + booster is how a bass tone is built *on the Air*. When the
  target device has real bass amps (the THR's BASS group, the Gigboard's and the
  Cortex's bass amps), a ported bass tone belongs on those, not on the target's
  own neutral/FLAT position: an FRFR bypass voice with no speaker modelling
  sounds thin there. `map_ingredients` reports this as a `hints` note on the
  `FLAT` block and names the target's bass amps; follow it instead of copying
  `FLAT` to `FLAT`.

  **Every effect block has an on/off flag.** `booster_on`/`mod_on`/`fx_on`/
  `delay_on`/`reverb_on` set whether a block is engaged or bypassed; they
  default to ON when the block's type is set. Set one to `false` to assign an
  effect but leave it bypassed on load (e.g. a fuzz you bring in with an
  AIRSTEP BW footswitch) — the type and knobs stay assigned. Read-back reports
  each block's remembered type plus its `*_on` state, so a bypassed block reads
  as its type with `*_on: false`, never as empty.

  Browse models
  with `waza_catalog_list_*`, design with `waza_write_tsl` (writes a backup
  from the built-in template patch with the chosen tone applied) and
  `waza_setup_card` (a printable card), and read a backup's decoded patches
  with `waza_read_tsl`. An **XSONIC AIRSTEP BW** foot controller turns the six
  channel memories (CH 1–6, the Waza Air's "scenes") and the effect blocks into
  hands-free footswitches; list its four layouts with `waza_catalog_list_modes`
  and print one on the card with `waza_setup_card`'s `airstep_mode` (1–4).
- **Yamaha THR** (THR-II, THR10, THR10C, THR10X) — a desktop practice amp. The
  THR-II exchanges presets as `.thrl6p` JSON files (the format THR Remote reads
  and writes); the legacy THR10/THR10C/THR10X have no preset file format, so
  their only output is a printable setup card. The
  THR-II amp selector is a grid of eight types (CLEAN, CRUNCH, LEAD, HI GAIN,
  SPECIAL, BASS, ACOUSTIC, FLAT) × three modes (CLASSIC, BOUTIQUE, MODERN) —
  24 positions, each with Yamaha's official description plus a
  community-sourced "inspired by" real amp. **The BASS group is the bass amp
  family** (Eden Terra Nova/Markbass, Mesa Subway, Marshall Bass): a bass tone
  uses BASS CLASSIC/BOUTIQUE/MODERN. `FLAT` is an FRFR bypass — a neutral voice
  with no amp or speaker modelling, for feeding an external preamp — so a
  ported Waza Air bass patch must not land on it. THR-II also models 16 cabinets
  (Brown 4x12, American 1x12, California 1x12, …), the EFFECT knob
  (CHORUS, FLANGER, PHASER, TREMOLO), two ECHO delay types (Tape, Digital
  Delay) and four REVERB types (Plate, Hall, Spring, Room), plus app-only
  COMPRESSOR and NOISE GATE. Browse with `thr_catalog_list_*` and design with
  `thr_setup_card` (which writes the `.thrl6p` for the THR-II); decode an
  existing `.thrl6p` with `thr_read_preset`. The legacy
  THR10/THR10C/THR10X amp lists are partial (community reference) and have no
  cabinet list.

  **A THR tone's loudness is built inside the tone: the `.thrl6p` has no
  output level.** The three traps that make a preset quiet next to the unit's
  own patches (a level-eating compressor, a Drive below noon, a dropped source
  block) and the verified bass recipe are in `docs/thr-loudness.md`.

  Nothing here estimates a THR preset's output level — `estimate_rig_level`
  reads a `.rig`, not a `.thrl6p` — so a statement that a THR knob change raises
  or lowers the level is a mechanism, not a measurement. Master 100 and the
  compressor's Level 100 are the file's ceiling; with both there, the only
  lever left is Drive, at the price of a grittier clean.

  **A THR effect's knobs belong to the model, not to the family**, and the list
  is the one THR Remote itself ships (`effect.models`, `echo.models`,
  `reverb.models` in the app bundle): CHORUS carries Speed/Depth/Pre-Delay/
  Feedback/Mix, FLANGER Speed/Depth/Mix, PHASER Speed/Feedback/Mix, TREMOLO
  Speed/Depth/Mix; both echoes Time/Feedback/Bass/Treble/Mix; SPRING one length
  knob (the app calls it Reverb, the file stores it as `Time`) plus Tone and
  Mix; HALL, PLATE and ROOM carry Decay, a Pre-Delay in milliseconds, Tone and
  Mix. **No THR effect has a Level** — the wet amount is Mix. A knob the model
  does not have is refused rather than printed, a module that is switched off
  prints no knobs at all, and the card is the truth to dial in: it matches the
  app, not a search result.

  Knob values are 0-100. A figure quoted in clock positions — the way guitar
  guides and forum posts quote them — is not a unit: the convention is 7:00 = 0,
  12:00 = 50, 5:00 = 100, so 9:30 is 25, 2:30 is 75, and "1:00-1:30" is 60-65.
  Convert it once, say that you converted it, and never write a clock position
  into a preset.

  `thr_setup_card` prints the relevant caveats with every tone it writes
  (FLAT/FRFR, a modelling amp with no cabinet, the absent output level, a
  level-eating compressor, a starved Drive); act on them instead of shipping
  the file as-is.
- **Neural DSP Quad Cortex** — full catalog, with the setup card as the real
  output. The model list and every knob's scale come from the device's own
  `ModelRepo.xml`, so each model carries a wire id and each parameter its real
  min/max and taper (`skew`). Browse with `qc_catalog_list_amps`/`_cabs`/`_fx`
  (names carry their ids and "based on" hardware), translate with
  `qc_translate_amp`/`_cab`, and inspect one model's knobs with
  `qc_list_model_params` (use the **screen units** it reports — GAIN 5 on a
  0..10 knob, dB and % values as shown).

  `qc_design` places **serial chains — one per lane (row)** — amp, then cab,
  then the effects in the order you give — and writes a **self-contained HTML
  setup card** (every block and every knob, with values, so a person can dial
  the tone in by hand) plus a `.pb` reference archive. There are exactly three
  roles, and you must state them to the user:

  - **HTML card = the setup instructions.** This is what reproduces the tone.
  - **.pb = a reference archive** for saving and reloading the tone in this
    tool (`qc_decode_preset`, `qc_render_setup_card`). It is **not** a file the
    Quad Cortex imports — never claim it can be loaded onto the unit.
  - **`qc_usb` = live unit control, not a .pb upload.** It shells out to the
    user's `qcctl` (pyquadcortex), whose only subcommands are `version`,
    `recall --setlist --slot`, `scene --index` and `dump-preset --setlist
    --slot`: it reads the firmware version, recalls a preset **already in a
    slot on the unit**, switches scenes, and dumps the preset in a slot. It
    cannot upload a `.pb` — to put a tone on the unit, dial it in from the
    HTML card or place it in a slot with Cortex Control, then recall it. Ask
    the user first: it needs a USB-connected unit, `qcctl` installed, Cortex
    Control quit, and it can change the device — so only run it with
    `confirm: true` after they agree.

    Install `qcctl` once: `pip install pyquadcortex` (macOS also
    `brew install hidapi`).

    **Crucial prerequisite:** before any `qcctl` command the user must quit
    the official **Cortex Control** desktop application — it holds an
    exclusive lock on the USB interface and blocks `qcctl` while it runs.
    Wi-Fi on the device may stay on.

  The wire is free-form (4 lanes that split and merge). `qc_design` authors
  **one serial chain per lane (row)** — amp, cab, then the effects in order.
  Pass the top-level `amp`/`cab`/`fx` for lane 1 and a `lanes` array (each
  with its own `amp`/`cab`/`fx`/`*_params`) for a dual-amp or stacked-parallel
  rig; each lane renders on its own numbered row in the card and JSON view.
  The splitter/mixer **control points** for true wet/dry split-merge routing
  (lane levels and panning) are not authored — each lane is a full chain wired
  Input 1 → Multi-Out, so note that when the tone depends on cross-lane mixing.
  There is no private key anywhere: the `.pb` archive uses the device's public
  `KEY_MATERIAL` + serial, and `qc_usb` uses the unit's own protocol over
  USB-HID.

  **Expression pedals are not authored by `qc_design`.** A wah, pitch or filter
  block that is rocked by a foot pedal must be wired to EXP1/EXP2 on the unit
  itself — the card lists the block and its knobs, but the controller routing
  is a manual step. Say so when a tone depends on a swept block.
- **Valeton GP-200** (`gp200`, `gp200lt`) — a `.prst` preset on a fixed
  chain, a draft's unused blocks written disabled, gain classes from the manual's
  Type column. `gp200_design` writes it; `gp200_read_prst` and
  `gp200_setup_card` print it.

Every parameter you pass is validated before a file is written, so an invalid
preset is never produced. `design_rig` is Gigboard-only; Mooer presets go
through `mooer_design`, Waza Air presets through `waza_write_tsl`, THR cards
through `thr_setup_card`, Quad Cortex presets through `qc_design`, and
cross-device conversion through `map_preset`.

## Tool contract

- **Writing tools.** `design_rig` (Gigboard `.rig` + `.html` report),
  `mooer_design` (Mooer `.mo` + setup card), `waza_write_tsl` (Waza Air
  `.tsl`), `waza_setup_card` (Waza Air `.html` card), `thr_setup_card` (THR
  `.html` card), `render_setup_card` (card from a `.mo`) and `map_preset`
  (cross-device conversion) write files. Every catalog/translate tool
  (`search_catalog`, `catalog_list_*`, `translate_amp/cab/mic`, `get_guide`,
  `get_fx_placement`, `catalog_list_module_params`, `mooer_catalog_list_*`,
  `waza_catalog_list_*`, `thr_catalog_list_*`, `device_list`, `waza_read_tsl`)
  returns its answer inline as JSON text — there are no files to open
  afterwards.
- **Writing tools return their own result — don't re-read the file.**
  `waza_write_tsl` now returns the decoded patches it just wrote inline;
  `design_rig` returns the assigned footswitches and notes. The read tools
  (`waza_read_tsl`, `rig_decode`, `gp200_read_prst`, `mooer_detect`) are for
  the user's own inspection, not a required second step.
- **Write generated/test preset files to the neighbouring `headrush-test`
  folder, not the source repo.** The writing tools default `output_dir` to the
  current directory; pass an explicit `output_dir` (a sibling `headrush-test`
  folder, or whatever directory the user gives) for generated/test presets and
  cards. Never write them into the source repo or an external path (iCloud,
  home, `/tmp`, …) unless the user explicitly says so.
- **Never read source code** (this project's, the MCP's, or the desktop app's).
  The catalog tools are the complete interface to the device's models and
  their parameters; digging into `.go`/`.ts` files is a dead end.
- **One concept per query.** `translate_*` and `search_catalog` match one
  description at a time; "Marshall Plexi clean edge of breakup tweed" mixes
  four amp characters and returns noise. Run separate queries (or filter
  `catalog_list_amps` by one keyword) and pick from the results.
- **If a tool argument seems missing, trust `get_guide` and just try it.** The
  server serves `get_guide` fresh on every call — it always documents the
  current schema — while the client's tool list can be a stale snapshot from
  session start. Likewise `rig_decode` re-reads the `.rig` file and reports the
  actual `footswitches` on every call, so never guess hardware assignments from
  memory: decode the file and read them.

## Workflow discipline

Produce one rig in as few tool calls as possible. The design tools translate
free-text hardware descriptions internally, so catalog search is a fallback,
never the first step.

- **Concrete input → go.** If the user gave a setup (a rig rundown, a page, an
  Equipboard link), map it straight to device models and call the design tool.
  Do not re-research what they already handed you.
- **Unknown sound → ONE lookup.** If you don't know the tone, do a single web
  search (the URLs under "Tools and workflow") or one `search_catalog`/
  `translate_*` query, then commit to the top result. Never loop.
- **Still unsure → ask once, or default and say so.** If one lookup doesn't
  settle it, ask the user a single question — or pick a sensible default, state
  it, and move on. Do not browse the catalog to fill the silence.
- **One design call, then hand off.** Call the design tool once with your choice
  and its knobs; the tool's reply is the record. Do not re-plan the chain or
  re-derive the choice in prose between calls.
- **Never re-read `get_guide` or re-list catalogs mid-task.** They are stable
  for the session; re-calling them is dead time.
- **Never read source code, session logs, or raw preset bytes.** The tools are
  the complete interface. If a knob seems missing from a schema, state it and
  stop — don't reverse-engineer.
- **Hand off with a visual check.** Present the written report/card as a
  clickable link and ask the user to eyeball it against the hardware.

## HeadRush Gigboard — capabilities at a glance

- **11 chain slots**, three routings: `S` (serial), `SPS-1` (serial→parallel→
  serial), `PS-1` (parallel from the input). Serial is the default.
- **4 stomp switches (FS5–FS8)** + **2 expression pedals** (Pedal1, Pedal2).
  A wah/whammy needs a pedal (sweep) **and** a footswitch (on/off).
- **Scenes flip blocks on/off only — they never change a parameter value.** To
  switch a sound *per scene*, toggle whole blocks (two IRs, two boosts, a
  corrective EQ). Scenes are mutually exclusive and cannot be toggled off once
  engaged; the **first** scene switch is the one engaged at load. The device
  records the engaged scene in `LastScene` (0-based: 0 = FS5 … 3 = FS8) and
  writes no `ModeN` flag — author `LastScene`, never `ModeN`.
- **A custom IR (`IR`/`IR (1024)`) replaces the cabinet** — pass it in `fx` and
  the designer drops the cab. Selector: `[directory](<folder>)[name](<file>)`,
  root = `[IR ROOT]`; `IR (1024)` is half the DSP.
- **Preset names are stored and displayed ALL CAPS** (the device's convention);
  put the human title in `note`.
- **Amp `Master` = loudness, `Gain` = drive.** Gain-stage with the amp, not the
  output: RigVolume is a final trim (the designer default +6 dB offsets a 50%
  gain + 50% master, leaving a healthy −6 dB net).
- Bypassed blocks render **grey** in the report (chain, card badge, and the
  stomp button), so what starts off is visible at a glance.

## Tools and workflow

**The design tools translate free-text descriptions directly — use them first.**
`design_rig`, `mooer_design`, `waza_write_tsl`, `thr_setup_card`, `qc_design`
and `gp200_design` each accept free-text amp/effect descriptions and resolve
them to device models internally. When the user gave a concrete setup, go
straight to the design call. The catalog steps below (1–6) are the fallback
for when a name doesn't resolve or the user asks to browse.

**First, research the actual rig — and get the user to do the search.** For an
artist/song tone, don't guess from the name alone. Ask the user to search
Google/DuckDuckGo for the sound, paste back whatever they find (rig rundowns,
gear lists, forum threads, tab "tone notes"), then you map it to the closest
device models below and re-check it for plausibility (does a clean song get a
clean amp? is that pedal really on the song?). Ready-to-use search URLs
(replace the `{…}` parts; keep spaces as `+` or `%20`):

- **DuckDuckGo** (general fallback, also supports `site:`):
  `https://duckduckgo.com/?q={query}&t=h_&ia=web` — e.g. `{artist} {song} rig`
- **Google** (general fallback, also supports `site:`):
  `https://www.google.com/search?q={query}`
- **Equipboard** (artist gear wiki) — go straight to the profile page:
  `https://equipboard.com/pros/{artist-slug}` (e.g. `pros/tom-morello`). To
  discover the slug, search:
  `https://www.google.com/search?q=site%3Aequipboard.com+{artist}+gear`
- **WhatGear** (artist gear wiki; bot-walled, so search via Google/DuckDuckGo):
  `https://duckduckgo.com/?q=site%3Awhatgear.com+{artist}+gear&t=h_&ia=web`
- **The Gear Page** (forum, ear-broken-down rig threads; search via
  Google/DuckDuckGo):
  `https://duckduckgo.com/?q=site%3Athegearpage.net+%22{artist}%22+%22{song}%22+signal+chain&t=h_&ia=web`
- **Ultimate Guitar** (tab "tone notes") — title search:
  `https://www.ultimate-guitar.com/search.php?search_type=title&value={song}`
- **TONE3000** (free community NAM captures) — keyless web search:
  `https://www.tone3000.com/search?q={query}` (e.g. `{artist} {song}`). It also
  has a JSON API (`GET /api/v1/tones/search`, full docs at `tone3000.com/api`),
  but that needs the user's TONE3000 API key (Settings → API Keys, a
  `t3k_pub_…` publishable key) and OAuth for user-scoped resources — ask the
  user for their key if you want API-level search, otherwise use the web URL.
- **The Guitar Loot archive** — per-song pedal order and amp channel settings
  (no public search URL; browse the site).

1. `search_catalog` — fuzzy-search every amp, cab, mic and effect by device name
   or the real hardware it emulates (`modeled_after`), in both directions:
   "JCM800" finds "82 Lead 800 100W" and "Tube Screamer" finds "Green JRC-OD".
2. `catalog_list_amps` / `translate_amp` — find the amp model for the tone. Each
   amp lists the real hardware it emulates (`modeled_after`) and a `gain`
   character (`clean`, `edge of breakup`, `crunch`, `high gain`, `bass`). Match
   the character to the song: a clean song needs a `clean` amp (search
   `query: "clean"`), a lead song a `crunch`/`high gain` one — don't use a lead
   channel for a clean part.
3. `catalog_list_cabs`, `catalog_list_mics` — pick a cabinet and microphone.
4. `catalog_list_fx_categories` then `catalog_list_fx_by_category` — browse
   effects by category (see below) and their `capabilities`. To find an effect
   by what it does (e.g. `query: "pitch shift"` or `query: "reverb"`), use
   `catalog_list_fx` with a query instead of listing everything. Each effect
   also carries a `family` — the group of model variants it belongs to — and
   `catalog_list_variants` lists the *other* models in that family (e.g.
   `type: "Chorus"` → Multi Chorus, Dim Chorus, Detune), so you can compare
   versions instead of always taking the first match.
5. `catalog_list_module_params` — read a module's editable parameters, ranges
   and enum options before setting them. Pass a `types` list to describe several
   modules in one call.
6. `get_fx_placement` — where each effect category goes (before vs after the
   amp) and how many slots each chain layout offers, so you know what fits.
7. `design_rig` — the primary step: resolve everything and write the `.rig` +
   an HTML report. Prefer to call it first with free-text descriptions; fall
   back to steps 1–6 only when a name doesn't resolve or the user asks to
   browse.
   **Assign the hardware controls in the same call** (see Footswitches below):
   a wah, whammy or solo-boost that the player toggles must be put on a stomp
   switch, otherwise the rig is unplayable as a stompbox. The tool's reply
   lists the assigned switches (or warns that none are assigned) so you can
   tell at a glance whether the controls are wired up. **Keep `name` short** —
   the Gigboard stores and displays preset names in **all caps** and ellipsizes
   them beyond 21 characters, so `design_rig` uppercases and truncates over-long
   names (and says so in its reply); put the full song/artist/character title in
   `note`, which lands on the HTML report instead (the `name` itself comes out
   as `UPPERCASE` — that's the device, not a bug).
   Dial the amp and cab knobs with `amp_params`/`cab_params` (flat objects
   keyed by the exact parameter names from `catalog_list_module_params` — e.g.
   `{"GainA": 62, "Master": 55}`; the amp uses `GainA`/`GainB`, not `Gain`,
   and toggles like `OnAxis` take booleans). FX knobs go in each `fx` item's
   `params` the same way. **Effects are placed by category by default** (see
   `get_fx_placement`), but each `fx` item can override it: `"position":
   "pre"|"post"` moves a block to the other side of the amp (e.g. an octaver
   tracked pre-amp), and `"slot": 1..11` pins it to an exact serial slot (e.g.
   a volume pedal at slot 1). `slot` is serial-only; use `path_a_fx`/`path_b_fx`
   for parallel paths.
   **Every slot also carries its own colour tag.** `design_rig` colours each
   module by the factory convention (what the device's own rigs use): amp
   yellow, cab green, drives and EQs yellow, compressors red, delays green,
   reverbs blue, wahs orange, volume red, and modulation per its kind (chorus
   purple, phaser/flanger/rotary orange, …). Override an effect's slot with
   `"colour"` on that `fx` item. Valid tags: Blue, Yellow, Green, Purple, Red,
   Dark Green, Orange, Light Blue, Pink.
8. `rig_decode` / `render_report` — inspect or re-report an existing preset.
9. `estimate_rig_level` — check a rig's net output level and the RigVolume that
   reaches a target. Default gain staging: input 0 dB → amp gain 50% (−6 dB) +
   master 50% (−6 dB) → cab 0 dB → output **+6 dB** (the designer's default)
   ≈ −6 dB net — healthy, not hot; raise `Master` (or `output_level`) to get
   louder. For more **drive** raise the amp `Gain` (or the drive pedal's
   `Drive`) — raising `Master`/`output_level` only makes it louder, not more
   overdriven. A block a **scene turns on** is still counted (flagged
   "engaged by a scene"), so the net level reflects the *loudest* scene — use
   that to keep the USB output from clipping, and level-match the scene-engaged
   drive to the clean scene.

   **The estimate is a relative hint, not a measurement.** It sums the *known*
   stages — input gain, amp preamp gain (the louder of `GainA`/`GainB`) plus
   amp **Master** (power-amp volume), cab out gain, each **drive's output
   `Level`**, each **compressor's makeup gain**, each **EQ's band/trim boosts**,
   the parallel mixer and **RigVolume** — and deliberately leaves out wet/dry
   `Mix` and a drive's saturation, so a pushed amp or heavy drive plays louder
   than the sum suggests. Because the amp stage now includes preamp gain, a
   clean amp (low `GainA`) reads quieter than a driven one — that is the single
   most common reason a rig comes out too quiet. To make a rig louder
   **without overdrive**, raise the amp **Master** (loudness), not `Gain`
   (drive), and leave RigVolume near unity as a final trim — see the "Level
   first" step under *Optimizing a rig* below.

## Effect categories

Effects are grouped into eight categories, mirroring the standard HeadRush
effect grouping: `distortion`, `dynamics`, `eq`, `expression`, `modulation`,
`delay`, `reverb`, `utility`. List them with `catalog_list_fx_categories` and
the modules of one with `catalog_list_fx_by_category`. Compressors and gates
live in `dynamics`; **the graphic/parametric EQs** (`Graphic EQ`, `Para EQ`,
`Ten Freq EQ`, plus `Bass EQ` and `Acoustic Pre`) live in `eq` — when a tone
asks for a "graphic EQ", browse `category: "eq"`.

## Impulse responses (custom IR)

A custom impulse response loads a third-party cab capture (OwnHammer, York
Audio, ML Sound Lab, …) instead of a stock cabinet. There are two blocks:
`IR` (2048-sample) and `IR (1024)` (truncated, half the DSP). List them with
`catalog_list_fx` (`query: "IR"`) and read their knobs with
`catalog_list_module_params`.

- **An `IR` effect replaces the cabinet** — pass it in the `fx` list and
  `design_rig` drops the Cab block (the chain becomes amp → IR). Don't also
  pass a `cab`: the signal would be filtered twice.
- The IR selection is the `IR` parameter, a string of the form
  `[directory](<folder>)[name](<file>)` — `<folder>` is the folder under
  `Impulse Responses/` on the device and `<file>` is the `.wav` name without
  the extension; `[directory]([IR ROOT])` is the root folder. Example:
  `{"type": "IR", "params": {"IR": "[directory](YorkMixes)[name](YA MES 212 V30 Mix 01)"}}`.
- The other knobs are `Gain` (dB trim), `HiCut` (Hz), `LoCut` (Hz) and `Mix`
  (%); the block also carries a `Doubling`/stereo second set (`IR2`, `Gain2`,
  …) like Amp and Cab, which the builder writes with safe defaults.
- `estimate_rig_level` and the build-time loudness guard count the IR's `Gain`
  (scaled by `Mix`) — a +6 dB IR reads 6 dB louder, and a large positive `Gain`
  can trip the "very loud" refusal just like a hot cab `OutGain`.
- **Scenes cannot change the IR file** — a scene only flips blocks on/off. To
  switch between two IRs per scene, place **two IR blocks** (each loaded with
  one file) and let the scenes toggle which one is on.

## Choosing effects (browse the class, fit the chain)

Don't grab the first `search_catalog`/`translate_*` hit and call it done. For a
category that carries the tone — especially **distortion** — list the whole
class and pick for the *chain*, not just for the real pedal it emulates:

1. `catalog_list_fx_by_category` (e.g. `category: "distortion"`) and read each
   module's `modeled_after`, `confirmed` flag and `capabilities`. Two pedals can
   both be "inspired by" a Tube Screamer yet sit very differently in a rig.
2. **One overdrive is usually not enough for a singing lead.** A lead tone is
   gain-staged, not a single pedal: stack a low-gain boost/OD (e.g. `Green JRC-OD`
   at low `Drive`, high `Level`) into a higher-gain drive, or into the amp's own
   `Gain` — the amp's `gain` character decides how much help it needs. A `clean`
   amp needs more staging than a `crunch`/`high gain` amp.
3. **Match the effect to the chain, not to the song's gear list.** Decide what
   the block must *do* (clean boost, edge-of-breakup push, mid-hump, fuzz wall,
   solo level bump) and choose the model that does that job where it sits
   (before the amp it pushes the amp; after the amp it shapes the tone).
4. **Occasional effects start off.** A modulation effect (phaser, chorus,
   flanger, tremolo) or filter that only colours certain sections of the song
   should be *configured but bypassed*: add it with its dialled params and
   `"enabled": false`, then wire it to a footswitch (or a scene) so the player
   can bring it in. Turn it on by default only when the user wants it always-on
   or explicitly proposes switching it — if it's unclear, ask.

The amp's `gain` character (`clean` → `high gain`, from `catalog_list_amps`)
tells you how much drive the chain already has: a `high gain` amp needs at most
a clean boost, while a `clean` amp may need two stacked gain stages to reach a
lead sound.

Distortion effects also carry a `gain` character — `boost` → `overdrive` →
`distortion` → `fuzz` (plus `bass` and `bitcrusher`) — shown by
`catalog_list_fx`, `catalog_list_fx_by_category` and `search_catalog`. Don't
default to `Green JRC-OD`: it is a low-gain TS-808 **overdrive**, and a
singing/high-gain lead usually wants a **distortion** (`Black OP` Pro Co Rat,
`DC Distort`, `D1 Dist`, `MX Dist`) or a drive→distortion stack. Match the
pedal's `gain` to the part exactly as you match the amp's. For a **fat bass
distortion** the body lives in the low mids, not the bass knob: raise `LoMids`
(≈ 5) and lower `LoMidFreq` (≈ 415 Hz) so the grit keeps weight instead of
thinning out (device-verified on `B Dist 7000`).

Delay and reverb effects carry a `character` the same way, shown by the same
three tools: delay `clean` (`Dyn Delay`), `atmospheric` (`AIR Delay`),
`analog` (`BBD Delay`), `tape` (`Tape Echo`), `pitch`, `resonant`, `reverse`;
reverb `hall` (`AIR Reverb`), `room` (`Eleven Reverb`), `spring`, `ambient`,
`modulated`, `shimmer`. **For a clean, uncolored repeat** (a percussive slap
delay, a crisp dotted-eighth) use `Dyn Delay` — it is the clean digital delay;
set its ducking off for fixed repeats. `AIR Delay` is an *atmospheric* wash,
not a clean digital delay, and is the wrong choice when the part needs crisp
repeats. Match the `character` to the part just like you match drive `gain`.

**Do not confuse this `character` with a module's slot colour.** The `character`
is a tonal flavour hint from the catalog; the slot colour is the device's
per-module `Colour` tag (Green, Yellow, Purple, …) — set on the device grid or
via `design_rig` (`fx[].colour`), and shown in the HTML report. They are
unrelated.

Every effect also carries a `family` — the group of model variants that are
interchangeable for the same job (`chorus`, `compressor`, `wah`, `phaser`,
`octave`, …). When several models share a family, **compare them, don't just
take the first**: list the family with `catalog_list_variants` (e.g.
`type: "Chorus"` → `Multi Chorus`, `Dim Chorus`, `Detune`) and pick the variant
whose description/`character`/`gain` fits the part — the first match is rarely the
best one.

**Compressors don't default to unity.** A compressor's output `Level` is a
makeup balance, not a plain volume knob — its unity/bypass point is **50
(noon)** on the device, not 100. `Gray Comp`'s `Level` defaults to 100%, so it
reads ≈ +6 dB hotter than bypass; `DynIII Comp` and `Side Comp` instead default
their makeup `Gain` to **+2.4 dB**. Either way a compressor added at its
defaults sounds louder when it is on — the level estimator reads a compressor's
`Level` about 50 to reflect that. When a compressor is on a footswitch, set its
output `Level`/`Gain` so toggling it doesn't change loudness — on a Ross-style
comp that lands around `Level` **50**; compare active vs bypassed by ear and
trim the compressor's own knob, never `RigVolume`.

## Signal chain & parallel routing

The Gigboard's 11 chain slots are not always one straight line — the chain can
split into **two parallel paths**. The topology is the `Routing` field, which
takes exactly three values:

| `Routing` | Topology | Slot layout (1–11) |
| --- | --- | --- |
| `S` | Serial | 11 slots, one path |
| `SPS-1` | Serial → parallel → serial | 3 shared → path A (3) + path B (3) → 2 shared |
| `PS-1` | Parallel from the input → serial | path A (3) → path B (4–5) → shared remainder |

Constraints:

- **`SPS-1` (dual amp).** The split and merge points are fixed: slots 1–3 are
  shared (pre-amp FX and/or a shared amp+cab), slots 4–6 are **path A**, slots
  7–9 are **path B**, slots 10–11 are shared (post FX). Each path holds at most
  **3** blocks, the prefix **3**, the suffix **2**.
- **Same amp on both channels vs two amps.** There is no switch: a second amp is
  just another `Amp` module. `Amp` (path A) and `Amp 2` (path B) may carry the
  **same** model (same amp on both channels) or **different** models. A single
  `Amp` in the shared prefix (slots 1–3) feeds *both* paths — the wet/dry/wet
  pattern.
- **`PS-1`** splits at the input: path A is the first **3** slots, path B the
  next **4–5**, then the merge and the remaining serial slots.
- **Path mixer.** `Para1Level`/`Para2Level` (dB, default −6),
  `Para1Pan`/`Para2Pan` (−100…100, default 0) and `ParaDelay` (ms, default 0)
  balance the two paths; pan −100/+100 hard-pans paths A/B for wet/dry/wet.
  Set them directly on `design_rig` (`para1_level`, `para2_level`, `para1_pan`,
  `para2_pan`, `para_delay`) — there is no need to edit the file afterwards.
- **Slot budget.** 11 slots total; a section that exceeds its budget is
  rejected rather than silently overflowing.

In `design_rig`, pass `routing: "SPS-1"` with `amp2` (and optional `cab2`,
`mic2`) for a dual-amp rig, or `routing: "SPS-1"` without `amp2` and
`path_a_fx`/`path_b_fx` for a shared-amp split. Balance and pan the two paths
with `para1_level`/`para2_level`, `para1_pan`/`para2_pan` and `para_delay`.

### A/B switching

To alternate between two tones on the Gigboard:

- **Toggle the modules that differ.** In a split (`SPS-1`/`PS-1`) or serial
  rig, assign a footswitch to each module you want on/off — e.g.
  `footswitches: [{"module":"Amp"},{"module":"Amp 2"}]` toggles each amp.
  This is the method `design_rig` emits today.
- **Amp/cab Doubling** (device): one Amp block can carry two channels —
  `Doubling`/`DoubleStates`, `Type`/`Type2`, `Master`/`Master2`, … — the
  tightest two-amps-in-one-block switch. Not yet emitted by `design_rig`.
- **Scene footswitches**: a footswitch can be set to Scene mode to recall a
  multi-block on/off snapshot in one press. Specify which blocks each scene
  turns on and off with the `scene` object (see below).

The Gigboard's mixer has **no "Solo A/B"** parameter — that belongs to newer
HeadRush hardware (Flex Prime / Prime). Do not try to assign a footswitch to a
mixer "Solo"; use module toggles, Doubling or Scenes instead.

## Footswitches

The Gigboard has four stomp switches (FS5–FS8) that can each turn a module on
and off (or control a module-specific parameter). When a rig needs a switch —
for example a **whammy toe switch** or a **boost on/off** — assign it with
`design_rig`'s `footswitches` argument, an ordered list of up to four entries
mapping to FS5, FS6, FS7 and FS8:

```json
"footswitches": [{"module": "Wham"}, {"module": "Green JRC-OD"}]
```

Each entry's `module` is the module **instance name** exactly as it appears in
the chain (`Wham`, `Green JRC-OD`, `Amp`, `Amp 2` — repeated modules get a
`" N"` suffix). The default `operation` is `"On"` (toggle the module on/off);
pass a different `operation` to control a module-specific parameter instead.
A module that is not in the chain is rejected, and you can never assign more
than four switches.

**The block's load-time on/off state is its `enabled` flag, not the switch.**
A `"Toggle"` switch flips the block on and off *from its saved state* — it does
not change what state the rig loads in. To ship a switch-controlled block
**off by default** (delay off, octave off, …), pass `"enabled": false` on its
`fx` item and still assign the footswitch; the player stomps it to bring the
block in. Conversely `"enabled": true` makes the block on at load and the
switch turns it off. The HTML report greys out blocks (and their buttons) that
start off, so always check it.

A **Scene** switch is how you **turn several blocks on and off at once** with a
single stomp: one press recalls a saved snapshot of which of the 11 chain slots
are on and off. Set `"mode": "scene"`, give it a `label` for the screen, and
list the blocks the scene turns `on` and `off` (any block not listed keeps its
current state). The `module` field is **optional** for a scene — it only names
the on-screen anchor (defaults to the first block the scene turns on). The
**first** scene switch in the `footswitches` array is the one engaged when the
preset loads, so put the default sound's scene first:

```json
"footswitches": [
  {"mode": "scene", "label": "LEAD",
   "scene": {"on": ["Green JRC-OD", "Tape Echo"], "off": ["Chorus"]}},
  {"mode": "scene", "label": "CLEAN",
   "scene": {"on": ["Chorus"], "off": ["Green JRC-OD", "Tape Echo"]}}
]
```

Here `LEAD` switches the drive *and* the delay on and the chorus off in one
press; `CLEAN` does the inverse. Every scene turns on (1), turns off (2), or
leaves alone (0) each of the 11 chain slots — exactly what the device's scene
editor writes — so a scene can flip any combination of blocks in the chain.

**A scene never changes a level, so level-match by block, not by knob.** If the
dirty scene is louder or quieter than the clean one, that is the *block's* own
output at fault, not the scene: set the drive/boost block's output level (its
`Level`/`Volume`/`Master`) so engaged ≈ bypassed. The unity point of a drive's
output knob is **not** fixed at 50: a drive with `Drive`/`DistLev` set high
adds its own gain, so its `Master` must drop below noon to stay level —
device-verified on `B Dist 7000` at Drive 70 / DistLev 70, where `Master` 30
(not 50) matched the clean scene. Fine-tune with a scene-exclusive post-cab EQ
`Gain` only after the block's own output is matched. Do **not** pile a large
`Gain` cut onto the dirt scene to "match" a level you have not measured — the
estimate now counts scene-engaged blocks, so run `estimate_rig_level` and
compare the two scenes' numbers instead of guessing.

**Order matters: put the most important switches first.** The first two entries
land on buttons 1 and 2 (FS5/FS6), which stay dedicated to the patch in every
button mode. Buttons 3 and 4 (FS7/FS8) are repurposed for bank switching in the
hybrid button mode, so a switch the player hits mid-song (a whammy toe switch,
a solo boost) must be in the first two slots.

## Expression pedals

A wah, whammy or volume pedal is **unplayable without an expression pedal** — a
footswitch only toggles it on/off, it does not sweep it. Wire the sweep with
`design_rig`'s `pedals` argument (Pedal1, then Pedal2) and **always set the
sweep range** (`min`/`max`):

```json
"pedals": [{"module": "Black Wah", "param": "Pedal", "min": 0, "max": 100}]
```

- `param` is the controller target: `"Pedal"` (wah sweep), `"Pitch"` (whammy),
  `"Volume"` (volume pedal).
- `min`/`max` is the controller range — 0–100 is the full sweep; a narrower
  range keeps a whammy in a usable window. Omit `max` to default to 100.
- `design_rig` auto-assigns the first wah/whammy/volume in the chain to Pedal1
  (0–100) when `pedals` is omitted — but don't rely on it: state the pedal and
  its range explicitly, and pair it with a `footswitches` entry that toggles
  the module on/off (a wah is usually **off by default**, brought in by its
  stomp switch).

## Songs with multiple sounds (scenes vs setlists)

When one song needs several distinct tones (clean, drive, solo), pick the tool
that fits. **Ask the user which they want when it is not obvious** — the wrong
guess wastes a round trip:

- **Scenes** — one rig, one chain. A Scene footswitch turns several blocks on
  and off at once in a single press. Use this when the sounds are variations
  of the *same chain* (same amp/cab, different pedals or a boost) — the
  classic clean↔lead: the clean scene switches the drive off and the chorus
  on, the lead scene switches the drive (and maybe a delay) on and the chorus
  off. Design the rig with scene footswitches (see Footswitches above); the
  on/off snapshot is written into the `.rig`, so nothing needs editing on the
  device afterwards. Scenes flip *on/off state only* — they do not change
  parameter values, so a scene cannot switch the amp's gain or the delay's
  time; for that you need two rigs (see setlists).
- **A Mooer bank** — on a Mooer device that files presets as bank + position,
  the footswitches step through a bank, so *several presets in one bank* is
  that device's scene equivalent. `mooer_design_bank` designs the song's
  variations in one call (2–4, one per position) and names each file for the
  position it belongs in. It is the only option there: Mooer has no per-effect
  footswitches and no scene snapshots in our model of it.
- **A setlist of rigs** — several full `.rig` files stepped through as a bank.
  Use this when the sounds need *incompatible chains* (different amps/cabs that
  won't all fit in 11 slots, or a chain that must be rebuilt). Design each rig
  with `design_rig`, then bind them with `create_setlist`.

Folder layout for a copy-ready card — write rigs into `Rigs/` and the setlist
into `Setlists/`, then copy both onto the Gigboard:

```
design_rig ... --out <card>/Rigs     # one call per sound
create_setlist --name "Song" --out <card>/Setlists <card>/Rigs/*.rig
```

`create_setlist` reads each `.rig` file's id and name, so the setlist always
points at the exact rigs you just wrote.

## Reading a rig (reverse-engineering)

To analyze an existing `.rig` file, pass its path to `rig_decode`. It returns a
structured summary instead of raw JSON:

- `routing` + `slots` — the topology and the full 11-slot layout (including
  `Empty Slot` placeholders), so you can see exactly where the split/merge
  points are.
- `mixer` — the parallel-path balance (`para1_level`, `para2_level`,
  `para1_pan`, `para2_pan`, `para_delay`).
- `modules` — every module in chain order with its `name`, `on` state and
  effective `params` (amp/cab models, pedal settings).
- `footswitches` — the FS5..FS8 assignments, if any.

Workflow to reproduce or tweak a preset:

1. `rig_decode` the file and note the amp/cab/mic models and each effect with
   the params that matter.
2. Rebuild it with `design_rig`, passing those models/params (and the same
   `routing`, `footswitches` and mixer values) — or adjust them deliberately.
3. `render_report` turns any `.rig` into a readable HTML report of the chain,
   params and switches, if you want a human-facing view.
4. `estimate_rig_level` on the existing file reports its net output level —
   useful before changing gain staging.

The HTML report visualises on/off state: a block that starts bypassed is
greyed in the chain picture, carries an `off` badge on its card, and its
stomp-switch button is grey instead of green (only for on/off toggles — scene
buttons stay green). Reading a rig this way shows at a glance which pedals
start off.

For a programmatic edit in the repo (not via MCP): decode a `.rig` with
`RigFile.Decode()` into the typed `Content` model, change any node or
parameter, then `RigFile.SetContent(content)` re-encodes and `Write` saves —
untouched sections (the FootSwitch/Pedal blobs) survive byte-for-byte, and
round-trip tests in `internal/headrush/rig/roundtrip_test.go` cover the no-op,
all-parameters-changed and block-toggle cases.

A `.rig` is plain JSON whose `content` field is an escaped second JSON document
(`{FootSwitch, Pedal1, Pedal2, data:{Patch}, info:{version}}`). Prefer
`rig_decode` over hand-parsing the raw JSON — it already resolves the
instance names, mixer and footswitches.

## Optimizing a rig

Once you have decoded a rig, improve it in this order:

1. **Level first.** `estimate_rig_level` with a target (default 0 dB) tells you
   how far off the rig is — treat it as a *relative* hint (it still leaves out
   wet/dry `Mix` and a drive's saturation). Balance in this order:
   - **Amp `Master` is the loudness control, `Gain` is the drive control.**
     Raise `Master` to get louder *without* overdriving; raise `Gain` only to
     add drive. This is the most common fix — an under-driven clean amp
     (Master left at 50%) is why a rig comes out quiet and tempts a big
     RigVolume boost.
   - **A clean amp needs a higher Master than a high-gain amp.** To reach the
     same loudness without overdrive, put a clean/bass amp's Master around
     70–80% and a high-gain amp's around 50–60% — the high-gain amp's preamp
     gain makes it naturally much hotter.
   - **A clean channel reads quieter than a driven one at equal peak levels.**
     Distortion compresses the signal (low crest factor), so a clean scene at
     the same peak meter sounds quieter. Level-match by ear and give the clean
     scene a small boost on a clean-scene-only block — the delay's `InputGain`,
     the chorus's `Level`, or a clean-only EQ — never `RigVolume`, which moves
     both scenes. (Device-verified: a clean Twin at GainA 30 matched a Recto
     drive channel only after the shared BBD Delay's `InputGain` went 50 → 69.)
   - **Leave RigVolume near unity as the final trim.** Crank `output_level`
     only for the last dB or two; a rig that needs +15 dB of RigVolume has a
     gain-staging problem (usually a quiet clean amp), not a trim problem.
   - **Aim for a healthy meter, not a specific number.** The goal is green
     meters that swing close to — but never into — the red on the loudest
     strum.
   Keep the summed estimate within −60…+20 dB or the build is refused; fix it
   with amp `Master` or cab `OutGain` before reaching for `output_level`.
2. **Match the amp to the part.** Compare the amp's `gain` character
   (`clean` → `high gain`) with the song. A lead-channel amp on a clean song is
   the most common mismatch — swap it and keep the cab/mic if they fit.
3. **Check placement.** Verify each effect sits on the right side of the amp
   (`get_fx_placement`): wah/boost/compressor before, time-based effects after.
   A delay in front of the amp muddies the tone.
4. **Wire the controls.** If the rig has a wah, whammy or boost but
   `footswitches` is empty, assign it (see Footswitches) — an unswitched
   whammy is unplayable.
5. **Trim or fill the chain.** Drop modules that fight the tone (two stacked
   drives where one suffices), add what's missing (a reverb for a spacey part,
   a boost for a solo).
6. **Rebuild through `design_rig`** with the corrected values. It re-validates
   every parameter, so a bad edit is rejected rather than written.

## Delay & reverb mix (avoiding mud)

The factory block defaults are wet-heavy — `Tape Echo` defaults to `Mix` 40,
`AIR Reverb` to `Mix` 40 — so two or three time-based effects stacked at their
defaults collapse into a cloudy tail. **Always set `Mix` explicitly; don't
leave the factory default.** Start low and push up only if the part calls for
it:

| Effect | `Mix` range | Notes |
| --- | --- | --- |
| Delay (`Dyn Delay`, `Tape Echo`, `BBD Delay`, `AIR Delay`, …) | **15–25** | The repeats should be *felt*, not heard as a separate echo; above ~30 the dry attack smears. Keep `Feedback` ≤ ~30 unless you want obvious repeats. |
| Reverb (`AIR Reverb`, `Eleven Reverb`, …) | clean **35–45**, dense/high-gain **15–30** | A clean or ambient part can sit wetter; a dense high-gain tone wants less room, or the reverb buries the gain. |
| Modulation (`Chorus`, `Flanger`, `Phaser`) | **15–25** | Low depth+mix reads as width; a high mix wobbles the pitch of the dry note. |

Rules of thumb:

- **Lower the mix for high-gain amps.** Distortion already fills the spectrum,
  so a driven tone wants *less* delay and reverb than a clean one. A lead patch
  at delay 24 + reverb 21 stays articulate; the same values on a clean patch
  can go delay 25 + reverb 42.
- **`Tails` stays on.** It only controls whether the trail rings out when the
  block is bypassed — it does not change the wet level.
- **If the dry attack is masked, lower `Mix`.** That is the fix, not an EQ
  or a tone knob.

## Validation

Every parameter you set is validated against the device's specifications:
unknown parameter names, out-of-range numbers, invalid enum options and unknown
amp/cab/mic models are rejected with a clear message.

A plausibility check also runs before a rig is written: a rig whose estimated
output level would be very loud (above +20 dB) or effectively muted (amp master
at 0%) is refused, with a hint on what to lower or raise. `design_rig`'s
`output_level` (and the `input_gain`, amp `Master` and cab `OutGain`) are all
capped, so an accidental `output_level: 100` is rejected rather than written.

Every format reads back the same way: `read_preset` (CLI `guitar-modeler-mcp read`) prints a
preset in the neutral form, and a value the target had no knob for is named in
`not_carried` ("Plate: decay = 1.6 s stays where the device has it").

Whether a chain will *play* is a separate question, and `validate_preset` (CLI
`guitar-modeler-mcp validate <preset>`) answers it for any format this tool reads: one amp, its
cab after it, one of each model in a serial chain. Each finding names the rule,
the block and the reason, so "the cab stands before the amp: a cabinet takes the
amp's output and cannot feed it" is the report rather than a reading of the
chain. A parallel chain is left alone - two amps in parallel is a rig somebody
meant - and a finding is not a read error: the file may load and still be
unplayable.

## Mooer devices & cross-device mapping

Mooer devices use a **fixed nine-module chain** (FX, DS/OD, AMP, CAB, NS, EQ,
MOD, DELAY, REVERB) — there is no free slot layout, no parallel paths and no
dual-amp config. Each module holds one effect, selected by its `effect_type`
index into that module's own list.

**A bank is how a Mooer device switches sounds mid-song.** Two of the four
devices file their presets as bank + position and step through the positions
with their footswitches: the **GE100 Pro** holds 50 banks of 3 (`01A`–`50C`, 150
presets) and the **GE150 Pro / GE150 Pro Li** 50 banks of 4 (`01A`–`50D`, 200).
No bank addressing is modelled for the **GE200** (whose manual switches presets
with ▼/▲, with no bank letters) or the classic **GE150**. So
when a song needs
several chains (clean, drive, solo), design them as **one bank**:
`mooer_design_bank` takes 2–4 whole designs, writes each as its own `.mo` named
for its position (`01A RHYTHM.mo`) and prints the bank plan on every card, so the
player loads them into one bank and switches with their feet. `device_list`
reports each device's `banks` and `positions_per_bank`; a device with none has no
bank to design into. The **position is not stored in the `.mo`** — the player
picks the slot when importing — so the file name and the card are what say where
each preset goes. Say so rather than claiming the file lands in `01A`.

1. `device_list` — which devices are supported and whether each supports
   preset **file exchange** (`file_ext`) or only a **printable setup card**
   (`file_exchange: false`).
2. `mooer_catalog_list_amps` / `mooer_catalog_list_cabs` /
   `mooer_catalog_list_fx` — browse a device's models
   (`model: ge150pro|ge200|ge150|ge100pro`); each row carries the real
   hardware it emulates (`inspired_by`).
3. `mooer_design` — resolve amp/cab/effects and write the preset. Arguments:
   `model`, `name`, `amp` (model name or a real-hardware description, e.g.
   `"Marshall JCM800"`), optional `cab`, and `fx` — an ordered list of
   `{"module": "od|fx|mod|delay|reverb|ns|eq", "type": "...", "enabled": bool}`.
   It always writes an `.html` setup card; file-capable models also write a
   `.mo` file.
4. `mooer_design_bank` — design a song's variations into one bank of a device
   that files presets as bank + position: `bank` (1..the device's banks) and 2–4
   `scenes`, each a whole design (`name`, `amp`, `cab`, `fx`, optional `note`),
   in position order. Each scene is written as its own `.mo` named for its
   position, and the card carries the bank plan.
5. `render_setup_card` — turn an existing `.mo` file into the printable card.
6. `map_preset` — convert a preset between devices: any pair of the Gigboard,
   Mooer (in `target_model`'s layout), GP-200, THR and Waza Air works, and the
   report names every *chain* block and knob that did not travel. A Quad Cortex
   `.pb` reads out (`serial` unlocks a unit file) but is never a target.
   Two level settings sit outside the chain and therefore outside that report:
   the Gigboard's own input gain and `RigVolume`, and an amp's second gain stage
   (`GainB`). A conversion writes the device defaults for them — measured, a
   same-device rig round trip turned `RigVolume` 6 dB into 0 dB and `GainB` 30
   into 50 — so for a preset that must keep its level, either write it with
   `design_rig`'s `input_gain`/`output_level` or set both on the unit, and use
   `rig_diff` to see what a conversion moved.

## Cross-modeler ingredient matching

`map_ingredients` ports a preset's *blocks* from one modeler to another by
their **ingredients** — the kind (amp/bassamp/cab/fx) plus a static set of
feature tags (`drive`, `fuzz`, `delay`, `reverb`, `pitch`, `tape`, `analog`,
…). It is deterministic: the tag rules are encoded in source, and matching is
a scored overlap, not an LLM guess.

- Arguments: `source_device`, `target_device` (names from `device_list`) and
  `blocks` — the source preset's block names in signal order.
- It returns a mapping table (source → target + score + reason), an overall
  **coverage** fraction and per-kind coverage. Unmatched blocks are listed with
  a reason; they are never silently dropped.
- For each matched block it also maps the **knobs** by canonical name
  (`GAIN`↔`DRIVE`, `LEVEL`↔`OUTPUT`, `MIX`↔`DIRECT MIX`, …): a `params` list of
  `{source, target, canonical}` links. These are *name* links — carry the
  source value across yourself with the target's own scale (each device
  numbers its knobs differently), and treat them as the starting point, not a
  finished conversion.
- The matching intentionally refuses spurious substitutions: a plain delay will
  not "cover" a harmonizer, but a delay that also pitch-shifts (carrying both
  `delay` and `pitch`) will — that is the cookbook case of a sub-feature
  standing in for a whole block.
- A block whose on-device **role does not travel** carries a `hints` list. The
  static caveats know what a name hides: the Waza Air's `FLAT` is its stand-in
  for the bass amp it does not have, so porting a bass tone from the Air must
  use the target's own bass amp (the hint names the target's concrete models,
  e.g. the THR's BASS CLASSIC/BOUTIQUE/MODERN) instead of copying `FLAT` onto
  the target's neutral position. Read the hints and follow them — a name match
  (`FLAT` → `FLAT`) is not a tone match.
- An **unmatched block that shaped level or tone** (a booster, drive,
  compressor, volume or EQ) also carries a `hints` note: its contribution has
  nowhere to land, so it has to be folded into the target's own amp
  (gain/master, EQ) and dynamics. A dropped boost is heard as a tone that is
  quiet and thin, not as a missing effect.

Use it as a first pass when porting a tone: run `map_ingredients`, present the
table and coverage to the user, then refine the actual target blocks with the
per-device design tools (`design_rig`, `mooer_design`, `waza_write_tsl`,
`thr_setup_card`, `qc_design`) for any blocks the user wants to adjust. The
signal-chain *shape* (shorter chains, missing parallel paths) is a separate
concern and is not yet modelled — say so when the target device has fewer
slots than the source chain.

### Rethink the chain, routing and switching

`map_ingredients` (and `map_preset`) match *blocks and knobs* — they cannot
carry over the source device's chain shape, parallel routing or footswitches,
because those are device-specific and often simply don't exist on the target.
Re-decide them for the target device instead of copying the source:

- **Chain shape differs.** Gigboard has 11 free slots with parallel routing
  (`S`/`SPS-1`/`PS-1`) and dual-amp configs; Mooer has a fixed nine-module
  chain (FX→OD→AMP→CAB→NS→EQ→MOD→DELAY→REVERB) with no parallel paths and no
  dual amp; Waza Air shares slots (booster vs mod, delay vs fx); the Quad
  Cortex is a free 4-lane wire. A parallel wet/dry/wet Gigboard rig must be
  flattened to a serial Mooer chain — decide which blocks survive the squeeze.
- **The THR-II is not a chain at all.** It has no pre-amp effect slot: a
  drive/boost must be folded into the amp's Gain (and the app compressor) —
  there is no pedal to place, so a driven source tone becomes a
  higher-gain amp. There is no graphic/parametric EQ either: the tone shaping
  is the amp's Bass/Mid/Treble plus the 3-band intent you re-create by hand.
  EFFECT/ECHO/REVERB are one block each (mode knobs, not a chain), and the
  cabinet is THR Remote-only. A dropped source block that carried level or low
  end (the Waza bass `CLEAN BOOST`) has nowhere to land, so it must be
  re-expressed as amp gain/master and compressor settings — this is also why
  ported THR tones come out quiet (see the THR notes above).
- **Switching differs.** Gigboard: 4 stomp switches (FS5–FS8) + scenes + 2
  expression pedals. Mooer: no per-effect footswitches — it switches whole
  patches, and the GE100 Pro / GE150 Pro Li file them as banks of 3 / 4 whose
  positions their footswitches step through (`mooer_design_bank`); no bank
  addressing is modelled for the GE200 or the classic GE150. Waza Air: no
  footswitches at all (an AIRSTEP BW
  adds them). Quad
  Cortex: 8+ switches + scenes. Re-map the *control intent* — a wah on a
  pedal, a drive on a stomp, a clean/lead scene — to what the target actually
  has, don't copy the source's assignments.
- **Convert in two passes.** First `map_ingredients` to line up the blocks and
  knobs, then rebuild with the target's own design tool re-deriving order,
  routing and footswitches for that device. Present both: the mapping is a
  starting point, not the finished preset.

The setup card is the deliverable for models without file exchange (the
non-pro GE150): it lists every module's effect, on/off state, the real hardware
it emulates, and the raw parameter values, so the player can dial it in by hand.

## Audio analysis (tone profiles)

`analyze_audio` (and the CLI `analyze <file>`) turns a short guitar or bass
recording (WAV, RF64 or FLAC) into a device-independent **tone profile** in
canonical units.
The profile is the input side of a recipe: it describes the source and the
tone, not a device, so the same profile can be realised with any device's
design tool.

**Which audio fits.** The analysis assumes one instrument:

- Best: 5-30 s of a single guitar or bass, single notes or a monophonic
  phrase, DI or close-mic, no backing track, a little silence between notes.
- A band mix is accepted with `input: "mix"`. Pitch, pickup position and
  instrument class are then skipped, and the profile carries only tone,
  dynamics and effects. Do not infer a pickup or a register from a mix.
- A mix whose guitar is panned: read the **side channel** (`channel: "side"`,
  CLI `--channel side`), which subtracts the two sides, so centred bass, kick
  and vocal cancel and the panned guitars remain. On a drop-tuned
  double-tracked track it took the 63 Hz band from −9.5 dB to −28 dB and read
  as one guitar at 0.95 confidence. It is arithmetic, not separation: a guitar
  in the middle cancels with everything else in the middle, and the profile
  records the channel it read in `provenance.channel`.
- `start_seconds` / `duration_seconds` (CLI `--start` / `--duration`) analyse
  one passage of the file, so a window chosen with `describe_audio` can be
  measured without cutting it first.
- Chords and doubled guitars in a non-mix sample make the pitch and pickup
  unreliable; ask for a single-note take instead of trusting those fields.
- The analysis never runs long by surprise: it estimates the runtime first,
  refuses a sample above `max_seconds` (default 90), reports the estimate
  with `estimate_only`, and stops on cancellation.

- **Source.** Median/min/max f0, tuning offset in cents, a guitar/bass class
  with a confidence, and the pickup **distance ratio** rho = d/L. A pickup's
  comb nulls fall at harmonic multiples of 1/rho, so rho is pitch-invariant;
  it maps to bridge/middle/neck only when the comb is strongly identified,
  because the same ratio is a different switch position on a different
  scale. Treat rho as the fingerprint and the named position as a hint.
  When `uncertain` names `pickup.position` or `instrument.class`, the profile
  is asking the player rather than guessing.
- **Gain.** Harmonic richness, dB/oct slope and odd/even balance of the
  harmonic envelope, plus spectral flatness. Odd/even is a symmetry measure,
  not a gain measure: symmetric clipping is odd-only, asymmetry adds evens.
- **Tone.** Eight octave bands, the strongest peak with its Q, cabinet -6 dB
  cut-offs, the direct-to-reverb ratio, and the microphone distance when the
  recording has a fixed reflection comb. A DI or amp-sim sample has no such
  comb, so the distance stays unmeasured rather than guessed; when it is
  reported, read its confidence first — a weak comb is a hint, not a fact.
  `tone.usable_bandwidth_hz` is how far the recording itself extends: read the
  bands above it as the format's edge, not as the cabinet. A 44.1 kHz file that
  a lossy codec capped stops near 15–16 kHz; a direct recording reaches the
  sample rate's own limit, and a dark source legitimately ends earlier.
- **Dynamics and time.** 10-90% attack, the decay rate in dB per second over
  the first 10 dB of the fall, the 50 ms-to-500 ms sustain ratio, loudness
  range, repeating-echo spacing with its feedback and wet mix, reverb RT60,
  tremolo rate/depth, and mains hum. A performance of several notes has no
  single string decay, so `decay_db_s` stays unmeasured there; read it from a
  held single note, and read it beside `sustain_ratio`: fast decay with a low
  sustain ratio is the instrument and the amp sagging, not the player.
  `feedback_db` is the drop from one repeat to the next; `wet_mix_db` is the
  first repeat against the dry note. They are different settings, so the
  profile keeps them apart. `reverb_rt60_s` is the time the tail takes to fall
  60 dB, extrapolated from a slope fitted after a stop that the recording
  leaves room for: every sharp stop is tried, and the fit ends at the
  recording's own noise floor rather than 60 dB down, so a legato take with no
  stops at all reports nothing. A room deep enough to fill the gaps erases the
  very note-offs the fit needs: on our riff with a 1.2 s room added there is no
  20 ms window that falls 6 dB anywhere in the file, so no RT60 can be read at
  all — that is the case `gap_level_db` exists for, and it read −8.1 dB where
  the dry take read −15.5 dB. Read a fitted RT60 under about 0.3 s as the note
  stopping rather than a room: a gated dry loop fits 0.18 s on its own note
  tails, and the recipe refuses to name a reverb for it. `delay_ms` needs two
  repeats after the dry
  note (a single repeat is indistinguishable from a second player), and its
  `feedback_db` needs one more pair on top of that. When the repeats never
  separate — which is every part dense enough to hide an echo — the delay is
  read instead from the comb the echo carves into the spectrum: a sound plus a
  quieter copy of itself τ later has a ripple of period 1/τ in its magnitude
  spectrum, and a riff's notes, arriving at their own times with their own
  spectra, do not. That reads echoes up to about 370 ms (half an analysis
  frame) and gives the time only, never `feedback_db` or `wet_mix_db`.
  Measured on one 30 s riff: 120 ms read exactly with a 4.4x-to-66x margin
  against the same riff dry. A figure that repeats one identical note is a
  delayed copy of itself, so it reads as a delay whatever the threshold is —
  the number is then honest about the signal, not about the rig.
  `reverb_damping` is the high band's decay time over the low band's: near 1
  for a bright plate or hall, well below 1 when the top end dies first, as in a
  spring tank or a dark room.

  Two limits of a tail fit are worth saying out loud. A take whose quietest
  window is **exactly zero** is not a room measurement: a microphone never
  hears silence, so that ramp is the recorder's fade-out or its noise gate, and
  the fit now refuses it rather than extrapolating sixty decibels of gain ramp
  as a hall. And a take that simply *ends* in a decay has that last decay
  fitted like any other stop — trimming the recording to before the fade and
  re-analysing is the cross-check that tells the two apart. On our phone take
  the whole file claimed a 3.4 s room and the trimmed file 0.9 s, which is the
  honest reading: the last decay of a take is the one figure a tail fit cannot
  check itself.
  `gap_level_db` is the level in the gaps between notes relative to the notes,
  and it is the one effect reading a wall of notes still allows: no note-off is
  exposed for a tail and no repeat separates out, but the room still stands in
  the gaps. About -15 dB is a dry part, a few dB is a filled one. It cannot
  tell a room from a delay or from legato playing, so read it beside `fx.*`
  rather than alone.
  An effect that the material did not allow is named in `fx.unmeasured` (and
  again in `uncertain`): `fx.delay_ms` when no repeat separated and the comb
  search came back empty under notes that never part, `fx.reverb_rt60_s` when
  there is no abrupt note-off to fit a tail after. Unmeasured is not absent — a
  double-tracked riff that
  measured no delay and no tail is a performance that hid them, and the fix is
  a sparser window of it, not a reverb block. Measured on one such riff,
  `gap_level_db` reads -15.5 dB; the same performance with a 1.2 s room added
  reads -8.2 dB and `reverb_rt60_s` still stays unmeasured, because the room
  filled every gap that would have shown the tail.
- **Stereo.** Channel correlation (1 mono, 0 uncorrelated, -1 out of phase),
  broadband side-to-mid width in dB, and the width of three bands (below
  250 Hz, 250 Hz to 2 kHz, above 2 kHz), when the file has two channels. A
  mono source leaves all of them unmeasured. Use the band split to tell a
  centred bass or kick from wide guitars: a mix can be mono below 250 Hz
  and wide above it.
- **Delivery level.** Integrated loudness (LUFS), true peak (dBTP), the
  loudest 3 s window and the loudness range (LU), per ITU-R BS.1770-4 and
  EBU R128, K-weighted and gated. Unlike every other entry these are
  absolute against digital full scale, and they answer "how hot is this take,
  and will it clip once normalised" — for a streaming target or a bounce,
  not for a preset. In particular `integrated_lufs` is a delivery level:
  never read it as an amp gain, and never copy it into a knob. A mono file
  counts as one channel, so it reads about 3 LU below the same signal in two
  identical channels; compare only numbers measured the same way.
- Every entry is a `{value, confidence}` measurement in Hz/dB/ms/seconds;
  unmeasured entries are omitted. Pass `input` (di/amp/mic) and `pickup` so
  the capture context travels with the profile: the same amp sounds different
  through a DI, a close mic and a room mic, and a profile is only comparable
  with another recorded the same way.
- `describe_audio` (CLI `analyze --describe`) reports the recording's shape
  without measuring a tone: a 100 ms level timeline, the runs of near-silence
  (50 ms or more below a tenth of the peak), the lags its envelope repeats
  at, and the delivery level above. It also reports `correlation` and
  `side_to_mid_db`: a dual-mono file reads 1 and −120 dB, and a track whose
  guitar is panned reads about 0.7 and −9 dB, so a number far below −20 dB says
  the side channel holds nothing and there is no point reading it. Use it to
  choose the window to analyse — the neighbours of a stop are where a reverb
  tail lives — and to tell a legato take from one with space.
  Its repeat lags are a hint, never a delay: two players and one echo look the
  same there, which is why only `analyze_audio` reports `delay_ms`, and only
  from three events.
- `compare_audio` (CLI `compare a.wav b.wav`) null-tests two recordings of the
  same take, such as a reamp or a bounce against its source. It analyzes both
  with the same capture kind, compares every gain-invariant measurement against
  its own repeatability, and reports the level difference in LU and dB. `same`
  is true only when nothing moved and no entry is measured on one side alone;
  `differing` names each entry that moved, with both values. Compare takes
  recorded the same way: across capture kinds the difference is the microphone,
  not the take. A codec copy is not the same take either: on a 64 kbps AAC copy
  of our own sample the level moved by 0.2 LU but the attack grew from 6 to
  40 ms, the stereo correlation fell, the upper band dropped and the reflection
  comb behind `mic_distance_m` vanished — read that list as the format, not as
  the amp.
- **Two performances are not a null test.** Re-recording the same riff on the
  same amp and comparing the two files is a different measurement: the median
  note moves with the phrase, the room moves with the phone's position, and the
  recorder's own gain moves with everything. `compare_audio` says so in its
  answer, `same: false` with most fields differing. Only the gain-invariant
  readings compare across takes — the level between notes (`gap_level_db`), the
  playing range, and each take's own repeatability — and a loudness difference
  across two such files is not a level change in the preset. To test a preset
  change, measure inside one take (before/after a phrase) or accept that the
  question is open; say which one you did.

- Two players can hide behind one stereo file. `stereo.part_split_cents` is how
  far the two channels' median pitches are apart: past a semitone the sides
  carry different lines, so the profile adds `instrument.multi` to `uncertain`
  and the monophonic measurements should be read as a blend. Pass `input: mix`
  (or analyse one channel) instead of trusting the pitch and pickup entries.
- The profile is monophonic. Chords, doubled guitars and full mixes produce
  meaningless pitch and comb measurements; ask for an isolated single-note
  sample instead of analysing a mix.
- Design from a profile by mapping its tags to the catalog: a low rho with a
  bright peak and high harmonic richness reads as a bridge pickup into a
  driven amp; scooped mid bands with high spectral flatness read as high
  gain. Use `search_catalog` and `catalog_list_module_params`, then the
  device's own design tool. The profile never contains device knob values —
  convert its units to the target's scale in the design call.
- Ask for `recipe: true` (CLI `--recipe`) to get the **device-independent
  recipe** instead of the raw profile: the gain class (clean, edge, crunch,
  highgain), one amp or bass-amp ingredient, and the fuzz, delay, reverb and
  tremolo ingredients the profile actually measured. The amp's gain class
  carries the gain; a separate drive block is only added when the source
  shows it, never as a copy of the amp's own gain. Every ingredient carries
  the measurement that named it and a confidence, so you can explain it and
  the player can disagree with a number. Ingredients use the cookbook's kind
  + tag vocabulary (`amp`/`bassamp`/`fx` with `clean`/`edge`/`crunch`/
  `highgain`/`fuzz`/`delay`/`reverb`/`tremolo`), so the next step is
  `search_catalog` for each tag and the device's design tool. A reverb or
  tremolo only appears when the signal shows a real note-off or gapless
  periodic modulation; a plausible-looking alternative is to ask for a
  cleaner sample. A recipe with no amp ingredient has an unmeasured gain;
  ask for a better sample instead of guessing.

### Where this tool stops and another one starts

The profile covers what a reference recording can be measured for — the eight
octave bands, harmonic slope and odd/even balance, spectral flatness, attack,
decay, sustain, loudness range, delay repeats with their feedback and wet mix,
reverb time and damping, tremolo, stereo correlation and per-band width, and
the delivery level (LUFS, true peak) for a bounce or a streaming target. Four
things it does not do, each with the next step:

- **Separate an instrument from a mix.** A full mix has no single f0 or pickup
  comb, so `input: mix` reports tone, dynamics and effects only. Before
  reaching for a stem separator, try the side channel (`channel: "side"`): if
  the guitar is panned and the bass and drums are centred, it already isolates
  what you need, and it costs nothing. If the guitar is centred too, isolate it
  with a stem separator: `htdemucs_6s` yields vocals, drums, bass, guitar, piano
  and other. StemDeck runs that model locally and answers on
  `POST /api/jobs` → `GET /api/jobs/{id}/stems/{name}.wav` (its endpoints are
  not a stable contract), Demucs-Gui is the same model behind a desktop window,
  and `demucs` itself is the scriptable engine both wrap. Analyze the guitar
  stem, but read it as a stem and not as a DI: it already carries the amp, the
  cabinet and bleed from the other parts, so trust its balance more than its
  pickup or fingerprint. Do not infer pitch or pickup from the mix.
- **Choose a capture or gear on another platform.** A `.nam` capture or an
  AmpliTube model is a different kind of choice from a device preset; a
  TONE3000-oriented server (ToneMakerMCP, tonesearch — both need a TONE3000
  key) answers *which capture*, not *which block on this device*. Bring the
  description back here: the recipe's `kind` + tag vocabulary is the handoff
  into `search_catalog`, `map_ingredients` and the device's design tool. This
  tool writes no Fractal, Helix or NAM file.
- **Check the reference itself.** Our own measurements answer whether a file is
  hot or clipping (LUFS, true peak) and how far it extends
  (`tone.usable_bandwidth_hz`), but not whether that edge is a codec cap or the
  source. A local, key-free server (`audio-mcp`, run with `uvx audio-mcp`) names
  it — on our own DI it said "almost no content above 13.0 kHz; could be a
  low-bitrate or upsampled source" — and its `audio_view` renders a spectrogram
  for a model that can see one. Do that before trusting any high-band
  measurement. `audio-analyzer-rs` (Rust, no dependencies, builds in half a
  minute) adds spectral contrast per band and section boundaries if the question
  is about the recording rather than the amp. Both report their own loudness
  numbers and their own null test: keep ours, and re-measure with the tool whose
  vocabulary you will use.
- **Edit and bounce.** For a DAW (the SoundCraft MCP server, or any host), the
  loop is: analyze the take → apply the levels and knobs it names → bounce →
  null-test the bounce → analyze it again. Compare the two profiles field by
  field, and only when both were captured the same way (`input` kind, pickup):
  the same amp through a DI and a close mic is not a like-for-like comparison.

**Never convert a foreign number into ours.** The same DI file reads 0.00097,
0.021 and 0.0267 in the three analyzers, which is a difference of convention, not
of sound; `docs/other-mcp-servers.md` records the figures and why they differ.
Re-measure with the tool whose vocabulary you will use, and keep every number that
reaches a recipe or a design in this tool's units.

`docs/other-mcp-servers.md` in the repository records which of those servers
were actually run, what they returned, and their licences.

Scripting needs no MCP host: the CLI runs the same tools (`analyze`, `design`,
`map`, `decode`, …). A host is only needed to reach another server's tools.

### From a recipe to effect blocks

`recipe: true` (CLI `analyze --recipe`) returns the device-independent
ingredients, and every `fx` ingredient carries the measurement it was named from
under `params`, in canonical units: a delay has `time_ms`, and `feedback_db` /
`wet_db` only when the repeats separated enough to time them; a reverb has
`rt60_s` and `damping` when a tail was exposed, and nothing when it was read
from `gap_level_db` instead; a tremolo has `rate_hz` and `depth`; a fuzz has
`flatness`. Set the device block from those numbers, not from the reason
sentence, and treat a missing key as a setting the recording did not measure:
the delay the ripple reads carries `time_ms` alone. Each parameter publishes its
unit, and a device knob takes the value only when it takes the same unit —
`time_ms` into a millisecond delay time, `rt60_s` into a decay in seconds — so
pass those and report the rest: a repeat level in dB has no device equivalent in
per cent, and inventing the curve is how a preset ends up with a delay nobody
measured. `map_ingredients` maps an
existing preset's blocks; it does not build an effect from a measurement, so a
recipe ingredient is turned into a device block by the design tool you pass it
to.

### From a profile to front-panel knobs

Ask for `suggest: true` (CLI `analyze --suggest`) to get the knobs a profile
implies, each with the measurement behind it. The table below
is what that call applies: piecewise-linear anchors fitted on measured tones
(a high-gain reference at 19.3 dB richness, a clean country lick at 8.3, a
single clean note at -11.9, a compressed lesson solo at 4.9), not preferences.
A device knob is not linear in dB, so treat a value as the right neighbourhood
and not as a precise setting.

| Knob | Measurement | Anchors (measurement → 0-100) |
|---|---|---|
| gain | harmonic richness | -12 dB → 25, 0 → 42, 5 → 55, 10 → 68, 19 → 85 |
| gain (floor) | odd-over-even | at +6 dB or more the signal is clipped symmetrically, so gain is raised to at least 55 |
| bass | 63 Hz band below the strongest band | 0 dB → 60, 10 → 45, 20 → 35, 30 → 25 |
| mid | 500 Hz band below the strongest band | 0 dB → 60, 6 → 52, 12 → 45 |
| mid_hz | strongest band between 250 Hz and 2 kHz | 250/500/1000/2000 → the same value in Hz |
| treble | 8 kHz band below the strongest band | 0 dB → 60, 10 → 52, 20 → 44 |
| presence | mean of the 2 kHz and 4 kHz shortfalls | 0 dB → 60, 5 → 50, 10 → 42 |

Three things this table cannot do, and says so in its own caveats:

- **Gain is a floor on a recording.** Harmonic richness under-reads on a
  compressed amp, mic or mix capture. A lesson or a song file measured 4.9 dB
  (which the richness thresholds would call "edge") while the odd/even balance
  said +12.7 dB of symmetric clipping; the player's ear then moved the same
  tone's Drive from 55 to 99. When `suggest` returns that caveat, raise gain
  by ear rather than lowering it.
- **Master is not inferred.** No measurement describes a device's output
  level; a channel or master knob stays at the device's own default.
- **A device may not have the control.** The response lists, per device, the
  knobs it cannot take: the THR-II has no presence and no mid-frequency
  control, the Mooer GE150 has no mid frequency, and only the Gigboard's amp
  block carries both `MidFreq` (Hz) and `GainA`/`GainB`. Drop the knob, do not
  approximate it with a different one.

Driving a device from a suggestion is a two-step: `analyze_audio` with
`suggest: true`, then the device's design tool with those values. A value the
device lacks is a reason to say what was lost, not to substitute another knob.

## Sketching a preset from a recording

`sketch_preset` (CLI `sketch <file.wav>`) runs the analysis, the recipe and the
writes the result out. Nothing is copied from another preset: the recipe names
the ingredients, the target device's catalog supplies the models, and the
measured numbers set the effect knobs. The draft is a serial chain - pedals in
playing order, then the amp, then a cab - written as `<name>.ir.json` and, for a
device this tool writes, as that device's own preset as well. The draft names the
device whose catalog it drew from in `sketch_device`, which is what lets `map`
plan the same draft onto another device (`--to ge100pro`); without it the planner
can only read the blocks in the target's own catalog.

Read the response in this order:

1. `intermediate` and `device_file` are the files; the `preset` object is the
   same draft in memory, so a caller can inspect a block before playing it.
2. `notes` are the places where the recording did not decide and the sketch
   had to. Each one is a decision worth a second look, not a failure: the cab is
   the catalog's first (a recording does not say which speaker was in the room),
   a catalog that does not tag its amps by gain character stands its first amp
   in, and a device without a verified knob row keeps its own tone defaults.
3. `not_carried` is the converter's report of what the device could not take.

Set the value, not the unit. A delay's time knob on the Gigboard has two faces -
a note division while `Sync` is on, a free time in milliseconds while it is off -
and the writer puts a measured time on the free face with `Sync` off, so 320 ms
lands as 320. A rate works the same way in hertz. A measured repeat level in dB
is the fraction a percentage knob means (-6 dB per repeat is 50), so it is
calculated rather than dropped. When several models carry the ingredient, the
draft asks them what their knobs take and picks the one that holds the most:
prefer that draft over picking a model by name.

Every block carries a `hint`: the ingredient that asked for it, the measurement
behind it, and the candidate models with their scores. A translator can re-choose
from the hints without re-analysing the audio, and `map_preset` can take the
`.ir.json` to any other device the same way as a device file.

### Naming a tone in words, with no units asked for

`configure` (CLI `guitar-modeler-mcp configure`) asks for a gain character, an instrument, a
space and an echo - never a millisecond, never a decibel - and writes the neutral
preset and the device file. A space carries its own tail and a slapback its own
spacing; an echo measured against the beat is calculated from a tempo and a note
value, and the hint records the arithmetic. Inside a terminal the questions are
gum menus; in a script the flags answer them.

The tempo is stored once: the preset carries `tempo_bpm` into every device with a
tempo field, so an effect added on the unit follows the same beat.

### Naming the model yourself

A device whose catalog states no gain character is searched by the class another
catalog states for the same hardware, so a high-gain word reaches a JCM800 and not
its first amp; `amp` and `cab` (`--amp`, `--cab`) name the model for taste, and
`models` (`list_models`) lists the names a device takes.

### Harvesting a tone you already play

`recipe` `action=harvest` (CLI `guitar-modeler-mcp recipe harvest <preset> --out mine.json`) reads
any preset this tool decodes into an entry - chain, effects, the amp's front panel,
the cabinet's speakers - keeping each block with the model it came from and the
hardware that model stands for, so the entry crosses to any device, and refusing a
preset for want of a tag never happens. `--library` puts it beside the shipped
shelf, a same-named entry winning. A recording outranks a stored dial.

### Starting from a recipe instead of a recording

When there is no recording, the library holds starting points written down: a
gain class, the ingredients a tone is built from, the numbers between them and a
note on where those numbers came from. `recipe` (CLI `guitar-modeler-mcp recipe`) lists them, and
`action=search` (CLI `guitar-modeler-mcp recipe search ping pong`) answers an idea: the words a
player types when they do not know what the shelf calls it, best match first, with
the words no recipe knows named in `missed`. Each entry also carries `keywords`
(what a search answers) and `when` (one sentence on reaching for it), so the shelf
is grown by adding a file rather than by editing one. `docs/recipes.md` says how to
add one and what the build holds it to; every shipped recipe is drafted on every
device that takes a file and read back with that device's own decoder.

An applied recipe drafts through the same path a recording takes, so the device's
own models, units and limits apply, and the notes name what the recipe left open. Give the apply a recording and the front panel comes from the take
while the chain comes from the recipe - the two entrances meet in one chain.

Two limits are structural rather than temporary. A recording whose gain cannot
be measured (a mix, a drum loop, a silence) is refused instead of guessed: the
amp is what the whole draft rests on. And a cab is never measured from a
recording that already went through one.

## Disclaimer

All trademarks, logos and brand names are the property of their respective
owners. Use of company, product and service names is for identification only and
implies no endorsement; this project is not affiliated with HeadRush or any
referenced brand.

This software, its MCP tools, and any output produced by AI agents or the MCP
server are provided "as is", without warranty of any kind. Presets, setup cards
and other generated files are for reference only: verify them before use. The
authors and contributors accept no liability for any damage to hardware, loss
of data, or other consequences arising from the use or misuse of this software
or of output produced by AI agents or the MCP server.
