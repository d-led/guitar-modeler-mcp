package gp200

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

func TestEncodeLaysAPlannedToneOntoTheGP200(t *testing.T) {
	// given a mapped Gigboard tone with matching units on both sides
	neutral := neutralTone()

	// when it is planned and encoded
	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if len(encoded.Lost) > 0 {
		t.Fatalf("nothing should be lost: %v", encoded.Lost)
	}

	// then the spec carries the mapped models and builds a real preset
	preset, rejected, err := device.BuildPreset(encoded.Spec)
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	if len(rejected) > 0 {
		t.Fatalf("rejected params: %v", rejected)
	}
	ampSlot := slotOf(t, "AMP")
	amp := preset.Blocks[ampSlot]
	if got := device.EffectName(amp.EffectID); !strings.Contains(got, "800") {
		t.Fatalf("amp = %q, want a GP-200 JCM800", got)
	}

	// and the gain, measured as a percent on both devices, kept its value
	gain := defNamed(t, amp.EffectID, "gain")
	if got := amp.Params[gain.Index]; got != 70 {
		t.Fatalf("gain = %v, want the source's 70", got)
	}
	if !contains(encoded.Verbatim, "82 Lead 800 100W.gain") {
		t.Fatalf("verbatim = %v, want the amp gain", encoded.Verbatim)
	}
}

func TestEncodePlacesABassAmpInTheAmpBlock(t *testing.T) {
	// given a sketched tone whose amplifier is a bass amp
	neutral := xchange.Preset{Name: "Low", Source: xchange.SourceSketch,
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Classic Bass", Role: xchange.RoleBassAmp, Enabled: true,
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{{From: "in", To: "amp"}, {From: "amp", To: "out"}},
		}}

	// when it is planned and encoded
	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the bass amp took the one amp block, and nothing was lost
	if got := encoded.Spec.Amp; got != "Classic Bass" {
		t.Fatalf("amp = %q, want the sketched bass amp", got)
	}
	if len(encoded.Lost) > 0 {
		t.Fatalf("nothing should be lost: %v", encoded.Lost)
	}
}

func TestEncodeCarriesCabKnobs(t *testing.T) {
	// given a GP-200 preset with one cab knob set
	def := cabKnobDef(t)
	value := float32((def.Min + def.Max) / 2)
	cab := device.Cabs()[0]
	preset, rejected, err := device.BuildPreset(device.Spec{
		Name: "Cab Knobs", Amp: "UK 800", Cab: cab.Name,
		CabParams: map[string]float32{def.Name: value},
	})
	if err != nil || len(rejected) > 0 {
		t.Fatalf("BuildPreset: %v (rejected %v)", err, rejected)
	}
	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// when it is planned and encoded
	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the cab knob travels with the cab
	if got := encoded.Spec.CabParams[def.Name]; got != value {
		t.Fatalf("cab %s = %v, want %v (all: %v)", def.Name, got, value, encoded.Spec.CabParams)
	}
}

func cabKnobDef(t *testing.T) device.ParamDef {
	t.Helper()
	for _, def := range device.Params(device.Cabs()[0].Code) {
		if def.Kind == "knob" && def.Min >= 0 && def.Max <= 100 && def.Step > 0 {
			return def
		}
	}
	t.Fatal("no percent cab knob found in the GP-200 catalog")
	return device.ParamDef{}
}

func TestEncodeReportsABlockTheDeviceCannotTake(t *testing.T) {
	// given a tone with a second amp, which the GP-200's single AMP block cannot hold
	neutral := neutralTone()
	neutral.Graph.Nodes = append(neutral.Graph.Nodes, xchange.Node{
		ID: "amp2", Kind: xchange.KindBlock, Block: &xchange.Block{
			Model: "65 Black SR", Role: xchange.RoleAmp, Enabled: true,
		},
	})
	neutral.Graph.Edges = append(neutral.Graph.Edges,
		xchange.Edge{From: "cab", To: "amp2"},
		xchange.Edge{From: "amp2", To: "fx"},
	)

	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the extra amp is reported, not silently overwritten
	if !containsText(encoded.Lost, "one amp block") {
		t.Fatalf("lost = %v, want the second amp named", encoded.Lost)
	}
}

func TestEncodeTurnsAUnitlessKnobIntoItsDialPosition(t *testing.T) {
	// given a Gigboard gain stored 25 on a 0..50 unitless scale
	neutral := neutralTone()
	neutral.Graph.Nodes[1].Block.Params = []xchange.Param{{
		Name: "Gain", Canonical: "gain", Unit: xchange.UnitRaw, Value: 25,
		Raw: xchange.RawValue{Value: 25, Min: 0, Max: 50, Curve: xchange.CurveLinear},
	}}
	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then it lands halfway up the GP-200's percent gain knob
	if got := encoded.Spec.AmpParams["Gain"]; got != float32(50) {
		t.Fatalf("amp Gain = %v, want 50 (half of 0..100)", got)
	}
}

func TestEncodeRefusesAPlanForAnotherDevice(t *testing.T) {
	// given a plan made for the Mooer
	report := plan.Report{Target: "ge200"}

	// then the GP-200 encoder refuses it rather than guessing
	if _, err := Encode(neutralTone(), report); err == nil {
		t.Fatal("expected an error for a plan targeting another device")
	}
}

