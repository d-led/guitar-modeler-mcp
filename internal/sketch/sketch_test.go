package sketch

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// drivenReverb is a recording's reading: a high-gain amp with a fuzz, a
// tremolo, a delay and a reverb, as the recipe would name them.
func drivenReverb() audio.Profile {
	return audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain: audio.Gain{
			HarmonicRichnessDB: audio.Measured(20, 1),
			SpectralFlatness:   audio.Measured(0.2, 1),
		},
		FX: audio.FX{
			DelayMS:       audio.Measured(380, 1),
			FeedbackDB:    audio.Measured(-6, 1),
			ReverbRT60S:   audio.Measured(1.2, 1),
			TremoloRateHz: audio.Measured(5, 1),
			TremoloDepth:  audio.Measured(0.6, 1),
		},
	}
}

func TestADrivenRecordingSketchesADrivenChain(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	blocks := result.Preset.Blocks()
	if len(blocks) < 4 {
		t.Fatalf("blocks = %v, want at least an amp, a cab, a delay and a reverb", models(blocks))
	}
	if amp := blockOfRole(t, blocks, xchange.RoleAmp); !strings.Contains(strings.ToLower(amp.BasedOn+amp.Model), "lead") {
		t.Fatalf("amp = %q (based on %q), want a high-gain model", amp.Model, amp.BasedOn)
	}
	if cab := blockOfRole(t, blocks, xchange.RoleCab); cab.Model == "" {
		t.Fatal("a sketch has no cab, and a recording cannot tell us the speaker")
	}
	for _, role := range []xchange.Role{xchange.RoleFX} {
		if len(blocksOfRole(blocks, role)) < 3 {
			t.Fatalf("effects = %v, want the fuzz, the tremolo, the delay and the reverb", models(blocks))
		}
	}
}

func TestThePedalsSitBeforeTheAmpAndAfterTheGuitar(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	want := []xchange.Role{xchange.RoleFX, xchange.RoleFX, xchange.RoleFX, xchange.RoleFX,
		xchange.RoleAmp, xchange.RoleCab}
	if got := roles(result.Preset.Blocks()); !equalRoles(got, want) {
		t.Fatalf("chain = %v, want %v: the pedals see the guitar and the amp sees the pedals", got, want)
	}
	if fuzz := result.Preset.Blocks()[0]; !strings.Contains(strings.ToLower(fuzz.Model), "op") {
		t.Fatalf("first pedal = %q, want the fuzz", fuzz.Model)
	}
}

func TestTheAmpCarriesTheReasonItWasChosen(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if amp.Hint == nil || amp.Hint.Ingredient != "highgain" {
		t.Fatalf("amp hint = %+v, want the highgain ingredient that asked for it", amp.Hint)
	}
	if !strings.Contains(amp.Hint.Reason, "harmonic richness") {
		t.Fatalf("hint reason = %q, want the measurement behind it", amp.Hint.Reason)
	}
	if len(amp.Hint.Candidates) == 0 {
		t.Fatal("hint lists no candidate, so nothing can re-choose the amp without the audio")
	}
	if chosen := amp.Hint.Candidates[0]; chosen.Model != amp.Model || chosen.Score != 1 {
		t.Fatalf("first candidate = %+v, want the chosen %q with a full score", chosen, amp.Model)
	}
}

func TestTheDelayTimeAndTheReverbTimeAreSetInTheirOwnUnits(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	delay := blockNamed(t, result.Preset.Blocks(), "AIR Delay")
	wantParam(t, delay, "time", xchange.UnitMillisecond, 380)
	wantParam(t, delay, "feedback", xchange.UnitDecibel, -6)

	reverb := blockNamed(t, result.Preset.Blocks(), "AIR Reverb")
	wantParam(t, reverb, "time", xchange.UnitSecond, 1.2)

	tremolo := blockNamed(t, result.Preset.Blocks(), "Tremolo")
	wantParam(t, tremolo, "rate", xchange.UnitHertz, 5)
	wantParam(t, tremolo, "depth", xchange.UnitPercent, 60)
}

