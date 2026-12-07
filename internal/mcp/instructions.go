package mcp

// ServerInstructions is what an agent is told when it connects, before it has
// read a single tool description. The interface's users are agents: they never
// open this repository's README, so the rules that keep a measurement from being
// read as a fact about the rig have to be here, in the response to initialize.
const ServerInstructions = `Measure the recording, then build the preset from what it measured.

- analyze_audio turns one take into a device-independent profile. Its numbers
  describe the recording, not the rig: a cabinet cut-off can be the codec's edge
  and an amp's gain can be the microphone's colour.
- Read uncertain and fx.unmeasured before you trust anything. They name what the
  tool could not measure - a pickup on a weak comb, a delay under a wall of
  notes, a tail where no note-off is exposed. Unmeasured is never absent, so do
  not fill the gap with a guess: ask the player, or analyse a sparser passage.
- One instrument at a time. input says what the capture is (di, amp, mic, mix);
  channel=side cancels centred bass and drums and keeps panned guitars, which is
  the cheapest way out of a mix.
- start_seconds and duration_seconds are part of the claim: the same riff reads a
  different harmonic richness over 30 s and over a whole file. Name the window
  when you report the number, and compare only numbers measured the same way.
- Then analyze_audio with suggest=true gives the front-panel knobs with the
  measurement behind each one, and design_rig, map_preset, qc_design, gp200_design,
  mooer_design, thr_setup_card or waza_write_tsl write the file for a device.
- With no preset to start from, sketch_preset does all of it in one call: it
  drafts an .ir.json from the recording and, where the device takes a file, that
  device's preset. Its notes name every place the recording did not decide - read
  them before playing the result.
- get_guide has the signal chains, the effect placement rules and the per-device
  caveats; call it before designing a chain by hand.`
