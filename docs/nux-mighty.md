# NUX Mighty: Mighty Plug Pro, Mighty Space, the Mighty modelling amps and the Mighty 40 MKII

The Mighty Plug Pro (MP-3) and Mighty Space (MS-1) share one preset payload
and one catalog; the Space adds a speaker EQ and a looper. The preset is the
MightyAmp patch container (`.mppropatch` for the Plug Pro, `.mspatch` for the
Space), reached through `map_preset` (`target_device: nux`, `target_model`
picks the unit). The tables in `internal/nux/catalog_data.go` are generated:
regenerate them with

```sh
node scripts/extract-nux-catalog.cjs <mightier_amp-dir> <nux-audio-dir> internal/nux/catalog_data.go
```

and never edit them by hand.

## The 128-byte preset payload (`PresetDataIndexPlugPro`)

| Bytes | Meaning |
|---|---|
| 0–9 | Block heads: WAH, CMP, EFX, AMP, EQ, NG, MOD, DLY, RVB, CAB. Each byte is `modelIndex \| (on ? 0 : 0x40)` — bit 6 set means **bypassed**, inverted against other vendors |
| 11–80 | Parameter slots in fixed groups (`AMP_Para1..8`, `DLY_Para1..8`, …). A model's knobs occupy slots by **its own** mapping (`devicePresetIndex`), not by position |
| 84 | Patch level (MASTER), decibel-formatted |
| 85–87 | delay-time flag, BPM hi/lo (14-bit) |
| 89–99 | `LINK1..LINK11` — the reorderable nine-head chain, as head ids (written via `kSYX_MODULELINK` 0x0D). The factory order is the one the manual lists: GATE, COMP, EFX, AMP, IR, EQ, MOD, DLY, RVB |
| 100–115 | Preset name (16 bytes) |
| 116–124 | `swsel`/`pdsel`/`version`/`scene` — preserved, not interpreted |

Every knob is a stored 0–100 position; the formatter says what the position
means (percent, decibel, tempo table in seconds, hertz, hertz-log, switch
index). The same slots are MIDI CC 0–70, MASTER is CC 73, channel change is
Program Change 0–6.

## Wire and files

```text
read:   F0 43 58 70 0B 02 <slot 0..6> F7
reply:  F0 43 58 70 0B 02 <slot> <128-byte payload> F7     (136 bytes)
write:  F0 43 58 70 0B 01 <slot> <128-byte payload> F7
```

(BLE wraps the same frames `80 80 … 80 F7`.) `internal/nux.ReadFile` accepts
the patch container and a captured preset frame (header-checked). The
container is 8404 bytes: a four-byte zero header, the payload's first 113
bytes at offset 4, zero padded — the same 113 bytes a `nux://MightyAmp:` QR
code carries after `[15, 1]`.

## Catalog

110 models: 29 amps (including the 8 "secret" ones), 34 factory cabs plus 20
user-IR slots (index 35–54), 14 efx, 14 mod, 6 delay, 6 reverb, 3 comp,
2 eq, the noise gate and a wah stub. Names, wire indices, slots, CCs,
defaults and formatter ranges come from `tuntorius/mightier_amp` (MIT). The
hardware each model stands for is NUX's own MP-3 model list (October 2024)
where it names it — `modelListInspiredBy` in `internal/nux/catalog.go` — and
`slundi/nux-audio` (MIT) where it is silent; a cabinet states its speaker
configuration, e.g. `HIWIRE412` → "Hiwatt SE4123F 4x12 cabinet". An amp's gain
class (clean, crunch, highgain) is the one the nux-audio amp tables state, the
Mighty's own hidden-amp list overruling where the two differ. A model also
carries the other names it goes by (`modelAliases`): `Match D30` is the
Matchless DC30, `Plexi 45` a Marshall JTM45, and a query such as `jtm45` or
`matchless dc30` finds them.

## The modelling amps: Mighty Lite MKII and Mighty 8BT MKII

The Mighty Amp units share the SysEx framing but not the Plug Pro's preset,
so they are a backend of their own (`internal/nuxmk2`). A patch travels as the
link the MightyAmp app reads out of a QR code:

```text
nux://MightyAmp:<base64>
     base64 = [unit id, format version 1, 113-byte payload]
     unit id 0x13 = Lite MKII, 0x14 = 8BT MKII (each unit reads either)
```

This tool writes that link into a `.nuxqr` text file; any QR generator turns
it back into the code the app scans. Map to and from the units through the
`nux-mk2` family (`--to nux-mk2`, `--model mightylitemk2` or `mighty8btmk2`),
and read a link as a source by its `.nuxqr` extension.

