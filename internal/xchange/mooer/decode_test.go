package mooer

import (
	"testing"

	device "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestTheKnobTableAgreesWithTheDevice(t *testing.T) {
	// given every module the device declares
	for _, module := range device.ModuleOrder {
		// then the reader's knobs are exactly the module's own, in its order
		want := device.ModuleKnobs(module)
		got := moduleKnobs[module]
		if len(got) != len(want) {
			t.Fatalf("%s: %d knobs, want %d", module, len(got), len(want))
		}
		for i := range want {
			if got[i].label != want[i] {
				t.Fatalf("%s knob %d = %q, want %q", module, i, got[i].label, want[i])
			}
		}
	}
}

func TestAmpKnobsAreTheAmountsTheDeviceStores(t *testing.T) {
	// given a preset whose amp gain and treble were dialled in
	p := device.New()
	p.Amp.Gain, p.Amp.Treble = 70, 33
	p.Amp.Enabled = true

	// when its amp block is read
	block, ok := blockOf(device.Models()[0], p, "amp")
	if !ok {
		t.Fatal("the amp module should carry a block")
	}

	// then the amounts come back as percent knobs with the stored number kept
	gain := paramNamed(t, block.Params, "gain")
	if gain.Unit != xchange.UnitPercent || gain.Value != 70 || gain.Raw.Value != 70 {
		t.Fatalf("gain = %+v, want 70 percent", gain)
	}
	if treble := paramNamed(t, block.Params, "treble"); treble.Value != 33 {
		t.Fatalf("treble = %v, want 33", treble.Value)
	}
}

func TestADelayTimeIsMilliseconds(t *testing.T) {
	// given a preset with a 420 ms delay
	p := device.New()
	p.Delay.TimeMS = 420
	p.Delay.Enabled = true

	// then its time knob is a millisecond value, not a percentage
	block, ok := blockOf(device.Models()[0], p, "delay")
	if !ok {
		t.Fatal("the delay module should carry a block")
	}
	time := paramNamed(t, block.Params, "time")
	if time.Unit != xchange.UnitMillisecond || time.Value != 420 {
		t.Fatalf("time = %+v, want 420 ms", time)
	}
}

func TestASelectorKeepsItsOptionIndex(t *testing.T) {
	// given a cab whose mic selector is on its third option
	p := device.New()
	p.Cab.Mic = 2
	p.Cab.Enabled = true

	// then the mic knob is an option index, not an amount
	block, ok := blockOf(device.Models()[0], p, "cab")
	if !ok {
		t.Fatal("the cab module should carry a block")
	}
	mic := paramNamed(t, block.Params, "mic")
	if mic.Unit != xchange.UnitIndex || mic.Value != 2 {
		t.Fatalf("mic = %+v, want option 2", mic)
	}
}

// TestTheGE100ProCabKeepsItsOwnKnobs: the GE100 Pro's cab block carries LOW CUT,
// HIGH CUT and ROOM, while the shared layout's four numbers are the mic, centre,
// distance and tube of the other units. Reading them as those knobs invents four
// values the device never showed, and writing them back is refused.
func TestTheGE100ProCabKeepsItsOwnKnobs(t *testing.T) {
	model, ok := device.ModelByName("ge100pro")
	if !ok {
		t.Fatal("the GE100 Pro should be in the model list")
	}
	p := device.New()
	p.Cab.Mic, p.Cab.Center = 2, 55
	p.Cab.Enabled = true

	block, ok := blockOf(model, p, "cab")
	if !ok {
		t.Fatal("the cab module should carry a block")
	}

	if len(block.Params) != 0 {
		t.Fatalf("cab params = %+v, want none: those numbers are the device's own knobs", block.Params)
	}
}

// TestAMooerFlangersSlotsAreItsOwnKnobs: the MOD module's five slots are not the
// same knob on every model. A flanger's second slot is its mix and its third the
// feedback, so the shared names would report a knob the device does not have and
// hide the one it does.
func TestAMooerFlangersSlotsAreItsOwnKnobs(t *testing.T) {
	params := modParamsOf(t, "FLANGER", device.Mod{Rate: 40, Level: 60, Depth: 70})

	if want := []string{"Rate", "Mix", "Feedback"}; !equalStrings(paramNames(params), want) {
		t.Fatalf("flanger knobs = %v, want %v", paramNames(params), want)
	}
	if feedback := paramNamed(t, params, "feedback"); feedback.Value != 70 {
		t.Fatalf("feedback = %g, want the third slot's 70", feedback.Value)
	}
}