func TestAMeasuredToneIsSetOnTheAmpKnobsTheDeviceHas(t *testing.T) {
	profile := drivenReverb()
	// Bass-heavy and treble-shy: the octave bands 63 Hz to 8 kHz, strongest first.
	profile.Tone.OctaveBandsDB = [8]audio.Measurement{
		audio.Measured(0, 1), audio.Measured(-2, 1), audio.Measured(-6, 1), audio.Measured(-8, 1),
		audio.Measured(-10, 1), audio.Measured(-12, 1), audio.Measured(-15, 1), audio.Measured(-18, 1),
	}

	result, err := FromProfile(profile, "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if bass, treble := knob(t, amp, "bass"), knob(t, amp, "treble"); bass <= treble {
		t.Fatalf("bass = %g, treble = %g: a bass-heavy recording must not get more treble than bass", bass, treble)
	}
}

// gp200AmpClass is the gain class the catalog states for a GP-200 model.
func gp200AmpClass(t *testing.T, model string) string {
	t.Helper()
	items, err := ingredients.Lookup("gp200")
	if err != nil {
		t.Fatalf("look up the GP-200 catalog: %v", err)
	}
	for _, item := range items {
		if item.Kind == cookbook.KindAmp && item.Name == model {
			return cookbook.GainOf(item.Tags)
		}
	}
	t.Fatalf("the GP-200 catalog has no amp called %q", model)
	return ""
}

// TestANamedAmpIsUsedEvenWhenTheCatalogCouldChoose: naming an amp wins over
// whatever the catalog would have picked, which is how a person overrides the
// class the recipe asks for.
func TestANamedAmpIsUsedEvenWhenTheCatalogCouldChoose(t *testing.T) {
	crunch := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
	}}

	auto, err := FromRecipe(crunch, nil, "gp200", "Riff")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	amp := blockOfRole(t, auto.Preset.Blocks(), xchange.RoleAmp)
	if gain := gp200AmpClass(t, amp.Model); gain != "crunch" {
		t.Fatalf("auto amp = %q classed %q, want a crunch amp: %v", amp.Model, gain, auto.Notes)
	}

	named, err := FromRecipe(crunch, nil, "gp200", "Riff", WithAmp("Mess4 LD"))
	if err != nil {
		t.Fatalf("FromRecipe with a named amp: %v", err)
	}
	if amp := blockOfRole(t, named.Preset.Blocks(), xchange.RoleAmp); amp.Model != "Mess4 LD" {
		t.Fatalf("amp = %q, want the model that was named", amp.Model)
	}
	if noteContains(named.Notes, "names no crunch amp") || noteContains(named.Notes, "the gain is unread") {
		t.Fatalf("notes = %v: nothing stood in for the amp, a person chose", named.Notes)
	}
}

// TestANamedAmpTheDeviceDoesNotHaveIsAnError: a typo is one clear error, not a
// silent substitution.
func TestANamedAmpTheDeviceDoesNotHaveIsAnError(t *testing.T) {
	crunch := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
	}}

	_, err := FromRecipe(crunch, nil, "gp200", "Riff", WithAmp("Bogs Vee"))
	if err == nil {
		t.Fatal("the GP-200 has no such amp")
	}
	if !strings.Contains(err.Error(), "Bogs Vee") || !strings.Contains(err.Error(), "Valeton GP-200") {
		t.Errorf("the error should name the model and the device properly, got %q", err)
	}
}

// TestANamedAmpIsReadTheWayAPersonTypesIt: the catalog's own spelling, a name
// the amplifier is also known by, or the same words spaced and cased
// differently all name one model.
func TestANamedAmpIsReadTheWayAPersonTypesIt(t *testing.T) {
	crunch := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
	}}

	for _, asked := range []string{"Match D30", "match d-30", "Matchless DC30", "matchless dc-30"} {
		result, err := FromRecipe(crunch, nil, "nux", "Riff", WithAmp(asked))
		if err != nil {
			t.Fatalf("FromRecipe with %q: %v", asked, err)
		}
		if amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp); amp.Model != "Match D30" {
			t.Errorf("%q drafted %q, want Match D30", asked, amp.Model)
		}
	}
}

