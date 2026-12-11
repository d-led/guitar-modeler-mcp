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

// TestAParallelChainIsLeftAlone: two amps in parallel is a rig somebody meant,
// and no rule here knows better.
func TestAParallelChainIsLeftAlone(t *testing.T) {
	preset := chainOf(
		xchange.Block{Model: "Amp A", Role: xchange.RoleAmp},
		xchange.Block{Model: "Amp B", Role: xchange.RoleAmp},
	)
	preset.Graph.Nodes = append(preset.Graph.Nodes, xchange.Node{ID: "mix", Kind: xchange.KindMix})

	if findings := Validate(preset); len(findings) != 0 {
		t.Fatalf("a parallel chain should not be judged, got %+v", findings)
	}
}
