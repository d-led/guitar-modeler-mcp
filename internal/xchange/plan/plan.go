// Package plan maps a neutral preset onto a target device and reports what did
// not travel. It never silently drops anything: an unmatched block and a knob
// the target block cannot carry are both listed, so the user sees what the
// conversion could not keep.
package plan

import (
	"fmt"
	"sort"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Entry is one source block's fate on the target device.
type Entry struct {
	Block   string  `json:"block"`
	Role    string  `json:"role"`
	Target  string  `json:"target,omitempty"`
	Matched bool    `json:"matched"`
	Score   float64 `json:"score"`
	Reason  string  `json:"reason,omitempty"`
	// Note is what moved beyond the model name, when the substitution changes what
	// a player hears: a cabinet that travelled as another speaker configuration.
	Note    string   `json:"note,omitempty"`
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
	// SharedLists says the two devices count the same catalogues - which is the
	// case within one family - so a selector may travel as the entry it names
	// rather than being reported as a number that means another thing.
	SharedLists bool `json:"shared_lists,omitempty"`
}

// sameDevice reports whether two device names are the same device, by id, so a
// display name and an id answer alike.
func sameDevice(left, right string) bool {
	return strings.EqualFold(devices.ID(left), devices.ID(right))
}

// sharesLists reports whether two devices count the same catalogues: the models of
// one family list their amps, cabs and effects in the same order, so an index names
// the same entry on both.
func sharesLists(source, target string) bool {
	srcFamily, _, srcKnown := devices.Family(source)
	dstFamily, _, dstKnown := devices.Family(target)
	return srcKnown && dstKnown && srcFamily == dstFamily
}

// Catalogs resolves a device id to its block list. It is the port the plan
// needs: the adapters know how each device reduces to ingredients, this package
// only knows how to match them.
type Catalogs func(device string) ([]cookbook.Ingredient, error)

// Build matches every block of the neutral preset against the target device's
// ingredients and records which of its knobs the target block can carry.
func Build(p xchange.Preset, target string, catalogs Catalogs) (Report, error) {
	ingredients, err := catalogs(target)
	if err != nil {
		return Report{}, fmt.Errorf("target %s: %w", target, err)
	}
	source := ingredients
	switch {
	case p.Source != xchange.SourceSketch:
		if source, err = catalogs(p.Source); err != nil {
			return Report{}, fmt.Errorf("source %s: %w", p.Source, err)
		}
	case p.SketchDevice != "" && !sameDevice(p.SketchDevice, target):
		// A draft names the device its models were drawn from, so a draft made for
		// one modeler can be planned onto another: its blocks are read where they
		// were chosen, not in a catalog they never came from.
		if source, err = catalogs(p.SketchDevice); err != nil {
			return Report{}, fmt.Errorf("the draft's device %s: %w", p.SketchDevice, err)
		}
	}

	blocks := p.Blocks()
	matched, err := cookbook.Map(source, ingredients, target, models(blocks))
	if err != nil {
		return Report{}, err
	}
	bySource := make(map[string]cookbook.Match, len(matched.Matches))
	for _, m := range matched.Matches {
		bySource[m.Source] = m
	}

	report := Report{Source: p.Source, Target: target, Coverage: matched.Coverage,
		SharedLists: sharesLists(p.Source, target)}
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
		Note:    match.Note,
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
