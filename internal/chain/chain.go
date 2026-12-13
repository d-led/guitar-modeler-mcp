// Package chain decides whether a signal chain will play as drawn. The rules
// are written down and checked in order, so a finding names the rule, the block
// and the reason rather than leaving a person to read the chain again.
//
// A finding is not an error: a device may still take the preset, and a person
// may want it that way. It is the answer to "will this play, and if not, why
// not" - the question that is checked by hand today.
package chain

import (
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Finding is one reason a chain will not play as drawn.
type Finding struct {
	// Rule is the name of the rule that spoke, so a report can group findings
	// and a test can pin which one fired.
	Rule string `json:"rule"`
	// Block is the model the finding is about, empty when it is about the chain
	// as a whole.
	Block string `json:"block,omitempty"`
	// Why says what is wrong in one sentence, in the terms a player uses.
	Why string `json:"why"`
}

// Options carry what a rule needs and the chain itself does not say.
//
// The zero value is a device with free chain slots, which is the conservative
// reading: no rule claims a device cannot hold a model twice.
type Options struct {
	// FixedChain says the device's preset has one slot per block, so a model
	// cannot stand in two places. It is what every writer this tool has refuses a
	// second block for; the Gigboard's eleven chain slots are free, so a second
	// delay there is a rig a player meant.
	FixedChain bool
}

// Validate reports what is wrong with the chain's order. A serial chain is held to
// one amp and its cab; a parallel one is judged by the paths it carries, because two
// amps in parallel is a rig somebody meant.
func Validate(p xchange.Preset) []Finding { return Check(p, Options{}) }

// Check reports what is wrong with the chain, for a device whose chain the
// caller can describe.
func Check(p xchange.Preset, opts Options) []Finding {
	blocks := p.Blocks()
	if len(blocks) == 0 {
		return nil
	}
	if !isSerial(p) {
		return pathFindings(p)
	}
	var findings []Finding
	findings = append(findings, ampFindings(blocks)...)
	findings = append(findings, cabFindings(blocks)...)
	if opts.FixedChain {
		findings = append(findings, duplicateFindings(blocks)...)
	}
	return findings
}

// pathFindings judges a parallel chain by the paths it carries rather than as one
// line. Two amps in parallel are the point of a split, so nothing counts them; what
// a path still cannot do is stop before the output, and a cab on it still needs an
// amp before it.
func pathFindings(p xchange.Preset) []Finding {
	ampBefore, reachesOutput := routes(p.Graph)
	var findings []Finding
	for _, node := range p.Graph.Nodes {
		if node.Kind != xchange.KindBlock || node.Block == nil {
			continue
		}
		if node.Block.Role == xchange.RoleCab && !ampBefore[node.ID] {
			findings = append(findings, Finding{
				Rule:  "cab-after-amp",
				Block: node.Block.Model,
				Why:   "the cab has no amp before it on its own path: a cabinet takes an amp's output",
			})
		}
		if !reachesOutput[node.ID] {
			findings = append(findings, Finding{
				Rule:  "reaches-output",
				Block: node.Block.Model,
				Why:   "the lane that holds it never rejoins the chain, so the signal it carries stops there",
			})
		}
	}
	return findings
}

// routes says, for every node, whether an amp stands before it on some path from
// the input, and whether the output is reachable from it. Both walk the graph
// rather than assume a line, so a split's lanes are followed as the paths they are.
func routes(g xchange.Graph) (ampBefore, reachesOutput map[string]bool) {
	roles := make(map[string]xchange.Role, len(g.Nodes))
	for _, node := range g.Nodes {
		if node.Block != nil {
			roles[node.ID] = node.Block.Role
		}
	}
	return ampUpstream(g.Edges, roles), outputDownstream(g.Output, g.Edges)
}

// ampUpstream marks the nodes an amp feeds, directly or through a path. The walk
// relaxes edge by edge until nothing changes, which is also what keeps it finite on
// a graph nobody validated.
func ampUpstream(edges []xchange.Edge, roles map[string]xchange.Role) map[string]bool {
	marked := make(map[string]bool, len(roles))
	for range edges {
		changed := false
		for _, edge := range edges {
			if !marked[edge.To] && (marked[edge.From] || isAmp(roles[edge.From])) {
				marked[edge.To] = true
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return marked
}

// outputDownstream marks the nodes from which the output can still be reached, so a
// lane that stops without merging is the one that is missing.
func outputDownstream(output string, edges []xchange.Edge) map[string]bool {
	feeds := make(map[string][]string, len(edges))
	for _, edge := range edges {
		feeds[edge.To] = append(feeds[edge.To], edge.From)
	}
	marked := map[string]bool{output: true}
	queue := []string{output}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, from := range feeds[id] {
			if !marked[from] {
				marked[from] = true
				queue = append(queue, from)
			}
		}
	}
	return marked
}

// ampFindings holds the chain to having exactly one amp, which is what every
// device this tool writes for expects.
func ampFindings(blocks []xchange.Block) []Finding {
	var amps []xchange.Block
	for _, block := range blocks {
		if isAmp(block.Role) {
			amps = append(amps, block)
		}
	}
	switch len(amps) {
	case 0:
		return []Finding{{
			Rule: "one-amp",
			Why:  "the chain has no amp, so nothing sets the level the cab or the speaker takes",
		}}
	case 1:
		return nil
	}
	return []Finding{{
		Rule:  "one-amp",
		Block: amps[1].Model,
		Why: fmt.Sprintf("two amps in one chain (%s): each one wants the whole signal to itself",
			names(amps)),
	}}
}

// cabFindings holds the cab to standing after the amp that feeds it.
func cabFindings(blocks []xchange.Block) []Finding {
	var cabs []xchange.Block
	ampSeen := false
	for _, block := range blocks {
		switch {
		case isAmp(block.Role):
			ampSeen = true
		case block.Role == xchange.RoleCab:
			cabs = append(cabs, block)
			if !ampSeen {
				return []Finding{{
					Rule:  "cab-after-amp",
					Block: block.Model,
					Why:   "the cab stands before the amp: a cabinet takes the amp's output and cannot feed it",
				}}
			}
		}
	}
	if len(cabs) > 1 {
		return []Finding{{
			Rule:  "one-cab",
			Block: cabs[1].Model,
			Why:   fmt.Sprintf("two cabs in one serial chain (%s): one of them would have nothing to do", names(cabs)),
		}}
	}
	return nil
}

// duplicateFindings reports a model that the chain holds twice, which a device
// with one slot per block cannot.
func duplicateFindings(blocks []xchange.Block) []Finding {
	var findings []Finding
	seen := make(map[string]bool, len(blocks))
	for _, block := range blocks {
		if seen[block.Model] {
			findings = append(findings, Finding{
				Rule:  "one-of-each",
				Block: block.Model,
				Why:   fmt.Sprintf("the chain holds %s twice: a fixed chain puts each model in one place", block.Model),
			})
			continue
		}
		seen[block.Model] = true
	}
	return findings
}

// isAmp reports whether a role is an amp, guitar or bass.
func isAmp(role xchange.Role) bool {
	return role == xchange.RoleAmp || role == xchange.RoleBassAmp
}

// isSerial reports whether the graph runs input to output without a split, so
// the rules about one of a thing hold. A split is a rig somebody meant.
func isSerial(p xchange.Preset) bool {
	for _, node := range p.Graph.Nodes {
		if node.Kind == xchange.KindSplit || node.Kind == xchange.KindMix {
			return false
		}
	}
	return true
}

// names lists the models of the blocks a finding is about.
func names(blocks []xchange.Block) string {
	models := make([]string, len(blocks))
	for i, block := range blocks {
		models[i] = block.Model
	}
	return strings.Join(models, ", ")
}
