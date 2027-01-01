# NUX Mighty: Mighty Plug Pro, Mighty Space and the Mighty modelling amps

> Status: **Mighty Plug Pro / Mighty Space delivered** (catalog, 128-byte
> payload, `.mppropatch` / `.mspatch` container, decode/encode through the
> neutral preset, `map` / `map_preset`). **Still open:** live USB control
> (`nux usb`), golden vectors from a real unit, the modelling-amp layouts,
> a dedicated design tool and setup card. This page records what the community
> reverse-engineering proves, what it does not, and what is left. It is the
> NUX analogue of [Quad Cortex](quad-cortex.md): read this before touching a
> NUX preset, a SysEx frame or a catalog number.

## Why this family, why now

Every other backend here needed its format dug out of a proprietary editor
(`.prst`, `.thrl6p`, `.mo`). NUX is the opposite: the wire protocol and two
complete model catalogs are already open-source, hardware-verified, and
MIT-licensed. The work left is transcription and wiring, not discovery —
which is why this is worth doing as one task with a defined order.

In scope, in the order they should land:

1. **NUX Mighty Plug Pro (MP-3)** — the headphone modelling amp. Seven
   preset channels, nine reorderable blocks, 29 amps, 34 factory IRs + 20
   user IRs.
2. **NUX Mighty Space (MS-1)** — the combo-amp sibling. Same preset payload,
   same catalog, same protocol; it adds a speaker EQ and a looper the plug
   does not have. One backend, two models — exactly the GP-200/GP-200 LT
   shape.
3. **The Mighty modelling amps** — Plug/Air (MP-2/MA-1), Lite BT, Lite BT
   MKII, 8 BT, 8 BT MKII, 20/40 BT, and the current **Mighty 20 MKII**
   (NGA-20, USB-MIDI). These share the Cherub/NUX SysEx header but **not**
   the preset layout. They are a second phase, and only the ones a real
   unit can vouch for (see "Hardware gate" below).

Out of scope: the MG-30/MG-50 floor modelers (a different, larger protocol
with its own community MCP servers already), the Amp Academy pedals, and
the experimental NAM custom-firmware scene (`santismo/mighty-nam`,
`igorpeclat/nuX-namlknk`) — interesting, hardware-proven, but it replaces
the stock firmware; this tool writes presets for stock units.

## The protocol, as proven

All Mighty-family control is MIDI SysEx over USB (and BLE MIDI on the
Bluetooth units, which this tool does not need — USB is always present on
the Pro/Space, and the 20 MKII has USB-C MIDI).

### Mighty Plug Pro / Mighty Space (the flat 128-byte preset)

Pro framing, from `tuntorius/mightier_amp`
(`communication.dart: createSysExMessagePro`, MIT):

```text
F0 43 58 <privacy> <msg> <dir> <payload...> F7
privacy  0x70 = PRIVATE, 0x00 = PUBLIC, 0x30 = IRCTRL
msg      0x0B PRESET   0x0C CURPRESET   0x0D MODULELINK (block order)
         0x09 CRCNAME (IR names)   0x12 PRESETNAME   0x14 SYSTEMSET
         0x19 DRUM   0x75 SPEC_CMD (0x30 save, 0x32 resetall)
dir      0x01 SET   0x02 REQ
```

Over BLE the same frames are wrapped `80 80 … 80 F7`; over USB-MIDI the
wrap is absent. `jbromley/mpp-librarian` verified the preset exchange
against a real NMP-03 over USB (`amidi`):

```text
read:   F0 43 58 70 0B 02 <slot 0..6> F7
reply:  F0 43 58 70 0B 02 <slot> <128-byte preset> F7     (136 bytes total)
write:  F0 43 58 70 0B 01 <slot> <128-byte preset> F7
ack:    F0 43 58 70 0B 03 <slot> 00 00 00 00 00 00 00 F7
```

Seven slots (the front-panel colours), each a flat array of bytes
0–100 (7-bit on the wire). Byte layout `PresetDataIndexPlugPro`:

