package gp200

import (
	"strings"
	"testing"

	device "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestDecodePresetKeepsEveryBlockInRoutingOrder(t *testing.T) {
	// given a preset built by the device backend: JCM800 amp, a drive in DST
	preset, rejected, err := device.BuildPreset(device.Spec{
		Name: "Neutral GP",
		Amp:  "UK 800",
		FX:   []device.FXSpec{{Slot: "dst", Type: "Green OD", Enabled: true}},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	if len(rejected) > 0 {
		t.Fatalf("unexpected rejected params: %v", rejected)
	}

	// when it is decoded
	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then every populated block is there, in the routing order, with its role
	amp := blockNamed(t, neutral, "UK 800")
	if amp.Role != xchange.RoleAmp {
		t.Fatalf("UK 800 role = %q, want amp", amp.Role)
	}
	if !strings.Contains(amp.BasedOn, "JCM800") {
		t.Fatalf("UK 800 based_on = %q, want the JCM800 it emulates", amp.BasedOn)
	}
	drive := blockNamed(t, neutral, "Green OD")
	if drive.Role != xchange.RoleFX {
		t.Fatalf("Green OD role = %q, want fx", drive.Role)
	}
	if neutral.TempoBPM != 120 {
		t.Fatalf("tempo = %g, want 120", neutral.TempoBPM)
	}
}

func TestDecodeKeepsTheDevicesKnobUnits(t *testing.T) {
	preset, _, err := device.BuildPreset(device.Spec{Name: "Neutral GP", Amp: "UK 800"})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	amp := blockNamed(t, neutral, "UK 800")

	// a 0-100 knob is a percent, not a bare number
	gain := paramNamed(t, amp, "gain")
	if gain.Unit != xchange.UnitPercent || gain.Value != gain.Raw.Value {
		t.Fatalf("gain = %g %s (raw %g), want the raw percent", gain.Value, gain.Unit, gain.Raw.Value)
	}

	// a serial preset has no split: the GP-200's fixed chain is one path
	for _, n := range neutral.Graph.Nodes {
		if n.Kind == xchange.KindSplit || n.Kind == xchange.KindMix {
			t.Fatalf("GP-200 preset decoded with a %q node", n.Kind)
		}
	}
}

func TestDecodeNamesAnAmpByTheModelItEmulates(t *testing.T) {
	// given a preset whose amp is the default INIT amp
	neutral, err := Decode(device.New())
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the amp block is resolvable by the hardware name it carries
	amp := blockNamed(t, neutral, "Tweedy")
	if !strings.Contains(amp.BasedOn, "Tweed") && !strings.Contains(amp.BasedOn, "tweed") {
		t.Fatalf("Tweedy based_on = %q, want the tweed amp it emulates", amp.BasedOn)
	}
}

func blockNamed(t *testing.T, p xchange.Preset, model string) xchange.Block {
	t.Helper()
	for _, n := range p.Graph.Nodes {
		if n.Block != nil && n.Block.Model == model {
			return *n.Block
		}
	}
	var models []string
	for _, n := range p.Graph.Nodes {
		if n.Block != nil {
			models = append(models, n.Block.Model)
		}
	}
	t.Fatalf("block %q not in the decoded preset (%v)", model, models)
	return xchange.Block{}
}

func paramNamed(t *testing.T, b xchange.Block, canonical string) xchange.Param {
	t.Helper()
	for _, p := range b.Params {
		if p.Canonical == canonical {
			return p
		}
	}
	t.Fatalf("block %q has no %q parameter", b.Model, canonical)
	return xchange.Param{}
}

// TestABassAmpReadsAsABassAmp: the GP-200's AMP module holds bass amps too, and
// a preset holding one must come back as a bass amp, or a mapped chain forgets
// what the tone is played on.
func TestABassAmpReadsAsABassAmp(t *testing.T) {
	preset, _, err := device.BuildPreset(device.Spec{Name: "Bass", Amp: "Classic Bass"})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}

	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	amp := blockNamed(t, neutral, "Classic Bass")
	if amp.Role != xchange.RoleBassAmp {
		t.Fatalf("Classic Bass role = %q, want a bass amp", amp.Role)
	}
}
