package waza

import (
	"strings"
	"testing"
)

// TestReadParamsTemplate decodes the built-in template patch and checks that
// it is a neutral CLEAN patch with every effect off.
func TestReadParamsTemplate(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}
	p := tmpl.ReadParams()

	wantEq(t, "amp type", p.AmpType, "CLEAN")
	wantEq(t, "amp gain", p.AmpGain, 50)
	wantEq(t, "amp volume", p.AmpVolume, 50)
	wantEq(t, "amp bass", p.AmpBass, 50)
	wantEq(t, "amp middle", p.AmpMiddle, 50)
	wantEq(t, "amp treble", p.AmpTreble, 50)
	wantEq(t, "amp presence", p.AmpPresence, 50)
	// Every effect block starts bypassed; the template may carry a remembered
	// type from the factory preset, but the block itself must be off.
	for name, on := range map[string]*bool{
		"booster": p.BoosterOn, "mod": p.ModOn, "fx": p.FXOn,
		"delay": p.DelayOn, "reverb": p.ReverbOn,
	} {
		if on == nil || *on {
			t.Fatalf("%s should be off, got %v", name, on)
		}
	}
	// The neutral template keeps the device's spatial defaults.
	wantEq(t, "position", p.Position, "SURROUND")
	wantEq(t, "ambience", p.Ambience, "STAGE")
	wantEq(t, "mode", p.Mode, "REVERB")
}

// TestWriteParamsRoundTrip writes a full set of parameters onto the template
// and reads them back, proving the offsets agree for both directions.
func TestWriteParamsRoundTrip(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{
		AmpType:       "BROWN",
		AmpGain:       55,
		AmpVolume:     68,
		AmpBass:       42,
		AmpMiddle:     50,
		AmpTreble:     60,
		AmpPresence:   75,
		BoosterType:   "T-SCREAM",
		BoosterDrive:  30,
		BoosterTone:   50,
		BoosterLevel:  80,
		ModType:       "CHORUS",
		FXType:        "FLANGER",
		DelayType:     "TAPE ECHO",
		DelayTime:     380,
		DelayFeedback: 32,
		DelayLevel:    40,
		ReverbType:    "HALL REVERB",
		ReverbLevel:   45,
	}).WithName("Round Trip")

	got := out.ReadParams()
	wantEq(t, "amp type", got.AmpType, "BROWN")
	wantEq(t, "amp gain", got.AmpGain, 55)
	wantEq(t, "amp volume", got.AmpVolume, 68)
	wantEq(t, "amp bass", got.AmpBass, 42)
	wantEq(t, "amp middle", got.AmpMiddle, 50)
	wantEq(t, "amp treble", got.AmpTreble, 60)
	wantEq(t, "amp presence", got.AmpPresence, 75)
	wantEq(t, "booster type", got.BoosterType, "T-SCREAM")
	wantEq(t, "booster drive", got.BoosterDrive, 30)
	wantEq(t, "booster tone", got.BoosterTone, 50)
	wantEq(t, "booster level", got.BoosterLevel, 80)
	wantEq(t, "mod type", got.ModType, "CHORUS")
	wantEq(t, "fx type", got.FXType, "FLANGER")
	wantEq(t, "delay type", got.DelayType, "TAPE ECHO")
	wantEq(t, "delay time", got.DelayTime, 380)
	wantEq(t, "delay feedback", got.DelayFeedback, 32)
	wantEq(t, "delay level", got.DelayLevel, 40)
	wantEq(t, "reverb type", got.ReverbType, "HALL REVERB")
	wantEq(t, "reverb level", got.ReverbLevel, 45)
	wantEq(t, "name", out.Name, "Round Trip")
}

// TestWriteParamsLeavesUnsetUntouched verifies that unspecified numeric knobs
// keep the template's bytes while unspecified effect blocks are turned off.
func TestWriteParamsLeavesUnsetUntouched(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{AmpType: "CRUNCH", AmpGain: 99})
	got := out.ReadParams()

	if got.AmpType != "CRUNCH" || got.AmpGain != 99 {
		t.Fatalf("specified params not applied: %+v", got)
	}
	// Unspecified amp knobs keep the template's noon values.
	if got.AmpVolume != 50 || got.AmpBass != 50 || got.AmpPresence != 50 {
		t.Fatalf("unspecified amp knobs were changed: %+v", got)
	}
	// Unspecified effect blocks must be OFF, not inherited from the template.
	for name, on := range map[string]*bool{
		"booster": got.BoosterOn, "mod": got.ModOn, "fx": got.FXOn,
		"delay": got.DelayOn, "reverb": got.ReverbOn,
	} {
		if on == nil || *on {
			t.Fatalf("unspecified %s block stayed on (%v)", name, on)
		}
	}
}