| Bytes | Meaning |
|---|---|
| 0–10 | Block "heads": WAH, CMP, EFX, AMP, EQ, NG, MOD, DLY, RVB, CAB, SR. Each byte is `modelIndex \| (enabled ? 0 : 0x40)` — bit 6 set means **bypassed**, inverted against other vendors |
| 11–80 | Per-block parameter slots, in fixed groups (`WAH_Para1..2`, `CMP_Para1..4`, `EFX_Para1..6`, `AMP_Para1..8`, `EQ_Para1..12`, `NG_Para1..4`, `MOD_Para1..6`, `DLY_Para1..8`, `RVB_Para1..4`, `CAB_Para1..6`). A model's parameters occupy slots by **its own** mapping (`devicePresetIndex`), not by position: e.g. a Tweedy's `tone` is slot P6, and the bass AGL's `midfreq` is P6 while `middle` is P4 |
| 84 | Patch level (MASTER), a decibel-formatted value |
| 85–87 | delay-time flag, BPM hi/lo |
| 89–99 | `LINK1..LINK11`: the reorderable chain order — a permutation of the head ids, written via `kSYX_MODULELINK` (0x0D). This is a **reorderable serial chain**, unlike the GP-200's fixed slots |
| 100–115 | Preset name, 16 × u8 |
| 116–124 | `swsel`/`pdsel`/`version`/`scene` bytes — preserved, not interpreted |

Live edits need no SysEx at all: the same slots are also MIDI CC
0–70 (model+enable per head, then `*_Para*` in order), `MASTER` is CC 73,
channel change is Program Change 0–6. An editor that wants to push a
whole preset uses the SET frame; an editor that wants to tweak uses CC.

QR exchange uses a 113-byte projection of the same array prefixed with
`[deviceQRId=15, deviceQRVersion=1]`, base64 inside `nux://MightyAmp:`.
The `.mppropatch` file is an 8404-byte container whose preset sits at
offset 4 (`tuntorius/mighty-patch-convert`); `.mspatch` is the Space twin.

### The modelling amps (different layout, same header)

`PresetDataIndex2040BT` (Mighty 20/40 BT) is a 28-byte layout: NG, wah,
amp (type + 5 knobs), mod, delay, reverb, tap-tempo bytes. The Lite MKII /
8 BT MKII share a 36-byte `PresetDataIndexLite` layout ("amped" drives as a
pseudo-block: drive type/subtype + 6 knobs). The **Mighty 20 MKII** is new
enough that its protocol was taken from USB captures and the official
editor binary (`clemabro/RustyMightyNux`, hardware-verified 2026-12-22):
a 137-byte SysEx dump `F0 43 58 70 0B <preset 0..6> <scene 0..2> <128B>
<checksum> F7`, 21 PC-addressable slots (7 channels × 3 Pro Scenes), and
live parameters as plain CC where **CC number = internal parameter
index** (128 documented indices; knobs are 0–100 UI ↔ 0–127 raw). Its
chain has no separate CAB block — the cab/IR lives inside the amp block.

So: one family of devices, **three preset layouts** (Plug Pro/Space flat
128B, 20/40 BT 28B, Lite/MK2 36B, 20 MKII 128B+scenes). That is the Mooer
situation again (one family, per-model layouts) — the registry already
knows how to say that.

## The catalogs, as proven

`tuntorius/mightier_amp` (MIT, 246★, the de-facto reference app) carries a
complete Dart transcription for every Mighty device: each model class
declares a display name, a `nuxIndex`, a default cabinet (amps), and
parameters as *(name, handle, default, formatter, preset slot, CC)*.
Extracting that is mechanical — the GP-200 extractor
(`scripts/extract-gp200-catalog.cjs`) is the exact precedent.

For the Plug Pro: **29 amps** (incl. the 8 "secret" amps the stock app
hides: Twin Reverb, Class A15, Vibro King, Budda, Brit Blues, Match D30,
Brit 2000, Uber HiGain), **34 factory cabs** (+20 user IR slots at index
35–54), 3 compressors, 14 drives/EFX, 14 modulations, 6 delays, 6 reverbs,
2 EQs, a noise gate, and a wah stub. Parameters are almost all 0–100
percent knobs; the exceptions that matter for travel are the formatter
classes: decibel (cab level, patch level), tempo-family (delay/mod time —
carry the **milliseconds**, not the dial), frequency-formatted EQ bands
and cab low/high cut (carry **Hz**), and switch formatters (Bright,
Boost mode, SCF mode… — carry the **index**). That is precisely the
`xchange.Param` unit system; nothing new is needed to express it.

