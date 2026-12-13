package mooer

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	device "github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

func TestEncodeKeepsTheMooerBlocksAndKnobs(t *testing.T) {
	// given a Mooer preset with an amp dialled in, a cab and a delay at 420 ms
	model := device.Default()
	p := device.New()
	p.Name = "Round Trip"
	device.SetModule(&p, "amp", 3, true)
	p.Amp.Gain, p.Amp.Treble = 70, 33
	device.SetModule(&p, "cab", 2, true)
	device.SetModule(&p, "delay", 1, true)
	p.Delay.TimeMS, p.Delay.Feedback = 420, 55
	neutral, err := Decode(model, p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// when it is planned and encoded back
	encoded, err := roundTrip(model, neutral)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the modules and the knobs come back
	if len(encoded.Spec.FX) != 1 || encoded.Spec.FX[0].Type != model.EffectName("delay", 1) {
		t.Fatalf("effects = %+v, want the delay", encoded.Spec.FX)
	}
	preset := build(t, model, encoded)
	if preset.Amp.Gain != 70 || preset.Amp.Treble != 33 {
		t.Fatalf("amp gain/treble = %d/%d, want 70/33", preset.Amp.Gain, preset.Amp.Treble)
	}
	if preset.Delay.TimeMS != 420 || preset.Delay.Feedback != 55 {
		t.Fatalf("delay = %d ms / feedback %d, want 420 / 55", preset.Delay.TimeMS, preset.Delay.Feedback)
	}
}

func TestEncodeSurvivesTheDeviceFile(t *testing.T) {
	// given an encoded tone
	model := device.Default()
	neutral, err := Decode(model, dialledPreset())
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	encoded, err := roundTrip(model, neutral)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// when it is written as the device's own .mo and read back
	path := filepath.Join(t.TempDir(), "encoded.mo")
	if err := device.WriteMOFile(model, path, build(t, model, encoded)); err != nil {
		t.Fatalf("WriteMOFile: %v", err)
	}
	detection, err := device.DetectMOFile(path)
	if err != nil {
		t.Fatalf("DetectMOFile: %v", err)
	}
	back, err := device.ReadMOFile(detection.Model, path)
	if err != nil {
		t.Fatalf("ReadMOFile: %v", err)
	}

	// then the amp and its knobs are the ones that were encoded
	if back.Name != "Encoded" || back.Amp.Gain != 70 {
		t.Fatalf("read back %q gain %d, want Encoded / 70", back.Name, back.Amp.Gain)
	}
}

// TestACabKnobTheDeviceKeepsItselfIsNamed: the GE100 Pro's cab block has no mic,
// centre, distance or tube - it carries LOW CUT, HIGH CUT and ROOM instead - so a
// mic read off another Mooer is named in the report. It used to refuse the whole
// preset, which made a GE100 Pro preset impossible to write back.
func TestACabKnobTheDeviceKeepsItselfIsNamed(t *testing.T) {
	ge200 := device.Default()
	p := device.New()
	p.Name = "Cab"
	device.SetModule(&p, "amp", 3, true)
	device.SetModule(&p, "cab", 2, true)
	p.Cab.Center = 55
	neutral, err := Decode(ge200, p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	ge100, ok := device.ModelByName("ge100pro")
	if !ok {
		t.Fatal("the GE100 Pro should be in the model list")
	}

	encoded, err := roundTrip(ge100, neutral)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	if encoded.Spec.Cab == "" {
		t.Fatal("the cab should be placed")
	}
	if len(encoded.Spec.CabParams) != 0 {
		t.Fatalf("cab params = %v, want none: that cab has no mic knob", encoded.Spec.CabParams)
	}
	if !strings.Contains(strings.Join(encoded.Lost, "\n"), ": center = 55") {
		t.Fatalf("lost = %v, want the mic knob named as staying behind", encoded.Lost)
	}
}

func TestEncodeRefusesASecondAmp(t *testing.T) {
	// given a neutral preset whose chain carries two amps
	model := device.Default()
	c, last := xchange.NewChain()
	last = c.Block(last, xchange.Block{Model: model.AmpName(3), Role: xchange.RoleAmp, Enabled: true})
	last = c.Block(last, xchange.Block{Model: model.AmpName(5), Role: xchange.RoleAmp, Enabled: true})
	neutral := xchange.Preset{Name: "Two Amps", Source: model.Name, Graph: c.Graph(last)}
	report, err := plan.Build(neutral, model.Name, ingredients.Lookup)
	if err != nil {
		t.Fatalf("plan.Build: %v", err)
	}

	// when it is encoded
	encoded, err := Encode(model, neutral, report)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the second amp is reported, not silently overwritten
	if !containsText(encoded.Lost, "has one amp") {
		t.Fatalf("lost = %v, want the second amp named", encoded.Lost)
	}
}

func TestEncodeRefusesAPlanForAnotherDevice(t *testing.T) {
	// given a plan made for the GP-200
	model := device.Default()
	neutral, err := Decode(model, dialledPreset())
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	report := plan.Report{Target: "gp200"}

	// then the Mooer encoder refuses it rather than guessing
	if _, err := Encode(model, neutral, report); err == nil {
		t.Fatal("expected an error for a plan targeting another device")
	}
}

// dialledPreset is a Mooer tone with an amp, a cab and an overdrive, as the
// device stores it.
func dialledPreset() device.Preset {
	p := device.New()
	p.Name = "Encoded"
	device.SetModule(&p, "amp", 3, true)
	p.Amp.Gain = 70
	device.SetModule(&p, "cab", 0, true)
	device.SetModule(&p, "od", 2, true)
	return p
}

// roundTrip plans the neutral preset for the model and encodes it.
func roundTrip(model device.Model, neutral xchange.Preset) (Encoded, error) {
	report, err := plan.Build(neutral, model.Name, ingredients.Lookup)
	if err != nil {
		return Encoded{}, err
	}
	return Encode(model, neutral, report)
}

// build resolves an encoded spec into the preset the device file carries.
func build(t *testing.T, model device.Model, encoded Encoded) device.Preset {
	t.Helper()
	preset, err := model.BuildPreset(encoded.Spec)
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	return preset
}

func containsText(values []string, want string) bool {
	for _, v := range values {
		if strings.Contains(v, want) {
			return true
		}
	}
	return false
}

// The Mooer's delay has a time knob in milliseconds and percentage knobs for the
// level and the repeats, so a measured time lands as it is and a measured level
// is the fraction the percentage means. A chooser can ask the same question.
func TestTheMooerAnswersWhatItsModulesTake(t *testing.T) {
	model, ok := device.ModelByName("GE150")
	if !ok {
		t.Fatal("GE150 missing")
	}
	time := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320,
		Raw: xchange.RawValue{Value: 320, Min: 320, Max: 320, Curve: xchange.CurveLinear}}
	level := xchange.Param{Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitDecibel, Value: -6,
		Raw: xchange.RawValue{Value: -6, Min: -6, Max: -6, Curve: xchange.CurveLinear}}
	rate := xchange.Param{Name: "Rate", Canonical: "rate", Unit: xchange.UnitHertz, Value: 5,
		Raw: xchange.RawValue{Value: 5, Min: 5, Max: 5, Curve: xchange.CurveLinear}}

	if !Carries(model, "DIGITAL", time) {
		t.Fatal("the Mooer's delay time knob is in milliseconds, so it carries 320 ms")
	}
	if !Carries(model, "DIGITAL", level) {
		t.Fatal("the delay's feedback is a percentage, which is what a level in dB describes")
	}
	if Carries(model, "DIGITAL", rate) {
		t.Fatal("no Mooer delay has a rate knob in hertz")
	}
}

// TestAnAmountIsWrittenAsTheNearestWholeStep: the Mooer counts every amount in
// whole percent steps, so a value a plan computed between steps - a feedback of
// 50.6 % - is written as the nearest step the device plays. It used to be
// truncated in silence (50 here), and the GE100 Pro refused it outright.
func TestAnAmountIsWrittenAsTheNearestWholeStep(t *testing.T) {
	model := device.Default()
	p := device.New()
	p.Name = "Step"
	device.SetModule(&p, "amp", 0, true)
	device.SetModule(&p, "delay", 1, true)
	p.Delay.Feedback = 50
	neutral, err := Decode(model, p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	setNeutralPercent(t, &neutral, "feedback", 50.6)

	encoded, err := roundTrip(model, neutral)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	preset := build(t, model, encoded)
	if preset.Delay.Feedback != 51 {
		t.Fatalf("feedback = %d, want the nearest whole step 51", preset.Delay.Feedback)
	}
}

// setNeutralPercent sets one canonical knob of a neutral preset to a value.
func setNeutralPercent(t *testing.T, p *xchange.Preset, canonical string, value float64) {
	t.Helper()
	for i := range p.Graph.Nodes {
		block := p.Graph.Nodes[i].Block
		if block == nil {
			continue
		}
		for j := range block.Params {
			if block.Params[j].Canonical == canonical {
				block.Params[j].Value = value
				return
			}
		}
	}
	t.Fatalf("no block carries the %q knob", canonical)
}

// A knob that exists but measures the value in another unit must be named: the
// Mooer's delay Time counts milliseconds, and a time handed over in seconds used
// to read as "no knob there takes it".
func TestAnUnplacedKnobNamesTheFieldThatMeasuresItDifferently(t *testing.T) {
	model := device.Default()
	p := device.New()
	p.Name = "Seconds"
	device.SetModule(&p, "amp", 3, true)
	device.SetModule(&p, "delay", 1, true)
	p.Delay.TimeMS = 420
	neutral, err := Decode(model, p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	setNeutralUnit(t, &neutral, "time", xchange.UnitSecond, 0.42)

	encoded, err := roundTrip(model, neutral)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	if !containsText(encoded.Lost, "its Time knob is milliseconds, not seconds") {
		t.Fatalf("lost = %v, want the delay's Time knob named", encoded.Lost)
	}
}

// setNeutralUnit changes one knob's unit and value, which is what a value
// measured in another unit looks like when it arrives from another device.
func setNeutralUnit(t *testing.T, p *xchange.Preset, canonical string, unit xchange.Unit, value float64) {
	t.Helper()
	for i := range p.Graph.Nodes {
		block := p.Graph.Nodes[i].Block
		if block == nil {
			continue
		}
		for j := range block.Params {
			if block.Params[j].Canonical == canonical {
				block.Params[j].Unit = unit
				block.Params[j].Value = value
				return
			}
		}
	}
	t.Fatalf("no block carries the %q knob", canonical)
}
