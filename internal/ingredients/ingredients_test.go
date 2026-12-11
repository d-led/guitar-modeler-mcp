package ingredients

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

func TestIngredientsCoversEveryDevice(t *testing.T) {
	for _, device := range []string{"gigboard", "quad-cortex", "wazaair", "ge200", "ge150", "ge150pro", "ge100pro", "thr", "thr10", "gp200", "gp200lt"} {
		ingredients, err := Lookup(device)
		if err != nil {
			t.Fatalf("Lookup(%q): %v", device, err)
		}
		if len(ingredients) == 0 {
			t.Fatalf("Lookup(%q) returned nothing", device)
		}
		kinds := map[string]bool{}
		for _, in := range ingredients {
			kinds[in.Kind] = true
		}
		// Every device has amps and effects; cabs are only present on the
		// full modelers.
		for _, kind := range []string{cookbook.KindAmp, cookbook.KindFX} {
			if !kinds[kind] {
				t.Errorf("%s: missing kind %q", device, kind)
			}
		}
	}
}

func TestUnknownDevice(t *testing.T) {
	if _, err := Lookup("boss-katana"); err == nil {
		t.Fatal("unknown device accepted, want error")
	}
}

// TestGP200PortsGigboardBlocks guards the last device without an ingredient
// table: the GP-200's catalog reduces to tagged ingredients like the others',
// so a Gigboard tone ports to it — amp, delay and their knobs.
func TestGP200PortsGigboardBlocks(t *testing.T) {
	plan, err := cookbook.Map(mustLookup(t, "gigboard"), mustLookup(t, "gp200"), "gp200",
		[]string{"82 Lead 800 100W", "Tape Echo"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if plan.Coverage != 1 {
		t.Fatalf("coverage = %g, want 1: %+v", plan.Coverage, plan.Matches)
	}
	for _, m := range plan.Matches {
		if len(m.Params) == 0 {
			t.Errorf("%s mapped to %s without knob links", m.Source, m.Target)
		}
	}
	if target := plan.Matches[0].Target; !strings.Contains(target, "800") {
		t.Fatalf("JCM800 amp mapped to %q, want a GP-200 JCM800", target)
	}
	if target := plan.Matches[1].Target; !strings.Contains(target, "Tape") {
		t.Fatalf("tape delay mapped to %q, want a GP-200 tape delay", target)
	}
}

func TestMatchAmpByReference(t *testing.T) {
	src, _ := Lookup("gigboard")
	tgt, _ := Lookup("quad-cortex")

	plan, err := cookbook.Map(src, tgt, "quad-cortex", []string{"82 Lead 800 100W"})
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if len(plan.Matches) != 1 || !plan.Matches[0].Matched {
		t.Fatalf("matches = %+v", plan.Matches)
	}
	if !strings.Contains(plan.Matches[0].Target, "JCM800") {
		t.Fatalf("JCM800 amp mapped to %q, want a JCM800", plan.Matches[0].Target)
	}
	if plan.Coverage != 1 {
		t.Fatalf("coverage = %g, want 1", plan.Coverage)
	}
}

// TestWazaFlatIsNeutralGuitarAmp documents that FLAT is the Waza Air's neutral
// guitar/acoustic amp, not a dedicated bass amp — bass tones use FLAT with a
// booster low-end lift instead (see the agent guide).
func TestWazaFlatIsNeutralGuitarAmp(t *testing.T) {
	ing, err := Lookup("wazaair")
	if err != nil {
		t.Fatalf("Ingredients: %v", err)
	}
	for _, in := range ing {
		if in.Name == "FLAT" {
			if in.Kind != cookbook.KindAmp {
				t.Fatalf("FLAT kind = %q, want %q (neutral guitar amp, not bassamp)", in.Kind, cookbook.KindAmp)
			}
			return
		}
	}
	t.Fatal("FLAT amp not found in wazaair ingredients")
}

// TestTHRBassSelectorPositionsAreBassIngredients documents that the THR's BASS
// group is a real bass amp family (Eden/Markbass, Mesa Subway, Marshall Bass):
// it carries the bassamp kind, as the Gigboard's and the Cortex's bass amps do.
func TestTHRBassSelectorPositionsAreBassLookup(t *testing.T) {
	want := map[string]string{
		"BASS CLASSIC":  cookbook.KindBassAmp,
		"BASS BOUTIQUE": cookbook.KindBassAmp,
		"BASS MODERN":   cookbook.KindBassAmp,
		"FLAT CLASSIC":  cookbook.KindAmp,
	}

	for _, in := range mustLookup(t, "thr") {
		kind, ok := want[in.Name]
		if !ok {
			continue
		}
		if in.Kind != kind {
			t.Errorf("%s kind = %q, want %q", in.Name, in.Kind, kind)
		}
		delete(want, in.Name)
	}
	for name := range want {
		t.Errorf("%s not found in the thr ingredients", name)
	}
}

// TestWazaFlatHintNamesTheTargetsBassVoices guards the case that motivated the
// hints: the Waza Air has no bass amp, so a bass tone stands in with FLAT.
// Porting that stand-in must not quietly land on the target's own neutral
// position — the plan says which of the target's amps to use instead.
func TestWazaFlatHintNamesTheTargetsBassVoices(t *testing.T) {
	target := mustLookup(t, "thr")

	plan, err := cookbook.Map(mustLookup(t, "wazaair"), target, "thr", []string{"FLAT"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}

	hint := onlyHint(t, plan)
	for _, voice := range namesOfKind(target, cookbook.KindBassAmp) {
		if !strings.Contains(hint, voice) {
			t.Errorf("hint does not name the target's bass amp %q: %s", voice, hint)
		}
	}
}

// TestWazaFlatHintWithoutABassAmpOnTheTarget keeps the advice usable when the
// target has no bass amp: no dangling placeholder, and the low-end lift stays
// the agent's own job.
func TestWazaFlatHintWithoutABassAmpOnTheTarget(t *testing.T) {
	plan, err := cookbook.Map(mustLookup(t, "wazaair"), mustLookup(t, "wazaair"), "wazaair", []string{"FLAT"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}

	hint := onlyHint(t, plan)
	if strings.ContainsAny(hint, "{}") {
		t.Errorf("hint left a placeholder unexpanded: %s", hint)
	}
	if !strings.Contains(hint, "low end") {
		t.Errorf("hint gives no fallback for a target without a bass amp: %s", hint)
	}
}

// TestOnlyTheFlatsRoleNeedsAHint: FLAT is the Air's one cross-device stand-in,
// so the amp models it stands in for carry no caveat.
func TestOnlyTheFlatsRoleNeedsAHint(t *testing.T) {
	plan, err := cookbook.Map(mustLookup(t, "wazaair"), mustLookup(t, "thr"), "thr", []string{"CLEAN"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}

	if hints := plan.Matches[0].Hints; len(hints) != 0 {
		t.Errorf("CLEAN carries hints = %v, want none", hints)
	}
}

// TestLostLevelBlockIsCalledOut: the Waza Air's bass tone gets its loudness and
// low end from the CLEAN BOOST, which the THR has no block for. Dropping it
// silently is how a ported tone ends up quiet, so the plan says to fold it in.
func TestLostLevelBlockIsCalledOut(t *testing.T) {
	plan, err := cookbook.Map(mustLookup(t, "wazaair"), mustLookup(t, "thr"), "thr", []string{"CLEAN BOOST"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}

	m := plan.Matches[0]
	if m.Matched {
		t.Fatalf("CLEAN BOOST matched a THR block: %+v", m)
	}
	hint := strings.Join(m.Hints, " ")
	if !strings.Contains(hint, "fold it into the target's own amp") {
		t.Errorf("unmatched level block carries no fold-in hint: %v", m.Hints)
	}
}

// TestMatchedBlocksCarryNoLostContributionHint: a block with a counterpart is
// re-dialled by value, not recreated by hand, so it needs no such caveat.
func TestMatchedBlocksCarryNoLostContributionHint(t *testing.T) {
	plan, err := cookbook.Map(mustLookup(t, "wazaair"), mustLookup(t, "thr"), "thr", []string{"DIGITAL DELAY"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}

	if hints := plan.Matches[0].Hints; len(hints) != 0 {
		t.Errorf("matched delay carries hints = %v, want none", hints)
	}
}

// TestUnmatchedPitchBlockIsNotALevelProblem keeps the fold-in hint for the
// blocks whose loss is audible as level: a dropped harmonizer is a missing
// effect, not a quiet tone.
func TestUnmatchedPitchBlockIsNotALevelProblem(t *testing.T) {
	src := []cookbook.Ingredient{{Device: "x", Kind: cookbook.KindFX, Name: "Smart Harm", Tags: []string{"fx", "pitch"}}}
	tgt := []cookbook.Ingredient{{Device: "y", Kind: cookbook.KindFX, Name: "Digital Delay", Tags: []string{"fx", "delay"}}}

	plan, err := cookbook.Map(src, tgt, "y", []string{"Smart Harm"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if hints := plan.Matches[0].Hints; len(hints) != 0 {
		t.Errorf("unmatched harmonizer hints = %v, want none", hints)
	}
}

func mustLookup(t *testing.T, device string) []cookbook.Ingredient {
	t.Helper()
	ingredients, err := Lookup(device)
	if err != nil {
		t.Fatalf("Lookup(%q): %v", device, err)
	}
	return ingredients
}

// onlyHint returns the hint of a one-block plan, failing when the block carries
// none — a port that silently drops the caveat is the bug being guarded.
func onlyHint(t *testing.T, plan cookbook.Plan) string {
	t.Helper()
	if len(plan.Matches) != 1 || len(plan.Matches[0].Hints) == 0 {
		t.Fatalf("matches = %+v, want one match carrying a hint", plan.Matches)
	}
	return strings.Join(plan.Matches[0].Hints, " ")
}

func TestTagsEncodeSubFeatures(t *testing.T) {
	// A "fancy delay" that pitch-shifts carries both delay and pitch.
	fancy := cookbook.NewIngredient("x", cookbook.KindFX, "Pitch Echo", "", "", "", "a delay with a built-in harmonizer")
	if !hasTag(fancy, "delay") || !hasTag(fancy, "pitch") {
		t.Fatalf("Pitch Echo tags = %v, want delay+pitch", fancy.Tags)
	}

	// A dedicated harmonizer carries pitch but not delay.
	harm := cookbook.NewIngredient("x", cookbook.KindFX, "Smart Harm", "", "pitch", "", "intelligent harmonizer")
	if !hasTag(harm, "pitch") {
		t.Fatalf("Smart Harm tags = %v, want pitch", harm.Tags)
	}
	if hasTag(harm, "delay") {
		t.Fatalf("Smart Harm unexpectedly tagged delay: %v", harm.Tags)
	}
}

func TestMatchCoverageAndUnknownBlock(t *testing.T) {
	src, _ := Lookup("gigboard")
	tgt, _ := Lookup("quad-cortex")

	plan, err := cookbook.Map(src, tgt, "quad-cortex", []string{"82 Lead 800 100W", "Green JRC-OD", "Not A Real Block"})
	if err != nil {
		t.Fatalf("Match: %v", err)
	}
	if plan.Coverage != 2.0/3.0 {
		t.Fatalf("coverage = %g, want 0.6667", plan.Coverage)
	}
	var unknown *cookbook.Match
	for i := range plan.Matches {
		if plan.Matches[i].Source == "Not A Real Block" {
			unknown = &plan.Matches[i]
		}
	}
	if unknown == nil || unknown.Matched || unknown.Reason != "unknown source block" {
		t.Fatalf("unknown block = %+v", unknown)
	}
	if plan.ByKind[cookbook.KindFX] != 1 {
		t.Fatalf("fx coverage = %g, want 1", plan.ByKind[cookbook.KindFX])
	}
}

func TestMatchAmpMapsParameters(t *testing.T) {
	src, _ := Lookup("gigboard")
	tgt, _ := Lookup("quad-cortex")

	plan, err := cookbook.Map(src, tgt, "quad-cortex", []string{"82 Lead 800 100W"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if len(plan.Matches) != 1 || !plan.Matches[0].Matched {
		t.Fatalf("matches = %+v", plan.Matches)
	}
	byCanon := map[string]cookbook.ParamLink{}
	for _, l := range plan.Matches[0].Params {
		byCanon[l.Canonical] = l
	}
	for _, want := range []string{"gain", "master", "bass", "mid", "treble", "presence", "level"} {
		if _, ok := byCanon[want]; !ok {
			t.Errorf("amp mapping missing canonical knob %q (links: %+v)", want, plan.Matches[0].Params)
		}
	}
	if byCanon["gain"].Target != "GAIN" {
		t.Fatalf("gain maps to %q, want the QC GAIN", byCanon["gain"].Target)
	}
}

// The classic GE150 and the GE200 number their mod and delay types differently
// (the GE150 has no MONO PITCH and has a MOD delay). The mapping must still be
// informed: a GE200-only MONO PITCH lands on the GE150's pitch shifter via the
// shared pitch tag, and the two devices' mod lists stay the right length.
func TestGE150GE200CrossMappingIsGapSafe(t *testing.T) {
	ge200, err := Lookup("ge200")
	if err != nil {
		t.Fatal(err)
	}
	ge150, err := Lookup("ge150")
	if err != nil {
		t.Fatal(err)
	}

	plan, err := cookbook.Map(ge200, ge150, "ge150", []string{"MONO PITCH"})
	if err != nil {
		t.Fatalf("Map: %v", err)
	}
	if len(plan.Matches) != 1 || !plan.Matches[0].Matched {
		t.Fatalf("MONO PITCH mapping = %+v, want a matched pitch target", plan.Matches)
	}
	if plan.Matches[0].Target != "PITCH SHIFT" {
		t.Fatalf("MONO PITCH mapped to %q, want PITCH SHIFT", plan.Matches[0].Target)
	}
}

// hasTag reports whether an ingredient carries a feature tag.
func hasTag(in cookbook.Ingredient, tag string) bool {
	for _, t := range in.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// namesOfKind lists the model names of one kind.
func namesOfKind(ingredients []cookbook.Ingredient, kind string) []string {
	out := make([]string, 0, len(ingredients))
	for _, in := range ingredients {
		if in.Kind == kind {
			out = append(out, in.Name)
		}
	}
	return out
}

// Find is what answers "which names may I pass to --amp", so it has to read a
// person's kind word and narrow by words they would say.
func TestFindListsTheNamesADeviceCanBeAsked(t *testing.T) {
	found, err := Find("gp200", "amp", []string{"mess4"})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(found) == 0 {
		t.Fatal("the GP-200 models a Mesa Mark IV, and the name should find it")
	}
	for _, in := range found {
		if !strings.Contains(strings.ToLower(in.Name+" "+in.Ref), "mess4") &&
			!strings.Contains(strings.ToLower(in.Ref), "mark iv") {
			t.Fatalf("%q does not match the word asked for", in.Name)
		}
	}
}

// TestFindReadsAmpAsBothAmpKinds: a person asking for a device's amps means its
// bass amps too.
func TestFindReadsAmpAsBothAmpKinds(t *testing.T) {
	found, err := Find("gigboard", "amp", nil)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	bass := 0
	for _, in := range found {
		if in.Kind == cookbook.KindBassAmp {
			bass++
		}
	}
	if bass == 0 {
		t.Fatalf("%d amps and not one bass amp: the Gigboard catalog has bass models", len(found))
	}
}

// TestFindNarrowsByKind for the cabinets a draft's --cab can name.
func TestFindNarrowsByKind(t *testing.T) {
	found, err := Find("thr", "cab", []string{"4x12"})
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(found) == 0 {
		t.Fatal("the THR names its cabinets by speaker configuration")
	}
	for _, in := range found {
		if in.Kind != cookbook.KindCab {
			t.Fatalf("%q is a %s, and only cabinets were asked for", in.Name, in.Kind)
		}
	}
}

// TestEveryNamedCabinetStatesItsSpeakers holds the catalog to the fact a draft
// relies on: a cabinet either says which speakers it has, or it is a slot that is
// not a cabinet at all - a user IR, an acoustic instrument simulation, or the one
// model the documentation describes only as the amp it belongs to.
func TestEveryNamedCabinetStatesItsSpeakers(t *testing.T) {
	documentedExceptions := map[string]bool{
		// The community list describes it as "Fender® '65 Twin Reverb", the amp,
		// rather than as a cabinet - so no speaker count is stated anywhere.
		"Dark Twin": true,
		// The GE100 Pro's manual prints these as bare model codes, where every
		// other Mooer list spells the configuration out ("CITRUS 412"), so nothing
		// readable states the speakers: a code is not a claim.
		"EAGLE P412":  true,
		"EAGLE S412":  true,
		"AMPOG B118":  true,
		"AMPOG SV115": true,
		"CALI PH810":  true,
	}
	for _, device := range []string{"gigboard", "gp200", "thr", "ge200", "ge150", "ge150pro", "ge100pro"} {
		found, err := Find(device, "cab", nil)
		if err != nil {
			t.Fatalf("Find(%q): %v", device, err)
		}
		for _, in := range found {
			if isNotACabinetSlot(in) || documentedExceptions[in.Name] {
				continue
			}
			if class := cookbook.CabClass(in.Name, in.Ref); class == "" {
				t.Errorf("%s: cabinet %q states no speaker configuration (%q), so it cannot travel",
					device, in.Name, in.Ref)
			}
		}
	}
}

// isNotACabinetSlot reports whether a CAB-module entry is a slot rather than a
// cabinet: a user IR, or one of the acoustic instrument simulations the GP-200
// keeps in the same module.
func isNotACabinetSlot(in cookbook.Ingredient) bool {
	lower := strings.ToLower(in.Name + " " + in.Ref)
	return strings.HasPrefix(strings.ToLower(in.Name), "ir-") ||
		strings.Contains(lower, "user ir") ||
		strings.Contains(lower, "simulat")
}

// TestTheMooerFamilyNameFindsItsCatalog: a .mo file names its model inside, so the
// family name has to resolve without one being chosen first.
func TestTheMooerFamilyNameFindsItsCatalog(t *testing.T) {
	catalog, err := Lookup("mooer")
	if err != nil {
		t.Fatalf("the mooer family should resolve: %v", err)
	}
	if len(catalog) == 0 {
		t.Fatal("the mooer family resolved to an empty catalog")
	}
}