What the Dart sources do **not** carry is "inspired by" hardware — and
that column is what makes a model travel to another device in this tool.
Two MIT-licensed sources do carry it:

- `slundi/nux-audio` (Rust, MIT): `effects.yaml` states `full_name` for
  ~100 models across the family (the same amp/effect set, keyed by name).
  Its model ids are explicitly marked provisional in places — names and
  gear attributions are the usable part, ids are not to be trusted over
  the Dart `nuxIndex`.
- `QEDan/mightier-tone-agent` (MIT code): `mightier_amp_settings.md` is a
  merged reference — Dart parameters/defaults/CC/slots **plus** a
  "Based on" column transcribed from the Blrfl Labs *NUX Mighty Plug Pro
  Effects Reference*. **That column is CC BY-NC-SA 4.0** (non-commercial,
  share-alike). This repo ships binaries commercially-adjacent (releases,
  no paywall — but "non-commercial" terms on a redistributed dataset are
  a real constraint, and the existing GP-200 precedent is careful about
  exactly this). **Decision needed before copying that column**: either
  keep the Blrfl attributions out and use slundi's `full_name` (MIT) +
  this tool's own cross-catalog knowledge (`CharacterOf` already borrows
  gain classes across devices from shared hardware words), or contact
  Blrfl Labs. The plan below assumes the MIT-safe path; the names
  themselves ("Fender Deluxe Reverb", "Marshall JCM800") are facts, and
  a short factual attribution string per model written in our own words
  is the same posture as the GP-200 `supplementalInspiredBy` table.

Cabinet facts need the same care: a cab must state a speaker config for
the matcher to travel it (`c.Speakers + SpeakersRef` on the Gigboard
side). The Dart cab names (`GB412`, `M1960AV`, `DR112`…) plus slundi's
`full_name` ("Marshall Greenback 4x12", "1964 Deluxe Reverb 1x12") give
that; bass cabs state `8x10`/`4x10` and no mic, acoustic cabs state
their guitar body. User IR slots travel as a named cab with an empty
hardware string — the Gigboard's "User IR" precedent.

## How it plugs in (the GP-200 template, every step named)

A new device family here is a fixed sequence; GP-200 is the most recent
proof. For NUX:

1. **`internal/nux/` backend package** (mirrors `internal/gp200/`):
   `model.go` (two models, `mightyplugpro` id `mighty_plug_pro`, `mightyspace`;
   one family, shared payload — the Space differs only in file ext and a
   speaker-EQ/labeller surface this tool does not need for translation),
   `catalog.go` + generated `catalog_data.go` (models with `nuxIndex`,
   module, parameters with slot/CC/formatter/min/max/default),
   `preset.go` (the 128-byte array ↔ typed preset: heads, params, patch
   level, name, chain order, tempo), `NOTICE.md` (sources + licences —
   write this one carefully, see above).
2. **`scripts/extract-nux-catalog.cjs`** — parses the Dart effect files
   and `effects.yaml`, emits `catalog_data.go`. Never hand-edit the
   generated file (the GP-200 rule; a test can hold counts: 29 amps,
   34+20 cabs, … per module, so a bad parse fails loudly).
3. **`internal/xchange/nux/{decode,encode}.go`** — the neutral graph is a
   **serial chain in LINK order** (decode walks LINK1..9, skipping heads
   with no model; encode re-derives the order from the planned chain and
   writes the permutation). Roles: AMP head → amp or bass amp by model
   category (`isSeparator`/`category` in Dart already separates
   Guitar/Bass/Acoustic), CAB head → cab, everything else FX. Parameter
   units follow the formatter: percent → `UnitPercent`, tempo → ms,
   frequency → Hz, decibel → dB, switch → `UnitIndex`. Encoder refuses a
   second block in a head the device holds once (fixed-chain, like every
   writer here) and reports it as lost, never silently.