// TestAChorusKeepsItsDepthInTheFourthSlot: the five slots are the same bytes in
// the same order on every model, and only the knob each one is changes. A chorus
// keeps its tone in the third slot and its depth in the fourth, which this record
// calls Depth and Param4 - so reading a depth off the third slot reads a tone.
func TestAChorusKeepsItsDepthInTheFourthSlot(t *testing.T) {
	params := modParamsOf(t, "ANA-CHORUS", device.Mod{Rate: 40, Level: 60, Depth: 30, Param4: 70})

	if want := []string{"Rate", "Mix", "Tone", "Depth"}; !equalStrings(paramNames(params), want) {
		t.Fatalf("chorus knobs = %v, want %v", paramNames(params), want)
	}
	if tone := paramNamed(t, params, "tone"); tone.Value != 30 {
		t.Fatalf("chorus tone = %g, want the third slot's 30", tone.Value)
	}
	if depth := paramNamed(t, params, "depth"); depth.Value != 70 {
		t.Fatalf("chorus depth = %g, want the fourth slot's 70", depth.Value)
	}
}

// modParamsOf reads the MOD block of a GE200 preset that selects one model.
func modParamsOf(t *testing.T, effect string, mod device.Mod) []xchange.Param {
	t.Helper()
	model, ok := device.ModelByName("ge200")
	if !ok {
		t.Fatal("the GE200 should be in the model list")
	}
	index, ok := model.EffectIndex("mod", effect)
	if !ok {
		t.Fatalf("the GE200 should list a %s", effect)
	}
	mod.Enabled, mod.Type = true, index
	p := device.New()
	p.Mod = mod
	block, ok := blockOf(model, p, "mod")
	if !ok {
		t.Fatal("the mod module should carry a block")
	}
	return block.Params
}

func paramNames(params []xchange.Param) []string {
	names := make([]string, 0, len(params))
	for _, param := range params {
		names = append(names, param.Name)
	}
	return names
}

// TestTheClassicGE150ReadsTheDualDelaysTwoHeads: its JSON record gives the dual
// delay six knobs - both heads, each with a time and a division - so the second
// head's 200 ms is Time B, not a fifth parameter of a record this device has not
// got.
func TestTheClassicGE150ReadsTheDualDelaysTwoHeads(t *testing.T) {
	// given the classic GE150 with a dual delay whose heads differ
	model, ok := device.ModelByName("ge150")
	if !ok {
		t.Fatal("the classic GE150 should be in the model list")
	}
	effect, ok := model.EffectIndex("delay", "DUAL DELAY")
	if !ok {
		t.Fatal("the classic GE150 should list a dual delay")
	}
	p := device.New()
	p.Delay = device.Delay{
		Enabled: true, Type: effect, Level: 50, Feedback: 30,
		TimeMS: 600, TimeBMS: 200, Subdivision: 1, Param6: 2,
	}

	// when its delay block is read
	block, ok := blockOf(model, p, "delay")
	if !ok {
		t.Fatal("the delay module should carry a block")
	}

	// then both heads have their own knobs, with the stored numbers on them
	want := []string{"Level", "Feedback", "Time A", "Sub A", "Time B", "Sub B"}
	if names := paramNames(block.Params); !equalStrings(names, want) {
		t.Fatalf("delay knobs = %v, want %v", names, want)
	}
	if time := paramNamed(t, block.Params, "time b"); time.Value != 200 {
		t.Errorf("second head's time = %v, want the stored 200 ms", time.Value)
	}
	if sub := paramNamed(t, block.Params, "sub b"); sub.Value != 2 {
		t.Errorf("second head's division = %v, want the stored 2", sub.Value)
	}
}

// TestTheGE200NamesTheTwoHeadsSecondTime: the GE200 keeps that time in its own wide
// field, and still shows the same six knobs - the second head's time and division are
// knobs of the device, not of the record shape.
func TestTheGE200NamesTheTwoHeadsSecondTime(t *testing.T) {
	model, ok := device.ModelByName("ge200")
	if !ok {
		t.Fatal("the GE200 should be in the model list")
	}
	effect, ok := model.EffectIndex("delay", "DUAL DELAY")
	if !ok {
		t.Fatal("the GE200 should list a dual delay")
	}
	p := device.New()
	p.Delay = device.Delay{Enabled: true, Type: effect, TimeMS: 350, TimeBMS: 640, Subdivision: 1, Param6: 2}

	block, ok := blockOf(model, p, "delay")
	if !ok {
		t.Fatal("the delay module should carry a block")
	}

	want := []string{"Level", "Feedback", "Time A", "Sub A", "Time B", "Sub B"}
	if names := paramNames(block.Params); !equalStrings(names, want) {
		t.Fatalf("delay knobs = %v, want %v", names, want)
	}
	if time := paramNamed(t, block.Params, "time b"); time.Value != 640 {
		t.Errorf("second head's time = %v, want the stored 640 ms", time.Value)
	}
}

