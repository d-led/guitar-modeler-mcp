// Package ingredients turns each device's catalog into the cookbook's
// ingredient lists: the adapter side of the cross-device matching, so the
// cookbook itself knows no device package.
package ingredients

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/params"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
	"github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/waza"
)

// Lookup returns every block of a device, reduced to tagged ingredients.
// The tags are derived statically from each catalog's own fields (category,
// gain character, speaker config) plus the keyword dictionary in cookbook.go.
func Lookup(device string) ([]cookbook.Ingredient, error) {
	// A person repeats the name the tool printed, which is the display name.
	named := strings.ToLower(devices.ID(device))
	if catalog, ok := familyCatalog(named); ok {
		return catalog, nil
	}
	if catalog, ok := modelCatalog(named); ok {
		return catalog, nil
	}
	return nil, fmt.Errorf("unknown device %q: `guitar-modeler-mcp device list` names every device this tool knows, "+
		"and its models are `guitar-modeler-mcp models <device>`", device)
}

// Finding names a device whose catalogue holds a model matching the query, and the
// model it found, so a query that answered nothing on one device can say where the
// model lives instead of leaving a person to think the tool has never heard of it.
// The first device in the registry order that carries it wins, and an empty query
// finds nothing.
func Finding(query string) (device, model string) {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return "", ""
	}
	for _, info := range devices.All() {
		catalog, err := Lookup(info.Name)
		if err != nil {
			continue
		}
		for _, in := range catalog {
			if strings.Contains(strings.ToLower(in.Hardware()), q) {
				return info.Name, in.Name
			}
		}
	}
	return "", ""
}

// Character is the gain class the catalogs state for a piece of hardware, and the
// model that states it. It is this tool's own knowledge base read across devices:
// a device whose catalog tags nothing still brings the hardware with it, and
// another device's catalog may say what that hardware sounds like.
type Character struct {
	Gain  string
	Model string
}

// characterEvidence is how many hardware words a model has to share with the
// hardware asked about before its class counts as a statement about that
// hardware: one word is often only the brand, and a brand is no gain class.
const characterEvidence = 2

// characterAnswers memoizes CharacterOf: a draft asks about every model of a device
// whose own catalog tags nothing, and the catalogs do not change while it runs.
var characterAnswers sync.Map

// CharacterOf finds the class the catalogs state for the hardware a block stands
// for, or nothing when no catalog says.
func CharacterOf(hardware string) (Character, bool) {
	if cached, ok := characterAnswers.Load(hardware); ok {
		answer := cached.(characterAnswer)
		return answer.Character, answer.ok
	}
	character, ok := characterOf(hardware)
	characterAnswers.Store(hardware, characterAnswer{Character: character, ok: ok})
	return character, ok
}

// characterAnswer is one memoized answer.
type characterAnswer struct {
	Character Character
	ok        bool
}

// characterOf is the lookup CharacterOf remembers: the hardware's own words first,
// because a model whose own description says "(Clean)" or "Hi Gain" says it best,
// then the catalogs, which have to share a model word rather than only the make.
func characterOf(hardware string) (Character, bool) {
	return characterFrom(catalogs(), hardware)
}

// characterFrom is characterOf over an explicit list of catalogs, so a caller
// building one of them can borrow from the others without a cycle.
func characterFrom(catalogs [][]cookbook.Ingredient, hardware string) (Character, bool) {
	if gain := cookbook.GainOf(cookbook.TagsIn(hardware)); gain != "" {
		return Character{Gain: gain, Model: hardware}, true
	}
	if character, ok := ownModel(catalogs, hardware); ok {
		return character, true
	}
	best, score := nearestCharacter(catalogs, hardware)
	return best, score >= characterEvidence
}