// TestWriteParamsTurnsDelay2Off proves a single requested delay switches the
// second delay block off, so the preset never carries a second repeat.
func TestWriteParamsTurnsDelay2Off(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{DelayType: "ANALOG DELAY", DelayTime: 380, DelayLevel: 40})

	if out.Raw[offDelayOnOff] != 1 {
		t.Fatalf("delay on/off = %d, want 1", out.Raw[offDelayOnOff])
	}
	if got := int(out.Raw[offDelayTimeHi])<<7 | int(out.Raw[offDelayTimeLo]); got != 380 {
		t.Fatalf("delay time = %d, want 380", got)
	}
	if out.Raw[offDelay2OnOff] != 0 {
		t.Fatalf("delay2 on/off = %d, want 0 (off)", out.Raw[offDelay2OnOff])
	}
}

// TestWriteParamsAmpGainScaled proves the amp gain knob is stored with the
// Katana scaling (stored = 20 + 0.8*gain) rather than the raw knob value.
func TestWriteParamsAmpGainScaled(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{AmpType: "CLEAN", AmpGain: 50})
	if got := out.Raw[offPreampGain]; got != 60 {
		t.Fatalf("gain byte = %d, want 60 (20 + 0.8*50)", got)
	}
	// Reading back recovers the knob value.
	if got := out.ReadParams().AmpGain; got != 50 {
		t.Fatalf("gain round-trip = %d, want 50", got)
	}
}

// TestWriteParamsBoosterOnOff proves the booster block is switched on only
// when a booster is selected.
func TestWriteParamsBoosterOnOff(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	on := tmpl.WriteParams(Params{BoosterType: "T-SCREAM", BoosterDrive: 40})
	if on.Raw[offBoosterOnOff] != 1 || on.Raw[offBoosterType] != boosterTypeIndex["T-SCREAM"] {
		t.Fatalf("booster on/type = %d/%d, want 1/%d", on.Raw[offBoosterOnOff], on.Raw[offBoosterType], boosterTypeIndex["T-SCREAM"])
	}

	off := tmpl.WriteParams(Params{})
	if off.Raw[offBoosterOnOff] != 0 {
		t.Fatalf("booster on/off = %d, want 0 (off)", off.Raw[offBoosterOnOff])
	}
	if got := off.ReadParams(); got.BoosterOn == nil || *got.BoosterOn {
		t.Fatalf("booster should read off, got %v", got.BoosterOn)
	}
}

// TestWriteParamsSpatial proves POSITION, AMBIENCE and MODE reach the gyro,
// ambience and reverb-mode offsets.
func TestWriteParamsSpatial(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{Position: "STAGE", Ambience: "STUDIO", Mode: "DLY+REV"})
	if out.Raw[offGyroType] != gyroTypeIndex["STAGE"] {
		t.Fatalf("gyro type = %d, want %d", out.Raw[offGyroType], gyroTypeIndex["STAGE"])
	}
	if out.Raw[offAmbType] != ambienceTypeIndex["STUDIO"] {
		t.Fatalf("ambience type = %d, want %d", out.Raw[offAmbType], ambienceTypeIndex["STUDIO"])
	}
	for _, off := range []int{offModeGreen, offModeRed, offModeYellow} {
		if out.Raw[off] != modeIndex["DLY+REV"] {
			t.Fatalf("mode at %d = %d, want %d", off, out.Raw[off], modeIndex["DLY+REV"])
		}
	}
	got := out.ReadParams()
	if got.Position != "STAGE" || got.Ambience != "STUDIO" || got.Mode != "DLY+REV" {
		t.Fatalf("spatial round-trip = %q/%q/%q", got.Position, got.Ambience, got.Mode)
	}
}

// TestWriteParamsEffectKnobs proves the MOD/FX effect sub-parameters (rate,
// depth, effect level) reach the correct per-effect offsets and read back.
func TestWriteParamsEffectKnobs(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{
		ModType:   "CHORUS",
		ModParams: map[string]float64{"rate": 35, "depth": 60, "effect_level": 50},
		FXType:    "FLANGER",
		FXParams:  map[string]float64{"rate": 15, "depth": 25},
	})

	got := out.ReadParams()
	if got.ModType != "CHORUS" || got.FXType != "FLANGER" {
		t.Fatalf("mod/fx = %q/%q", got.ModType, got.FXType)
	}
	if got.ModParams["rate"] != 35 || got.ModParams["depth"] != 60 || got.ModParams["effect_level"] != 50 {
		t.Fatalf("chorus knobs = %v", got.ModParams)
	}
	if got.FXParams["rate"] != 15 || got.FXParams["depth"] != 25 {
		t.Fatalf("flanger knobs = %v", got.FXParams)
	}
}

