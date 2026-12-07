package xchange

import (
	"fmt"
	"math"
)

// Validate reports the first invariant the preset violates. A decoder calls it
// once, where device data enters; the converter can then trust it.
func (p Preset) Validate() error {
	// The version comes first: a preset written by another build cannot be read
	// field by field, so its other fields say nothing about whether it is valid.
	if p.Version != CurrentVersion {
		return fmt.Errorf("preset is version %d, this build reads version %d", p.Version, CurrentVersion)
	}
	if p.Source == "" {
		return fmt.Errorf("preset has no source device")
	}
	if p.TempoBPM < 0 {
		return fmt.Errorf("tempo %g BPM is negative", p.TempoBPM)
	}
	return p.Graph.Validate()
}

// Validate reports the first invariant the graph violates: a node or edge that
// cannot be encoded, a split without branches, or a routing cycle.
func (g Graph) Validate() error {
	nodes, err := g.indexNodes()
	if err != nil {
		return err
	}
	if err := g.validateEndpoints(nodes); err != nil {
		return err
	}
	if err := g.validateEdges(nodes); err != nil {
		return err
	}
	return g.validateAcyclic()
}

// indexNodes validates every node and returns them by id.
func (g Graph) indexNodes() (map[string]Node, error) {
	nodes := make(map[string]Node, len(g.Nodes))
	for _, n := range g.Nodes {
		if err := n.validate(); err != nil {
			return nil, err
		}
		if _, duplicate := nodes[n.ID]; duplicate {
			return nil, fmt.Errorf("duplicate node id %q", n.ID)
		}
		nodes[n.ID] = n
	}
	return nodes, nil
}

func (n Node) validate() error {
	if n.ID == "" {
		return fmt.Errorf("node without an id")
	}
	if !n.Kind.Valid() {
		return fmt.Errorf("node %q has unknown kind %q", n.ID, n.Kind)
	}
	if n.Kind != KindBlock {
		if n.Block != nil {
			return fmt.Errorf("node %q is a %q node but carries a block", n.ID, n.Kind)
		}
		return nil
	}
	if n.Block == nil {
		return fmt.Errorf("node %q has no block", n.ID)
	}
	return n.Block.validate()
}

func (b Block) validate() error {
	if b.Model == "" {
		return fmt.Errorf("block without a model")
	}
	if !b.Role.Valid() {
		return fmt.Errorf("block %q has unknown role %q", b.Model, b.Role)
	}
	for _, p := range b.Params {
		if err := p.validate(); err != nil {
			return fmt.Errorf("block %q: %w", b.Model, err)
		}
	}
	return nil
}

func (p Param) validate() error {
	if p.Name == "" {
		return fmt.Errorf("parameter without a name")
	}
	if p.Canonical == "" {
		return fmt.Errorf("parameter %q has no canonical name", p.Name)
	}
	if !p.Unit.Valid() {
		return fmt.Errorf("parameter %q has unknown unit %q", p.Name, p.Unit)
	}
	if err := p.validateValue(); err != nil {
		return err
	}
	if err := p.Raw.validate(); err != nil {
		return fmt.Errorf("parameter %q: %w", p.Name, err)
	}
	return nil
}

// validateValue checks a canonical value against the range its unit implies.
func (p Param) validateValue() error {
	if !finite(p.Value) {
		return fmt.Errorf("parameter %q: value is not a finite number", p.Name)
	}
	low, high, bounded := p.Unit.bounds()
	if bounded && (p.Value < low || p.Value > high) {
		return fmt.Errorf("parameter %q: %g %s is outside %g..%g", p.Name, p.Value, p.Unit, low, high)
	}
	if p.Unit == UnitIndex && p.Value != math.Trunc(p.Value) {
		return fmt.Errorf("parameter %q: option index %g is not a whole number", p.Name, p.Value)
	}
	return nil
}

// bounds reports the inclusive range a unit allows, and whether it is bounded.
func (u Unit) bounds() (low, high float64, bounded bool) {
	switch u {
	case UnitHertz, UnitMillisecond, UnitSecond:
		return 0, math.Inf(1), true
	case UnitPercent:
		return 0, 100, true
	case UnitPerceptual:
		return 0, 10, true
	case UnitIndex:
		return 0, math.Inf(1), true
	default:
		return 0, 0, false
	}
}

func (r RawValue) validate() error {
	if !r.Curve.Valid() {
		return fmt.Errorf("raw value has unknown curve %q", r.Curve)
	}
	if !finite(r.Value) || !finite(r.Min) || !finite(r.Max) {
		return fmt.Errorf("raw value is not a finite number")
	}
	if r.Min > r.Max {
		return fmt.Errorf("raw range %g..%g is inverted", r.Min, r.Max)
	}
	// A log taper is a ratio (min * (max/min)^position), so its minimum must
	// be away from zero. An audio taper is exponential from the minimum and
	// may start at zero.
	if r.Curve == CurveLog && r.Min <= 0 {
		return fmt.Errorf("raw log curve needs a positive minimum, got %g", r.Min)
	}
	return nil
}