The 113 bytes are the **first 113 bytes of the Plug Pro layout** — seven head
bytes (NG, EFX, AMP, IR, MOD, DLY, RVB), the parameter slots and the patch
level at 84 — with the units' own effect lists, the shared 34 Mighty cabinets
and 21 of the shared amplifier rows (the unit's picker leaves eight out; the
wire indices are the shared ones). NUX's own Mighty Editor, which embeds a
per-device catalog, agrees on every index and slot but the K Comp's and the
Touch Wah's (see `internal/nuxmk2/NOTICE.md`). The chain is fixed: the payload carries
no chain order, no preset name and no tempo, so a preset written for a unit
leaves those bytes empty. The neutral conversion is the Plug Pro's, read
through the unit's own catalog (`internal/xchange/nux` takes the model tables
as a parameter). `internal/nuxmk2/catalog_data.go` is generated:

```sh
node scripts/extract-nux-mk2-catalog.cjs <mightier_amp-dir> internal/nuxmk2/catalog_data.go
```

## The Mighty 40 MKII

The Mighty 40 MKII is a **Plug Pro family** unit that exchanges presets as a
QR link: `nux` maps to it with `--model mighty40mk2` and writes `.nuxqr`
instead of the patch container. The link is the same `nux://MightyAmp:` form as
the MKII pair's, with the 40's unit id **22** (the Lite MKII 19, 8BT MKII 20,
Mighty 20 BT MKII 21, 60 BT MKII 23) and the **113-byte Plug Pro payload**
after it — heads, parameter slots, patch level at 84, the name's first 13 bytes
at 100–112. So a preset for the 40 is the Plug Pro's bytes in a link.

Its effect lists are its own (`internal/nux/mk40.go`, the Mighty Editor 2.4.7.5
per-device catalog): **28 amps** — the shared Plug Pro amplifiers at their
shared wire indices 1–25, then three the unit alone runs, **Vivo* 26,
**Princeton** 27 and **L Star** 28 — 3 compressors, 14 efx, 11 mod, 5 delay
(Analog, Digital, Mod Delay, Tape Echo, Phi Delay — no Analog Delay), 5 reverb
(Room, Hall, Plate, Spring, Damp), the 6-band and 10-band EQ and the noise gate.
**It has no cabinet models**: the neutral conversion drops a cab and the amp's
cabinet slot stays empty. The three unit-only amplifiers carry their names
only — no source states the hardware they stand for.

NUX's own page for the unit states **21 amplifier models** and 43 effects,
7 user presets with 3 Pro Scenes each, the patch level function and a routable
chain. The 28 rows above are what the editor's embedded catalogue carries for
the unit (index 1–28, the three unit-only names included); the page counts
fewer, and the per-device lists in the editor are the only source that names
the wire indices, so the tables follow the editor. Pro Scenes are device state
of their own and are not part of the 113-byte payload this tool writes.

## The other Mighty modelling amps

The legacy **Mighty 40 BT** (and 20 BT) writes 40 bytes of its own
(`PresetDataIndex2040BT`) with eight generic amp channels, no named amps.

The older Lite BT / 8 BT write 40 bytes of their own (`PresetDataIndexLite`),
and the Mighty 20 MKII (NGA-20) is CC-indexed: 128 bytes plus three scenes, the
CC number being the internal parameter index. Those units are not supported
here.

## For later

Validation on a real unit: golden preset vectors, `nux usb` live control, a
`nux_design` tool with a setup card, and the older modelling-amp layouts
(the Lite BT / 8 BT and the 20/40 BT).

## Sources

| Repo | What was taken | Licence |
|---|---|---|
| `tuntorius/mightier_amp` | Protocols, catalogs, preset layouts, formatters | MIT |
| NUX MP-3 model list (October 2024) | The hardware each model stands for | facts only |
| `tuntorius/mighty-patch-convert` | `.mppropatch` container offset, QR form | facts only |
| `jbromley/mpp-librarian` | USB preset read/write/verify | facts only |
| `slundi/nux-audio` | `full_name` hardware attributions | MIT |
| `clemabro/RustyMightyNux` | Mighty 20 MKII CC-index protocol | facts only |
| NUX Mighty Editor 2.4.7.5 | MKII and Mighty 40 MKII per-device catalogs: indices, knob offsets, amp picker | facts only |
| nuxaudio.com, Mighty 40 MKII page | the unit's feature list: 21 amp models, 43 effects, 7 presets × 3 Pro Scenes, patch level, routable chain | facts only |
| `cordfuse/nux-qr-tool` | The QR unit ids (Plug Pro 15, Lite MKII 19, 8BT MKII 20, 20/40/60 BT MKII 21/22/23) and the `[unit id, 1]` + 113-byte payload frame | facts only |
| `Leonidas-from-XIV/nux-qr-format` | The QR link's text form | facts only |

Protocol frames, byte offsets and model indices are facts about a file
format (the GP-200 `NOTICE.md` posture): tables are transcribed, prose and
code are not reproduced.
