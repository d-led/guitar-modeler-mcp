package cookbook

import (
	"fmt"
	"sort"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/params"
	"github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/waza"
)

// Ingredients returns every block of a device, reduced to tagged ingredients.
// The tags are derived statically from each catalog's own fields (category,
// gain character, speaker config) plus the keyword dictionary in cookbook.go.
func Ingredients(device string) ([]Ingredient, error) {
	d := strings.ToLower(strings.TrimSpace(device))
	switch d {
	case "gigboard", "headrush", "headrush-gigboard":
		return fromGigboard(), nil
	case "quad-cortex", "quad cortex", "qc", "neural-dsp-quad-cortex":
		return fromQC(), nil
	case "wazaair", "waza", "waza-air", "boss-waza-air":
		return fromWaza(), nil
	}
	for _, m := range gp200.Models() {
		if strings.EqualFold(m.Name, d) {
			return fromGP200(), nil
		}
	}
	for _, m := range mooer.Models() {
		if strings.EqualFold(m.Name, d) {
			return fromMooer(m), nil
		}
	}
	for _, t := range thr.Models() {
		if strings.EqualFold(t.Name, d) {
			return fromTHR(t), nil
		}
	}
	return nil, fmt.Errorf("unknown device %q", device)
}

func fromGigboard() []Ingredient {
	cat := catalog.New()
	ampParams := gigboardParamNames(cat, "Amp")
	cabParams := gigboardParamNames(cat, "Cab")
	var out []Ingredient
	for _, a := range cat.Amps() {
		kind := KindAmp
		if a.Bass {
			kind = KindBassAmp
		}
		extra := append([]string{}, a.Style...)
		extra = append(extra, a.Brand)
		in := newIngredient("gigboard", kind, a.Model, a.ModeledAfter, kind, a.Gain,
			strings.Join(extra, " ")+" "+a.Description)
		in.Params = ampParams
		out = append(out, in)
	}
	for _, c := range cat.Cabs() {
		in := newIngredient("gigboard", KindCab, c.Model, c.ModeledAfter, KindCab, "",
			c.Speakers+" "+c.SpeakersRef+" "+c.Description)
		in.Params = cabParams
		out = append(out, in)
	}
	for _, f := range cat.FX() {
		in := newIngredient("gigboard", KindFX, f.Name, f.ModeledAfter, primaryFX(f.Category), "",
			f.Description+" "+f.Category)
		in.Params = gigboardParamNames(cat, f.Name)
		out = append(out, in)
	}
	return out
}

// gigboardParamNames returns the sorted parameter names of a module, or nil
// when the catalog has no spec for it.
func gigboardParamNames(cat *catalog.Catalog, name string) []string {
	spec, err := params.Describe(cat, name)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(spec))
	for k := range spec {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func fromQC() []Ingredient {
	d := qc.Default()
	var out []Ingredient
	for _, a := range d.Amps {
		in := newIngredient(d.Name, KindAmp, a.Name, a.InspiredBy, KindAmp, "", a.Name)
		in.Params = qcParamNames(d, a.ID)
		out = append(out, in)
	}
	for _, a := range d.BassAmps {
		in := newIngredient(d.Name, KindBassAmp, a.Name, a.InspiredBy, KindBassAmp, "", a.Name)
		in.Params = qcParamNames(d, a.ID)
		out = append(out, in)
	}
	for _, c := range d.Cabs {
		in := newIngredient(d.Name, KindCab, c.Name, c.InspiredBy, KindCab, "", c.Name)
		in.Params = qcParamNames(d, c.ID)
		out = append(out, in)
	}
	for category, items := range d.Effects {
		for _, f := range items {
			in := newIngredient(d.Name, KindFX, f.Name, f.InspiredBy, primaryFX(category), "", f.Name)
			in.Params = qcParamNames(d, f.ID)
			out = append(out, in)
		}
	}
	return out
}

// qcParamNames returns the parameter names of a Quad Cortex model, or nil.
func qcParamNames(d qc.Device, id int) []string {
	m, ok := d.Catalog.Model(id)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(m.Params))
	for _, p := range m.Params {
		if p.Name != "" {
			out = append(out, p.Name)
		}
	}
	return out
}