func (m Mix) validate() error {
	if !finite(m.Level) || !finite(m.Pan) || !finite(m.DelayMS) {
		return fmt.Errorf("mix is not a finite number")
	}
	if m.Level < 0 || m.Level > 1 {
		return fmt.Errorf("mix level %g is outside 0..1", m.Level)
	}
	if m.Pan < -1 || m.Pan > 1 {
		return fmt.Errorf("mix pan %g is outside -1..1", m.Pan)
	}
	if m.DelayMS < 0 {
		return fmt.Errorf("mix delay %g ms is negative", m.DelayMS)
	}
	return nil
}

func (g Graph) validateEndpoints(nodes map[string]Node) error {
	if g.Input == "" {
		return fmt.Errorf("graph has no input")
	}
	if g.Output == "" {
		return fmt.Errorf("graph has no output")
	}
	if n, ok := nodes[g.Input]; !ok {
		return fmt.Errorf("input names unknown node %q", g.Input)
	} else if n.Kind != KindInput {
		return fmt.Errorf("input %q is a %q node, want an input", g.Input, n.Kind)
	}
	if n, ok := nodes[g.Output]; !ok {
		return fmt.Errorf("output names unknown node %q", g.Output)
	} else if n.Kind != KindOutput {
		return fmt.Errorf("output %q is a %q node, want an output", g.Output, n.Kind)
	}
	return nil
}

// validateEdges checks every edge, then that split and mix points have
// something to split or merge.
func (g Graph) validateEdges(nodes map[string]Node) error {
	outgoing := make(map[string]int, len(g.Nodes))
	incoming := make(map[string]int, len(g.Nodes))
	seen := make(map[[2]string]bool, len(g.Edges))
	for _, e := range g.Edges {
		if err := validateEdge(nodes, seen, e); err != nil {
			return err
		}
		outgoing[e.From]++
		incoming[e.To]++
	}
	return g.validateBranchCounts(outgoing, incoming)
}

// validateEdge checks one edge's endpoints, uniqueness and mix.
func validateEdge(nodes map[string]Node, seen map[[2]string]bool, e Edge) error {
	from, ok := nodes[e.From]
	if !ok {
		return fmt.Errorf("edge from unknown node %q", e.From)
	}
	if _, ok := nodes[e.To]; !ok {
		return fmt.Errorf("edge to unknown node %q", e.To)
	}
	if e.From == e.To {
		return fmt.Errorf("node %q feeds itself", e.From)
	}
	key := [2]string{e.From, e.To}
	if seen[key] {
		return fmt.Errorf("duplicate edge %s -> %s", e.From, e.To)
	}
	seen[key] = true
	if e.Mix == nil {
		return nil
	}
	if from.Kind != KindSplit {
		return fmt.Errorf("edge %s -> %s carries a mix but %q is not a split", e.From, e.To, e.From)
	}
	if err := e.Mix.validate(); err != nil {
		return fmt.Errorf("edge %s -> %s: %w", e.From, e.To, err)
	}
	return nil
}

// validateBranchCounts refuses split and mix points that split or merge
// nothing.
func (g Graph) validateBranchCounts(outgoing, incoming map[string]int) error {
	for _, n := range g.Nodes {
		if n.Kind == KindSplit && outgoing[n.ID] < 2 {
			return fmt.Errorf("split %q has %d branch(es), want at least 2", n.ID, outgoing[n.ID])
		}
		if n.Kind == KindMix && incoming[n.ID] < 2 {
			return fmt.Errorf("mix %q has %d input(s), want at least 2", n.ID, incoming[n.ID])
		}
	}
	return nil
}

// validateAcyclic reports the first cycle, following edges depth first.
func (g Graph) validateAcyclic() error {
	next := make(map[string][]string, len(g.Nodes))
	for _, e := range g.Edges {
		next[e.From] = append(next[e.From], e.To)
	}
	const (
		unvisited = 0
		onStack   = 1
		done      = 2
	)
	state := make(map[string]int, len(g.Nodes))
	var visit func(id string) error
	visit = func(id string) error {
		switch state[id] {
		case onStack:
			return fmt.Errorf("routing has a cycle through node %q", id)
		case done:
			return nil
		}
		state[id] = onStack
		for _, child := range next[id] {
			if err := visit(child); err != nil {
				return err
			}
		}
		state[id] = done
		return nil
	}
	for _, n := range g.Nodes {
		if err := visit(n.ID); err != nil {
			return err
		}
	}
	return nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