// TestWriteParamsBlockExtras proves reverb time, delay high cut and the noise
// suppressor are encoded with their documented scalings.
func TestWriteParamsBlockExtras(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{
		ReverbType:       "HALL REVERB",
		ReverbTime:       3.2,
		DelayType:        "DIGITAL DELAY",
		DelayHighCut:     7,
		NSOn:             boolPtr(false),
		BoosterType:      "T-SCREAM",
		BoosterBottom:    -30,
		BoosterSolo:      true,
		BoosterSoloLevel: 80,
	})

	wantEq(t, "reverb time byte", out.Raw[offReverbTime], byte(31))
	wantEq(t, "delay high cut byte", out.Raw[offDelayHighCut], byte(7))
	wantEq(t, "NS on/off", out.Raw[offNSOn], byte(0))
	wantEq(t, "booster bottom byte", out.Raw[offBoosterBottom], byte(20))
	wantEq(t, "booster solo switch", out.Raw[offBoosterSoloSW], byte(1))
	wantEq(t, "booster solo level", out.Raw[offBoosterSoloLv], byte(80))

	got := out.ReadParams()
	wantEq(t, "reverb time", got.ReverbTime, 3.2)
	wantEq(t, "booster bottom", got.BoosterBottom, -30)
	wantEq(t, "delay high cut", got.DelayHighCut, 7)
	if got.NSOn == nil || *got.NSOn {
		t.Fatalf("NS should read as off, got %v", got.NSOn)
	}
}

// TestTypeIndexMaps guards the amp type mapping against accidental edits; the
// first three values are read back from real backups.
func TestTypeIndexMaps(t *testing.T) {
	checks := []struct {
		name string
		m    map[string]byte
		key  string
		want byte
	}{
		{"ampTypeIndex", ampTypeIndex, "FLAT", 1},
		{"ampTypeIndex", ampTypeIndex, "CLEAN", 8},
		{"ampTypeIndex", ampTypeIndex, "CRUNCH", 11},
		{"ampTypeIndex", ampTypeIndex, "LEAD", 24},
		{"ampTypeIndex", ampTypeIndex, "BROWN", 23},
		{"boosterTypeIndex", boosterTypeIndex, "T-SCREAM", 12},
		{"boosterTypeIndex", boosterTypeIndex, "BLUES DRIVE", 10},
		{"boosterTypeIndex", boosterTypeIndex, "MUFF FUZZ", 20},
		{"modFXTypeIndex", modFXTypeIndex, "CHORUS", 29},
		{"modFXTypeIndex", modFXTypeIndex, "FLANGER", 20},
		{"modFXTypeIndex", modFXTypeIndex, "COMP", 3},
		{"delayTypeIndex", delayTypeIndex, "DIGITAL DELAY", 0},
		{"delayTypeIndex", delayTypeIndex, "REVERSE DELAY", 6},
		{"delayTypeIndex", delayTypeIndex, "ANALOG DELAY", 7},
		{"delayTypeIndex", delayTypeIndex, "TAPE ECHO", 8},
		{"delayTypeIndex", delayTypeIndex, "MODULATE", 9},
		{"delayTypeIndex", delayTypeIndex, "SDE-3000", 10},
		{"reverbTypeIndex", reverbTypeIndex, "ROOM REVERB", 1},
		{"reverbTypeIndex", reverbTypeIndex, "HALL REVERB", 3},
		{"reverbTypeIndex", reverbTypeIndex, "PLATE REVERB", 4},
		{"reverbTypeIndex", reverbTypeIndex, "SPRING REVERB", 5},
		{"reverbTypeIndex", reverbTypeIndex, "MODULATE REVERB", 6},
		{"gyroTypeIndex", gyroTypeIndex, "OFF", 0},
		{"gyroTypeIndex", gyroTypeIndex, "SURROUND", 1},
		{"gyroTypeIndex", gyroTypeIndex, "STATIC", 2},
		{"gyroTypeIndex", gyroTypeIndex, "STAGE", 3},
		{"ambienceTypeIndex", ambienceTypeIndex, "STUDIO", 0},
		{"ambienceTypeIndex", ambienceTypeIndex, "STAGE", 1},
		{"modeIndex", modeIndex, "DELAY", 0},
		{"modeIndex", modeIndex, "DLY+REV", 1},
		{"modeIndex", modeIndex, "REVERB", 2},
	}
	for _, c := range checks {
		wantIndex(t, c.name, c.m, c.key, c.want)
	}
}

