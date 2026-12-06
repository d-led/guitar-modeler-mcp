# Roadmap

Planned work that is **not yet implemented**. Anything described as implemented
in the [README](../README.md) or the [Quad Cortex page](quad-cortex.md) is done.

- **Cross-device mapping** — block-level porting (`map_ingredients`) covers
  every device, and whole-preset conversion spans Gigboard ↔ Mooer, GP-200,
  THR and Waza Air (each direction writes the target file plus a report of what
  did not travel). There is deliberately no whole-preset target for the Quad
  Cortex: the unit takes presets through Cortex Cloud sync, not a file, so the
  only honest output there is the setup card + `.pb` that `qc_design` already
  writes. To port a QC preset's blocks out, `qc_decode_preset` plus
  `map_ingredients` is the path.

There is deliberately no entry for uploading a designed preset to the Quad
Cortex: the unit takes presets through Cortex Cloud sync, not USB file import —
see [Getting presets onto the unit](quad-cortex.md#getting-presets-onto-the-unit).


