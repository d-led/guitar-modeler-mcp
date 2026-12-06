package qc

import (
	"testing"

	qdevice "github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestDecodeWalksTheGridInModelOrder(t *testing.T) {
	// given a Cortex preset built by the device backend: amp, cab, delay
	d := qdevice.Default()
	delay := d.Effects["delay"][0].Name
	preset, err := qdevice.BuildPreset(d.Catalog, qdevice.DesignSpec{
		Name: "QC Tone",
		Blocks: []qdevice.BlockSpec{
			{Model: d.Amps[0].Name, Params: map[string]float64{"GAIN": 6.5}},
			{Model: d.Cabs[0].Name},
			{Model: delay},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}

	// when it is decoded
	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the blocks keep the grid order and their roles
	roles := blockRoles(neutral)
	if len(roles) != 3 || roles[0] != xchange.RoleAmp || roles[1] != xchange.RoleCab || roles[2] != xchange.RoleFX {
		t.Fatalf("roles = %v, want amp, cab, fx", roles)
	}
	blocks := neutral.Blocks()
	if blocks[0].Model != d.Amps[0].Name {
		t.Fatalf("first block = %q, want %q", blocks[0].Model, d.Amps[0].Name)
	}

	// and the amp keeps the hardware it emulates plus real-unit knobs
	if blocks[0].BasedOn == "" {
		t.Fatal("the amp block lost its based-on hardware")
	}
	if len(blocks[0].Params) == 0 {
		t.Fatal("the amp block lost its knobs")
	}
}

func TestDecodeTurnsRowsIntoBranches(t *testing.T) {
	// given a two-row preset
	d := qdevice.Default()
	preset, err := qdevice.BuildPreset(d.Catalog, qdevice.DesignSpec{
		Name: "Two Rows",
		Lanes: []qdevice.LaneSpec{
			{Blocks: []qdevice.BlockSpec{{Model: d.Amps[0].Name}, {Model: d.Cabs[0].Name}}},
			{Blocks: []qdevice.BlockSpec{{Model: d.Amps[1].Name}, {Model: d.Cabs[0].Name}}},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}

	// when it is decoded
	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the rows are branches of a split and a mix, each with its lane hint
	if !hasKind(neutral, xchange.KindSplit) || !hasKind(neutral, xchange.KindMix) {
		t.Fatal("a two-row preset must decode to a split and a mix")
	}
	lanes := map[string]bool{}
	for _, n := range neutral.Graph.Nodes {
		if n.Lane != "" {
			lanes[n.Lane] = true
		}
	}
	if len(lanes) != 2 {
		t.Fatalf("lanes = %v, want two row hints", lanes)
	}
}

func TestDecodeRejectsAnEmptyGrid(t *testing.T) {
	// given a preset with no chains, the decoded form is a bare input → output
	neutral, err := Decode(&qdevice.BinaryPreset{Name: "Empty"})
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if len(neutral.Blocks()) != 0 {
		t.Fatalf("blocks = %v, want none", neutral.Blocks())
	}
}

func TestDecodeMarksABlockOffOnlyWhenEverySceneBypassesIt(t *testing.T) {
	// given a two-block preset whose amp is bypassed
	d := qdevice.Default()
	preset, err := qdevice.BuildPreset(d.Catalog, qdevice.DesignSpec{
		Name: "Bypass",
		Blocks: []qdevice.BlockSpec{
			{Model: d.Amps[0].Name},
			{Model: d.Cabs[0].Name},
		},
	})
	if err != nil {
		t.Fatalf("BuildPreset: %v", err)
	}
	chain := preset.Chains[0]
	buildBypass := func(scenes ...bool) []*qdevice.Bypass {
		sceneBypasses := make([]*qdevice.SceneBypass, 0, len(scenes))
		for _, bypassed := range scenes {
			sceneBypasses = append(sceneBypasses, &qdevice.SceneBypass{Bypass: bypassed})
		}
		return []*qdevice.Bypass{{
			XRow: &qdevice.Bypass_Row{Row: chain.GetRow()},
			ColBypass: []*qdevice.ColBypass{{
				XColumn:     &qdevice.ColBypass_Column{Column: chain.Models[0].GetColumn()},
				SceneBypass: sceneBypasses,
			}},
		}}
	}

	// when every scene bypasses the amp
	preset.Bypass = buildBypass(true, true)
	neutral, err := Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	// then the amp decodes as switched off
	if neutral.Blocks()[0].Enabled {
		t.Fatal("a block every scene bypasses must decode as disabled")
	}

	// and when one scene uses it, it stays enabled
	preset.Bypass = buildBypass(true, false)
	neutral, err = Decode(preset)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if !neutral.Blocks()[0].Enabled {
		t.Fatal("a block some scenes use must stay enabled")
	}
}

func blockRoles(p xchange.Preset) []xchange.Role {
	out := make([]xchange.Role, 0, len(p.Graph.Nodes))
	for _, n := range p.Graph.Nodes {
		if n.Block != nil {
			out = append(out, n.Block.Role)
		}
	}
	return out
}

func hasKind(p xchange.Preset, kind xchange.Kind) bool {
	for _, n := range p.Graph.Nodes {
		if n.Kind == kind {
			return true
		}
	}
	return false
}