// TestSetupCardShowsValues ensures the card renders the new knob values.
func TestSetupCardShowsValues(t *testing.T) {
	d := Default()
	s, err := d.Resolve(Spec{
		Name:          "Brown Practice",
		Amp:           "BROWN",
		Booster:       "T-SCREAM",
		Delay:         "TAPE ECHO",
		Reverb:        "HALL REVERB",
		Gain:          55,
		Volume:        68,
		Bass:          42,
		Middle:        50,
		Treble:        60,
		Presence:      75,
		BoosterDrive:  30,
		DelayTime:     380,
		DelayFeedback: 32,
		ReverbLevel:   45,
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}

	html := d.SetupCardHTML(s)
	for _, want := range []string{
		"BROWN", "T-SCREAM", "TAPE ECHO", "HALL REVERB",
		"GAIN", "55", "VOLUME", "68", "BASS", "42",
		"MIDDLE", "50", "TREBLE", "60", "PRESENCE", "75",
		"DRIVE", "30", "TIME", "380 ms", "FEEDBACK", "32", "LEVEL", "45",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("setup card missing %q:\n%s", want, html)
		}
	}
	// The amp knobs sit inside the AMP block, before the delay and reverb blocks.
	if amp, gain := strings.Index(html, "AMP"), strings.Index(html, "GAIN"); amp < 0 || gain < 0 || gain < amp {
		t.Fatalf("expected GAIN grouped after the AMP block:\n%s", html)
	}
	// Unspecified knobs must not leak zeros.
	if strings.Contains(html, "TONE") || strings.Contains(html, "HIGH CUT") {
		t.Fatalf("setup card shows unspecified knobs:\n%s", html)
	}
}

// TestWriteParamsBlocksProgrammedOff proves every effect block can be assigned
// but bypassed: the type is written while the on/off byte stays off.
func TestWriteParamsBlocksProgrammedOff(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	cases := []struct {
		name string
		p    Params
		off  int
	}{
		{"booster", Params{BoosterType: "RAT", BoosterOn: boolPtr(false)}, offBoosterOnOff},
		{"mod", Params{ModType: "CHORUS", ModOn: boolPtr(false)}, offFX1OnOff},
		{"fx", Params{FXType: "TREMOLO", FXOn: boolPtr(false)}, offFX2OnOff},
		{"delay", Params{DelayType: "ANALOG DELAY", DelayOn: boolPtr(false)}, offDelayOnOff},
		{"reverb", Params{ReverbType: "HALL REVERB", ReverbOn: boolPtr(false)}, offReverbOnOff},
	}
	for _, c := range cases {
		out := tmpl.WriteParams(c.p)
		if out.Raw[c.off] != 0 {
			t.Fatalf("%s on/off = %d, want 0 (off)", c.name, out.Raw[c.off])
		}
	}
}

// TestWriteParamsBoosterProgrammedOffRoundTrip proves a bypassed booster keeps
// its assigned type and knobs on read-back, so "assigned but off" survives a
// write → read cycle.
func TestWriteParamsBoosterProgrammedOffRoundTrip(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{BoosterType: "RAT", BoosterOn: boolPtr(false), BoosterDrive: 70})
	if out.Raw[offBoosterType] != boosterTypeIndex["RAT"] {
		t.Fatalf("booster type = %d, want %d (RAT)", out.Raw[offBoosterType], boosterTypeIndex["RAT"])
	}

	got := out.ReadParams()
	wantEq(t, "booster type", got.BoosterType, "RAT")
	wantEq(t, "booster drive", got.BoosterDrive, 70)
	if got.BoosterOn == nil || *got.BoosterOn {
		t.Fatalf("booster should read off, got %v", got.BoosterOn)
	}
}

// A knob that lists its values takes only those values: a number the list does
// not name leaves the patch's own value alone instead of writing a code the
// device would read as some other setting.
func TestWriteParamsIgnoresAValueTheKnobListDoesNotName(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}
	// CHORUS xover_frequency is a seventeen-entry list.
	template := tmpl.ReadParams().ModParams["xover_frequency"]

	out := tmpl.WriteParams(Params{ModType: "CHORUS", ModParams: map[string]float64{"xover_frequency": 40}})
	wantEq(t, "xover frequency after an unlisted value", out.ReadParams().ModParams["xover_frequency"], template)

	listed := tmpl.WriteParams(Params{ModType: "CHORUS", ModParams: map[string]float64{"xover_frequency": 10}})
	wantEq(t, "xover frequency after a listed value", listed.ReadParams().ModParams["xover_frequency"], float64(10))
}

// A knob with a plain range is clamped into that range, so neither a stray
// large number nor a negative one wraps into a different setting.
func TestWriteParamsClampsAPlainRangeKnob(t *testing.T) {
	tmpl, err := TemplatePatch()
	if err != nil {
		t.Fatalf("TemplatePatch: %v", err)
	}

	out := tmpl.WriteParams(Params{ModType: "CHORUS", ModParams: map[string]float64{
		"low_rate":  250,
		"low_depth": -5,
	}})

	got := out.ReadParams().ModParams
	wantEq(t, "rate above the range", got["low_rate"], float64(100))
	wantEq(t, "depth below the range", got["low_depth"], float64(0))
}