// nearestCharacter is the catalog row that shares the most hardware words with a
// description and, among rows that share as many, the one whose description is
// mostly those words - a model named after the amp beats a blurb that merely
// mentions it. Two rows that fit equally well and state different classes are two
// channels of one amp, and a description that names no channel does not say
// which, so a true tie answers nothing rather than letting row order decide.
func nearestCharacter(catalogs [][]cookbook.Ingredient, hardware string) (Character, int) {
	wanted := cookbook.HardwareWords(hardware)
	var (
		best = fit{}
		tied bool
	)
	for _, catalog := range catalogs {
		for _, item := range catalog {
			candidate, match := characterOfItem(wanted, hardware, item)
			if match.shared == 0 {
				continue
			}
			switch {
			case match.betterThan(best.match):
				best, tied = fit{character: candidate, match: match}, false
			case match == best.match && candidate.Gain != best.character.Gain:
				tied = true
			}
		}
	}
	if tied {
		return Character{}, 0
	}
	return best.character, best.match.shared
}

// fit is one candidate's answer and how well it fits.
type fit struct {
	character Character
	match     match
}

// match is how a catalog row fits a description: the hardware words it shares,
// and how many it carries that the description does not (its precision).
type match struct {
	shared int
	extra  int
}

// betterThan reports whether one fit outranks another: more shared words first,
// then the tighter description.
func (m match) betterThan(other match) bool {
	if m.shared != other.shared {
		return m.shared > other.shared
	}
	return m.extra < other.extra
}

// characterOfItem is one catalog row's answer and how well it fits: zero shared
// words when the row is not an amp, states no class, shares no model word with
// the hardware, or names a different channel or model number of the same family.
// The model number is read from the row's name and its reference alike, because
// a row called "Cali Crunch" states which Mark it stands for only in the
// reference ("Mesa/Boogie Mark I").
func characterOfItem(wanted map[string]bool, hardware string, item cookbook.Ingredient) (Character, match) {
	if item.Kind != cookbook.KindAmp && item.Kind != cookbook.KindBassAmp {
		return Character{}, match{}
	}
	gain := cookbook.GainOf(item.Tags)
	described := item.Name + " " + item.Ref
	theirs := cookbook.HardwareWords(described)
	shared := cookbook.SharedHardware(wanted, theirs)
	if gain == "" || shared == 0 || cookbook.SharedModels(wanted, theirs) == 0 || !sameModel(hardware, described) {
		return Character{}, match{}
	}
	return Character{Gain: gain, Model: item.Name}, match{shared: shared, extra: len(theirs) - shared}
}

// ownModel is the catalog row a hardware string names: the longest model name
// the string starts with. This needs no shared-word evidence, because the string
// IS that model - the rule that stops a brand being taken for a class must not
// make a model unreadable from the catalog that lists it.
func ownModel(catalogs [][]cookbook.Ingredient, hardware string) (Character, bool) {
	words := cookbook.ModelWords(hardware)
	var (
		best    Character
		longest int
	)
	for _, catalog := range catalogs {
		for _, item := range catalog {
			if item.Kind != cookbook.KindAmp && item.Kind != cookbook.KindBassAmp {
				continue
			}
			gain, name := cookbook.GainOf(item.Tags), cookbook.ModelWords(item.Name)
			if gain == "" || len(name) == 0 || len(name) <= longest || len(name) > len(words) {
				continue
			}
			if !sameWords(name, words[:len(name)]) {
				continue
			}
			best, longest = Character{Gain: gain, Model: item.Name}, len(name)
		}
	}
	return best, longest > 0
}

