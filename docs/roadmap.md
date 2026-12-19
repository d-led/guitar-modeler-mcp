# Roadmap

Nothing built is missing from the [README](../README.md),
[recipes](recipes.md), [Quad Cortex](quad-cortex.md) and
[CLI reference](cli.md). A question turns up on this page only once it is settled
what would answer it.

## Open, with the answer named

- **Validation order: THR-II 10 first, the modelers later.** The amp ladder and
  the cab pair run on the THR-II 10 in the session's usual take (the player's
  own phrase and gesture; a take that quotes a gain class needs a single-note
  passage, because a chord has no single pitch and the harmonic measures come
  back confidence 0). The HeadRush Gigboard follows much later, driven by the
  agent, covering as many of G1–G4 as one recording can hold; the drive pair
  belongs there, since the THR-II has no drive block.
  Measured so far (THR-II 10, `input: amp`): the amp ladder and the CRUNCH
  CLASSIC drive sweep (drive 20, 60, 80, 100) gave the amp take's gain class
  its crest bands — 18 dB clean, 11 dB crunch — because a cabinet steepens the
  harmonic slope past the DI crunch line at every drive (19.5 dB/oct at drive
  20, 21.7 at 100). Confirmed since: cab on against cab bypassed at drive 60
  moved the slope from 21.9 to 16.5 dB/oct with the crest at 14.9 against
  15.5, and the same ladder on the bridge humbucker read 25.0 / 15.3 / 9.1 —
  the same bands. Still open: the same sweep on a modeler, and the pickup
  comb, which none of the five takes identified.

  On the Gigboard there is no such skeleton to hold still — every knob is in
  the chain — so closure is built: a `.rig` pins the whole chain, and the
  input is one DI note reamped over USB repeatedly while the `.setlist` steps
  through the probes inside one continuous recording — the same signal for
  every preset and one capture gain. Each probe differs in one thing.
  `scripts/gigboard-probes` writes the first set into `rigs/probes/gigboard`
  (`PB Level Probes.setlist`): a clean amp at low Gain (`67 Black Duo`,
  GainA/B 25, Master 100) with one cab, then amp Master 100→50, cab OutGain
  0→−6, InputGain 0→+6, RigVolume 0→−10, a volume block 100→50, a drive
  bypassed against engaged, compressor level 50→100, and one active parallel
  path against two equal paths — each testing one assumption of
  `estimate_rig_level` (the percent conversion, the dB knobs, the
  compressor's unity at 50, the "louder path carries the net" sum).
  Then the same gain ladder for the crest bands and the drive pair.

  THR USB control is implemented as `guitar-modeler-mcp thr usb status|upload|select`
  (and the `thr_usb` MCP tool): inquiry, firmware query, symbol-table lookup,
  CRC-32 activation key (`CRC32(Y2MainSymTab.dat)` = the magic key), patch-dump
  upload from a `.thrl6p` (active settings or user memories 1–5), and user-memory
  recall. The frame header carries the model byte from the amp's universal
  identity reply: `24 00 4d` for the THR10II and `24 02 4d` for the THR30II
  (the THR30II-only `02 4d` header gets no reply from a THR10II). Verified live
  on 2026-12-19 against the connected THR10II, firmware 1.50.0b (`0x01500062`):
  `thr usb status` activates with 373 symbols and key `0xDD54CD72`,
  `thr usb select 1` recalls user memory 1, and `thr usb upload kj1.thrl6p
  --slot 0` is acknowledged. THR Remote must be quit first. The opt-in probes
  are `THR_LIVE=1 go test ./internal/thr/usb -run TestLiveTHR`.
- **A room time fitted on a take's last decay cannot check itself.** On the
  2026-12-13 phone take the whole file read 3.4 s and the same take trimmed
  before its fade read 0.9 s. On the 2026-12-14 THR-II USB takes the same Spring
  reverb at Decay 30 / Mix 20 read 1.04 / 1.93 / 3.50 s across three takes, and
  a three-chord take with 3.6 s of silence after each chord read 2.08 / 2.05 /
  1.86 s by the tail fit — so the tail fit is repeatable once a real stop
  exists, while the 1.04 s came from a continuous phrase reading the gaps
  between notes. On the 2026-12-15 THR-II USB pair (same preset, Master 30, one
  chord muted then silence): the reverb off stops dead onto the floor (-92 dBFS
  within 100 ms, L and R identical bit for bit), and Hall at decay 100 / mix 50
  is still 20 dB above the floor 17 s after the mute, falling only 0.4 dB/s by
  a trend fit — the fit is refused because the tail never spans the fifteen
  decibels it extrapolates from, and `fx.reverb_rt60_s` is now named unmeasured
  for a take that ends in the tail (it used to read as dry). **Parked**: what a
  given Decay should read needs a setting a take can hold (Hall decay 20 and
  50) — the room is the least heard part and the least measurable, so the
  validation takes go to the amp, the cabinet and the drive first (see the
  validate-preset skill).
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