// TestANamedModelThatIsNearlyRightSuggestsTheRealOne: a name typed from memory
// should lead to the catalog's spelling, not to a dead end.
func TestANamedModelThatIsNearlyRightSuggestsTheRealOne(t *testing.T) {
	crunch := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
	}}

	_, err := FromRecipe(crunch, nil, "gp200", "Riff", WithAmp("mess4"))
	if err == nil {
		t.Fatal("a name that does not match exactly is not the model")
	}
	if !strings.Contains(err.Error(), "Mess4 LD") {
		t.Errorf("the error should offer the catalog's spelling, got %q", err)
	}
}

// TestAnEffectTheRecipeNamesIsDrafted: a recipe that asks for a piece of hardware
// gets it, not whichever model of that kind the catalog lists first. The idea
// ("delays that bounce left and right") is written once and each device answers
// with its own model of the same thing - the GP-200 calls it Ping Pong, the Mooer
// family PINGPONG.
func TestAnEffectTheRecipeNamesIsDrafted(t *testing.T) {
	bouncing := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
		{Kind: "fx", Tag: "delay", Name: "PINGPONG", Ref: "Stereo Ping-Pong Delay", Confidence: 1,
			Reason: "the repeats answer each other across the stereo field"},
	}}

	for _, tc := range []struct{ device, want string }{
		{"gp200", "Ping Pong"},
		{"ge100pro", "PINGPONG"},
	} {
		result, err := FromRecipe(bouncing, nil, tc.device, "Bounce")
		if err != nil {
			t.Fatalf("%s: FromRecipe: %v", tc.device, err)
		}
		delay := blockWithIngredient(t, result.Preset.Blocks(), "delay")
		if delay.Model != tc.want {
			t.Fatalf("%s delay = %q, want %q: the recipe named the hardware", tc.device, delay.Model, tc.want)
		}
	}
}

// TestADeviceWithoutTheNamedEffectSaysWhatStoodIn: the idea travels but the box
// does not, and the draft says which of the two happened rather than leaving the
// person to notice the delay is a different one.
func TestADeviceWithoutTheNamedEffectSaysWhatStoodIn(t *testing.T) {
	bouncing := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
		{Kind: "fx", Tag: "delay", Name: "PINGPONG", Ref: "Stereo Ping-Pong Delay", Confidence: 1,
			Reason: "the repeats answer each other across the stereo field"},
	}}

	result, err := FromRecipe(bouncing, nil, "wazaair", "Bounce")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	delay := blockWithIngredient(t, result.Preset.Blocks(), "delay")
	if delay.Model == "PINGPONG" {
		t.Fatal("the Waza Air has no ping-pong, so something else had to stand in")
	}
	if !noteContains(result.Notes, "no Stereo Ping-Pong Delay") {
		t.Fatalf("notes = %v, want the missing hardware named", result.Notes)
	}
	if !noteContains(result.Notes, delay.Model) {
		t.Fatalf("notes = %v, want the stand-in named", result.Notes)
	}
}

// TestAFuzzDoesNotStandInForANoiseGate: a word in a blurb is not a category. The
// Gigboard lists "Black OP", a distortion whose description says it gates, and no
// noise gate at all - so a gate is left out with the device named, rather than a
// fuzz being dropped where the gate belongs.
func TestAFuzzDoesNotStandInForANoiseGate(t *testing.T) {
	gated := recipe.Recipe{GainClass: "highgain", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "highgain", Confidence: 1},
		{Kind: "fx", Tag: "gate", Name: "NOISE KILLER", Ref: "Mooer Noise Killer", Confidence: 1,
			Reason: "nothing to gate the hiss with"},
	}}

	result, err := FromRecipe(gated, nil, "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	if fx := blocksOfRole(result.Preset.Blocks(), xchange.RoleFX); len(fx) != 0 {
		t.Fatalf("effects = %v, want none: the Gigboard's catalog lists no gate", models(result.Preset.Blocks()))
	}
	if !noteContains(result.Notes, "has no gate model") {
		t.Fatalf("notes = %v, want the missing gate said", result.Notes)
	}
}

