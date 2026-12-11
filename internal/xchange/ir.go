// Package xchange is the device-neutral preset that every cross-device
// mapping goes through.
//
// A preset decoded from any supported modeler becomes one Preset holding a
// Graph: a directed acyclic graph whose nodes are either a Block (amp, cab or
// effect) or a structural input, output, split or mix point, and whose edges
// are the audio flow. A serial chain is a path; the Gigboard's two parallel
// paths are a split and a mix; a Quad Cortex row is a lane hint. The devices
// keep their own topologies instead of pretending to share one.
//
// Glossary:
//   - Block: one amp, cab or effect as the source device names it, with the
//     real hardware it emulates when that is documented.
//   - Param: a knob on a block, stored twice — as a canonical Value in a
//     physical Unit, and as the source device's Raw encoding. The physical
//     value carries the musical intent (420 ms stays 420 ms); the raw
//     encoding lets a round trip back to the same device restore the exact
//     stored number. A normalized 0–1 position alone is never stored: it
//     means "half the dial" on knobs whose halves sound nothing alike.
//   - Role: what a block is for (amp, bass amp, cab, effect).
//   - Lane: a layout hint on a node ("A", "B"), never a promise about the
//     target device's routing.
package xchange

import "math"

// CurrentVersion is the version of the intermediate representation this build
// reads and writes. It is bumped when a field's meaning changes, not when one is
// added.
const CurrentVersion = 1

// SourceSketch marks a preset that was derived from a recording rather than read
// off a device. Such a preset has no source catalog: its blocks were chosen from
// the target device's own catalog, so the planner reads them there.
const SourceSketch = "sketch"

// Role is what a block is for on the device.
type Role string

// The block roles every backend shares. The split mirrors the cookbook's
// ingredient kinds, so a decoded block maps onto the same equivalence rules.
const (
	RoleAmp     Role = "amp"
	RoleBassAmp Role = "bassamp"
	RoleCab     Role = "cab"
	RoleFX      Role = "fx"
)

// Valid reports whether r is a known role.
func (r Role) Valid() bool {
	switch r {
	case RoleAmp, RoleBassAmp, RoleCab, RoleFX:
		return true
	}
	return false
}

// Kind is what a graph node is: a block, or a structural point in the routing.
type Kind string

// The node kinds. A serial chain needs only the block kind between the input
// and the output; a parallel chain adds a split and a mix.
const (
	KindInput  Kind = "input"
	KindOutput Kind = "output"
	KindSplit  Kind = "split"
	KindMix    Kind = "mix"
	KindBlock  Kind = "block"
)

// Valid reports whether k is a known node kind.
func (k Kind) Valid() bool {
	switch k {
	case KindInput, KindOutput, KindSplit, KindMix, KindBlock:
		return true
	}
	return false
}

// Unit is the physical unit a canonical parameter value is expressed in.
type Unit string

// The units a canonical value may use. UnitPerceptual is the 0–10 faceplate
// convention for unitless knobs (gain, drive, treble). UnitIndex is the option
// index of a switch or list parameter. UnitRaw marks a value that could not be
// classified, so only a round trip to the same device should use it.
const (
	UnitPerceptual  Unit = "perceptual"
	UnitPercent     Unit = "%"
	UnitDecibel     Unit = "dB"
	UnitHertz       Unit = "Hz"
	UnitSecond      Unit = "s"
	UnitMillisecond Unit = "ms"
	UnitIndex       Unit = "index"
	UnitRaw         Unit = "raw"
)

// Valid reports whether u is a known unit.
func (u Unit) Valid() bool {
	switch u {
	case UnitPerceptual, UnitPercent, UnitDecibel, UnitHertz, UnitSecond, UnitMillisecond, UnitIndex, UnitRaw:
		return true
	}
	return false
}

// Curve is the taper a knob's stored raw value follows between its endpoints.
// It matters because the same stored half-dial is a different physical value on
// a linear and an audio taper.
type Curve string

// The tapers the supported devices declare.
const (
	CurveLinear Curve = "linear"
	CurveLog    Curve = "log"
	CurveAudio  Curve = "audio"
)

// Valid reports whether c is a known curve.
func (c Curve) Valid() bool {
	switch c {
	case CurveLinear, CurveLog, CurveAudio:
		return true
	}
	return false
}

// Preset is one device preset in the neutral form.
type Preset struct {
	// Name is the preset name as the source device stores it.
	Name string `json:"name,omitempty"`
	// Source is the device identifier from device_list ("ge200", "gp200", …), or
	// "sketch" when the preset was derived from a recording rather than read off
	// a device.
	Source string `json:"source"`
	// SketchDevice is the device whose catalogue a sketch drew its models from,
	// set on a draft and empty on an older one. A draft has no source device to read
	// its blocks again, so this is what lets it be planned onto another device
	// instead of only onto the one it was drawn for.
	SketchDevice string `json:"sketch_device,omitempty"`
	// Version is the intermediate representation's own version. A file written
	// today must still be readable after the shape changes, so a reader checks
	// it before trusting anything else.
	Version int `json:"version"`
	// TempoBPM is the preset tempo; 0 means the source did not carry one.
	TempoBPM float64 `json:"tempo_bpm,omitempty"`
	// Graph is the signal chain.
	Graph Graph `json:"graph"`
}

