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
- **The sketched cabinet is the target catalog's first.** The THR cabinet models
  carry only a speaker type, so "American" for a Fender-style amp would be an
  invented table. Answered by a source of cabinet makes for the THR list, or by
  leaving the choice to `--cab`.
- **Every sound is a fixed capture when it is measured.** Level and room
  readings from two takes are not comparable (`compare_audio` says `same:
  false`). Answered by measuring several presets inside one continuous
  recording, so the capture's gain never changes between them.
- **Dependabot: `github.com/sirupsen/logrus` v1.9.0** (indirect, through
  `mermaid-ascii` in `chainview`) is flagged high for `Entry.Writer`. Answered
  by a version bump and a `go mod tidy`, with the mapping reports re-checked
  after it.