// TestARecipeCabComesOutAsTheSameSpeakerConfiguration: a harvested 4x12 is
// drafted as a 4x12 on another device, not as whichever cabinet the catalog lists
// first.
func TestARecipeCabComesOutAsTheSameSpeakerConfiguration(t *testing.T) {
	recipeWithCab := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
		{Kind: "cab", Tag: "4x12", Confidence: 1},
	}}

	for _, device := range []string{"gp200", "thr", "ge150"} {
		result, err := FromRecipe(recipeWithCab, nil, device, "Riff")
		if err != nil {
			t.Fatalf("FromRecipe for %s: %v", device, err)
		}
		cab := blockOfRole(t, result.Preset.Blocks(), xchange.RoleCab)
		if class := cookbook.CabClass(cab.Model, cab.BasedOn); class != "4x12" {
			t.Errorf("%s: cab = %q (%q), want a 4x12", device, cab.Model, class)
		}
	}
}

// TestARecipeCabTheDeviceCannotMatchIsNamed: a class the catalog does not state
// falls back to its first cabinet, and the note says which one stood in.
func TestARecipeCabTheDeviceCannotMatchIsNamed(t *testing.T) {
	recipeWithCab := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
		{Kind: "cab", Tag: "2x18", Confidence: 1},
	}}

	result, err := FromRecipe(recipeWithCab, nil, "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	if !noteContains(result.Notes, "names no 2x18 cabinet") {
		t.Fatalf("notes = %v, want the missing class named", result.Notes)
	}
}

// TestANamedCabIsUsedInsteadOfTheFirst: a person who knows the speaker says it.
func TestANamedCabIsUsedInsteadOfTheFirst(t *testing.T) {
	crunch := recipe.Recipe{GainClass: "crunch", Instrument: "guitar", Ingredients: []recipe.Ingredient{
		{Kind: "amp", Tag: "crunch", Confidence: 1},
	}}

	result, err := FromRecipe(crunch, nil, "gigboard", "Riff", WithCab("4x12 65W"))
	if err != nil {
		t.Fatalf("FromRecipe with a named cab: %v", err)
	}

	if cab := blockOfRole(t, result.Preset.Blocks(), xchange.RoleCab); cab.Model != "4x12 65W" {
		t.Fatalf("cab = %q, want the cabinet that was named", cab.Model)
	}
	if noteContains(result.Notes, "the catalog's first") {
		t.Fatalf("notes = %v: the cab was chosen, so nothing stood in", result.Notes)
	}
}

// TestARecordingOutranksTheDialInARecipe: a take is a measurement of this guitar
// in this room, so it decides the front panel; a recipe's own dial only stands
// in when nobody measured anything.
func TestARecordingOutranksTheDialInARecipe(t *testing.T) {
	recipeWithDial := recipe.Recipe{
		GainClass:  "crunch",
		Instrument: "guitar",
		Ingredients: []recipe.Ingredient{{
			Kind: "amp", Tag: "crunch", Confidence: 1,
			Params: map[string]float64{recipe.ParamGain: 12, recipe.ParamBass: 90},
		}},
	}
	measured := drivenReverb()
	measured.Tone.OctaveBandsDB = [8]audio.Measurement{
		audio.Measured(-18, 1), audio.Measured(-15, 1), audio.Measured(-12, 1), audio.Measured(-10, 1),
		audio.Measured(-8, 1), audio.Measured(-6, 1), audio.Measured(-2, 1), audio.Measured(0, 1),
	}

	result, err := FromRecipe(recipeWithDial, &measured, "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if bass := knob(t, amp, "bass"); bass == 90 {
		t.Fatalf("bass = %g, want the recording's treble-heavy reading to win over the recipe's dial", bass)
	}
	if noteContains(result.Notes, "no recording") {
		t.Fatalf("notes = %v: a measured take should not claim nobody measured the tone", result.Notes)
	}
}