4. **`internal/ingredients/`** — `fromNUX()` in the GP-200 style:
   `KindAmp/KindBassAmp/KindCab/KindFX` from the module, `Ref` =
   inspired-by, gain class borrowed via `otherCatalogs()` the way
   `fromGP200` does (NUX amps carry no gain tag of their own; the class
   comes from the hardware words, which `CharacterOf` already resolves
   across catalogs). Register in `familyCatalog`/`modelCatalog`.
5. **`internal/devices/`** — family const `FamilyNUX = "nux"`, two
   `Info` rows (`FileExchange: true`, ext `.mppropatch`-adjacent — see
   "File exchange" below), `FixedChain` semantics: the chain is reorderable
   but one-per-head, so `FixedChain: true` still applies (the registry
   field means "the same model cannot stand in two places").
6. **`internal/xchange/convert/`** — `DeviceNUX`, extension mapping,
   `readNUX`/`toNUX` beside `readGP200`/`toGP200`, `Sources()` entry.
   `cmd/map.go` help text gains `nux` in both flag descriptions (the
   `cli_reference_test` will enforce the docs match — generate the
   reference, don't hand-write it: `scripts/gen-cli-help.sh`).
7. **Design/configure surface** — the generic machinery (`design`,
   `configure`, `chat`, `recipe apply`, setup card via `cardchain`) needs
   only the catalog + a `Spec`/`BuildPreset` pair in the backend, the
   GP-200 `design.go` shape. Setup card: reuse `internal/cardchain`
   templates; name-gate is the 16-byte name field.
8. **MCP tools** — nothing device-specific: `device_list`, `models`,
   `catalog_query`, `design_preset`, `map_preset`, `decode_preset` all
   read the registry/convert layers above.

### File exchange — the one real design decision

There is **no official preset file** for the Plug Pro. The candidates this
tool picks one (or two) from:

| Vehicle | What it is | Verdict |
|---|---|---|
| Raw SysEx dump (136B `.syx`, mpp-librarian's bank format) | The exact wire frame; needs a device to load into | **Primary.** It is what the device accepts over USB today, needs no vendor app, and round-trips byte-exact. Restore path = `thr usb`-style live upload (below) |
| `.mppropatch` (8404B container, preset at offset 4) | What MightyAmp's import accepts | **Secondary.** Trivial to write once the 128B array exists (offset 4 + zero-fill, verified by `mightier-tone-agent`'s generator). Ship it as the shareable artifact; the QR image is the same bytes base64'd — a PNG QR is a one-liner with an existing Go QR lib if wanted |
| QR code (`nux://MightyAmp:<b64>`, 115B) | Scan with the phone app | Cheap once `.mppropatch` exists; include the text form in the report. Nice-to-have |
| MightyAmp cloud JSON | App-internal | No — undocumented, moving |

**Delivered:** `WriteFile` writes the `.mppropatch` / `.mspatch` container (device-importable via MightyAmp), and `ReadFile` reads the container as well as a captured 136-byte SysEx frame (`F0 43 58 70 0B … F7`, refused unless the header matches). The extension names the device for `map` inference: `.mppropatch` and `.mspatch` → nux, `.syx` → nux with the header check.

Live device control (USB, opt-in like `thr usb`): `nux usb status|upload|select`
— read slot via REQ frame, write via SET frame + read-back verify
(mpp-librarian already proves the pacing: serialize, ≥150 ms settle,
verify by re-read). This is **phase 2**, after the file path works; it
needs a real unit on the bench (see below) and must never be the only way
a preset reaches the device.

### Modelling amps — phase 3, per-layout

Same backend shape, one layout package per family, gated on hardware:

- **Mighty Plug/Air (MP-2/MA-1)** — Dart catalogs exist (`plug_air/`,
  v1+v2 amp/EFX tables, 34-byte layout). Cheapest of the amps; likely
  phase 3a.
- **Lite BT / Lite MKII / 8 BT MKII** — 36-byte MK2 layout (`MightyMk2Preset`),
  shared `mighty_lite2` preset class. Phase 3b.
- **Mighty 20 MKII (NGA-20)** — 128B+scene layout, CC-index live protocol,
  catalog still to be extracted (RustyMightyNux documents the index table
  and scene addressing; the model lists live in its `src-tauri` state and
  in the same Dart `mighty_2040bt/` tables for the older 20 BT). Phase 3c,
  and the most valuable amp — it's the current product.
- **20/40 BT, 8 BT (v1)** — marked "not tested, might not work" by their
  own reference app. Catalog-only (design + setup card, `FileExchange:
  false`) until a unit proves the layout. The registry already says
  exactly this for legacy THR.

Each lands as additional `Model`s under the same `FamilyNUX`, with the
layout chosen by model — the Mooer pattern, not a new family per layout.

## Hardware gate

Two of the three sources were verified against real units by their
authors (mpp-librarian on an NMP-03 over USB; RustyMightyNux on an
NGA-20). This repo's rule — a writer is only as good as a unit that
loaded its file — means:

- **Before the live-USB phase:** a Plug Pro (or Space) on the bench,
  `validate-preset` skill run end-to-end (deploy → play → measure →
  screen-check), golden `.mppropatch`/`.syx` pairs captured from the
  device for the testdata corpus (the GP-200 `testdata/` precedent:
  factory files whose bytes pin the format independently of any extractor).
- **Before each modelling-amp layout ships as file-exchange:** the same,
  per layout. A layout with no bench unit ships as catalog-only with the
  registry `Note` saying so, the way THR10 does today.

Golden vectors needed from hardware (or already public and to be
re-captured): one factory preset per Plug Pro channel (pins heads, slots,
LINK order, name field), one user-IR preset (pins cab index ≥35), one
reordered-chain preset (pins LINK semantics), one per modelling-amp layout.

## What is left

1. **Bench session:** golden vectors from a real Plug Pro / Space (a factory
   preset per channel, a user-IR preset, a reordered chain) into `testdata/`,
   then the `validate-preset` run.
2. **Live USB control:** `nux usb status|upload|select` — read a slot via the
   REQ frame, write via SET + read-back verify (mpp-librarian's pacing:
   serialize, ≥150 ms settle, re-read), opt-in like `thr usb`.
3. **Design surface:** a `nux_design` tool and a setup card (the catalog and
   `Preset` API are ready; the GP-200 `design.go` / `setupcard.go` are the
   template), plus the QR text form (`nux://MightyAmp:<base64>`) in the report.
4. **Modelling-amp layouts** in the order above, each behind its own
   hardware gate: Plug/Air → Lite/MKII/8BT MKII → Mighty 20 MKII → the
   untested v1 amps as catalog-only.

Delivered in phase 1: `scripts/extract-nux-catalog.cjs` and
`internal/nux/catalog_data.go` (110 models, MIT sources, 22 supplemented),
`internal/nux` (catalog API, 128-byte payload codec, patch container, SysEx
frame), `internal/xchange/nux` (decode/encode with unit-carry rules and
`Carries`), devices/ingredients/convert wiring, `map --to nux`, and the
convert matrix covering nux↔every device.

## Sources

| Repo | What was taken | Licence |
|---|---|---|
| `tuntorius/mightier_amp` | Plug Pro/Space + all amp protocols, catalogs, preset layouts, formatters | MIT |
| `jbromley/mpp-librarian` | USB SysEx preset read/write/verify, pacing | none stated — facts/protocol only, code rewritten |
| `tuntorius/mighty-patch-convert` | `.mppropatch` container offset, QR form | — (tiny JS tool; same facts) |
| `slundi/nux-audio` | `full_name` hardware attributions, cross-checks | MIT |
| `clemabro/RustyMightyNux` | Mighty 20 MKII CC-index protocol, scene addressing (hardware-verified) | none stated — facts only |
| `QEDan/mightier-tone-agent` | Merged Plug Pro reference; proves the `.mppropatch` write path end-to-end | MIT code; **Blrfl column CC BY-NC-SA — see decision above** |
| `santismo/mighty-nam`, `igorpeclat/nuX-namlknk` | NAM custom-firmware context only; not used | MIT |

Protocol frames, byte offsets and model indices are facts about a file
format and are treated as such (the GP-200 `NOTICE.md` posture): tables
are transcribed, prose and code are not reproduced.