// TestTheGE100ProDelayReadsItsFourKnobs: its delay stores four knobs, and the
// shared record has six fields, so the two extras were read as Param5 and Param6 -
// numbers the device never showed, and which its writer then refused.
func TestTheGE100ProDelayReadsItsFourKnobs(t *testing.T) {
	model, ok := device.ModelByName("ge100pro")
	if !ok {
		t.Fatal("the GE100 Pro should be in the model list")
	}
	p := device.New()
	p.Delay.TimeMS, p.Delay.Feedback = 420, 55
	p.Delay.Enabled = true

	block, ok := blockOf(model, p, "delay")
	if !ok {
		t.Fatal("the delay module should carry a block")
	}

	var names []string
	for _, param := range block.Params {
		names = append(names, param.Name)
	}
	if want := []string{"Level", "Feedback", "Time", "Sub-D"}; !equalStrings(names, want) {
		t.Fatalf("delay knobs = %v, want %v", names, want)
	}
	if time := paramNamed(t, block.Params, "time"); time.Value != 420 {
		t.Fatalf("time = %v, want the stored 420 ms", time.Value)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestDecodeWalksTheChainInOrder(t *testing.T) {
	// given a preset with an amp, a cab and a delay switched on
	model := device.Models()[0]
	p := device.New()
	p.Name = "Order"
	device.SetModule(&p, "amp", 0, true)
	device.SetModule(&p, "cab", 0, true)
	device.SetModule(&p, "delay", 0, true)

	// when it is decoded
	preset, err := Decode(model, p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the blocks follow the device's chain and the preset names its model
	if err := preset.Validate(); err != nil {
		t.Fatalf("the decoded preset should be valid: %v", err)
	}
	if preset.Source != model.Name {
		t.Fatalf("source = %q, want %q", preset.Source, model.Name)
	}
	want := []string{model.AmpName(0), model.CabName(0), model.EffectName("delay", 0)}
	if got := modelsOf(preset.Blocks()); !equal(got, want) {
		t.Fatalf("blocks = %v, want %v", got, want)
	}
}

func TestAModuleWhoseModelIsUnknownIsNotABlock(t *testing.T) {
	// given a preset whose modulation type is outside the catalog
	model := device.Models()[0]
	p := device.New()
	p.Mod.Enabled = true
	p.Mod.Type = 250

	// then no modulation block is invented for it
	if _, ok := blockOf(model, p, "mod"); ok {
		t.Fatal("a module with no catalog model should not become a block")
	}
}

// paramNamed returns the parameter with a canonical name.
func paramNamed(t *testing.T, params []xchange.Param, canonical string) xchange.Param {
	t.Helper()
	for _, p := range params {
		if p.Canonical == canonical {
			return p
		}
	}
	t.Fatalf("no %q knob in %v", canonical, params)
	return xchange.Param{}
}

func modelsOf(blocks []xchange.Block) []string {
	out := make([]string, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, b.Model)
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestABassPreampReadsAsABassAmp: the GE100 Pro lists bass preamps in its AMP
// module, and a preset holding one must come back as a bass amp - otherwise a
// mapped or re-written chain forgets what the tone is played on.
func TestABassPreampReadsAsABassAmp(t *testing.T) {
	model, ok := device.ModelByName("ge100pro")
	if !ok {
		t.Fatal("no ge100pro")
	}
	index, ok := model.EffectIndex("amp", "AMPOG B18 CL")
	if !ok {
		t.Fatal("the GE100 Pro catalog has no AMPOG B18 CL")
	}
	p := device.New()
	p.Name = "Bass"
	device.SetModule(&p, "amp", index, true)

	neutral, err := Decode(model, p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	for _, block := range neutral.Blocks() {
		if block.Role != xchange.RoleBassAmp {
			t.Errorf("%s came back as %q, want a bass amp", block.Model, block.Role)
		}
	}
}
