# Roadmap

Planned work that is **not yet implemented**. Anything described as implemented
in the [README](../README.md) or the [Quad Cortex page](quad-cortex.md) is done.

- **Cross-device mapping** — block-level porting (`map_ingredients`) covers
  every device, and every whole-preset conversion runs through the neutral
  preset: Gigboard ↔ Mooer, GP-200, THR and Waza Air, each direction writing the
  target file plus a report of what did not travel. A Quad Cortex `.pb` can be
  read back into a Gigboard rig (`map_preset` with the unit's serial), so blocks
  can leave the platform, but there is deliberately no whole-preset *target*:
  the unit takes presets through Cortex Cloud sync, not a file, so the only
  honest output there is the setup card + `.pb` that `qc_design` already writes.

There is deliberately no entry for uploading a designed preset to the Quad
Cortex: the unit takes presets through Cortex Cloud sync, not USB file import —
see [Getting presets onto the unit](quad-cortex.md#getting-presets-onto-the-unit).


