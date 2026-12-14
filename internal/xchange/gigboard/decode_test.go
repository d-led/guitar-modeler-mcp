package gigboard

import (
	"math"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestDecodeSerialRigBecomesOnePath(t *testing.T) {
	// given a serial rig: amp → cab → tape echo
	preset := decodeRig(t, rig.Spec{
		Name:  "Neutral Serial",
		Tempo: 110,
		Blocks: []rig.Block{
			ampBlock("65 Black SR"),
			cabBlock("1x12 Black Panel Lux"),
			{Type: "Tape Echo", Enabled: true, Params: map[string]any{"Delay": 420.0}},
		},
	})

	// then the blocks keep their order and their models
	if got := models(preset); !equal(got, []string{"65 Black SR", "1x12 Black Panel Lux", "Tape Echo"}) {
		t.Fatalf("models = %v", got)
	}
	if preset.TempoBPM != 110 {
		t.Fatalf("tempo = %g, want 110", preset.TempoBPM)
	}
	if hasKind(preset, xchange.KindSplit) || hasKind(preset, xchange.KindMix) {
		t.Fatal("a serial rig must not decode to a split/mix graph")
	}

	// and the delay time is a physical value, not a bare number
	delay := paramOfBlock(t, preset, "Tape Echo", "time")
	if delay.Unit != xchange.UnitMillisecond || delay.Value != 420 {
		t.Fatalf("delay = %g %s, want 420 ms", delay.Value, delay.Unit)
	}
}

func TestABassAmpReadsAsABassAmp(t *testing.T) {
	// given a rig whose amp is the catalog's bass SVT model
	preset := decodeRig(t, rig.Spec{
		Name:   "Low",
		Blocks: []rig.Block{ampBlock("69 Blue Line Bass"), cabBlock("4x10 Tweed Bass")},
	})

	// then the block is a bass amp, and a guitar amp beside it is not
	if got := roleOfBlock(t, preset, "69 Blue Line Bass"); got != xchange.RoleBassAmp {
		t.Fatalf("role = %q, want a bass amp", got)
	}
	guitar := decodeRig(t, rig.Spec{
		Name:   "High",
		Blocks: []rig.Block{ampBlock("65 Black SR"), cabBlock("4x10 Tweed Bass")},
	})
	if got := roleOfBlock(t, guitar, "65 Black SR"); got != xchange.RoleAmp {
		t.Fatalf("role = %q, want a guitar amp", got)
	}
}

func TestDecodeTwoPathRigKeepsTheBranches(t *testing.T) {
	// given an SPS-1 rig: shared amp/cab, then two parallel paths
	preset := decodeRig(t, rig.Spec{
		Name:       "Two Path",
		Routing:    rig.RoutingSPS,
		Prefix:     []rig.Block{ampBlock("82 Lead 800 100W"), cabBlock("4x12 Green 25W")},
		PathA:      []rig.Block{{Type: "Tape Echo", Enabled: true}},
		PathB:      []rig.Block{{Type: "Eleven Reverb", Enabled: true}},
		Para1Level: ptr(-8), Para1Pan: ptr(-100), ParaDelay: ptr(12),
		Para2Level: ptr(-6), Para2Pan: ptr(100),
	})

	// then the split and the mix are in the graph, with a lane per branch
	if !hasKind(preset, xchange.KindSplit) || !hasKind(preset, xchange.KindMix) {
		t.Fatal("a two-path rig must decode to a split and a mix")
	}
	if got := lanes(preset); !equal(got, []string{"A", "B"}) {
		t.Fatalf("lanes = %v, want A and B", got)
	}

	// and the mixer's dB levels became branch gains with the pans carried over
	mixes := branchMixes(preset)
	if len(mixes) != 2 {
		t.Fatalf("branch mixes = %d, want 2", len(mixes))
	}
	if got, want := mixes[0].Level, math.Pow(10, -8.0/20); math.Abs(got-want) > 1e-9 {
		t.Fatalf("branch A level = %g, want %g", got, want)
	}
	if mixes[0].Pan != -1 || mixes[0].DelayMS != 12 {
		t.Fatalf("branch A mix = %+v, want pan -1 and 12 ms", mixes[0])
	}
	if mixes[1].Pan != 1 {
		t.Fatalf("branch B pan = %g, want 1", mixes[1].Pan)
	}
}

func TestDecodePS1UsesItsOwnSectionLayout(t *testing.T) {
	// given a PS-1 rig: 3 slots of path A, 5 of path B, the rest shared
	preset := decodeRig(t, rig.Spec{
		Name:    "Input Split",
		Routing: rig.RoutingPS,
		PathA:   []rig.Block{ampBlock("65 Black SR"), cabBlock("1x12 Black Panel Lux"), {Type: "Tape Echo", Enabled: true}},
		PathB: []rig.Block{
			{Type: "Eleven Reverb", Enabled: true},
			{Type: "BBD Delay", Enabled: true},
		},
		Suffix: []rig.Block{{Type: "AIR Reverb", Enabled: true}},
	})

	// then both branches exist and the suffix plays after the merge
	if !hasKind(preset, xchange.KindSplit) {
		t.Fatal("PS-1 must split at the input")
	}
	if got := models(preset); !equal(got, []string{
		"65 Black SR", "1x12 Black Panel Lux", "Tape Echo",
		"Eleven Reverb", "BBD Delay", "AIR Reverb",
	}) {
		t.Fatalf("models = %v", got)
	}
}

func TestDecodeFallsBackToSerialWhenOnePathIsEmpty(t *testing.T) {
	// given an SPS-1 rig with nothing in path B
	preset := decodeRig(t, rig.Spec{
		Name:    "One Sided",
		Routing: rig.RoutingSPS,
		Prefix:  []rig.Block{ampBlock("65 Black SR"), cabBlock("1x12 Black Panel Lux")},
		PathA:   []rig.Block{{Type: "Tape Echo", Enabled: true}},
	})

	// then the chain is serial: a one-branch split is not a routing the IR allows
	if hasKind(preset, xchange.KindSplit) {
		t.Fatal("a single populated path must decode as a serial chain")
	}
	if got := models(preset); !equal(got, []string{"65 Black SR", "1x12 Black Panel Lux", "Tape Echo"}) {
		t.Fatalf("models = %v", got)
	}
}

func decodeRig(t *testing.T, spec rig.Spec) xchange.Preset {
	t.Helper()
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	file, err := builder.Build(spec)
	if err != nil {
		t.Fatalf("Build(%q): %v", spec.Name, err)
	}
	summary, err := rig.Describe(file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	preset, err := Decode(summary)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	return preset
}

// TestASecondCopyOfAModelKeepsItsKnobs: the rig names the second block after its
// model and the slot it sits in ("AIR Delay 2"). Reading that name as a model of
// its own found no knob row, so a second delay came back with none of its values
// while the file held them.
func TestASecondCopyOfAModelKeepsItsKnobs(t *testing.T) {
	preset := decodeRig(t, rig.Spec{
		Name: "Two delays",
		Blocks: []rig.Block{
			ampBlock("65 Black SR"),
			cabBlock("1x12 Black Panel Lux"),
			{Type: "AIR Delay", Enabled: true, Params: map[string]any{"Delay": 120.0}},
			{Type: "AIR Delay", Enabled: true, Params: map[string]any{"Delay": 375.0}},
		},
	})

	var times []float64
	var models []string
	for _, block := range preset.Blocks() {
		if block.Role != xchange.RoleFX {
			continue
		}
		models = append(models, block.Model)
		times = append(times, knobValue(t, block, "time"))
	}
	if !equal(models, []string{"AIR Delay", "AIR Delay"}) {
		t.Fatalf("fx models = %v, want both blocks read as the model they load", models)
	}
	if len(times) != 2 || times[0] != 120 || times[1] != 375 {
		t.Fatalf("delay times = %v, want 120 and 375", times)
	}
}

// paramOf is one canonical knob of a block.
func knobValue(t *testing.T, block xchange.Block, canonical string) float64 {
	t.Helper()
	for _, param := range block.Params {
		if param.Canonical == canonical {
			return param.Value
		}
	}
	t.Fatalf("%s sets no %s knob: %+v", block.Model, canonical, block.Params)
	return 0
}

func ampBlock(model string) rig.Block {
	return rig.Block{Type: "Amp", Enabled: true, Params: map[string]any{"Type": model}}
}

func cabBlock(model string) rig.Block {
	return rig.Block{Type: "Cab", Enabled: true, Params: map[string]any{"CabType": model}}
}

func ptr(v float64) *float64 { return &v }

// models lists the block models in the order the graph plays them.
func roleOfBlock(t *testing.T, p xchange.Preset, model string) xchange.Role {
	t.Helper()
	for _, n := range p.Graph.Nodes {
		if n.Block != nil && n.Block.Model == model {
			return n.Block.Role
		}
	}
	t.Fatalf("no block for %q", model)
	return ""
}

func models(p xchange.Preset) []string {
	var out []string
	for _, n := range p.Graph.Nodes {
		if n.Kind == xchange.KindBlock && n.Block != nil {
			out = append(out, n.Block.Model)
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

func lanes(p xchange.Preset) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range p.Graph.Nodes {
		if n.Lane != "" && !seen[n.Lane] {
			seen[n.Lane] = true
			out = append(out, n.Lane)
		}
	}
	return out
}

func branchMixes(p xchange.Preset) []*xchange.Mix {
	var out []*xchange.Mix
	for _, e := range p.Graph.Edges {
		if e.Mix != nil {
			out = append(out, e.Mix)
		}
	}
	return out
}

func paramOfBlock(t *testing.T, p xchange.Preset, model, canonical string) xchange.Param {
	t.Helper()
	for _, n := range p.Graph.Nodes {
		if n.Block == nil || n.Block.Model != model {
			continue
		}
		for _, param := range n.Block.Params {
			if param.Canonical == canonical {
				return param
			}
		}
		t.Fatalf("block %q has no %q parameter: %+v", model, canonical, n.Block.Params)
	}
	t.Fatalf("block %q has no %q parameter", model, canonical)
	return xchange.Param{}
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

// TestDecodedBlocksKeepTheHardwareTheyStandFor: the neutral preset is the form
// every device can be written from, and its contract is that each block keeps the
// model it came from *and* the hardware that model stands for. A rig read as
// 65 Black SR alone cannot be offered the Super Reverb it models.
func TestDecodedBlocksKeepTheHardwareTheyStandFor(t *testing.T) {
	preset := decodeRig(t, rig.Spec{
		Name: "Hardware",
		Blocks: []rig.Block{
			ampBlock("65 Black SR"),
			cabBlock("1x12 Black Panel Lux"),
			{Type: "Green JRC-OD", Enabled: true},
		},
	})

	for _, tc := range []struct{ model, want string }{
		{"65 Black SR", "Fender Super Reverb Blackface Combo"},
		{"1x12 Black Panel Lux", "Fender 64 Blackface Delux Reverb"},
		{"Green JRC-OD", "Ibanez TS-808 Tube Screamer"},
	} {
		if got := basedOnOfBlock(t, preset, tc.model); got != tc.want {
			t.Errorf("%s stands for %q, want the catalog's %q", tc.model, got, tc.want)
		}
	}
}

// basedOnOfBlock is the hardware text a decoded block carries.
func basedOnOfBlock(t *testing.T, preset xchange.Preset, model string) string {
	t.Helper()
	for _, node := range preset.Graph.Nodes {
		if node.Block != nil && node.Block.Model == model {
			return node.Block.BasedOn
		}
	}
	t.Fatalf("no block %q in %v", model, models(preset))
	return ""
}
