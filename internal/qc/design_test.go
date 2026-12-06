package qc

import (
	"math"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestBuildPresetLaysOutASerialChain(t *testing.T) {
	cat := mustCatalog(t)
	preset, err := BuildPreset(cat, DesignSpec{
		Name:   "JCM800 Rhythm",
		Author: "test",
		Blocks: []BlockSpec{
			{Model: "Ibanez TS808", Params: map[string]float64{"OVERDRIVE": 5}},
			{Model: "JCM800", Params: map[string]float64{"GAIN": 5, "OUTPUT": 0}},
			{Model: "Mesa Rectifier", Params: map[string]float64{}},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}

	wantEq(t, "chains", len(preset.Chains), 1)
	chain := preset.Chains[0]
	wantEq(t, "in port", chain.GetInPortid(), InputInput1)
	wantEq(t, "out port", chain.GetOutPortid(), OutputMultiple)
	wantEq(t, "models", len(chain.Models), 3)
	// TS808 = drive id 5, JCM800 = amp id 1001; the cab resolves to category 12.
	wantEq(t, "block 0 hash", chain.Models[0].GetHash(), uint32(5))
	wantEq(t, "block 1 hash", chain.Models[1].GetHash(), uint32(1001))
	if got := chain.Models[2].GetHash(); got < 12000 || got >= 13000 {
		t.Fatalf("block 2 hash = %d, want a guitar cab (12xxx)", got)
	}
	wantEq(t, "output control count", len(chain.OutputControl), 1)
	wantEq(t, "output control hash", chain.OutputControl[0].GetHash(), uint32(laneOutputHash))
}

func TestBuildPresetLaysOutMultipleLanes(t *testing.T) {
	cat := mustCatalog(t)
	preset, err := BuildPreset(cat, DesignSpec{
		Name:   "Dual Amp",
		Blocks: []BlockSpec{{Model: "JCM800"}},
		Lanes:  []LaneSpec{{Blocks: []BlockSpec{{Model: "Mesa Rectifier"}}}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}

	wantEq(t, "chains", len(preset.Chains), 2)

	row0 := preset.Chains[0]
	wantEq(t, "row 0", row0.GetRow(), uint32(0))
	wantEq(t, "row 0 in port", row0.GetInPortid(), InputInput1)
	wantEq(t, "row 0 out port", row0.GetOutPortid(), OutputMultiple)
	wantEq(t, "row 0 models", len(row0.Models), 1)
	wantEq(t, "row 0 hash", row0.Models[0].GetHash(), uint32(1001))

	row1 := preset.Chains[1]
	wantEq(t, "row 1", row1.GetRow(), uint32(1))
	wantEq(t, "row 1 in port", row1.GetInPortid(), InputInput1)
	wantEq(t, "row 1 out port", row1.GetOutPortid(), OutputMultiple)
	wantEq(t, "row 1 models", len(row1.Models), 1)
	if got := row1.Models[0].GetHash(); got < 12000 || got >= 13000 {
		t.Fatalf("row 1 hash = %d, want a guitar cab (12xxx)", got)
	}
}

func TestBuildPresetLanesOnlyTakeRowZero(t *testing.T) {
	cat := mustCatalog(t)
	preset, err := BuildPreset(cat, DesignSpec{
		Name: "Two Lanes",
		Lanes: []LaneSpec{
			{Blocks: []BlockSpec{{Model: "JCM800"}}},
			{Blocks: []BlockSpec{{Model: "Mesa Rectifier"}}},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	wantEq(t, "chains", len(preset.Chains), 2)
	wantEq(t, "row 0", preset.Chains[0].GetRow(), uint32(0))
	wantEq(t, "row 1", preset.Chains[1].GetRow(), uint32(1))
}

func TestBuildPresetEncodesGainLinearly(t *testing.T) {
	cat := mustCatalog(t)
	preset, err := BuildPreset(cat, DesignSpec{
		Name:   "Gain Check",
		Blocks: []BlockSpec{{Model: "JCM800", Params: map[string]float64{"GAIN": 5, "OUTPUT": 0}}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	amp := preset.Chains[0].Models[0]
	byName := map[string]float64{}
	for _, p := range amp.Params {
		byName[paramName(cat, 1001, p.GetIndex())] = float64(p.ParamValues[0].GetFloatValue())
	}
	if got := byName["GAIN"]; math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("GAIN 5 on a 0..10 knob = wire %g, want 0.5", got)
	}
	// OUTPUT 0 dB on the -60..+12 dB skew-3.8018 knob lands at wire 0.5 too.
	if got := byName["OUTPUT"]; math.Abs(got-0.5) > 1e-3 {
		t.Fatalf("OUTPUT 0 dB = wire %g, want ~0.5", got)
	}
}

func TestBuildPresetRejectsUnknownParameter(t *testing.T) {
	cat := mustCatalog(t)
	_, err := BuildPreset(cat, DesignSpec{
		Name:   "Bad",
		Blocks: []BlockSpec{{Model: "JCM800", Params: map[string]float64{"NOT A KNOB": 1}}},
	})
	if err == nil {
		t.Fatal("unknown parameter accepted, want error")
	}
}

// encoded_params is the escape hatch for a knob whose bounds nobody measured:
// the value goes onto the device's own 0..1 line, untouched by any skew.
func TestBuildPresetWritesEncodedParamsStraightToTheWire(t *testing.T) {
	cat := mustCatalog(t)
	preset, err := BuildPreset(cat, DesignSpec{
		Name:   "Encoded",
		Blocks: []BlockSpec{{Model: "JCM800", EncodedParams: map[string]float64{"GAIN": 0.25}}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}

	amp := preset.Chains[0].Models[0]
	for _, p := range amp.Params {
		if paramName(cat, 1001, p.GetIndex()) == "GAIN" {
			if got := p.ParamValues[0].GetFloatValue(); got != 0.25 {
				t.Fatalf("encoded GAIN = wire %v, want 0.25", got)
			}
			return
		}
	}
	t.Fatal("encoded GAIN did not reach the preset")
}

// The escape hatch is a 0..1 line, so a screen value there means the caller
// confused the two maps.
func TestBuildPresetRefusesAnEncodedParamOutsideTheWireLine(t *testing.T) {
	cat := mustCatalog(t)
	_, err := BuildPreset(cat, DesignSpec{
		Name:   "Encoded Out Of Range",
		Blocks: []BlockSpec{{Model: "JCM800", EncodedParams: map[string]float64{"GAIN": 5}}},
	})
	if err == nil || !strings.Contains(err.Error(), "0..1") {
		t.Fatalf("BuildPreset with an encoded value of 5 = %v, want a 0..1 complaint", err)
	}
}

func TestBuildPresetEncodesAndDecodesRoundTrip(t *testing.T) {
	cat := mustCatalog(t)
	want, err := BuildPreset(cat, DesignSpec{
		Name: "Round Trip",
		Blocks: []BlockSpec{
			{Model: "JCM800", Params: map[string]float64{"GAIN": 7, "MASTER": 6}},
			{Model: "Tape Delay (M)", Params: map[string]float64{"MIX": 35}},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	data, err := EncodePreset("QA00XXXXX", want)
	if err != nil {
		t.Fatalf("EncodePreset: %v", err)
	}
	got, err := DecodePreset("QA00XXXXX", data)
	if err != nil {
		t.Fatalf("DecodePreset: %v", err)
	}
	if !proto.Equal(got, want) {
		t.Fatalf("round trip changed the preset:\n got %v\nwant %v", got, want)
	}
}

// paramName resolves a model's parameter at a wire index, for test assertions.
func paramName(cat *Catalog, modelID int, index uint32) string {
	m, ok := cat.Model(modelID)
	if !ok || int(index) >= len(m.Params) {
		return ""
	}
	return m.Params[index].Name
}

// A list parameter is selected by its option index, so a number between two
// options names nothing and must not be truncated into a neighbouring one.
func TestEncodeValueTakesOnlyWholeOptionIndices(t *testing.T) {
	mode := ParamSpec{Name: "MODE", Min: 0, Max: 1, Steps: 2, StepNames: []string{"Chorus", "Vibrato"}}

	if _, err := encodeValue(mode, 1.5); err == nil {
		t.Fatal("encodeValue accepted 1.5 as an option index")
	}
	wire, err := encodeValue(mode, 1)
	if err != nil {
		t.Fatalf("encodeValue(index 1): %v", err)
	}
	if wire != 1 {
		t.Fatalf("encodeValue(index 1) = %v, want the last option at wire 1", wire)
	}
}

// A knob whose bounds nobody has measured cannot be converted from screen
// units; the caller is told to use the device's own 0..1 line instead.
func TestEncodeValueRefusesAnUnmeasuredKnob(t *testing.T) {
	spec := ParamSpec{Name: "MYSTERY", unmeasured: true}

	_, err := encodeValue(spec, 3)
	if err == nil || !strings.Contains(err.Error(), "encoded_params") {
		t.Fatalf("encodeValue on an unmeasured knob = %v, want a pointer to encoded_params", err)
	}
}
