# Quad Cortex support

The Quad Cortex is supported for **cataloguing, translation, parameter listing
and preset design** — but the tool cannot upload a preset file to the unit.
This page explains exactly what is and isn't possible.

## What's implemented

- **Model catalog** — `qc_catalog_list_*` lists amps, cabs and effects with the
  real hardware each is based on. The catalog is parsed from the device's own
  `ModelRepo.xml`, so every model carries its wire id and every knob its real
  scale (min/max/skew).
- **Translation** — `qc_translate_amp` / `qc_translate_cab` map real-world
  hardware descriptions to the exact device model.
- **Parameter listing** — `qc_list_model_params` describes one model's knobs
  with their scale, so values can be set on the screen's own line.
- **Preset design** — `qc_design` builds a serial chain (amp → cab → effects)
  and writes a **self-contained HTML setup card** (the dial-in instructions)
  plus a `.pb` **reference archive** for saving and reloading the tone with
  `qc_decode_preset` / `qc_render_setup_card`.

## The `.pb` file is not importable

The `.pb` written by `qc_design` is this tool's own reference archive — **not a
file the unit imports**. To put the tone on the unit, dial it in from the HTML
card, or place a preset in a slot with Cortex Control and let `qcctl` recall it.
There is no private key involved: the archive uses the device's public
`KEY_MATERIAL` + serial (AES-128-CTR).

## Getting presets onto the unit

The unit has no USB file import: presets are tied to your Neural DSP account
and arrive through **Cortex Cloud** over Wi-Fi. Every route onto the hardware
is therefore the same:

1. Add the preset to your Cortex Cloud account in a browser or the mobile app,
   signed in with the same Neural DSP account the unit uses.
2. Connect the Quad Cortex to Wi-Fi.
3. Tap the active preset name to open the **Directory**, then
   **Presets → Downloads**.
4. Tap the downloaded preset to try it, then **Save** it into a setlist of
   your own (for example `My Presets`).

If a downloaded preset makes no sound, check its output block: many creators
route their presets to outputs 3/4 instead of 1/2.

### Where free, hand-built presets are

- **Cortex Cloud** ([quadcortex.co](https://www.quadcortex.co)) — filter for
  *Presets* rather than Neural Captures; a download queued there is the one
  that lands on the unit.
- **Tons of Tones** — a dedicated Quad Cortex section of free, guitarist-built
  presets.
- **Presets for Modeler** — a free-presets page whose links point at the
  creators' Cortex Cloud profiles (for example `Pelle78`).
- **Liveplayrock** — free rock and lead presets, published under the Cortex
  Cloud user `LiveplayrockQC`.
- **Neural DSP forum** — the Quad Cortex section, where users post free,
  manually dialed presets with audio demos and Cortex Cloud links.
- **YouTube** — creators put Cortex Cloud links in their video descriptions;
  search `Quad Cortex free preset` to hear a tone before claiming it.

Our own `qc_design` output is for building and keeping a tone in this tool:
dial it in from the setup card, or rebuild it in Cortex Control and let it
sync the same way.

## Live USB (`qc_usb` → `qcctl`)

`qc_usb` shells out to the user's `qcctl` CLI (from
[pyquadcortex](https://github.com/stokes-audio/pyquadcortex)). `qcctl` has
exactly four subcommands — `version`, `recall --setlist --slot`,
`scene --index` and `dump-preset --setlist --slot` — and none of them takes a
file: it reads the firmware version, recalls a preset that is **already in a
slot on the unit**, switches scenes, and prints (dumps) the preset in a slot.
It does **not** upload the `.pb`. The whole wire format is the device's native
**protobuf**, not JSON: `qcctl dump-preset` prints a `BinaryPreset` protobuf,
there is no JSON import or export anywhere in pyquadcortex, and its
`write_preset` is a documented trap — a full preset written back wholesale is
silently ignored, so only keyed edits like `set_param` / `set_bypass` /
`set_chain_input` actually persist.

Install `qcctl` once:

```sh
pip install pyquadcortex        # macOS also: brew install hidapi
```

> **Crucial prerequisite:** before running any `qcctl` command, **quit the
> official Cortex Control desktop application**. It holds an exclusive lock on
> the hardware's USB interface and will block `qcctl` while it runs. (Wi-Fi on
> the device can stay active.)

## Attribution

The parameter scale law and firmware constants are attributed to
[pyquadcortex](https://github.com/stokes-audio/pyquadcortex) (MIT); the catalog
and preset schema come from
[OpenCortex](https://github.com/VanIseghemThomas/OpenCortex). See
`internal/qc/NOTICE.md`.