// neutralTone is a serial Gigboard tone in the neutral form.
func neutralTone() xchange.Preset {
	return xchange.Preset{
		Name:   "Tone",
		Source: "gigboard",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "82 Lead 800 100W", Role: xchange.RoleAmp, Enabled: true,
					Params: []xchange.Param{{
						Name: "Gain", Canonical: "gain", Unit: xchange.UnitPercent, Value: 70,
						Raw: xchange.RawValue{Value: 70, Min: 0, Max: 100, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "cab", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "4x12 Green 25W", Role: xchange.RoleCab, Enabled: true,
				}},
				{ID: "fx", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Green JRC-OD", Role: xchange.RoleFX, Enabled: true,
					Params: []xchange.Param{{
						Name: "Drive", Canonical: "gain", Unit: xchange.UnitPercent, Value: 40,
						Raw: xchange.RawValue{Value: 40, Min: 0, Max: 100, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "cab"},
				{From: "cab", To: "fx"},
				{From: "fx", To: "out"},
			},
		},
	}
}

// delayDraft is what the sketch writes for a device whose own catalog it used:
// the amp it picked, and a delay whose time and repeat level were measured.
func delayDraft() xchange.Preset {
	return xchange.Preset{
		Version: xchange.CurrentVersion,
		Name:    "Draft",
		Source:  xchange.SourceSketch,
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "UK 800", Role: xchange.RoleAmp, Enabled: true,
				}},
				{ID: "delay", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Tape", Role: xchange.RoleFX, Enabled: true,
					Params: []xchange.Param{
						{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 380,
							Raw: xchange.RawValue{Value: 380, Min: 380, Max: 380, Curve: xchange.CurveLinear}},
						{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitDecibel, Value: -6,
							Raw: xchange.RawValue{Value: -6, Min: -6, Max: -6, Curve: xchange.CurveLinear}},
					},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "delay"},
				{From: "delay", To: "out"},
			},
		},
	}
}

func slotOf(t *testing.T, module string) int {
	t.Helper()
	for i, m := range device.SlotModules() {
		if m == module {
			return i
		}
	}
	t.Fatalf("the GP-200 has no %s block", module)
	return 0
}

func defNamed(t *testing.T, code uint32, canonical string) device.ParamDef {
	t.Helper()
	for _, def := range device.Params(code) {
		if cookbook.Canonical(def.Name) == canonical {
			return def
		}
	}
	t.Fatalf("effect %q has no %q knob", device.EffectName(code), canonical)
	return device.ParamDef{}
}

func contains(values []string, want string) bool {
	for _, v := range values {
		if v == want {
			return true
		}
	}
	return false
}

func containsText(values []string, want string) bool {
	for _, v := range values {
		if strings.Contains(v, want) {
			return true
		}
	}
	return false
}

// The GP-200 delay's time knob is in milliseconds and its feedback is a
// percentage, so a measured time lands as it is and a measured level becomes the
// fraction it describes. A chooser can ask the same question the writer answers.
func TestAMeasuredDelayLandsOnTheGP200(t *testing.T) {
	neutral := delayDraft()

	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if len(encoded.Lost) > 0 {
		t.Fatalf("nothing should be lost: %v", encoded.Lost)
	}

	preset, rejected, err := device.BuildPreset(encoded.Spec)
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	if len(rejected) > 0 {
		t.Fatalf("rejected params: %v", rejected)
	}
	delay := preset.Blocks[slotOf(t, "DLY")]
	time := defNamed(t, delay.EffectID, "time")
	if got := delay.Params[time.Index]; got != 380 {
		t.Fatalf("Time = %v, want the measured 380 ms", got)
	}
	feedback := defNamed(t, delay.EffectID, "feedback")
	if got := delay.Params[feedback.Index]; got < 49 || got > 51 {
		t.Fatalf("Feedback = %v, want about 50: minus 6 dB per repeat returns half the signal", got)
	}
}

func TestTheGP200AnswersWhatItsModelsTake(t *testing.T) {
	time := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 380,
		Raw: xchange.RawValue{Value: 380, Min: 380, Max: 380, Curve: xchange.CurveLinear}}
	pitch := xchange.Param{Name: "Pitch", Canonical: "pitch", Unit: xchange.UnitHertz, Value: 440,
		Raw: xchange.RawValue{Value: 440, Min: 440, Max: 440, Curve: xchange.CurveLinear}}

	if !Carries("Tape", time) {
		t.Fatal("the GP-200 Tape delay's time knob is in milliseconds, so it carries 380 ms")
	}
	if Carries("Tape", pitch) {
		t.Fatal("no GP-200 delay has a pitch knob")
	}
}

// TestAKnobThatCannotReachSaysSo: a value outside the range a knob offers is not
// the same news as a knob that does not exist, and the report should read which.
func TestAKnobThatCannotReachSaysSo(t *testing.T) {
	neutral := delayDraft()
	neutral.Graph.Nodes[2].Block = &xchange.Block{
		Model: "A-Chorus", Role: xchange.RoleFX, Enabled: true,
		Params: []xchange.Param{{Name: "Rate", Canonical: "rate", Unit: xchange.UnitHertz, Value: 0,
			Raw: xchange.RawValue{Value: 0, Min: 0, Max: 0, Curve: xchange.CurveLinear}}},
	}

	report, err := plan.Build(neutral, "gp200", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	if !containsText(encoded.Lost, "its Rate knob takes") {
		t.Fatalf("lost = %v, want the knob's own reason", encoded.Lost)
	}
}
