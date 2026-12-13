package chain

import (
	"fmt"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// chainOf builds the serial chain a test talks about: input, the blocks in the
// order given, output.
func chainOf(blocks ...xchange.Block) xchange.Preset {
	nodes := []xchange.Node{{ID: "in", Kind: xchange.KindInput}}
	edges := []xchange.Edge{}
	from := "in"
	for i := range blocks {
		id := fmt.Sprintf("n%d", i+1)
		nodes = append(nodes, xchange.Node{ID: id, Kind: xchange.KindBlock, Block: &blocks[i]})
		edges = append(edges, xchange.Edge{From: from, To: id})
		from = id
	}
	nodes = append(nodes, xchange.Node{ID: "out", Kind: xchange.KindOutput})
	edges = append(edges, xchange.Edge{From: from, To: "out"})
	return xchange.Preset{Graph: xchange.Graph{Input: "in", Output: "out", Nodes: nodes, Edges: edges}}
}

// rules returns the rules that spoke, so a test can say which one fired without
// pinning the wording.
func rules(findings []Finding) []string {
	out := make([]string, len(findings))
	for i, finding := range findings {
		out[i] = finding.Rule
	}
	return out
}

// TestAPlayableChainHasNothingToReport: an amp, its cab and an echo behind them
// is what every device here expects.
func TestAPlayableChainHasNothingToReport(t *testing.T) {
	preset := chainOf(
		xchange.Block{Model: "Dyn Delay", Role: xchange.RoleFX},
		xchange.Block{Model: "Amp", Role: xchange.RoleAmp},
		xchange.Block{Model: "Cab", Role: xchange.RoleCab},
		xchange.Block{Model: "Reverb", Role: xchange.RoleFX},
	)

	if findings := Validate(preset); len(findings) != 0 {
		t.Fatalf("a plain amp-cab chain is playable, got %+v", findings)
	}
}

// TestACabBeforeTheAmpIsReported: a cabinet takes an amp's output, so it cannot
// stand in front of one.
func TestACabBeforeTheAmpIsReported(t *testing.T) {
	preset := chainOf(
		xchange.Block{Model: "Cab", Role: xchange.RoleCab},
		xchange.Block{Model: "Amp", Role: xchange.RoleAmp},
	)

	findings := Validate(preset)
	if len(findings) == 0 || findings[0].Rule != "cab-after-amp" {
		t.Fatalf("a cab before the amp should be reported, got %+v", findings)
	}
	if findings[0].Block != "Cab" {
		t.Errorf("the finding should name the cab, got %q", findings[0].Block)
	}
}

// TestTwoAmpsInOneSerialChainAreReported: each amp wants the whole signal.
func TestTwoAmpsInOneSerialChainAreReported(t *testing.T) {
	preset := chainOf(
		xchange.Block{Model: "Amp A", Role: xchange.RoleAmp},
		xchange.Block{Model: "Amp B", Role: xchange.RoleAmp},
		xchange.Block{Model: "Cab", Role: xchange.RoleCab},
	)

	if got := rules(Validate(preset)); len(got) == 0 || got[0] != "one-amp" {
		t.Fatalf("two amps in one chain should be reported, got %v", got)
	}
}

// TestAChainWithNoAmpIsReported: without an amp nothing sets the level the cab
// takes.
func TestAChainWithNoAmpIsReported(t *testing.T) {
	preset := chainOf(xchange.Block{Model: "Dyn Delay", Role: xchange.RoleFX})

	if got := rules(Validate(preset)); len(got) == 0 || got[0] != "one-amp" {
		t.Fatalf("an amp-less chain should be reported, got %v", got)
	}
}

// TestTheSameModelTwiceIsReported: a device with one slot per block holds each
// model in one place.
func TestTheSameModelTwiceIsReported(t *testing.T) {
	preset := chainOf(
		xchange.Block{Model: "Amp", Role: xchange.RoleAmp},
		xchange.Block{Model: "Dyn Delay", Role: xchange.RoleFX},
		xchange.Block{Model: "Dyn Delay", Role: xchange.RoleFX},
	)

	got := rules(Check(preset, Options{FixedChain: true}))
	if len(got) != 1 || got[0] != "one-of-each" {
		t.Fatalf("the same delay twice should be reported, got %v", got)
	}
}

// TestTwoOfOneModelOnAFreeSlotDeviceIsARig: the Gigboard's eleven chain slots take
// the same model twice, so a second delay there is not a mistake and the rule that
// speaks for a fixed chain stays quiet.
func TestTwoOfOneModelOnAFreeSlotDeviceIsARig(t *testing.T) {
	preset := chainOf(
		xchange.Block{Model: "Amp", Role: xchange.RoleAmp},
		xchange.Block{Model: "Cab", Role: xchange.RoleCab},
		xchange.Block{Model: "AIR Delay", Role: xchange.RoleFX},
		xchange.Block{Model: "AIR Delay", Role: xchange.RoleFX},
	)

	if findings := Check(preset, Options{FixedChain: false}); len(findings) != 0 {
		t.Fatalf("a free-slot device can hold two delays, got %+v", findings)
	}
}

// parallelOf builds a chain that splits into the given lanes and merges them into
// the output: input, split, one lane each, mix, output.
func parallelOf(lanes ...[]xchange.Block) xchange.Preset {
	nodes := []xchange.Node{
		{ID: "in", Kind: xchange.KindInput},
		{ID: "split", Kind: xchange.KindSplit},
		{ID: "mix", Kind: xchange.KindMix},
		{ID: "out", Kind: xchange.KindOutput},
	}
	edges := []xchange.Edge{{From: "in", To: "split"}, {From: "mix", To: "out"}}
	for laneIndex, lane := range lanes {
		from := "split"
		for blockIndex := range lane {
			id := fmt.Sprintf("l%d-%d", laneIndex, blockIndex)
			nodes = append(nodes, xchange.Node{ID: id, Kind: xchange.KindBlock, Block: &lane[blockIndex]})
			edges = append(edges, xchange.Edge{From: from, To: id})
			from = id
		}
		edges = append(edges, xchange.Edge{From: from, To: "mix"})
	}
	return xchange.Preset{Graph: xchange.Graph{Input: "in", Output: "out", Nodes: nodes, Edges: edges}}
}

// TestTwoAmpsInParallelAreNotReported: a split is how a player runs two amps, so no
// rule counts them.
func TestTwoAmpsInParallelAreNotReported(t *testing.T) {
	preset := parallelOf(
		[]xchange.Block{{Model: "Amp A", Role: xchange.RoleAmp}, {Model: "Cab A", Role: xchange.RoleCab}},
		[]xchange.Block{{Model: "Amp B", Role: xchange.RoleAmp}, {Model: "Cab B", Role: xchange.RoleCab}},
	)

	if findings := Validate(preset); len(findings) != 0 {
		t.Fatalf("two amps in parallel are a rig somebody meant, got %+v", findings)
	}
}

// TestACabInALaneWithoutAnAmpIsReported: each lane is a signal path of its own, so
// the cab in the dry lane has nothing to take.
func TestACabInALaneWithoutAnAmpIsReported(t *testing.T) {
	preset := parallelOf(
		[]xchange.Block{{Model: "Amp", Role: xchange.RoleAmp}},
		[]xchange.Block{{Model: "Cab", Role: xchange.RoleCab}},
	)

	findings := Validate(preset)
	if len(findings) != 1 || findings[0].Rule != "cab-after-amp" || findings[0].Block != "Cab" {
		t.Fatalf("the cab in the amp-less lane should be reported, got %+v", findings)
	}
}

// TestALaneThatNeverRejoinsIsReported: a split whose lane stops without merging
// carries its signal nowhere, whatever the rest of the chain does.
func TestALaneThatNeverRejoinsIsReported(t *testing.T) {
	preset := parallelOf(
		[]xchange.Block{{Model: "Amp", Role: xchange.RoleAmp}, {Model: "Cab", Role: xchange.RoleCab}},
		[]xchange.Block{{Model: "Dyn Delay", Role: xchange.RoleFX}},
	)
	// take the second lane's merge away: it dangles after the delay
	preset.Graph.Edges = withoutEdge(preset.Graph.Edges, "l1-0", "mix")

	findings := Validate(preset)
	if len(findings) != 1 || findings[0].Rule != "reaches-output" || findings[0].Block != "Dyn Delay" {
		t.Fatalf("the dangling lane should be reported, got %+v", findings)
	}
}

// withoutEdge drops one edge, so a test can break a chain on purpose.
func withoutEdge(edges []xchange.Edge, from, to string) []xchange.Edge {
	out := make([]xchange.Edge, 0, len(edges))
	for _, edge := range edges {
		if edge.From == from && edge.To == to {
			continue
		}
		out = append(out, edge)
	}
	return out
}