func fromWaza() []Ingredient {
	d := waza.Default()
	var out []Ingredient
	ampParams := []string{"Gain", "Volume", "Bass", "Middle", "Treble", "Presence"}
	boosterParams := []string{"Drive", "Bottom", "Tone", "Solo Level", "Level", "Direct Mix"}
	delayParams := []string{"Time", "Feedback", "Level", "Direct Mix"}
	reverbParams := []string{"Time", "Pre Delay", "Level", "Direct Mix"}
	for _, a := range d.Amps {
		in := newIngredient(d.Name, KindAmp, a.Name, a.InspiredBy, KindAmp, "", a.Name)
		in.Params = ampParams
		out = append(out, in)
	}
	for _, b := range d.Boosters {
		in := newIngredient(d.Name, KindFX, b.Name, b.InspiredBy, "drive", "", b.Name)
		in.Params = boosterParams
		out = append(out, in)
	}
	for _, f := range d.ModFX {
		out = append(out, newIngredient(d.Name, KindFX, f.Name, f.InspiredBy, "mod", "", f.Name))
	}
	for _, f := range d.Delays {
		in := newIngredient(d.Name, KindFX, f.Name, f.InspiredBy, "delay", "", f.Name)
		in.Params = delayParams
		out = append(out, in)
	}
	for _, f := range d.Reverbs {
		in := newIngredient(d.Name, KindFX, f.Name, f.InspiredBy, "reverb", "", f.Name)
		in.Params = reverbParams
		out = append(out, in)
	}
	return out
}

func fromMooer(m mooer.Model) []Ingredient {
	var out []Ingredient
	for _, a := range m.Amps {
		in := newIngredient(m.Name, KindAmp, a.Name, a.InspiredBy, KindAmp, "", a.Name)
		in.Params = mooer.ModuleKnobs("amp")
		out = append(out, in)
	}
	for _, c := range m.Cabs {
		in := newIngredient(m.Name, KindCab, c.Name, c.InspiredBy, KindCab, "", c.Name)
		in.Params = mooer.ModuleKnobs("cab")
		out = append(out, in)
	}
	for module, items := range m.Effects {
		for _, f := range items {
			in := newIngredient(m.Name, KindFX, f.Name, f.InspiredBy, primaryFX(module), "", f.Name)
			in.Params = mooer.ModuleKnobs(module)
			out = append(out, in)
		}
	}
	return out
}

func fromTHR(t thr.Device) []Ingredient {
	var out []Ingredient
	ampParams := []string{"Gain", "Master", "Bass", "Mid", "Treble"}
	modParams := []string{"Speed", "Depth", "PreDelay", "Feedback", "Mix"}
	echoParams := []string{"Time", "Feedback", "Bass", "Treble", "Mix"}
	reverbParams := []string{"Level", "Decay", "PreDelay", "Tone", "Mix"}
	for _, a := range t.Amps {
		// The THR's BASS selector group is a real bass amp family (Eden/
		// Markbass, Mesa Subway, Marshall Bass), so it carries the bassamp kind
		// like the Gigboard's and the Cortex's bass amps do.
		kind := KindAmp
		if strings.EqualFold(a.Type, "BASS") {
			kind = KindBassAmp
		}
		in := newIngredient(t.Name, kind, a.Name, a.InspiredBy, kind, "", a.Name+" "+a.Description)
		in.Params = ampParams
		out = append(out, in)
	}
	for _, c := range t.Cabs {
		out = append(out, newIngredient(t.Name, KindCab, c.Name, c.InspiredBy, KindCab, "", c.Name))
	}
	for _, f := range t.Modulation {
		in := newIngredient(t.Name, KindFX, f.Name, f.InspiredBy, "mod", "", f.Name)
		in.Params = modParams
		out = append(out, in)
	}
	for _, f := range t.Echo {
		in := newIngredient(t.Name, KindFX, f.Name, f.InspiredBy, "delay", "", f.Name)
		in.Params = echoParams
		out = append(out, in)
	}
	for _, f := range t.Reverb {
		in := newIngredient(t.Name, KindFX, f.Name, f.InspiredBy, "reverb", "", f.Name)
		in.Params = reverbParams
		out = append(out, in)
	}
	// The compressor and the noise gate are always in the chain, so they are
	// ingredients like any effect even though the catalog has no list for
	// them.
	comp := newIngredient(t.Name, KindFX, "Compressor", "", "comp", "", "compressor")
	comp.Params = []string{"Sustain", "Level"}
	out = append(out, comp)
	gate := newIngredient(t.Name, KindFX, "Noise Gate", "", "gate", "", "noise gate")
	gate.Params = []string{"Threshold", "Decay"}
	out = append(out, gate)
	return out
}