// Graph is the signal chain: nodes joined by edges, starting at Input and
// ending at Output. It is acyclic by definition (see Validate).
type Graph struct {
	// Input and Output name the primary input and output nodes.
	Input  string `json:"input"`
	Output string `json:"output"`
	Nodes  []Node `json:"nodes"`
	Edges  []Edge `json:"edges"`
}

// Node is one element of the graph: a block, or a structural point.
type Node struct {
	ID   string `json:"id"`
	Kind Kind   `json:"kind"`
	// Block is set exactly when Kind is KindBlock.
	Block *Block `json:"block,omitempty"`
	// Lane is a layout hint ("A", "B") used to lay the graph out on devices
	// that have lanes; it carries no routing meaning.
	Lane string `json:"lane,omitempty"`
}

// Edge is one audio connection. Mix is set on a branch edge leaving a split:
// it is what that branch contributes where it joins again.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Mix  *Mix   `json:"mix,omitempty"`
}

// Mix is one parallel branch's contribution at a merge point.
type Mix struct {
	// Level is the branch gain, 0 (silent) to 1 (unity).
	Level float64 `json:"level"`
	// Pan is the branch position, -1 (left) to +1 (right), 0 centre.
	Pan float64 `json:"pan"`
	// DelayMS is the branch delay at the merge; 0 means none.
	DelayMS float64 `json:"delay_ms,omitempty"`
}

// Block is one amp, cab or effect on the source device.
type Block struct {
	// Model is the source device's model name, also the block name the
	// cross-device ingredient matching works on.
	Model string `json:"model"`
	// BasedOn is the real hardware the model emulates, "" when undocumented.
	BasedOn string  `json:"based_on,omitempty"`
	Role    Role    `json:"role"`
	Enabled bool    `json:"enabled"`
	Params  []Param `json:"params,omitempty"`
	// Hint is what the block was chosen from when the preset was not read off a
	// device: the ingredient that asked for it, the measurement behind it and the
	// models that matched. A translator may use it; nothing requires it.
	Hint *Hint `json:"hint,omitempty"`
}

// Hint is the evidence behind a block a converter or a sketch put there.
type Hint struct {
	// Ingredient is the cookbook tag that asked for the block ("highgain",
	// "crunch", "delay", "reverb", "fuzz", "tremolo"), "" when the block was
	// copied from a source preset instead.
	Ingredient string `json:"ingredient,omitempty"`
	// Reason is the sentence the measurement behind the choice was stated in.
	Reason string `json:"reason,omitempty"`
	// Measured is the recipe's canonical parameter values, by name, each in the
	// unit the name carries (see recipe.ParamUnits).
	Measured map[string]float64 `json:"measured,omitempty"`
	// Candidates are the device models the ingredient matched, best first, so a
	// translator can profit from a direct match instead of re-deriving it.
	Candidates []Candidate `json:"candidates,omitempty"`
}

// Candidate is one model that matched an ingredient, with the tags they share.
type Candidate struct {
	Model string   `json:"model"`
	Score float64  `json:"score"`
	Tags  []string `json:"tags,omitempty"`
}

// Param is one knob: the musical value in a physical unit, plus the source
// device's own encoding of it.
type Param struct {
	// Name is the knob label on the source device, as the catalog lists it.
	Name string `json:"name"`
	// Canonical is the shared knob name ("gain", "level", "time", "mix"),
	// used to find the equivalent knob on the target block.
	Canonical string  `json:"canonical"`
	Unit      Unit    `json:"unit"`
	Value     float64 `json:"value"`
	// Raw is the source device's encoding, so a round trip can restore the
	// exact stored number instead of re-deriving it through a taper.
	Raw RawValue `json:"raw"`
}

// RawValue is a knob's stored value on the source device and the scale it sits
// on.
type RawValue struct {
	Value float64 `json:"value"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Curve Curve   `json:"curve"`
}

// Position reports where the knob sits on its own dial, 0..1, so a value with
// no shared unit can still travel as "the same place on the knob". It is false
// for a tapered scale: without the taper's exponent the position cannot be
// computed honestly.
func (p Param) Position() (float64, bool) {
	r := p.Raw
	if r.Curve != CurveLinear || r.Max <= r.Min {
		return 0, false
	}
	position := (r.Value - r.Min) / (r.Max - r.Min)
	return math.Min(1, math.Max(0, position)), true
}

// Blocks returns the block nodes in the order the graph plays them: depth
// first from the input, following each node's outgoing edges in order, so a
// split's branches come out one after the other.
func (p Preset) Blocks() []Block {
	nodes := make(map[string]Node, len(p.Graph.Nodes))
	for _, n := range p.Graph.Nodes {
		nodes[n.ID] = n
	}
	outgoing := make(map[string][]Edge, len(p.Graph.Edges))
	for _, e := range p.Graph.Edges {
		outgoing[e.From] = append(outgoing[e.From], e)
	}

	var out []Block
	seen := make(map[string]bool, len(p.Graph.Nodes))
	var walk func(string)
	walk = func(id string) {
		if seen[id] {
			return
		}
		seen[id] = true
		if n, ok := nodes[id]; ok && n.Kind == KindBlock && n.Block != nil {
			out = append(out, *n.Block)
		}
		for _, e := range outgoing[id] {
			walk(e.To)
		}
	}
	walk(p.Graph.Input)
	return out
}
