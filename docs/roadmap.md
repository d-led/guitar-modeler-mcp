# Roadmap

Nothing built is missing from the [README](../README.md),
[recipes](recipes.md), [Quad Cortex](quad-cortex.md) and
[CLI reference](cli.md). A question turns up on this page only once it is settled
what would answer it.

## Open, with the answer named

- **A room time fitted on a take's last decay cannot check itself.** On the
  2026-12-13 phone take the whole file read 3.4 s and the same take trimmed
  before its fade read 0.9 s. Answered by one session whose takes are fixed in
  every way but the reverb: one chord muted at 1 s then 5 s of silence, with the
  reverb off and then Hall at decay 100 / mix 50 (the tail fit should move with
  the setting or be refused), captured over USB rather than a phone.
- **THR Remote does not show a stored knob as exactly value×100.** A preset
  written with Treble 0.62 reads 61 in the app. Answered by loading a probe
  preset at 0.60/0.61/0.62/0.63 and reading the four displayed values; if the app
  rounds down, the writer should add half a step.
- **The THR's cabinet list cannot be read for a make.** The THR names its
  cabinets by voicing - "American 2x12", "British 4x12" - so nothing in the list
  says whose speaker is in the box, and a draft therefore keeps the catalog's
  first cabinet instead of taking one of the amp's own make the way every other
  catalog allows. The THR Remote app ships 46 factory guitar presets, and they do
  pair cabinets with amps (a Fender Deluxe with American 1x12, a Marshall with
  British 4x12, the two classic bass amps with the cabinet bypassed) - but that is
  one to five presets per amp, which is a sample rather than a rule, and a table
  fitted to it would state more than the device says. Answered by a source of
  cabinet makes for the THR's 16 names, or by deciding to leave the cabinet to
  `--cab` and to the app.
- **Every sound is a fixed capture when it is measured.** Level and room
  readings from two takes are not comparable (`compare_audio` says `same:
  false`). Answered by measuring several presets inside one continuous
  recording, so the capture's gain never changes between them.
