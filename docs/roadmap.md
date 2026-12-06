# Roadmap

Planned work that is **not yet implemented**. Anything described as implemented
in the [README](../README.md) or the [Quad Cortex page](quad-cortex.md) is done.

- **Quad Cortex** — get a designed preset onto the unit. Today `qc_design`
  writes a setup card plus a `.pb` reference archive, and `qc_usb` (via
  `qcctl`) can recall a slot already on the unit, switch scenes and dump a
  preset — but nothing uploads a file or applies keyed edits
  (`set_param` / `set_bypass` / `set_chain_input`).
- **Cross-device mapping** — `map_ingredients` ports blocks between the
  Gigboard, all four Mooer models, the Waza Air, every THR model and the Quad
  Cortex, but the Valeton GP-200 has no ingredient table yet. Whole-preset
  conversion (`map_preset`) is Gigboard ↔ Mooer only, and only to the GE150
  Pro Li, so no other device's preset file can be converted.

