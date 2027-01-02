package thr

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

func TestEncodeKeepsTheTHRBlocksAndKnobs(t *testing.T) {
	// given a THR tone: amp with gain 70, cab, an echo at 350 ms
	d := device.Default()
	source := device.NewSpec()
	source.Name = "Round Trip"
	source.Amp = d.Amps[0].Name
	source.Cab = d.Cabs[0].Name
	source.Echo = d.Echo[0].Name
	source.EchoParams.Time = 350
	source.AmpParams.Gain = 70

	neutral, err := Decode(source)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	report, err := plan.Build(neutral, "thr", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded back
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the blocks and the same-unit knobs come back
	if encoded.Spec.Amp != source.Amp || encoded.Spec.Cab != source.Cab || encoded.Spec.Echo != source.Echo {
		t.Fatalf("spec = %+v, want amp/cab/echo %q/%q/%q", encoded.Spec, source.Amp, source.Cab, source.Echo)
	}
	if encoded.Spec.AmpParams.Gain != 70 {
		t.Fatalf("gain = %d, want 70", encoded.Spec.AmpParams.Gain)
	}
	if encoded.Spec.EchoParams.Time != 350 {
		t.Fatalf("echo time = %d, want 350 ms", encoded.Spec.EchoParams.Time)
	}
}

// The THR labels a compressor's amount Sustain and a modulation's speed Speed,
// while the neutral form calls them gain and rate. A THR tone must therefore
// keep both through a decode and an encode, or its knobs come back at noon.
func TestATHRToneKeepsItsCompressorSustainAndModulationSpeed(t *testing.T) {
	// given a THR tone with the compressor at 35 and a chorus at 30
	d := device.Default()
	source := device.NewSpec()
	source.Name = "Sustained Chorus"
	source.Amp = d.Amps[0].Name
	source.Compressor = true
	source.CompParams = device.CompressorParams{Sustain: 35, Level: 75}
	source.Mod = "CHORUS"
	source.ModParams = device.ModParams{Speed: 30, Depth: 40, Mix: 50}

	// when it goes through the neutral form and back
	neutral, err := Decode(source)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	report, err := plan.Build(neutral, "thr", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then both knobs are the ones the tone had
	if encoded.Spec.CompParams.Sustain != 35 {
		t.Errorf("compressor sustain = %d, want 35", encoded.Spec.CompParams.Sustain)
	}
	if encoded.Spec.ModParams.Speed != 30 {
		t.Errorf("modulation speed = %d, want 30", encoded.Spec.ModParams.Speed)
	}
}

func TestEncodedTHRSpecRoundTripsThroughTheDeviceFile(t *testing.T) {
	// given an encoded THR tone
	d := device.Default()
	neutral, err := Decode(device.Spec{
		Name: "File Trip", Amp: d.Amps[0].Name, Cab: d.Cabs[0].Name, Echo: d.Echo[0].Name,
	})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	report, err := plan.Build(neutral, "thr", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the spec marshals and reads back as the same amp
	written, err := device.UnmarshalThrl6p(device.MarshalThrl6p(encoded.Spec))
	if err != nil {
		t.Fatalf("round trip: %v", err)
	}
	if written.Amp != d.Amps[0].Name {
		t.Fatalf("written amp = %q, want %q", written.Amp, d.Amps[0].Name)
	}
}

func TestEncodeRefusesASecondEffectInOneFamily(t *testing.T) {
	// given a tone with two echo blocks, which the THR's one ECHO knob cannot hold
	d := device.Default()
	neutral, err := Decode(device.Spec{
		Name: "Two Echos", Amp: d.Amps[0].Name, Cab: d.Cabs[0].Name, Echo: d.Echo[0].Name,
	})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	neutral.Graph.Nodes = append(neutral.Graph.Nodes, xchange.Node{
		ID: "echo2", Kind: xchange.KindBlock, Block: &xchange.Block{
			Model: d.Echo[len(d.Echo)-1].Name, Role: xchange.RoleFX, Enabled: true,
		},
	})
	neutral.Graph.Edges = append(neutral.Graph.Edges,
		xchange.Edge{From: "echo2", To: neutral.Graph.Output},
	)
	for i := range neutral.Graph.Edges {
		if neutral.Graph.Edges[i].To == neutral.Graph.Output && neutral.Graph.Edges[i].From != "echo2" {
			neutral.Graph.Edges[i].To = "echo2"
			break
		}
	}

	report, err := plan.Build(neutral, "thr", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the extra echo is reported, not silently overwritten
	if !containsText(encoded.Lost, "echo block is taken") {
		t.Fatalf("lost = %v, want the second echo named", encoded.Lost)
	}
}

func TestEncodeRefusesAPlanForAnotherDevice(t *testing.T) {
	if _, err := Encode(neutralGigboard(), plan.Report{Target: "gp200"}); err == nil {
		t.Fatal("expected an error for a plan targeting another device")
	}
}

func TestEncodeTurnsAUnitlessKnobIntoItsDialPosition(t *testing.T) {
	// given a THR tone whose gain sits 25 on a 0..50 unitless scale
	d := device.Default()
	neutral, err := Decode(device.Spec{Name: "Dial", Amp: d.Amps[0].Name, Cab: d.Cabs[0].Name})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	amp := ampBlockOf(t, &neutral)
	amp.Params = replaceParam(amp.Params, xchange.Param{
		Name: "Gain", Canonical: "gain", Unit: xchange.UnitRaw, Value: 25,
		Raw: xchange.RawValue{Value: 25, Min: 0, Max: 50, Curve: xchange.CurveLinear},
	})
	report, err := plan.Build(neutral, "thr", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then it lands halfway up the THR's percent gain knob
	if encoded.Spec.AmpParams.Gain != 50 {
		t.Fatalf("gain = %d, want 50", encoded.Spec.AmpParams.Gain)
	}
}

// The hint that a knob exists in another unit has to be looked up on the target
// block: asked with the source's model name, the THR table found nothing and the
// report claimed the device had no such knob at all.
func TestEncodeNamesTheKnobThatMeasuresTheValueInAnotherUnit(t *testing.T) {
	// given a spring reverb whose decay arrives in seconds
	d := device.Default()
	source := device.NewSpec()
	source.Name = "Spring"
	source.Amp = d.Amps[0].Name
	source.Cab = d.Cabs[0].Name
	source.Reverb = "Spring"
	source.ReverbParams.Decay = 30
	source.ReverbParams.Mix = 20

	neutral, err := Decode(source)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	block := springBlock(t, &neutral)
	block.Params = replaceParam(block.Params, xchange.Param{
		Name: "Decay", Canonical: "decay", Unit: xchange.UnitSecond, Value: 1.5,
	})
	block.Params = replaceParam(block.Params, xchange.Param{
		Name: "Tone", Canonical: "tone", Unit: xchange.UnitHertz, Value: 6000,
	})
	report, err := plan.Build(neutral, "thr", ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the report names the spring's own knob and the unit it reads
	if !containsText(encoded.Lost, "its Reverb knob is a percentage, not seconds") {
		t.Fatalf("lost = %v, want the Reverb knob's unit named", encoded.Lost)
	}
	if !containsText(encoded.Lost, "its Tone knob is a percentage") {
		t.Fatalf("lost = %v, want the Tone knob's unit named", encoded.Lost)
	}
}

// springBlock is the reverb block itself, so a test can change one knob on it.
func springBlock(t *testing.T, p *xchange.Preset) *xchange.Block {
	t.Helper()
	for i := range p.Graph.Nodes {
		block := p.Graph.Nodes[i].Block
		if block != nil && block.Model == "Spring" {
			return block
		}
	}
	t.Fatal("no spring block in the preset")
	return nil
}

// ampBlockOf returns the amp block of a neutral preset.
func ampBlockOf(t *testing.T, p *xchange.Preset) *xchange.Block {
	t.Helper()
	for i := range p.Graph.Nodes {
		block := p.Graph.Nodes[i].Block
		if block != nil && block.Role == xchange.RoleAmp {
			return block
		}
	}
	t.Fatal("no amp block in the preset")
	return nil
}

func replaceParam(params []xchange.Param, replacement xchange.Param) []xchange.Param {
	for i := range params {
		if params[i].Canonical == replacement.Canonical {
			params[i] = replacement
			return params
		}
	}
	return append(params, replacement)
}

func neutralGigboard() xchange.Preset {
	return xchange.Preset{
		Source: "gigboard",
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{{From: "in", To: "out"}},
		},
	}
}

func containsText(values []string, want string) bool {
	for _, v := range values {
		if strings.Contains(v, want) {
			return true
		}
	}
	return false
}