// TestARecipeDialStandsInWithoutARecording: with nothing measured, the numbers a
// tone was played at are what to play.
func TestARecipeDialStandsInWithoutARecording(t *testing.T) {
	recipeWithDial := recipe.Recipe{
		GainClass:  "crunch",
		Instrument: "guitar",
		Ingredients: []recipe.Ingredient{{
			Kind: "amp", Tag: "crunch", Confidence: 1,
			Params: map[string]float64{recipe.ParamGain: 72},
		}},
	}

	result, err := FromRecipe(recipeWithDial, nil, "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if got := knob(t, amp, "gain"); got != 72 {
		t.Errorf("gain = %g, want the recipe's own dial", got)
	}
	if noteContains(result.Notes, "no recording") {
		t.Errorf("notes = %v: the recipe carried a dial, so nothing is missing", result.Notes)
	}
}

func TestASketchNamesTheSpeakerItCouldNotMeasure(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	if !noteContains(result.Notes, "does not say which speaker") {
		t.Fatalf("notes = %v, want the cab assumption named", result.Notes)
	}
}

// TestARecordingSetsTheToneAndNotTheLevel: a take is a measurement of the tone.
// How loud the preset comes out is the room's decision and the device's knob, so
// a draft that sets the tone must say it left the level alone.
func TestARecordingSetsTheToneAndNotTheLevel(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "thr", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	if !noteContains(result.Notes, "not the output level") {
		t.Fatalf("notes = %v, want the output level named as unset", result.Notes)
	}
}

// TestASketchNamesTheToneKnobsTheDeviceHasNotBeenCheckedFor: a device whose panel
// nobody verified keeps its own tone and the draft says which device that was, so
// nobody reads the defaults as the recording's tone.
func TestASketchNamesTheToneKnobsTheDeviceHasNotBeenCheckedFor(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "quad-cortex", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	if !noteContains(result.Notes, "no verified knob row") {
		t.Fatalf("notes = %v, want the unchecked tone knobs named", result.Notes)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if len(amp.Params) != 0 {
		t.Fatalf("amp %q sets %+v on a panel nobody checked", amp.Model, amp.Params)
	}
}

// TestABossWazaAirDraftCarriesTheMeasuredDial: the Air's amp panel has been
// checked - Gain, Bass, Middle, Treble and Presence, with Volume as its output -
// so a recording's dial reaches it.
func TestABossWazaAirDraftCarriesTheMeasuredDial(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "wazaair", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}
	if noteContains(result.Notes, "no verified knob row") {
		t.Fatalf("notes = %v, want the checked Air panel used", result.Notes)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if len(amp.Params) == 0 {
		t.Fatalf("amp %q sets no tone knobs from the recording", amp.Model)
	}
}

func TestAnUnmeasuredGainGivesNoSketchAtAll(t *testing.T) {
	profile := audio.Profile{Instrument: audio.Instrument{Class: "guitar"}}

	_, err := FromProfile(profile, "gigboard", "Riff")
	if err == nil || !strings.Contains(err.Error(), "gain") {
		t.Fatalf("FromProfile = %v, want a refusal that names the unmeasured gain", err)
	}
}

func TestABassRecordingSketchesABassAmp(t *testing.T) {
	profile := audio.Profile{
		Instrument: audio.Instrument{Class: "bass"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(2, 1)},
	}

	result, err := FromProfile(profile, "gigboard", "Low")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}
	if amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleBassAmp); amp.Model == "" {
		t.Fatal("a bass recording got no bass amp")
	}
}

func TestASketchIsWrittenInTheVersionThisBuildReads(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gigboard", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	if result.Preset.Version != xchange.CurrentVersion {
		t.Fatalf("version = %d, want %d", result.Preset.Version, xchange.CurrentVersion)
	}
	if result.Preset.Source != Source {
		t.Fatalf("source = %q, want %q so a translator can tell a sketch from a device preset",
			result.Preset.Source, Source)
	}
}

