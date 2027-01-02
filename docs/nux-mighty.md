# NUX Mighty: Mighty Plug Pro, Mighty Space and the Mighty modelling amps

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

## The modelling amps

The amps share the SysEx header but not the preset layout, so each layout is
another model of the same family: Plug/Air (MP-2/MA-1) 34 bytes; Lite BT /
Lite MKII / 8 BT MKII 36 bytes (`PresetDataIndexLite`); 20/40 BT 28 bytes;
the current Mighty 20 MKII (NGA-20) 128 bytes plus three scenes, where the
CC number is the internal parameter index. The v1 20/40 BT and 8 BT are
untested upstream.

## For later

Validation on a real unit: golden preset vectors, `nux usb` live control,
a `nux_design` tool with a setup card, and the modelling-amp layouts.

## Sources

| Repo | What was taken | Licence |
|---|---|---|
| `tuntorius/mightier_amp` | Protocols, catalogs, preset layouts, formatters | MIT |
| NUX MP-3 model list (October 2024) | The hardware each model stands for | facts only |
| `tuntorius/mighty-patch-convert` | `.mppropatch` container offset, QR form | facts only |
| `jbromley/mpp-librarian` | USB preset read/write/verify | facts only |
| `slundi/nux-audio` | `full_name` hardware attributions | MIT |
| `clemabro/RustyMightyNux` | Mighty 20 MKII CC-index protocol | facts only |

Protocol frames, byte offsets and model indices are facts about a file
format (the GP-200 `NOTICE.md` posture): tables are transcribed, prose and
code are not reproduced.