// sameWords reports whether two word lists are the same words in the same order.
func sameWords(left, right []string) bool {
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

// sameModel reports whether a candidate model is the one a hardware string
// names rather than a sibling of it. A marker a name omits says nothing, so it
// agrees with everything.
func sameModel(hardware, candidate string) bool {
	wanted, theirs := cookbook.ChannelMarker(hardware), cookbook.ChannelMarker(candidate)
	if wanted != "" && theirs != "" && wanted != theirs {
		return false
	}
	return numbersAgree(cookbook.ModelNumbers(hardware), cookbook.ModelNumbers(candidate))
}

// numbersAgree reports whether a candidate's numbers are the query's: a model
// that states a number the query does not is another model of the family.
func numbersAgree(wanted, theirs map[string]bool) bool {
	for number := range theirs {
		if !wanted[number] {
			return false
		}
	}
	return true
}

// Cabinet is the speaker configuration the catalogs state for a cabinet's
// hardware, and the model that states it.
type Cabinet struct {
	Class string
	Model string
}

// CabinetClassOf reads a cabinet's speaker configuration from whichever catalog
// states it, by the same rule a gain class is read: hardware another device
// models carries its speakers with it.
func CabinetClassOf(hardware string) (Cabinet, bool) {
	wanted := cookbook.HardwareWords(hardware)
	var (
		best  Cabinet
		score int
	)
	for _, catalog := range catalogs() {
		for _, item := range catalog {
			if item.Kind != cookbook.KindCab {
				continue
			}
			class := cookbook.CabClass(item.Name, item.Ref)
			match := cookbook.SharedHardware(wanted, cookbook.HardwareWords(item.Name+" "+item.Ref))
			if class == "" || match <= score {
				continue
			}
			best, score = Cabinet{Class: class, Model: item.Name}, match
		}
	}
	return best, score >= characterEvidence
}

// catalogs is every catalog this tool can read, which is what makes a harvest
// able to read a character no single device states.
func catalogs() [][]cookbook.Ingredient {
	others := otherCatalogs()
	out := [][]cookbook.Ingredient{others[0], others[1], others[2], fromGP200(others), fromNUX(others)}
	return append(out, others[3:]...)
}

// otherCatalogs is every catalog except the GP-200's, in the order the character
// search reads them. The GP-200's own amps borrow a class from these, so it
// cannot be among them without a cycle.
func otherCatalogs() [][]cookbook.Ingredient {
	defaultModel := mooer.Default()
	out := [][]cookbook.Ingredient{fromGigboard(), fromQC(), fromWaza(), fromMooer(defaultModel, mooerSources(defaultModel))}
	for _, model := range thr.Models() {
		out = append(out, fromTHR(model))
	}
	return out
}

// familyCatalog is the catalog of a device named by its family: the Gigboard, the
// Quad Cortex and the Waza Air have one model each, and the Mooer family means
// whichever unit the file came off.
func familyCatalog(device string) ([]cookbook.Ingredient, bool) {
	switch device {
	case "gigboard", "headrush", "headrush-gigboard":
		return fromGigboard(), true
	case "quad-cortex", "quad cortex", "qc", "neural-dsp-quad-cortex":
		return fromQC(), true
	case "wazaair", "waza", "waza-air", "boss-waza-air":
		return fromWaza(), true
	case "mooer":
		// The file names the model and the preset format is shared, so the family
		// name resolves to the default one's catalog.
		m := mooer.Default()
		return fromMooer(m, mooerSources(m)), true
	case "nux":
		// Both NUX Mighty units share one catalog, so the family name resolves to
		// the default unit's list.
		return fromNUX(otherCatalogs()), true
	case "nux-mk2":
		// The two Mighty Amp units share one catalog too.
		return fromNUXMK2(otherCatalogs()), true
	}
	return nil, false
}

// modelCatalog is the catalog of a device named by its model, which is how a file
// that says which unit it came off is read.
func modelCatalog(device string) ([]cookbook.Ingredient, bool) {
	for _, m := range gp200.Models() {
		if strings.EqualFold(m.Name, device) {
			return fromGP200(otherCatalogs()), true
		}
	}
	for _, m := range mooer.Models() {
		if strings.EqualFold(m.Name, device) {
			return fromMooer(m, mooerSources(m)), true
		}
	}
	for _, t := range thr.Models() {
		if strings.EqualFold(t.Name, device) {
			return fromTHR(t), true
		}
	}
	return mightyCatalog(device)
}

// mightyCatalog is the Mighty catalog a device name stands for, either family:
// a unit of the Plug Pro family answers with the shared Mighty list, a unit of
// the Mighty Amp family with its own.
func mightyCatalog(device string) ([]cookbook.Ingredient, bool) {
	for _, m := range nux.Models() {
		if strings.EqualFold(m.Name, device) {
			return fromMightyUnit(m, otherCatalogs()), true
		}
	}
	if unitListed(device, nuxmk2.Models(), func(m nuxmk2.Model) string { return m.Name }) {
		return fromNUXMK2(otherCatalogs()), true
	}
	return nil, false
}

// unitListed reports whether a name is one of the units a backend lists.
func unitListed[T any](device string, models []T, name func(T) string) bool {
	return slices.ContainsFunc(models, func(m T) bool { return strings.EqualFold(name(m), device) })
}

func fromGigboard() []cookbook.Ingredient {
	cat := catalog.New()
	ampParams := gigboardParamNames(cat, "Amp")
	cabParams := gigboardParamNames(cat, "Cab")
	var out []cookbook.Ingredient
	for _, a := range cat.Amps() {
		kind := cookbook.KindAmp
		if a.Bass {
			kind = cookbook.KindBassAmp
		}
		extra := append([]string{}, a.Style...)
		extra = append(extra, a.Brand)
		in := cookbook.NewIngredient("gigboard", kind, a.Model, a.ModeledAfter, kind, a.Gain,
			strings.Join(extra, " ")+" "+a.Description)
		in.Params = ampParams
		out = append(out, in)
	}
	for _, c := range cat.Cabs() {
		in := cookbook.NewIngredient("gigboard", cookbook.KindCab, c.Model, c.ModeledAfter, cookbook.KindCab, "",
			c.Speakers+" "+c.SpeakersRef+" "+c.Description)
		in.Params = cabParams
		out = append(out, in)
	}
	for _, f := range cat.FX() {
		in := cookbook.NewIngredient("gigboard", cookbook.KindFX, f.Name, f.ModeledAfter, cookbook.PrimaryFX(f.Category), "",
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

func fromQC() []cookbook.Ingredient {
	d := qc.Default()
	var out []cookbook.Ingredient
	for _, a := range d.Amps {
		in := cookbook.NewIngredient(d.Name, cookbook.KindAmp, a.Name, a.InspiredBy, cookbook.KindAmp, "", a.Name)
		in.Params = qcParamNames(d, a.ID)
		out = append(out, in)
	}
	for _, a := range d.BassAmps {
		in := cookbook.NewIngredient(d.Name, cookbook.KindBassAmp, a.Name, a.InspiredBy, cookbook.KindBassAmp, "", a.Name)
		in.Params = qcParamNames(d, a.ID)
		out = append(out, in)
	}
	for _, c := range d.Cabs {
		in := cookbook.NewIngredient(d.Name, cookbook.KindCab, c.Name, c.InspiredBy, cookbook.KindCab, "", c.Name)
		in.Params = qcParamNames(d, c.ID)
		out = append(out, in)
	}
	for category, items := range d.Effects {
		for _, f := range items {
			in := cookbook.NewIngredient(d.Name, cookbook.KindFX, f.Name, f.InspiredBy, cookbook.PrimaryFX(category), "", f.Name)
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

func fromWaza() []cookbook.Ingredient {
	d := waza.Default()
	var out []cookbook.Ingredient
	ampParams := []string{"Gain", "Volume", "Bass", "Middle", "Treble", "Presence"}
	boosterParams := []string{"Drive", "Bottom", "Tone", "Solo Level", "Level", "Direct Mix"}
	delayParams := []string{"Time", "Feedback", "Level", "Direct Mix"}
	reverbParams := []string{"Time", "Pre Delay", "Level", "Direct Mix"}
	for _, a := range d.Amps {
		in := cookbook.NewIngredient(d.Name, cookbook.KindAmp, a.Name, a.InspiredBy, cookbook.KindAmp, "", a.Name)
		in.Params = ampParams
		out = append(out, in)
	}
	for _, b := range d.Boosters {
		in := cookbook.NewIngredient(d.Name, cookbook.KindFX, b.Name, b.InspiredBy, "drive", "", b.Name)
		in.Params = boosterParams
		out = append(out, in)
	}
	for _, f := range d.ModFX {
		out = append(out, cookbook.NewIngredient(d.Name, cookbook.KindFX, f.Name, f.InspiredBy, "mod", "", f.Name))
	}
	for _, f := range d.Delays {
		in := cookbook.NewIngredient(d.Name, cookbook.KindFX, f.Name, f.InspiredBy, "delay", "", f.Name)
		in.Params = delayParams
		out = append(out, in)
	}
	for _, f := range d.Reverbs {
		in := cookbook.NewIngredient(d.Name, cookbook.KindFX, f.Name, f.InspiredBy, "reverb", "", f.Name)
		in.Params = reverbParams
		out = append(out, in)
	}
	return out
}

// fromMooer reduces one model's catalog. An amp's class is its own model's manual
// where that states one, and otherwise what another catalog says about the same
// hardware - sources is that list. A model built as a source passes none, so no
// model can borrow from one that borrows from it.
func fromMooer(m mooer.Model, sources [][]cookbook.Ingredient) []cookbook.Ingredient {
	var out []cookbook.Ingredient
	for _, a := range m.Amps {
		kind := cookbook.KindAmp
		if mooer.IsBassAmp(a.Name) {
			kind = cookbook.KindBassAmp
		}
		in := cookbook.NewIngredient(m.Name, kind, a.Name, a.InspiredBy, kind,
			mooerAmpGain(a, kind, sources), a.Name)
		in.Params = mooer.ModuleKnobs("amp")
		out = append(out, in)
	}
	for _, c := range m.Cabs {
		in := cookbook.NewIngredient(m.Name, cookbook.KindCab, c.Name, c.InspiredBy, cookbook.KindCab, "", c.Name)
		in.Params = mooer.ModuleKnobs("cab")
		out = append(out, in)
	}
	for module, items := range m.Effects {
		for _, f := range items {
			in := cookbook.NewIngredient(m.Name, cookbook.KindFX, f.Name, f.InspiredBy, cookbook.PrimaryFX(module), "", f.Name)
			in.Params = mooer.ModuleKnobsFor(m.Name, module, f.Name)
			out = append(out, in)
		}
	}
	return out
}

// mooerAmpGain is the gain class of a Mooer amp: the model's own manual first,
// then whatever another catalog states for the same hardware. A bass amp carries
// no guitar class, and an amp nobody classes stays unread so a caller can tell
// "clean" from "not documented".
func mooerAmpGain(a mooer.Item, kind string, sources [][]cookbook.Ingredient) string {
	if kind != cookbook.KindAmp {
		return ""
	}
	if class := mooer.GainClass(a.Name); class != "" {
		return class
	}
	if character, ok := characterFrom(sources, a.Name+" "+a.InspiredBy); ok {
		return character.Gain
	}
	return ""
}

// mooerSources are the catalogs a Mooer model may borrow an amp's class from:
// every other device this tool reads, and every other Mooer model, built without
// sources of its own so the composition cannot cycle.
func mooerSources(m mooer.Model) [][]cookbook.Ingredient {
	out := [][]cookbook.Ingredient{fromGigboard(), fromQC(), fromWaza()}
	for _, other := range mooer.Models() {
		if !strings.EqualFold(other.Name, m.Name) {
			out = append(out, fromMooer(other, nil))
		}
	}
	for _, t := range thr.Models() {
		out = append(out, fromTHR(t))
	}
	return out
}

func fromTHR(t thr.Device) []cookbook.Ingredient {
	var out []cookbook.Ingredient
	ampParams := []string{"Gain", "Master", "Bass", "Mid", "Treble"}
	modParams := []string{"Speed", "Depth", "PreDelay", "Feedback", "Mix"}
	echoParams := []string{"Time", "Feedback", "Bass", "Treble", "Mix"}
	reverbParams := []string{"Level", "Decay", "PreDelay", "Tone", "Mix"}
	for _, a := range t.Amps {
		// The THR's BASS selector group is a real bass amp family (Eden/
		// Markbass, Mesa Subway, Marshall Bass), so it carries the bassamp kind
		// like the Gigboard's and the Cortex's bass amps do.
		kind := cookbook.KindAmp
		if strings.EqualFold(a.Type, "BASS") {
			kind = cookbook.KindBassAmp
		}
		in := cookbook.NewIngredient(t.Name, kind, a.Name, a.InspiredBy, kind, "", a.Name+" "+a.Description)
		in.Params = ampParams
		out = append(out, in)
	}
	for _, c := range t.Cabs {
		out = append(out, cookbook.NewIngredient(t.Name, cookbook.KindCab, c.Name, c.InspiredBy, cookbook.KindCab, "", c.Name))
	}
	for _, f := range t.Modulation {
		in := cookbook.NewIngredient(t.Name, cookbook.KindFX, f.Name, f.InspiredBy, "mod", "", f.Name)
		in.Params = modParams
		out = append(out, in)
	}
	for _, f := range t.Echo {
		in := cookbook.NewIngredient(t.Name, cookbook.KindFX, f.Name, f.InspiredBy, "delay", "", f.Name)
		in.Params = echoParams
		out = append(out, in)
	}
	for _, f := range t.Reverb {
		in := cookbook.NewIngredient(t.Name, cookbook.KindFX, f.Name, f.InspiredBy, "reverb", "", f.Name)
		in.Params = reverbParams
		out = append(out, in)
	}
	// The compressor and the noise gate are always in the chain, so they are
	// ingredients like any effect even though the catalog has no list for
	// them.
	comp := cookbook.NewIngredient(t.Name, cookbook.KindFX, "Compressor", "", "comp", "", "compressor")
	comp.Params = []string{"Sustain", "Level"}
	out = append(out, comp)
	gate := cookbook.NewIngredient(t.Name, cookbook.KindFX, "Noise Gate", "", "gate", "", "noise gate")
	gate.Params = []string{"Threshold", "Decay"}
	out = append(out, gate)
	return out
}

// fromGP200 reduces the GP-200's shared catalog to ingredients. Its eleven
// blocks are fixed-function, so the module a model sits in carries the primary
// feature tag (DST is drive, DLY is delay, …) the way a Mooer module does.
func fromGP200(others [][]cookbook.Ingredient) []cookbook.Ingredient {
	d := gp200.Default()
	var out []cookbook.Ingredient
	for _, a := range gp200.Amps() {
		kind := cookbook.KindAmp
		if gp200.IsBassAmp(a.Name) {
			kind = cookbook.KindBassAmp
		}
		out = append(out, gp200Ingredient(d.Name, kind, kind, a, others))
	}
	for _, c := range gp200.Cabs() {
		out = append(out, gp200Ingredient(d.Name, cookbook.KindCab, cookbook.KindCab, c, others))
	}
	for _, e := range gp200.Effects() {
		if strings.EqualFold(e.Module, "AMP") || strings.EqualFold(e.Module, "CAB") {
			continue
		}
		out = append(out, gp200Ingredient(d.Name, cookbook.KindFX, cookbook.PrimaryFX(e.Module), e, others))
	}
	return out
}

// gp200Ingredient reduces one catalog entry. An amp's gain class is the
// manual's own category where it states one, and otherwise what another
// catalog says about the hardware the model stands for - the same rule Harvest
// applies to a preset whose device says nothing.
func gp200Ingredient(device, kind, primary string, e gp200.Effect, others [][]cookbook.Ingredient) cookbook.Ingredient {
	ref := gp200.InspiredBy(e.Name)
	gain := ""
	if kind == cookbook.KindAmp {
		gain = gp200Gain(e.Name, ref, others)
	}
	in := cookbook.NewIngredient(device, kind, e.Name, ref, primary, gain, e.Name+" "+e.Module)
	in.Params = gp200ParamNames(e.Code)
	return in
}

// fromNUX reduces the NUX Mighty catalog to ingredients. Its heads are
// fixed-function modules, so the head a model sits on carries the primary
// feature tag (the amp head amps, the delay head delays, …) the way a Mooer
// module or a GP-200 block does.
func fromNUX(others [][]cookbook.Ingredient) []cookbook.Ingredient {
	d := nux.Default()
	var out []cookbook.Ingredient
	for _, a := range nux.Amps() {
		kind := cookbook.KindAmp
		if nux.IsBassAmp(a.Name) {
			kind = cookbook.KindBassAmp
		}
		out = append(out, nuxIngredient(d.Name, kind, kind, a, others))
	}
	for _, c := range nux.Cabs() {
		out = append(out, nuxIngredient(d.Name, cookbook.KindCab, cookbook.KindCab, c, others))
	}
	for _, h := range nux.Heads() {
		if h.Key == nux.HeadAmp || h.Key == nux.HeadCab || h.Key == nux.HeadWah {
			continue
		}
		for _, e := range nux.Effects(h.Key) {
			out = append(out, nuxIngredient(d.Name, cookbook.KindFX, nuxPrimaryFX(h.Key), e, others))
		}
	}
	return out
}

// nuxIngredient reduces one catalog entry. An amp's gain class is the one the
// catalog states for the model; a model the catalog leaves unclassed borrows
// whatever another device's catalog says about the hardware it stands for —
// the same rule the GP-200 uses for an amp its manual leaves uncategorised.
func nuxIngredient(device, kind, primary string, e nux.Effect, others [][]cookbook.Ingredient) cookbook.Ingredient {
	ref := nux.InspiredBy(e)
	gain := ""
	if kind == cookbook.KindAmp {
		gain = e.Gain
		if gain == "" {
			if character, ok := characterFrom(others, e.Name+" "+ref); ok {
				gain = character.Gain
			}
		}
	}
	in := cookbook.NewIngredient(device, kind, e.Name, ref, primary, gain, e.Name+" "+e.Category+" "+e.Head)
	in.Aliases = nux.Aliases(e)
	in.Params = nuxParamNames(e)
	return in
}

// fromNUXMK2 reduces the Mighty Amp catalog to ingredients. The amplifier,
// cabinet and gate models are the shared Mighty ones; the four effect heads
// hold the unit's own lists.
func fromNUXMK2(others [][]cookbook.Ingredient) []cookbook.Ingredient {
	d := nuxmk2.Default()
	var out []cookbook.Ingredient
	for _, a := range nuxmk2.Amps() {
		kind := cookbook.KindAmp
		if nuxmk2.IsBassAmp(a.Name) {
			kind = cookbook.KindBassAmp
		}
		out = append(out, nuxmk2Ingredient(d.Name, kind, kind, a, others))
	}
	for _, c := range nuxmk2.Cabs() {
		out = append(out, nuxmk2Ingredient(d.Name, cookbook.KindCab, cookbook.KindCab, c, others))
	}
	for _, e := range nuxmk2.Effects(nuxmk2.HeadGate) {
		out = append(out, nuxmk2Ingredient(d.Name, cookbook.KindFX, cookbook.PrimaryFX("gate"), e, others))
	}
	for _, h := range nuxmk2.Heads() {
		if h.Key == nuxmk2.HeadAmp || h.Key == nuxmk2.HeadCab || h.Key == nuxmk2.HeadGate {
			continue
		}
		for _, e := range nuxmk2.Effects(h.Key) {
			out = append(out, nuxmk2Ingredient(d.Name, cookbook.KindFX, nuxPrimaryFX(h.Key), e, others))
		}
	}
	return out
}

// nuxmk2Ingredient reduces one Mighty Amp catalog entry, the way nuxIngredient
// reduces a Plug Pro one: the gain class is the catalog's own, and a model the
// catalog leaves unclassed borrows what another catalog says about the
// hardware it stands for.
func nuxmk2Ingredient(device, kind, primary string, e nux.Effect, others [][]cookbook.Ingredient) cookbook.Ingredient {
	ref := nuxmk2.InspiredBy(e)
	gain := ""
	if kind == cookbook.KindAmp {
		gain = e.Gain
		if gain == "" {
			if character, ok := characterFrom(others, e.Name+" "+ref); ok {
				gain = character.Gain
			}
		}
	}
	in := cookbook.NewIngredient(device, kind, e.Name, ref, primary, gain, e.Name+" "+e.Head)
	in.Aliases = nuxmk2.Aliases(e)
	in.Params = nuxParamNames(e)
	return in
}

// fromMightyUnit reduces one Mighty unit: the shared Mighty catalog for the
// Plug Pro and the Space, the unit's own tables for a guitar combo that runs a
// shorter list (the Mighty 40 MKII).
func fromMightyUnit(m nux.Model, others [][]cookbook.Ingredient) []cookbook.Ingredient {
	if strings.EqualFold(m.Name, "mighty40mk2") {
		return fromMighty40(m.Name, others)
	}
	return fromNUX(others)
}

// fromMighty40 reduces the Mighty 40 MKII catalog: its guitar-only amplifier
// list, no cabinets, and its shorter effect lists.
func fromMighty40(device string, others [][]cookbook.Ingredient) []cookbook.Ingredient {
	var out []cookbook.Ingredient
	for _, a := range nux.Mighty40.Effects(nux.HeadAmp) {
		kind := cookbook.KindAmp
		if nux.Mighty40.IsBassAmp(a.Name) {
			kind = cookbook.KindBassAmp
		}
		out = append(out, nuxIngredient(device, kind, kind, a, others))
	}
	for _, h := range nux.Heads() {
		if h.Key == nux.HeadAmp || h.Key == nux.HeadCab || h.Key == nux.HeadWah {
			continue
		}
		for _, e := range nux.Mighty40.Effects(h.Key) {
			out = append(out, nuxIngredient(device, cookbook.KindFX, nuxPrimaryFX(h.Key), e, others))
		}
	}
	return out
}

// nuxPrimaryFX is the primary feature tag of a NUX head: the head's own key is
// the tag the cookbook speaks, except the drive head, which is named for what
// it holds.
func nuxPrimaryFX(head string) string {
	if head == nux.HeadEFX {
		return cookbook.PrimaryFX("drive")
	}
	return cookbook.PrimaryFX(head)
}

// nuxParamNames returns a model's parameter names in a stable order.
func nuxParamNames(e nux.Effect) []string {
	out := make([]string, 0, len(e.Params))
	for _, p := range e.Params {
		out = append(out, p.Name)
	}
	sort.Strings(out)
	return out
}

// gp200Gain is the gain class of an amp. The manual's own category wins over a
// class another device's catalog states for the same hardware: a vendor naming
// its own model's gain stage is the better witness, and the borrow stays only
// for a model the manual does not categorize at all (a NAM slot).
func gp200Gain(name, ref string, others [][]cookbook.Ingredient) string {
	if category, ok := gp200.AmpType(name); ok {
		return gainFromAmpType(category)
	}
	if character, ok := characterFrom(others, name+" "+ref); ok {
		return character.Gain
	}
	return ""
}

// gainFromAmpType maps the manual's categories onto the classes this tool
// speaks. Drive is crunch - a driven channel, not yet the saturated lead that
// makes a Hi Gain model - and Bass and Acoustic are not guitar gain stages, so
// they carry no class.
func gainFromAmpType(category string) string {
	switch category {
	case "Clean":
		return "clean"
	case "Drive":
		return "crunch"
	case "Hi Gain":
		return "highgain"
	}
	return ""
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

// Find lists the models a device can be asked for, filtered by kind and by words
// that must each appear in the model's name, the hardware it emulates, or its
// tags. It is what answers "which names may I pass to --amp", for every device,
// where the rich catalog listing covers only the Gigboard.
func Find(device, kind string, words []string) ([]cookbook.Ingredient, error) {
	catalog, err := Lookup(device)
	if err != nil {
		return nil, err
	}
	out := make([]cookbook.Ingredient, 0, len(catalog))
	for _, ing := range catalog {
		if kind != "" && !kindMatches(kind, ing.Kind) {
			continue
		}
		if !hasWords(ing, words) {
			continue
		}
		out = append(out, ing)
	}
	return out, nil
}

// kindMatches reads "amp" as both amp kinds, because a person asking for the amps
// of a device means the bass amps too.
func kindMatches(want, kind string) bool {
	switch strings.ToLower(strings.TrimSpace(want)) {
	case "amp":
		return kind == cookbook.KindAmp || kind == cookbook.KindBassAmp
	case "cab":
		return kind == cookbook.KindCab
	case "fx", "effect":
		return kind == cookbook.KindFX
	}
	return kind == want
}

// hasWords reports whether every word is somewhere in the entry.
// hasWords reports whether a model answers every word asked of it. A word is
// looked for in the model's name, the hardware it stands for, the names it
// also goes by and its tags, with case and the separators a name is written
// with left out: "jtm45" finds "JTM 45", "dc30" finds "Matchless DC30".
func hasWords(ing cookbook.Ingredient, words []string) bool {
	haystack := strings.ToLower(strings.Join(append([]string{ing.Name, ing.Ref, strings.Join(ing.Aliases, " ")}, ing.Tags...), " "))
	squeezed := cookbook.Compact(haystack)
	for _, word := range words {
		asked := strings.ToLower(strings.TrimSpace(word))
		if strings.Contains(haystack, asked) {
			continue
		}
		if compact := cookbook.Compact(word); compact != "" && strings.Contains(squeezed, compact) {
			continue
		}
		return false
	}
	return true
}