func TestAMooerTargetNeedsItsModel(t *testing.T) {
	if _, err := Device("mooer", ""); err == nil {
		t.Fatal("Device accepted a Mooer target with no model, so the catalog cannot be chosen")
	}
	if device, err := Device("mooer", "GE150"); err != nil || device != "GE150" {
		t.Fatalf("Device = %q, %v; want the GE150 catalog", device, err)
	}
	if device, err := Device("gigboard", ""); err != nil || device != "gigboard" {
		t.Fatalf("Device = %q, %v; want the gigboard catalog as it stands", device, err)
	}
}

func models(blocks []xchange.Block) []string {
	out := make([]string, 0, len(blocks))
	for _, block := range blocks {
		out = append(out, block.Model)
	}
	return out
}

func roles(blocks []xchange.Block) []xchange.Role {
	out := make([]xchange.Role, 0, len(blocks))
	for _, block := range blocks {
		out = append(out, block.Role)
	}
	return out
}

func equalRoles(got, want []xchange.Role) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func blocksOfRole(blocks []xchange.Block, role xchange.Role) []xchange.Block {
	out := make([]xchange.Block, 0, len(blocks))
	for _, block := range blocks {
		if block.Role == role {
			out = append(out, block)
		}
	}
	return out
}

func blockOfRole(t *testing.T, blocks []xchange.Block, role xchange.Role) xchange.Block {
	t.Helper()
	for _, block := range blocks {
		if block.Role == role {
			return block
		}
	}
	t.Fatalf("no %s block in %v", role, models(blocks))
	return xchange.Block{}
}

func blockNamed(t *testing.T, blocks []xchange.Block, model string) xchange.Block {
	t.Helper()
	for _, block := range blocks {
		if block.Model == model {
			return block
		}
	}
	t.Fatalf("no %q block in %v", model, models(blocks))
	return xchange.Block{}
}

// blockWithIngredient is the block a recipe's ingredient asked for, found by the
// hint the draft left on it rather than by the model name a device gave it.
func blockWithIngredient(t *testing.T, blocks []xchange.Block, ingredient string) xchange.Block {
	t.Helper()
	for _, block := range blocks {
		if block.Hint != nil && block.Hint.Ingredient == ingredient {
			return block
		}
	}
	t.Fatalf("no %q block in %v", ingredient, models(blocks))
	return xchange.Block{}
}

func wantParam(t *testing.T, block xchange.Block, canonical string, unit xchange.Unit, value float64) {
	t.Helper()
	for _, param := range block.Params {
		if param.Canonical != canonical {
			continue
		}
		if param.Unit != unit || param.Value != value {
			t.Fatalf("%s %s = %g %s, want %g %s", block.Model, canonical,
				param.Value, param.Unit, value, unit)
		}
		return
	}
	t.Fatalf("%s sets no %s knob, only %+v", block.Model, canonical, block.Params)
}

// knob is the percentage a block's canonical knob sits at.
func knob(t *testing.T, block xchange.Block, canonical string) float64 {
	t.Helper()
	for _, param := range block.Params {
		if param.Canonical == canonical && param.Unit == xchange.UnitPercent {
			return param.Value
		}
	}
	t.Fatalf("%s sets no %s percentage knob, only %+v", block.Model, canonical, block.Params)
	return 0
}

func noteContains(notes []string, text string) bool {
	for _, note := range notes {
		if strings.Contains(note, text) {
			return true
		}
	}
	return false
}