// fromGP200 reduces the GP-200's shared catalog to ingredients. Its eleven
// blocks are fixed-function, so the module a model sits in carries the primary
// feature tag (DST is drive, DLY is delay, …) the way a Mooer module does.
func fromGP200() []Ingredient {
	d := gp200.Default()
	var out []Ingredient
	for _, a := range gp200.Amps() {
		out = append(out, gp200Ingredient(d.Name, KindAmp, KindAmp, a))
	}
	for _, c := range gp200.Cabs() {
		out = append(out, gp200Ingredient(d.Name, KindCab, KindCab, c))
	}
	for _, e := range gp200.Effects() {
		if strings.EqualFold(e.Module, "AMP") || strings.EqualFold(e.Module, "CAB") {
			continue
		}
		out = append(out, gp200Ingredient(d.Name, KindFX, primaryFX(e.Module), e))
	}
	return out
}

func gp200Ingredient(device, kind, primary string, e gp200.Effect) Ingredient {
	in := newIngredient(device, kind, e.Name, gp200.InspiredBy(e.Name), primary, "", e.Name+" "+e.Module)
	in.Params = gp200ParamNames(e.Code)
	return in
}

// gp200ParamNames returns the effect's parameter names in a stable order, or
// nil when the catalog lists none.
func gp200ParamNames(code uint32) []string {
	defs := gp200.Params(code)
	out := make([]string, 0, len(defs))
	for _, d := range defs {
		if d.Name != "" {
			out = append(out, d.Name)
		}
	}
	sort.Strings(out)
	return out
}

// primaryFX maps a device's own category/module name to the canonical primary
// feature tag. Empty means "derive from the name via the keyword dictionary".
func primaryFX(category string) string {
	return primaryFXMap[strings.ToLower(strings.TrimSpace(category))]
}

var primaryFXMap = map[string]string{
	"distortion":       "drive",
	"od":               "drive",
	"drive":            "drive",
	"overdrive":        "drive",
	"boost":            "boost",
	"booster":          "boost",
	"compressor":       "comp",
	"comp":             "comp",
	"gate":             "gate",
	"ns":               "gate",
	"noise suppressor": "gate",
	"equalizer":        "eq",
	"eq":               "eq",
	"filter":           "filter",
	"wah":              "wah",
	"pitch":            "pitch",
	"delay":            "delay",
	"echo":             "delay",
	"reverb":           "reverb",
	"reverbs":          "reverb",
	"modulation":       "mod",
	"mod":              "mod",
	// GP-200 fixed blocks: DST holds drives, DLY delays, RVB reverbs, NR
	// the noise gates and VOL the volume block.
	"dst": "drive",
	"dly": "delay",
	"rvb": "reverb",
	"nr":  "gate",
	"vol": "volume",
}
