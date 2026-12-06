// Package plan maps a neutral preset onto a target device and reports what did
// not travel. It never silently drops anything: an unmatched block and a knob
// the target block cannot carry are both listed, so the user sees what the
// conversion could not keep.
package plan

import (
	"fmt"
	"sort"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Entry is one source block's fate on the target device.
type Entry struct {
	Block   string   `json:"block"`
	Role    string   `json:"role"`
	Target  string   `json:"target,omitempty"`
	Matched bool     `json:"matched"`
	Score   float64  `json:"score"`
	Reason  string   `json:"reason,omitempty"`
	Carried []string `json:"carried,omitempty"`
	Dropped []string `json:"dropped,omitempty"`
}

// Report is the conversion plan: the block mapping, the knobs that travel and
// those that do not, and the overall block coverage.
type Report struct {
	Source   string  `json:"source_device"`
	Target   string  `json:"target_device"`
	Entries  []Entry `json:"entries"`
	Coverage float64 `json:"coverage"`
}

// Build matches every block of the neutral preset against the target device's
// ingredients and records which of its knobs the target block can carry.
func Build(p xchange.Preset, target string) (Report, error) {
	source, err := cookbook.Ingredients(p.Source)
	if err != nil {
		return Report{}, fmt.Errorf("source %s: %w", p.Source, err)
	}
	ingredients, err := cookbook.Ingredients(target)
	if err != nil {
		return Report{}, fmt.Errorf("target %s: %w", target, err)
	}

	blocks := orderedBlocks(p)
	matched, err := cookbook.Map(source, ingredients, target, models(blocks))
	if err != nil {
		return Report{}, err
	}
	bySource := make(map[string]cookbook.Match, len(matched.Matches))
	for _, m := range matched.Matches {
		bySource[m.Source] = m
	}

	report := Report{Source: p.Source, Target: target, Coverage: matched.Coverage}
	for _, block := range blocks {
		report.Entries = append(report.Entries, entryFor(block, bySource[block.Model]))
	}
	return report, nil
}

func entryFor(block xchange.Block, match cookbook.Match) Entry {
	entry := Entry{
		Block:   block.Model,
		Role:    string(block.Role),
		Target:  match.Target,
		Matched: match.Matched,
		Score:   match.Score,
		Reason:  match.Reason,
	}
	entry.Carried = carriedKnobs(match.Params)
	entry.Dropped = droppedKnobs(block, entry.Carried)
	return entry
}

func carriedKnobs(links []cookbook.ParamLink) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(links))
	for _, link := range links {
		if seen[link.Canonical] {
			continue
		}
		seen[link.Canonical] = true
		out = append(out, link.Canonical)
	}
	sort.Strings(out)
	return out
}

func droppedKnobs(block xchange.Block, carried []string) []string {
	kept := make(map[string]bool, len(carried))
	for _, name := range carried {
		kept[name] = true
	}
	seen := map[string]bool{}
	var out []string
	for _, param := range block.Params {
		if kept[param.Canonical] || seen[param.Canonical] || param.Canonical == "" {
			continue
		}
		seen[param.Canonical] = true
		out = append(out, param.Canonical)
	}
	sort.Strings(out)
	return out
}

func models(blocks []xchange.Block) []string {
	out := make([]string, 0, len(blocks))
	for _, b := range blocks {
		out = append(out, b.Model)
	}
	return out
}

// orderedBlocks walks the graph from its input, depth first in edge order, so
// a split's branches are planned in the order the device plays them.
func orderedBlocks(p xchange.Preset) []xchange.Block {
	nodes := make(map[string]xchange.Node, len(p.Graph.Nodes))
	for _, n := range p.Graph.Nodes {
		nodes[n.ID] = n
	}
	outgoing := make(map[string][]xchange.Edge, len(p.Graph.Edges))
	for _, e := range p.Graph.Edges {
		outgoing[e.From] = append(outgoing[e.From], e)
	}

	var out []xchange.Block
	seen := make(map[string]bool, len(p.Graph.Nodes))
	var walk func(string)
	walk = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		if n, ok := nodes[id]; ok && n.Kind == xchange.KindBlock && n.Block != nil {
			out = append(out, *n.Block)
		}
		for _, e := range outgoing[id] {
			walk(e.To)
		}
	}
	walk(p.Graph.Input)
	return out
}