// TestTheMooerModelsThatShareTheGE150sAmpCarryTheMeasuredDial: every Mooer model
// this tool writes stores the same Gain, Bass, Mid, Treble and Presence fields as
// the GE150 whose row was checked, so a recording's dial reaches them rather than
// being dropped as unverified.
func TestTheMooerModelsThatShareTheGE150sAmpCarryTheMeasuredDial(t *testing.T) {
	for _, device := range []string{"ge150", "ge150pro", "ge200", "ge100pro"} {
		result, err := FromProfile(drivenReverb(), device, "Riff")
		if err != nil {
			t.Fatalf("FromProfile for %s: %v", device, err)
		}
		if noteContains(result.Notes, "no verified knob row") {
			t.Fatalf("%s: notes = %v, want its checked amp row used", device, result.Notes)
		}
		amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
		if len(amp.Params) == 0 {
			t.Fatalf("%s: amp %q sets no tone knobs from the recording", device, amp.Model)
		}
	}
}

// TestAGP200DraftCarriesTheMeasuredDial: the GP-200's amp knobs have been
// checked against its catalog, so a recording's dial reaches the amp. A device
// with no verified row keeps its own defaults and says so.
func TestAGP200DraftCarriesTheMeasuredDial(t *testing.T) {
	result, err := FromProfile(drivenReverb(), "gp200", "Riff")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}

	if noteContains(result.Notes, "no verified knob row") {
		t.Fatalf("notes = %v: the GP-200 panel has been checked", result.Notes)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if len(amp.Params) == 0 {
		t.Fatalf("amp %q sets no tone knobs from the recording", amp.Model)
	}
}

// TestABassRecordingReachesTheGP200: the device's catalog has no field that says
// guitar or bass, so this draft used to be refused with "no bassamp block". Its
// own model names say it, so the bass amp is found.
func TestABassRecordingReachesTheGP200(t *testing.T) {
	profile := audio.Profile{
		Instrument: audio.Instrument{Class: "bass"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(2, 1)},
	}

	result, err := FromProfile(profile, "gp200", "Low")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleBassAmp)
	if amp.Model == "" {
		t.Fatal("a bass recording got no bass amp on the GP-200")
	}
}

// TestABassRecordingDoesNotHuntForACleanAmp: the gain class measured on a bass
// says nothing about which bass amp to take, so the draft must not announce a
// search for a "clean amp" it never made - it names the hardware, or stands the
// device's first bass amp in and says that.
func TestABassRecordingDoesNotHuntForACleanAmp(t *testing.T) {
	profile := audio.Profile{
		Instrument: audio.Instrument{Class: "bass"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(2, 1)},
	}

	result, err := FromProfile(profile, "ge100pro", "Low")
	if err != nil {
		t.Fatalf("FromProfile: %v", err)
	}
	for _, note := range result.Notes {
		if strings.Contains(note, "no clean amp") {
			t.Errorf("a bass amp carries no guitar gain class, but the draft said %q", note)
		}
	}
}

