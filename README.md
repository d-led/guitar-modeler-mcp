# guitar-modeler-mcp

## Disclaimer

> **!!! USE AT YOUR OWN RISK !!!** — This project writes preset files and set up instructions for
> third-party hardware. We do our best to get the formats right, but we can't
> guarantee compatibility with every device or firmware version. Well-meant
> contributions (fixes, corrections, new devices) are always welcome.

## In Short

> Tired of tweaking parameters by hand hoping to land a sound? This MCP lets
> AI assistants use the device catalogs and preset formats to dial in the sound you seek.

**What it does:** designs guitar presets for real modelers — HeadRush Gigboard,
Mooer GE150 Pro / GE200 / GE100 Pro, BOSS Waza Air, Yamaha THR, NUX Mighty
Plug Pro / Mighty Space and Neural DSP Quad Cortex. Describe a tone ("Master of
Puppets rhythm for a Mooer GE200") and it writes the device's preset file plus
a printable setup card.

**How to use it:** download the binary, install it into your AI assistant, and
ask for a tone. No programming needed.

## Quick start

1. **Download** the binary for your computer:

   | Computer      | Download |
   | ------------- | -------- |
   | macOS (Intel & Apple Silicon) | [guitar-modeler-mcp-macos-universal.zip](https://nightly.link/d-led/guitar-modeler-mcp/workflows/ci/main/guitar-modeler-mcp-macos-universal.zip) |
   | Windows       | [guitar-modeler-mcp-windows-amd64.zip](https://nightly.link/d-led/guitar-modeler-mcp/workflows/ci/main/guitar-modeler-mcp-windows-amd64.zip) |
   | Linux (Intel/AMD) | [guitar-modeler-mcp-linux-amd64.zip](https://nightly.link/d-led/guitar-modeler-mcp/workflows/ci/main/guitar-modeler-mcp-linux-amd64.zip) |
   | Linux (ARM)   | [guitar-modeler-mcp-linux-arm64.zip](https://nightly.link/d-led/guitar-modeler-mcp/workflows/ci/main/guitar-modeler-mcp-linux-arm64.zip) |

2. **Unzip** it. On macOS/Linux make it runnable:

   ```sh
   chmod +x guitar-modeler-mcp
   ```

3. **Install it into your AI assistant** (one command):

   ```sh
   guitar-modeler-mcp mcp install            # VS Code / GitHub Copilot (global)
   guitar-modeler-mcp mcp install --target claude   # Claude Desktop
   ```

4. **Ask your assistant** for the tone you want, e.g.:

   > "Create a Master of Puppets rhythm preset for my Mooer GE200."

   The assistant drives the tools and hands you the device's preset file plus a
   printable setup card.

That's it. The rest of this document lists the supported hardware and the
finer details (CLI, tool list, internals) for anyone who wants them.

## Supported hardware

### Modelers & amps

| Device | Models | Preset exchange | Extra output |
|---|---|---|---|
| HeadRush Gigboard | — | `.rig` (read & write) | HTML report |
| Mooer | GE150 Pro Li, GE200, GE100 Pro | `.mo` (read & write, each model's own layout) | printable setup card |
| Mooer GE150 | GE150 | `.mo` (read & write, JSON) | printable setup card |
| BOSS Waza Air | — | `.tsl` (read & write) | printable setup card |
| Yamaha THR | THR-II, THR10, THR10C, THR10X | `.thrl6p` (read & write; THR-II only) | printable setup card |
| NUX Mighty | Mighty Plug Pro, Mighty Space | `.mppropatch` / `.mspatch` (read & write) | — (see [NUX Mighty](docs/nux-mighty.md)) |
| Neural DSP Quad Cortex | — | — (see [Quad Cortex](docs/quad-cortex.md)) | setup card + `.pb` reference archive |

### Accessories

| Accessory | Works with | Modelled as |
|---|---|---|
| XSONIC AIRSTEP BW Edition | BOSS Waza Air | 4 footswitch modes (channel memories CH 1–6 + BOOSTER/MOD/FX/DELAY/REVERB toggles), printable on the setup card |

## Trademarks & disclaimer

All trademarks, logos and brand names are the property of their respective
owners. All company, product and service names used in this project are for
identification purposes only; use of these names, trademarks and brands does not
imply endorsement. This project is not affiliated with, endorsed by, or
sponsored by HeadRush or any of the referenced brands.

## Features

Designs and writes presets for the HeadRush Gigboard (`.rig` read/write,
parallel routing, footswitch scenes, setlists), Mooer GE150 Pro Li / GE200 /
GE100 Pro (`.mo` read/write in each device's own layout, plus a setup card; the
classic GE150 writes a JSON `.mo`),
BOSS Waza Air (`.tsl` read/write, setup card, XSONIC AIRSTEP BW footswitch
modes), Yamaha THR (`.thrl6p` read/write for the THR-II, setup cards) and Neural DSP Quad Cortex (catalog,
translation, per-model parameters, a setup card plus a `.pb` reference archive,
and `qcctl` live USB). See [Quad Cortex](docs/quad-cortex.md) for exactly what
the Quad Cortex workflow can and cannot do, and
[other MCP servers](docs/other-mcp-servers.md) for which analysis and capture
servers were tried, what they return, and where each one hands off to this tool,
and [THR loudness](docs/thr-loudness.md) for why a THR tone ends up loud or
quiet; planned work lives in [docs/roadmap.md](docs/roadmap.md).

**Recipes, and crossing between devices.** A preset you already play can be
harvested into a device-neutral recipe (`guitar-modeler-mcp recipe harvest`):
every block keeps the model it came from and the hardware that model stands for,
so the entry can be drafted onto any other supported modeler, and the draft says
which model stood in and why. `guitar-modeler-mcp configure` builds a chain from
words a player uses - a gain character, a space, an echo - in a terminal wizard or
from flags, with no model in the loop, and `guitar-modeler-mcp recipe apply`
drafts a shelf entry for a device (`guitar-modeler-mcp recipe list` browses the
shelf, `guitar-modeler-mcp recipe search ping pong` finds one by an idea). See
[recipes](docs/recipes.md) for how the shelf is searched, how a recipe is made to
travel, and how to add one. See
[listen, build, test, refine](docs/listen-build-test-refine.md) for the closed
loop - measure a take, draft a preset, test it against the take, and write down
what changed - and for scoring a model's claims about tone against those
measurements. The model is the client: `guitar-modeler-mcp mcp install` registers
the server, and the model's key never leaves its own side.

**Talking to it.** `guitar-modeler-mcp chat` is the configurator as a
conversation: a sentence names the gain, the space and the echo, the chat asks for
whatever the sentence left out, a later sentence changes an earlier answer, and
`write` produces the same preset and report `configure` writes. Nothing is
downloaded and no model runs - the words are matched against the configurator's
own vocabulary, so a word it does not know is named instead of guessed at. A
second binary, `guitar-modeler-smarter`, runs the same conversation through a
small sentence-embedding model and a ~90 MB encoder; see
[smarter](smarter/README.md), and `scripts/build-smarter.sh` to build it with the
encoder ready.

## Workflow

Give it a song and a tone description, and it will:

1. translate real-world hardware (amps, cabs, mics) into the models the device
   emulates,
2. order the effects into a musically sensible signal chain,
3. write the device's preset file (`.rig` / `.mo` / `.tsl` / `.thrl6p`) or, for the Quad
   Cortex, a setup card plus a `.pb` reference archive — the `.pb` is not a
   file the unit imports,
4. produce a human-readable HTML page of the settings used,
5. decode an existing preset so an agent can analyze or fix it.

## How it works

The design core (translation, effect ordering, hardware-control assignment,
level estimation, report rendering, the agent workflow) is device-agnostic. A
per-device backend supplies the model catalog and preset file format:

- **Gigboard backend** — `internal/headrush/catalog` (amps/cabs/mics/FX + the
  translation layer from [Gigboard Hints](https://boguz.github.io/gigboardhints/)),
  `internal/headrush/rig` (the exact on-disk `.rig` format: outer JSON envelope
  whose `content` field is a second JSON document describing the signal chain),
  `internal/headrush/modspec` (parameter ranges/enums extracted from the
  editor), `internal/headrush/design` (effect ordering + placement),
  `internal/headrush/htmlreport` (report rendering) and
  `internal/headrush/setlist` (`.setlist` files).
- **Mooer backend** — `internal/mooer` (per-model catalogs, the `.mo` format
  and setup cards).
- **Waza Air backend** — `internal/waza` (amp/effect catalogs, the BOSS TONE
  STUDIO `.tsl` backup format and setup cards).
- **THR backend** — `internal/thr` (amp/effect catalogs, the THR-II `.thrl6p`
  preset format the THR Remote app reads and writes, and setup cards).
- **Quad Cortex backend** — `internal/qc` (catalogs, the `.pb` reference
  archive, decode and setup cards) and `internal/qcctl` (live USB via the
  external `qcctl` helper).
- **GP-200 backend** — `internal/gp200` (catalogs, the `.prst` preset file and
  setup cards).
- **NUX Mighty backend** — `internal/nux` (the Mighty Plug Pro / Mighty Space
  catalog, the 128-byte preset payload and the `.mppropatch` / `.mspatch`
  MightyAmp patch container; see [NUX Mighty](docs/nux-mighty.md)).
- The HeadRush adapter owns `internal/headrush/params` (capability keywords
  derived from the editor's parameter names).
- Shared pieces: `internal/device` (catalog model + name resolution),
  `internal/devices` (the one registry of supported devices the CLI and
  `device_list` both read),
  `internal/cookbook` (the cross-device ingredient matcher: kinds, feature tags
  and the mapping algorithm, with no device package in sight),
  `internal/ingredients` (the adapter side that reduces each device's catalog to
  those ingredients and is handed to the plan),
  `internal/xchange` (the device-neutral preset every whole-preset conversion
  goes through: a signal graph of blocks with physical-unit knob values — a
  knob travels when both ends measure it the same way, or as its linear dial
  position, and a tapered value is reported rather than scaled — the plan that
  says what does not travel, and the Gigboard, Mooer, GP-200, THR, Waza Air
  and Quad Cortex decoders/encoders),
  `internal/cardchain` (HTML setup-card templates) and
  `internal/headrush/assets/data/blocks` (factory block definitions captured
  from the device backup, used as defaults for every effect module).
- `internal/docs/agent-guide.md` — the agent-facing guide (signal-chain topology,
  parallel routing constraints, effect categories, workflow). It is embedded in
  the binary and exposed to agents through the `get_guide` MCP tool, which
  serves it in three depths — a 1.4 kB rule sheet, the 18 kB opening with a
  chapter index, or one chapter — with the whole 83 kB only on request.

## Build

```sh
go build -o guitar-modeler-mcp .
go test ./...
```

Requires Go 1.27+.

## Releases

Binaries are built with [GoReleaser](https://goreleaser.com) and published as
GitHub release artifacts when a `v*.*.*` tag is pushed (Linux `amd64`/`arm64`,
Windows `amd64`, macOS universal). Nightly "latest" builds are linked from
[Quick start](#quick-start) above.

To publish a release:

```sh
git tag v1.0.0
git push origin v1.0.0   # goreleaser publishes the release
```

## CLI

The CLI mirrors the MCP tools. The Gigboard-facing commands are `catalog`,
`translate`, `search`, `fx-placement`, `design`, `report`, `decode`, `diff`,
`level` and `setlist`; `map` converts a preset between any two of the Gigboard,
Mooer, Valeton GP-200, Yamaha THR and BOSS Waza Air — writing the target's own
file plus a report of what did not travel — and reads a `.pb` out of the Quad
Cortex; `serve` runs the MCP server, `mcp install`
registers it, and `device list` shows every supported device. The other devices
(Mooer, Waza Air, THR, Quad Cortex, GP-200) are reached through the MCP tools. A
few representative calls:

```sh
# Translate real hardware into a Gigboard model
guitar-modeler-mcp translate amp "Marshall JCM800"

# Search the Gigboard catalog
guitar-modeler-mcp search "tube screamer" --kind fx

# Dial in a tone and write the .rig + HTML report
guitar-modeler-mcp design --name "Brown Sound" --amp "Marshall JCM800" --out ./rigs

# Decode / diff / estimate an existing .rig
guitar-modeler-mcp decode "001 HOW DOES IT FEEL.rig"
guitar-modeler-mcp diff BEFORE.rig AFTER.rig
guitar-modeler-mcp level "001 HOW DOES IT FEEL.rig"

# Install the MCP server in a client
guitar-modeler-mcp mcp install
```

### Talking a preset into being

`chat` takes sentences in the words a player uses instead of flags. Run it without
arguments for the console, or with `--say` for one sentence and a preset:

```console
$ guitar-modeler-mcp chat --out ./out
say what it should sound like, for example:
  a warm clean with a hall and a slapback, for the Mooer GE200
  tight djent into the Gigboard
  edge of breakup with a plate and an eighth note delay at 140, on the Quad Cortex
`write` when it sounds right, `quit` to stop
a warm clean with a hall and a slapback, for a mooer ge200
heard: echo slapback, space hall, device ge200, gain clean
ready: say `write` to make the preset
write
```

Typing `help` lists every word it hears beside the answer it fills - the devices by the
name printed on them as well as by their id:

```
the words it hears, by what they fill:
  device     gigboard (HeadRush Gigboard), ge200 (Mooer GE200), quad-cortex (Neural DSP Quad Cortex), …
  gain       clean, edge, crunch, highgain, bass
  space      no room, small room, plate, hall, big hall
  echo       no echo, slapback, in tempo, wash
  note value quarter note, dotted eighth, eighth note, eighth triplet, sixteenth note
  instrument guitar, bass
```

What the console then says is where the files went and the chain they play - the
written device file read back, so a `.mo` that keeps its own order shows that order:

```
wrote "Clean hall" for Mooer GE200
  neutral: out/Clean hall.ir.json
  preset:  out/Clean hall.mo
chain:
┌────┐    ┌─────────┐    ┌──────┐    ┌──────────┐    ┌────────────┐    ┌─────┐
│    │    │         │    │      │    │          │    │            │    │     │
│ IN ├───►│ DIGITAL ├───►│ HALL ├───►│ 65 US TW ├───►│ US DLX 112 ├───►│ OUT │
│    │    │         │    │      │    │          │    │            │    │     │
└────┘    └─────────┘    └──────┘    └──────────┘    └────────────┘    └─────┘
```

stdout stays the machine-readable report, so `chat --say "..." | jq` works, and a
word the vocabulary does not know is named, with the nearest answer offered beside
it, instead of being guessed at:

```console
$ guitar-modeler-mcp chat --say "a warm clean for a ge200 with a slapbackk" --out ./out
heard: device ge200, gain clean, echo slapback
unknown: slapbackk - did you mean slapback?
ready: say `write` to make the preset
```

A sentence that leaves an answer out is asked about, and the run stops with a
non-zero status so a script can pass the missing answers as flags and try again:

```console
$ guitar-modeler-mcp chat --say "a crystal clean"
heard: gain clean
which device should it be written for? (guitar-modeler-mcp device list)
```

`guitar-modeler-smarter` (see [smarter](smarter/README.md)) runs the same console
with the embedding matcher; `scripts/build-smarter.sh` builds it and fetches its
encoder.

The complete `--help` output for every command is in [docs/cli.md](docs/cli.md),
regenerated with `bash scripts/gen-cli-help.sh`.

<!-- command-map:start -->
### Command map

```mermaid
mindmap
  root((guitar-modeler-mcp))
    analyze
    catalog
      amps
      cabs
      fx
      fx-categories
      mics
      params
      presets
      variants
    chat
    compare
    completion
      bash
      fish
      powershell
      zsh
    configure
    decode
    design
    device
      list
    diff
    fx-placement
    help
    level
    map
    mcp
      install
      uninstall
    models
    read
    recipe
      apply
      harvest
      list
      search
      show
    report
    search
    serve
    setlist
    sketch
    thr
      card
      usb
        select
        status
        upload
    translate
      amp
      cab
      mic
    validate
```

Every command with its description, and every MCP tool with its arguments,
is in [docs/commands_reference.md](docs/commands_reference.md) — regenerate both
with `bash scripts/gen-commands-reference.sh`.
<!-- command-map:end -->

## MCP server

Run over stdio:

```sh
guitar-modeler-mcp serve
```

`mcp install` writes the registration for you. The equivalent manual
`.vscode/mcp.json` entry is:

```json
{
  "servers": {
    "guitar-modeler-mcp": {
      "type": "stdio",
      "command": "/absolute/path/to/guitar-modeler-mcp",
      "args": ["serve"]
    }
  }
}
```

### Tools

The full, generated list — every tool, its arguments and its purpose — is in
[docs/commands_reference.md](docs/commands_reference.md), produced from the
running server by `bash scripts/gen-commands-reference.sh`. In short, the tools
cover the embedded agent guide, audio analysis, the Gigboard catalog and rig
design/report/decode/level/setlist, per-device catalogs and preset writers for
Mooer, BOSS Waza Air, Yamaha THR, Valeton GP-200 and Neural DSP Quad Cortex,
the Quad Cortex USB bridge to `qcctl`, and cross-device ingredient mapping.

Example agent workflow: list amps → translate the song's amp → `design_rig` with
effects → read the report → tweak by re-running `design_rig` with parameter
overrides or by decoding and fixing an existing file.

The analysis measures a take — the tone, the dynamics, the time-based effects and
the delivery level (LUFS, true peak) — but it does not separate stems, search
`.nam` captures, or write presets for a platform it does not support. The agent
guide says what to hand to another MCP server in each of those cases, and how to
compare two profiles honestly.

A reference recording is measured on its own terms: pick the passage and the
channel, and the tool reads only that.

```bash
# one window of one channel: the side channel cancels centred bass and drums,
# leaving the panned guitars of a mix
guitar-modeler-mcp analyze song.wav --channel side --start 52 --duration 14
# is this the same take with only the level moved? (a reamp or a bounce)
guitar-modeler-mcp compare take-a.wav take-b.wav --input di
```

The effects are measured, never inferred, and the profile says when the
recording did not allow one: a delay comes from the repeats when they separate
or from the spectral comb an echo carves when the notes run together, a reverb
time only from a tail an exposed note-off leaves, a tremolo only from a single
rate. What is left over is `fx.unmeasured` — an effect this take could not show,
which is not the same as an effect the player did not use. `gap_level_db` is
the reading that survives a wall of notes: the level between the notes, about
-15 dB dry and a few dB when a room or a delay fills them.

Every tool call is logged to stderr as `mcp: tool called: <name>` — the name
only, never the arguments — so you can see at a glance whether and when the MCP
is being used.

## Signal chain & parallel routing

The full agent-facing guide lives in `internal/docs/agent-guide.md` and is
embedded in the binary — agents read it via the `get_guide` tool, chapter by
chapter unless they ask for all of it. In short, the
Gigboard's 11 chain slots can split into **two parallel paths**; the `Routing`
field takes exactly three values in the device backups:

| `Routing` | Topology | Slot layout (1–11) |
| --- | --- | --- |
| `S` | Serial | 11 slots, one path |
| `SPS-1` | Serial → parallel → serial | 3 shared → path A (3) + path B (3) → 2 shared |
| `PS-1` | Parallel from the input → serial | path A (3) → path B (4–5) → shared remainder |

Key constraints: **`SPS-1`** has fixed split/merge points (3 shared slots,
3+3 parallel, 2 shared); a second amp is just another `Amp` module (`Amp` vs
`Amp 2`, same model = same amp on both channels); a single `Amp` in the shared
prefix feeds both paths (wet/dry/wet). Each section has a hard slot budget the
builder enforces. In `design_rig` pass `routing`, `amp2`, `cab2`, `mic2`,
`path_a_fx`, `path_b_fx` (CLI: `--routing`, `--amp2`, …).

### Footswitches

The four stomp switches (FS5–FS8) can each turn a module on/off. Assign them
with `design_rig`'s `footswitches` argument (CLI: `--footswitches`), an ordered
list of up to four `{"module": "...", "operation": "On"}` entries mapped to
FS5, FS6, FS7 and FS8. `module` is the module **instance name** exactly as it
appears in the chain (`Wham`, `Green JRC-OD`, `Amp 2`); `operation` defaults to
`"On"` (toggle on/off). A module not in the chain — or a fifth switch — is
rejected.

A **Scene** switch (`"mode": "scene"`) recalls a multi-block on/off snapshot in
one press: give it a `label` and list the blocks the scene turns `on` and `off`
(blocks not listed keep their current state):

```sh
guitar-modeler-mcp design --name "Always" --amp "67 Black Duo" \
  --fx '[{"type":"S1 Drive"},{"type":"Green JRC-OD"},{"type":"BBD Delay"}]' \
  --footswitches '[
    {"module":"Green JRC-OD","mode":"scene","label":"DRIVE",
     "scene":{"on":["S1 Drive","Green JRC-OD"],"off":["BBD Delay"]}},
    {"module":"BBD Delay","mode":"scene","label":"CLEAN",
     "scene":{"on":["BBD Delay"],"off":["S1 Drive","Green JRC-OD"]}}]'
```

The scene writes each slot's state directly into the `.rig` (0 = no change,
1 = on, 2 = off), matching what the device's own scene editor produces.

### Songs with multiple sounds (Gigboard)

Setlists are a **Gigboard-only** feature — the other devices have no setlist
file format. On the Gigboard, one song with incompatible chains (e.g. clean,
drive, solo) is best handled as **several rigs bound into a setlist** — design
each rig, then bind them:

```sh
guitar-modeler-mcp design --name "Song Clean" --amp "65 Black SR" --out <card>/Rigs
guitar-modeler-mcp design --name "Song Drive" --amp "68 Plexiglas 50W" --out <card>/Rigs
guitar-modeler-mcp setlist --name "Song" --out <card>/Setlists <card>/Rigs/*.rig
```

Copy `Rigs/` and `Setlists/` onto the Gigboard over USB and the whole song
travels as one bank. Scenes (one rig, blocks toggled) suit variations of the
*same* chain; setlists suit chains that must be rebuilt. On the Mooer devices
that file presets as bank + position — the GE100 Pro (50 banks of 3, `01A`–`50C`)
and the GE150 Pro / GE150 Pro Li (50 banks of 4, `01A`–`50D`) — the footswitches
step through a bank, so `mooer_design_bank` designs the song's variations into
one; on the GE200 and the classic GE150, keep the song's sounds as separate
presets.

The builder **validates every parameter** against the device's specifications
(extracted from `headrush-desktop/renderer/config/modules/*.ts` plus the
backup-derived catalog): unknown parameter names, out-of-range numbers and
invalid enum options are rejected with a clear message, so an invalid `.rig` is
never written. On top of that, a **plausibility check** refuses to write a rig
whose estimated output level would be very loud (> +20 dB) or effectively muted
(amp master 0%), pointing out the offending level and how to fix it; `output
level`, `input gain` and `cab out gain` are all range-capped. Regenerate the
extracted spec with
`node scripts/extract-module-config.cjs <headrush-desktop-root> internal/modspec/data/params.json`,
and the hints data with
`node scripts/extract-hints.cjs <gigboardhints-root> internal/catalog/data/hints.json`.

## Data provenance

Amp/cab/mic model lists come from the device backup and the community-maintained
[Gigboard Hints](https://boguz.github.io/gigboardhints/) translation table.
Where the emulated amplifier is not publicly documented, the brand is left empty
rather than guessed.

## Adding a device line

The recipe for supporting another modeler — or another model in an existing
line — is the same everywhere. A new backend reuses the device-agnostic core
(translation, effect ordering, capability search, setup-card shell) and only
supplies its own catalog, file format and card. Roughly, in order:

1. **Catalog** — enumerate the device's amps, cabs, mics and effects with the
   real hardware each emulates (`inspired_by`). Where the emulation is
   undocumented, leave the brand empty rather than guess.
2. **Parameter spec** — for every model, the knob list with its **unit and
   range on the device's own screen** (e.g. GP-200 `Rate` is 0.1–10 Hz; a
   Mooer GE100 Pro EQ band is −16…+16 dB wired as 0…32 with 16 = flat). Kind
   (knob / switch / combo), min/max/step, enum options and default.
3. **File codec** — read and write the device's preset format (`.rig`, `.mo`,
   `.tsl`, `.prst`, …). For read-only or card-only devices, produce the setup
   card only (see the legacy THR10/THR10C/THR10X).
4. **Translation + search** — register the catalog in the fuzzy search and the
   translate tools so "JCM800" finds "82 Lead 800 100W" in both directions.
5. **Capabilities** — add any new parameter names to `internal/headrush/params` so
   capability search (`pitch shift`, `reverb`, …) keeps working.
6. **Cross-device mapping** — reduce the model's catalog to ingredients in
   `internal/ingredients`, then add a decoder into `internal/xchange` and an
   encoder back out, so `map_preset`, `map` and `map_ingredients` carry the
   preset through the neutral form.
7. **Setup card / report** — a template under the backend plus the shared
   `internal/cardchain` HTML shell.
8. **Wire-up** — one MCP tool per capability (list / translate / design /
   decode) in `internal/tools`, one CLI subcommand in `cmd/`, and a
   `device_list` entry that says whether the device exchanges preset files.
9. **Validation & guards** — the builder must reject unknown parameter names,
   out-of-range values and invalid enums, and never write a file the device
   can't parse. Keep the plausibility guard (never write a muted or
   ear-splitting preset) for any device with a level model.
10. **Tests** — round-trip the file codec, golden-snapshot the catalog and the
    exact bytes written, and exercise one end-to-end `design → decode → card`
    trip through the MCP server.
11. **Docs** — update this README's hardware table,
    `internal/docs/agent-guide.md` (the single source of agent-facing
    knowledge) and [docs/roadmap.md](docs/roadmap.md).

## Testing

```sh
scripts/test.sh           # tests + the full lint suite (one command)
scripts/test.sh --no-lint # tests only
go test ./...             # unit + approval + integration tests
go test -race ./...       # with the race detector
UPDATE_GOLDEN=1 go test ./...   # regenerate approval snapshots after a change
```

- **Unit tests** cover the translation layer, rig builder (round-trip,
  validation, parameter overrides), design ordering, and config install logic.
- **Approval tests** (`internal/golden`) snapshot the full catalog, the exact
  `.rig` JSON the builder emits, and the HTML report, so any change to the
  device format or model data is caught by a diff.
- **Integration tests** (`internal/tools/integration_test.go`) drive the real
  MCP server over the JSON-RPC stdio transport: initialize, tools/list, and a
  full `design_rig` → `rig_decode` → `render_report` round trip.
- **The opt-in chat test with a language model** lives in
  [smol](smol/README.md): SmolLM2-135M-Instruct runs in Go and writes the tone a
  player would ask for in proper English, `chat --say` has to write the preset
  the sentence names, and the MCP then reads that preset, maps it onto another
  modeler and decodes it. `scripts/test.sh` runs it after the fast suite,
  fetching the model (262 MB) into `CHAT_LLM_DIR` (the user's cache by default)
  on the first run; without `CHAT_LLM_DIR` the module's tests skip.
