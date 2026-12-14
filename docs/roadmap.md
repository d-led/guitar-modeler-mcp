# Roadmap

Nothing built is missing from the [README](../README.md),
[recipes](recipes.md), [Quad Cortex](quad-cortex.md) and
[CLI reference](cli.md). A question turns up on this page only once it is settled
what would answer it.

## Open, with the answer named

- **A room time fitted on a take's last decay cannot check itself.** On the
  2026-12-13 phone take the whole file read 3.4 s and the same take trimmed
  before its fade read 0.9 s. On the 2026-12-14 THR-II USB takes the same Spring
  reverb at Decay 30 / Mix 20 read 1.04 / 1.93 / 3.50 s across three takes, and
  a three-chord take with 3.6 s of silence after each chord read 2.08 / 2.05 /
  1.86 s by the tail fit — so the tail fit is repeatable once a real stop
  exists, while the 1.04 s came from a continuous phrase reading the gaps
  between notes. What is still not answered is what a given Decay should read.
  Answered by one session whose takes are fixed in every way but the reverb: one
  chord muted at 1 s then 5 s of silence, with the reverb off and then Hall at
  decay 100 / mix 50 (the tail fit should move with the setting or be refused),
  captured over USB rather than a phone.
- **THR Remote does not show a stored knob as exactly value×100.** A preset
  written with Treble 0.62 reads 61 in the app. Not a storage grid: the app's own
  46 factory presets store arbitrary floats with float32 noise
  (0.6000000238418579 for a knob at 0.6, 0.1999999434 for 0.2), so there is no
  quantisation to match and the reading has to come from the display itself.
  Answered by loading a probe preset at 0.60/0.61/0.62/0.63 and reading the four
  displayed values; if the app rounds down, the writer should add half a step.
- **The THR's cabinet list cannot be read for a make.** The THR names its
  cabinets by voicing - "American 2x12", "British 4x12" - so nothing in the list
  says whose speaker is in the box, and a draft therefore keeps the catalog's
  first cabinet instead of taking one of the amp's own make the way every other
  catalog allows. The THR Remote app's own `default_preset.json` starts a preset
  at `SpkSimType` 13, "American 1x12", and its 46 factory guitar presets pair
  cabinets with amps (a Fender Deluxe with American 1x12, a Marshall with British
  4x12, the two classic bass amps with the cabinet bypassed) - but that is one to
  five presets per amp, a sample rather than a rule, and a table fitted to it
  would state more than the device says. It also raises a separate question: our
  writer carries the bypass when nobody names a cabinet, where the app carries
  American 1x12. Answered by a source of cabinet makes for the THR's 16 names, or
  by deciding what a preset with no named cabinet should carry and leaving the
  rest to `--cab` and to the app.
- **Every sound is a fixed capture when it is measured.** Level and room
  readings from two takes are not comparable (`compare_audio` says `same:
  false`). Answered by measuring several presets inside one continuous
  recording, so the capture's gain never changes between them.