// TestANamedAmpKeepsItsOwnKind: a person may name any amplifier the catalog has,
// and the check that the name exists already looked among both kinds - then the
// draft refused the name it had just accepted, and a bass amp named for a clean
// tone said nothing about being one.
func TestANamedAmpKeepsItsOwnKind(t *testing.T) {
	clean := recipe.Recipe{
		Instrument:  "guitar",
		GainClass:   "clean",
		Ingredients: []recipe.Ingredient{{Kind: cookbook.KindAmp, Tag: "clean", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(clean, nil, "gp200", "Clean", WithAmp("Classic Bass"))
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleBassAmp)
	if amp.Model != "Classic Bass" {
		t.Fatalf("amp = %q, want the one that was named", amp.Model)
	}
	cab := blockOfRole(t, result.Preset.Blocks(), xchange.RoleCab)
	if !strings.Contains(strings.ToLower(cab.BasedOn), "bass cabinet") {
		t.Fatalf("cab = %q (%s), want a bass cabinet under a bass amp", cab.Model, cab.BasedOn)
	}
}

// TestABassToneTakesABassAmpThatIsNamedOne: the GP-200's first bass amp, Foxy
// 15TB, is a 15-watt combo the manual files under Clean; the catalog's own names
// say which models are bass amps, so one that says so stands in.
func TestABassToneTakesABassAmpThatIsNamedOne(t *testing.T) {
	bass := recipe.Recipe{
		Instrument:  "bass",
		GainClass:   "bass",
		Ingredients: []recipe.Ingredient{{Kind: cookbook.KindBassAmp, Tag: "bass", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(bass, nil, "gp200", "Low")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleBassAmp)
	if !cookbook.HardwareWords(amp.Model)["bass"] {
		t.Fatalf("amp = %q, want a bass amp that is named one", amp.Model)
	}
}

// TestABassToneTakesABassCabinet: the GP-200's catalog names ten bass cabinets,
// and its first cab is a guitar 4x12, so a bass draft stood a guitar speaker in
// for a bass amp.
func TestABassToneTakesABassCabinet(t *testing.T) {
	bass := recipe.Recipe{
		Instrument:  "bass",
		GainClass:   "bass",
		Ingredients: []recipe.Ingredient{{Kind: cookbook.KindBassAmp, Tag: "bass", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(bass, nil, "gp200", "Low")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	cab := blockOfRole(t, result.Preset.Blocks(), xchange.RoleCab)
	if !strings.Contains(strings.ToLower(cab.BasedOn), "bass cabinet") {
		t.Fatalf("cab = %q (%s), want a bass cabinet", cab.Model, cab.BasedOn)
	}
}

// TestADeviceWithoutABassAmpStillTakesABassTone: the GE200's catalog has no
// bass amp at all, and refusing the draft leaves the player with nothing. An amp
// it does have stands in - a guitar amp, so the block says amp - and the draft
// says the device has no bass amp.
func TestADeviceWithoutABassAmpStillTakesABassTone(t *testing.T) {
	bass := recipe.Recipe{
		Instrument:  "bass",
		GainClass:   "bass",
		Ingredients: []recipe.Ingredient{{Kind: cookbook.KindBassAmp, Tag: "bass", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(bass, nil, "ge200", "Low")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleAmp)
	if amp.Model == "" {
		t.Fatal("a bass recipe got no amp")
	}
	if !noteContains(result.Notes, "has no bass amp") {
		t.Fatalf("notes = %v, want the stand-in named as one", result.Notes)
	}
}

// TestABassRecipePicksTheBassAmpWithoutExcusingItself: a recipe that asks for the
// bass gain character asks for a bass amp, and the block's kind says so. The
// search used to want a "bass" tag on top of the kind, then stood the first amp
// in with a note claiming the device had no bass amp at all.
func TestABassRecipePicksTheBassAmpWithoutExcusingItself(t *testing.T) {
	bass := recipe.Recipe{
		Instrument:  "bass",
		GainClass:   "bass",
		Ingredients: []recipe.Ingredient{{Kind: cookbook.KindBassAmp, Tag: "bass", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(bass, nil, "ge100pro", "Low")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}
	amp := blockOfRole(t, result.Preset.Blocks(), xchange.RoleBassAmp)
	if amp.Model == "" {
		t.Fatal("a bass recipe got no bass amp")
	}
	for _, note := range result.Notes {
		if strings.Contains(note, "names no bass amp") {
			t.Errorf("the device does have bass amps, but the draft said %q", note)
		}
	}
}

// TestAPartialCatalogSaysSo: the legacy THR10's amp list holds three models of
// its eight, so a draft that says "the catalog names no clean amp" is claiming
// something about the device when the tool merely never listed it.
func TestAPartialCatalogSaysSo(t *testing.T) {
	clean := recipe.Recipe{
		Instrument:  "guitar",
		GainClass:   "clean",
		Ingredients: []recipe.Ingredient{{Kind: cookbook.KindAmp, Tag: "clean", Reason: "words", Confidence: 1}},
	}

	result, err := FromRecipe(clean, nil, "thr10", "Clean")
	if err != nil {
		t.Fatalf("FromRecipe: %v", err)
	}

	if !noteContains(result.Notes, "not the full factory set") {
		t.Fatalf("notes = %v, want the partial catalog named", result.Notes)
	}
}
