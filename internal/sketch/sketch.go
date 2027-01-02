// Package sketch turns a recording into the first draft of a preset: the audio
// analysis names the ingredients, the target device's catalog supplies the
// models, and the design tools set the knobs. Nothing here is learned from
// another preset - a sketch comes from the sound alone - so every choice is
// written into the preset's hints for a translator or a human to check.
//
// The draft is a device-neutral intermediate representation, not a device file:
// the converter plans it onto any writer the tool has, which is where the
// target's own limits are applied and reported.
package sketch

import (
	"fmt"
	"sort"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/voicing"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// Source is the source identifier a sketched preset carries: it was derived
// from a recording rather than read off a device.
const Source = xchange.SourceSketch

// Result is a sketched preset and the assumptions it rests on.
type Result struct {
	Preset xchange.Preset
	// Notes are the assumptions a person should check before playing: a cab
	// nobody measured, a tag the device has no model for, a knob it does not
	// have. They are not errors - a draft is still a draft - but each one is a
	// place where the recording did not decide and the sketch had to.
	Notes []string
}

// Device is the catalog name for a target device. Most devices have one
// catalog; the Mooer's are per model, so there the model names it.
func Device(device, model string) (string, error) {
	if strings.EqualFold(strings.TrimSpace(device), "mooer") {
		if strings.TrimSpace(model) == "" {
			return "", fmt.Errorf("a Mooer target needs its model, for example GE150")
		}
		return model, nil
	}
	return device, nil
}

// catalogFor is the catalog a draft is made against. A device that names several
// models needs the model: drafting against the family would pick one of them
// silently, and the device's writer would then refuse the model the draft chose.
func catalogFor(device string) ([]cookbook.Ingredient, error) {
	if _, err := Device(device, ""); err != nil {
		return nil, err
	}
	return ingredients.Lookup(device)
}

// FromProfile sketches the first draft of a preset for device, named name.
// device is a catalog name: any id ingredients.Lookup accepts (see Device).
func FromProfile(p audio.Profile, device, name string, opts ...Option) (Result, error) {
	panel := voicing.Suggest(p)
	catalog, err := catalogFor(device)
	if err != nil {
		return Result{}, err
	}
	return draft(catalog, &panel, recipe.FromProfile(p), device, name, opts...)
}

// FromRecipe drafts a preset from a recipe that was written down rather than
// measured - a starting point from the library - and, when a profile comes with
// it, takes the front-panel knobs from that.
func FromRecipe(rec recipe.Recipe, p *audio.Profile, device, name string, opts ...Option) (Result, error) {
	catalog, err := catalogFor(device)
	if err != nil {
		return Result{}, err
	}
	var panel *voicing.Suggestion
	if p != nil {
		suggested := voicing.Suggest(*p)
		panel = &suggested
	}
	return draft(catalog, panel, rec, device, name, opts...)
}

// An Option changes one decision a draft would otherwise make from the catalog's
// own order: the amp, the cabinet, an effect. A person who knows what they want
// says so, and the draft stops guessing.
type Option func(*sketch)

// WithAmp names the amp model instead of the one the gain class picks. It is how
// a device whose catalog does not tag its amps by gain character stops returning
// its first model every time.
func WithAmp(model string) Option { return func(s *sketch) { s.ampModel = model } }

// Choices turns the two models a command line can name into options, skipping
// the ones nobody named.
func Choices(amp, cab string) []Option {
	var opts []Option
	if strings.TrimSpace(amp) != "" {
		opts = append(opts, WithAmp(amp))
	}
	if strings.TrimSpace(cab) != "" {
		opts = append(opts, WithCab(cab))
	}
	return opts
}

// WithCab names the cabinet model instead of the one the draft picks.
func WithCab(model string) Option { return func(s *sketch) { s.cabModel = model } }

// draft is the one path both entrances take: a recipe in, a preset and its
// assumptions out.
func draft(catalog []cookbook.Ingredient, panel *voicing.Suggestion, rec recipe.Recipe, device, name string,
	opts ...Option) (Result, error) {
	s := &sketch{device: device, catalog: catalog, recipe: rec, measured: panel != nil}
	for _, option := range opts {
		option(s)
	}
	if panel != nil {
		s.panel = s.verifiedPanel(*panel)
	}
	preset, err := s.build(name)
	if err != nil {
		return Result{}, err
	}
	// A partial catalog is a fact about the device, so the draft says it: every
	// "the catalog names no ..." note above is about what this build lists, not
	// about what the device has.
	if note := devices.Note(device); note != "" {
		s.note("%s: %s", s.deviceName(), note)
	}
	return Result{Preset: preset, Notes: s.notes}, nil
}

// sketch is one run: the catalog it chooses from, the recipe it fills in and the
// assumptions it has had to make so far.
type sketch struct {
	device  string
	catalog []cookbook.Ingredient
	recipe  recipe.Recipe
	// measured says the front-panel knobs came from a recording, so an empty
	// panel means the device has no verified row rather than that nobody
	// measured anything.
	measured bool
	panel    voicing.DeviceView
	// ampModel and cabModel are the models a person named, empty when the draft
	// chooses.
	ampModel string
	cabModel string
	// ampKind is the kind of the amp block the draft built, which is the kind of
	// the model chosen rather than of the ingredient asked for: a person may name
	// a bass amp for a clean tone.
	ampKind string
	// ampBlock is the amp the draft settled on. The cabinet is chosen after it,
	// because the amp is what says whose speaker is in the room.
	ampBlock xchange.Block
	notes    []string
}

// build lays the chain out as a guitar sees it: the pedals, then the amp, then
// the cab.
func (s *sketch) build(name string) (xchange.Preset, error) {
	if err := s.checkNamedModels(); err != nil {
		return xchange.Preset{}, err
	}
	amp, err := s.amp()
	if err != nil {
		return xchange.Preset{}, err
	}
	chain, at := xchange.NewChain()
	for _, ing := range pedals(s.recipe.Ingredients) {
		if block, ok := s.effect(ing); ok {
			at = chain.Block(at, block)
		}
	}
	at = chain.Block(at, amp)
	cab, ok, err := s.cab()
	if err != nil {
		return xchange.Preset{}, err
	}
	if ok {
		at = chain.Block(at, cab)
	}
	preset := xchange.Preset{
		Version:      xchange.CurrentVersion,
		Name:         name,
		Source:       Source,
		SketchDevice: s.device,
		TempoBPM:     s.recipe.TempoBPM,
		Graph:        chain.Graph(at),
	}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("sketch %q: %w", name, err)
	}
	return preset, nil
}

// amp is the block the whole draft rests on, so a recording whose gain could not
// be measured gets no draft at all rather than a guessed amp.
func (s *sketch) amp() (xchange.Block, error) {
	ing, ok := s.ampIngredient()
	if !ok {
		return xchange.Block{}, fmt.Errorf("the recording's gain could not be measured, so there is no amp to choose")
	}
	model, err := s.ampModelFor(ing)
	if err != nil {
		return xchange.Block{}, err
	}
	s.ampKind = model.Kind
	s.ampBlock = xchange.Block{
		Model:   model.Name,
		BasedOn: model.Ref,
		Role:    ampRole(model.Kind),
		Enabled: true,
		Params:  s.toneParams(ing, model),
		Hint:    s.hintFor(ing, model),
	}
	return s.ampBlock, nil
}

// checkNamedModels refuses a model the device does not have before anything is
// drafted, so a typo is one clear error rather than a quiet substitution.
func (s *sketch) checkNamedModels() error {
	for _, named := range []struct {
		model string
		kinds []string
	}{{s.ampModel, []string{cookbook.KindAmp, cookbook.KindBassAmp}}, {s.cabModel, []string{cookbook.KindCab}}} {
		if strings.TrimSpace(named.model) == "" {
			continue
		}
		if _, err := s.named(named.model, named.kinds...); err != nil {
			return err
		}
	}
	return nil
}

// ampModelFor is the amp model to draft with: the one a person named, else the
// catalog's answer for the gain class, else its nearest neighbour, else its first
// amp with a note.
func (s *sketch) ampModelFor(ing recipe.Ingredient) (cookbook.Ingredient, error) {
	if strings.TrimSpace(s.ampModel) != "" {
		// The name was accepted among both amplifier kinds when the draft started,
		// so the one that carries it decides what kind the block is.
		return s.named(s.ampModel, cookbook.KindAmp, cookbook.KindBassAmp)
	}
	if ing.Kind == cookbook.KindBassAmp {
		return s.bassAmpFor(ing)
	}
	model, tagged := s.pick(ing.Tag, ing.Kind)
	if tagged {
		return model, nil
	}
	if model, match := s.sameHardware(ing, ing.Kind); match > 0 {
		s.noteAmpHardware(ing, model, match)
		return model, nil
	}
	if model, ok := s.nearestGain(ing); ok {
		s.note("the %s has no %s amp, so %s, the nearest it has, stands in",
			s.deviceName(), ing.Tag, model.Name)
		return model, nil
	}
	return s.ampFailingAClass(ing)
}

// bassAmpFor is the bass amp a draft takes. A bass amp carries no guitar gain
// class, so the measured class says nothing about which one to use: the hardware
// a recipe names decides, and otherwise the device's first bass amp stands in,
// with a note that says exactly that.
func (s *sketch) bassAmpFor(ing recipe.Ingredient) (cookbook.Ingredient, error) {
	if model, match := s.sameHardware(ing, ing.Kind); match > 0 {
		s.noteAmpHardware(ing, model, match)
		return model, nil
	}
	if model, ok := s.namedBassAmp(); ok {
		s.note("a bass tone takes a bass amp, so %s, the %s's first named one, stands in",
			model.Name, s.deviceName())
		return model, nil
	}
	if model, ok := s.firstOfKind(ing.Kind); ok {
		s.note("a bass tone takes a bass amp, so %s, the %s's first, stands in", model.Name, s.deviceName())
		return model, nil
	}
	// A device may have no bass amp at all, and a bass tone played through one of
	// its amps beats no preset: the voice asked for decides, and the draft says
	// the device has no bass amp.
	if model, ok := s.nearestGain(ing); ok {
		s.note("the %s has no bass amp, so %s, the nearest it has, stands in", s.deviceName(), model.Name)
		return model, nil
	}
	model, ok := s.firstOfKind(cookbook.KindAmp)
	if !ok {
		return cookbook.Ingredient{}, fmt.Errorf("the %s catalog has no %s block", s.deviceName(), ing.Kind)
	}
	s.note("the %s has no bass amp, so %s, its first amp, stands in", s.deviceName(), model.Name)
	return model, nil
}

// ampFailingAClass is the amp a draft uses when nothing names the class: the front
// panel a preset stores, which says a lot or a little even when the model does not,
// and otherwise the catalog's first, with a note saying which it was.
func (s *sketch) ampFailingAClass(ing recipe.Ingredient) (cookbook.Ingredient, error) {
	if model, ok := s.ampFromDial(ing); ok {
		return model, nil
	}
	model, ok := s.firstOfKind(ing.Kind)
	if !ok {
		return cookbook.Ingredient{}, fmt.Errorf("the %s catalog has no %s block", s.deviceName(), ing.Kind)
	}
	if unread(ing.Tag) {
		s.note("the gain is unread, so %s, the %s's first amp, stands in", model.Name, s.deviceName())
		return model, nil
	}
	s.note("the %s names no %s amp, so %s, its first, stands in", s.deviceName(), ing.Tag, model.Name)
	return model, nil
}

// dialCrunchPercent and dialHighGainPercent are where a gain knob's travel reads as
// crunch and as high gain. The knob is scaled per model - a crunch amp can sit at
// 100 % and a clean one at 50 - so a reading can only say "a lot" or "some", and the
// class it stands in for is the nearest the device has.
const (
	dialCrunchPercent   = 55
	dialHighGainPercent = 80
)

// ampFromDial reads the class off the amp's own gain knob when nothing else states
// one: a preset stores the panel it was played at, so a knob four fifths of the way
// up is a high-gain setting on every amp this tool writes, and the note says the
// reading the choice came from.
func (s *sketch) ampFromDial(ing recipe.Ingredient) (cookbook.Ingredient, bool) {
	percent, stored := ing.Params[recipe.ParamGain]
	if !stored || percent < dialCrunchPercent {
		return cookbook.Ingredient{}, false
	}
	class := "crunch"
	if percent >= dialHighGainPercent {
		class = "highgain"
	}
	model, ok := s.pick(class, ing.Kind)
	if !ok {
		return cookbook.Ingredient{}, false
	}
	s.note("the gain is unread, but the amp's own gain knob is at %g %%, so %s stands in", percent, model.Name)
	return model, true
}

// sameHardware finds the model of another device that stands for the hardware the
// ingredient names. A recipe harvested off one device keeps that identity, which is
// what lets a preset cross over when neither catalog tags the block by character.
func (s *sketch) sameHardware(ing recipe.Ingredient, kind string) (cookbook.Ingredient, int) {
	wanted := cookbook.HardwareWords(ing.Name + " " + ing.Ref)
	best, score := cookbook.Ingredient{}, 0
	for _, model := range s.catalog {
		if !containsKind([]string{kind}, model.Kind) {
			continue
		}
		if match := hardwareMatch(wanted, ing, model); match > score {
			best, score = model, match
		}
	}
	return best, score
}

// sameHardwareConfident is the model that names the same hardware with more than a
// shared word. One word is often a coincidence - "Pure volume control" and "Mooer
// Pure Boost" share only "pure" - so an effect or a cabinet is only claimed when
// two words agree, or when the device carries the block under the same name.
const sameHardwareWords = 2

// hardwareMatch is how strongly a model names the hardware an ingredient came off.
// The block's own name is the strongest evidence there is, so a device that carries
// it under the same name is claimed outright.
func hardwareMatch(wanted map[string]bool, ing recipe.Ingredient, model cookbook.Ingredient) int {
	if strings.EqualFold(strings.TrimSpace(model.Name), strings.TrimSpace(ing.Name)) {
		return sameHardwareWords
	}
	return cookbook.SharedHardware(wanted, cookbook.HardwareWords(model.Name+" "+model.Ref))
}

// unread reports whether a class was never read, which is not the same as a class
// the device does not model.
func unread(tag string) bool { return tag == "" || tag == "unknown" }

// noteDropped says why an effect did not travel: a class the device does not
// model, or a block nobody classified, which is named as the block it is.
func (s *sketch) noteDropped(ing recipe.Ingredient) {
	if ing.Tag == "" || ing.Tag == "unknown" {
		s.note("the %s has nothing for %s, so it is left out", s.deviceName(), nameOf(ing))
		return
	}
	s.note("the %s has no %s model, so %s is left out", s.deviceName(), ing.Tag, nameOf(ing))
}

// nameOf is what a note calls an ingredient: the model it was harvested from, or
// its class when it has no name.
func nameOf(ing recipe.Ingredient) string {
	if ing.Name != "" {
		return ing.Name
	}
	return ing.Tag
}

// gainNeighbours is the order a gain class borrows from when the device has no
// model of its own: an edge-of-breakup take sits between clean and crunch, so a
// catalog that names only one of them gets the crunch side.
var gainNeighbours = map[string][]string{
	"clean":    {"edge"},
	"edge":     {"crunch", "clean"},
	"crunch":   {"edge", "highgain"},
	"highgain": {"crunch"},
}

// nearestGain is the closest gain class the catalog does model.
func (s *sketch) nearestGain(ing recipe.Ingredient) (cookbook.Ingredient, bool) {
	for _, neighbour := range gainNeighbours[ing.Tag] {
		if model, ok := s.pick(neighbour, ing.Kind); ok {
			return model, true
		}
	}
	return cookbook.Ingredient{}, false
}

// named finds the model a person asked for, and says so when the device has no
// such model rather than drafting something else. The name is read the way a
// person writes it: the model's own name or one of its aliases, in any case
// and with any spacing — "jtm45", "JTM 45" and "JTM-45" are one name.
func (s *sketch) named(model string, kinds ...string) (cookbook.Ingredient, error) {
	for _, ing := range s.catalog {
		if !containsKind(kinds, ing.Kind) || !ing.Named(model) {
			continue
		}
		return ing, nil
	}
	near := s.closest(model, kinds)
	if len(near) > 0 {
		return cookbook.Ingredient{}, fmt.Errorf("the %s catalog has no %s called %q; did you mean %s? `models %s` lists them all",
			s.deviceName(), kindWords(kinds), model, strings.Join(near, ", "), s.deviceName())
	}
	return cookbook.Ingredient{}, fmt.Errorf("the %s catalog has no %s called %q; `models %s` lists the ones it has",
		s.deviceName(), kindWords(kinds), model, s.deviceName())
}

// closest lists the models whose name, alias or emulated hardware holds what
// was asked for, so a near miss is one glance away instead of another search.
func (s *sketch) closest(model string, kinds []string) []string {
	asked := strings.ToLower(strings.TrimSpace(model))
	if asked == "" {
		return nil
	}
	var out []string
	for _, ing := range s.catalog {
		if !containsKind(kinds, ing.Kind) {
			continue
		}
		if strings.Contains(strings.ToLower(ing.Hardware()), asked) {
			out = append(out, ing.Name)
			if len(out) == 3 {
				break
			}
		}
	}
	return out
}

// kindWords names the block kinds the way a player does: an amp and a bass amp,
// not the catalog's "amp or bassamp".
func kindWords(kinds []string) string {
	words := make([]string, len(kinds))
	for i, kind := range kinds {
		words[i] = strings.ReplaceAll(kind, "bassamp", "bass amp")
	}
	return strings.Join(words, " or ")
}

// containsKind reports whether a block kind is one of the kinds a name may match.
func containsKind(kinds []string, kind string) bool {
	for _, k := range kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// deviceName is the target the way a person says it: "Yamaha THR-II", not "thr".
// Every note the draft carries is read by a person, so the notes use it too.
func (s *sketch) deviceName() string { return devices.Describe(s.device) }

// ampRole is the block role of an amp ingredient: a bass profile gets a bass
// amp, so it is not forced onto a guitar model.
func ampRole(kind string) xchange.Role {
	if kind == cookbook.KindBassAmp {
		return xchange.RoleBassAmp
	}
	return xchange.RoleAmp
}

// ampIngredient is the recipe's amp, which is absent when the gain class is
// unknown.
func (s *sketch) ampIngredient() (recipe.Ingredient, bool) {
	for _, ing := range s.recipe.Ingredients {
		if ing.Kind == cookbook.KindAmp || ing.Kind == cookbook.KindBassAmp {
			return ing, true
		}
	}
	return recipe.Ingredient{}, false
}

// effect is one pedal of the recipe, on the model that can hold the most of what
// was measured. A tag the device does not model is named in the notes instead of
// being left silent.
func (s *sketch) effect(ing recipe.Ingredient) (xchange.Block, bool) {
	model, params, ok := s.bestEffect(ing)
	if !ok {
		s.noteDropped(ing)
		return xchange.Block{}, false
	}
	s.noteUnset(ing, model, params)
	return xchange.Block{
		Model:   model.Name,
		BasedOn: model.Ref,
		Role:    xchange.RoleFX,
		Enabled: true,
		Params:  params,
		Hint:    s.hintFor(ing, model),
	}, true
}

// bestEffect is the model that can hold the most of what the recording measured,
// because a value the knobs cannot take is a value the module will not play: the
// AIR Delay's time knob only offers note divisions, so a measured 320 ms lands
// on the first model whose time knob is a time. Ties go to the catalog's own
// order, so the same recording gives the same draft every run.
func (s *sketch) bestEffect(ing recipe.Ingredient) (cookbook.Ingredient, []xchange.Param, bool) {
	if model, ok := s.reverbForDecay(ing); ok {
		return model, measuredOn(ing, model), true
	}
	best, bestParams, bestHeld := s.bestTaggedEffect(ing)
	if best.Name == "" {
		if model, params, ok := s.effectByHardware(ing); ok {
			return model, params, true
		}
	} else {
		s.noteNotTheNamedEffect(ing, best)
	}
	if first := s.firstTagged(ing.Tag, ing.Kind); best.Name != "" && bestHeld > 0 && best.Name != first {
		s.note("%s plays on %s, the first model here whose knobs take the measured %s",
			ing.Tag, best.Name, paramWords(bestParams[0]))
	}
	return best, bestParams, best.Name != ""
}

// bestTaggedEffect is the model of the recipe's class that holds the most of what
// was measured, with the count of what it holds. A tie goes to the model that
// stands for the hardware the recipe names, because a recipe asking for a
// ping-pong delay is asking for the repeats that bounce, not for the first delay
// the catalog lists.
func (s *sketch) bestTaggedEffect(ing recipe.Ingredient) (cookbook.Ingredient, []xchange.Param, int) {
	var (
		best       cookbook.Ingredient
		bestParams []xchange.Param
		bestHeld   int
	)
	for _, candidate := range s.catalog {
		if candidate.Kind != cookbook.KindFX || !hasTag(candidate, ing.Tag) {
			continue
		}
		if !carriesTheFunction(ing.Tag, candidate) {
			continue
		}
		params := measuredOn(ing, candidate)
		held := s.held(candidate.Name, params)
		switch {
		case best.Name == "" || held > bestHeld:
			best, bestParams, bestHeld = candidate, params, held
		case held == bestHeld && s.standsForTheNamedHardware(ing, candidate):
			best, bestParams = candidate, params
		}
	}
	return best, bestParams, bestHeld
}

// blockFunctions are the tags that name what a block is for rather than how it
// sounds: a delay repeats, a reverb tails, a gate closes, a compressor evens out.
// The catalog's own category is the evidence for one of those, because a device
// whose category never says it has no such block - and a word in a blurb does not
// make one: the Gigboard's "Black OP" is a distortion described as gated, not a
// noise gate. A character - fuzz, drive, tremolo, chorus - is answered by any
// model that says it, which is how a device's "Jet", described as a flanger,
// still plays a flanger.
var blockFunctions = map[string]bool{"delay": true, "reverb": true, "gate": true, "comp": true}

// carriesTheFunction reports whether the model can answer the tag at all.
func carriesTheFunction(tag string, model cookbook.Ingredient) bool {
	if !blockFunctions[tag] {
		return true
	}
	return model.Primary == tag
}

// standsForTheNamedHardware reports whether the model is the hardware the
// ingredient names, by the same evidence every other hardware claim is made on:
// the block's own name, or the words it shares with what the recipe asked for.
func (s *sketch) standsForTheNamedHardware(ing recipe.Ingredient, model cookbook.Ingredient) bool {
	if strings.TrimSpace(ing.Name+ing.Ref) == "" {
		return false
	}
	wanted := cookbook.HardwareWords(ing.Name + " " + ing.Ref)
	return hardwareMatch(wanted, ing, model) >= sameHardwareWords
}

// noteNotTheNamedEffect says when the device answered with a model of the same
// kind instead of the hardware the recipe named, so a person hears that the idea
// travelled but the box did not.
func (s *sketch) noteNotTheNamedEffect(ing recipe.Ingredient, model cookbook.Ingredient) {
	if ing.Tag == "" || strings.TrimSpace(ing.Name+ing.Ref) == "" || s.standsForTheNamedHardware(ing, model) {
		return
	}
	s.note("the %s has no %s, so %s, the nearest %s it has, plays for it",
		s.deviceName(), hardwareName(ing), model.Name, ing.Tag)
}

// hardwareName is what a note calls the hardware a recipe named: the ref the
// catalog states, or the model's own name when the ref is unknown.
func hardwareName(ing recipe.Ingredient) string {
	if strings.TrimSpace(ing.Ref) != "" {
		return ing.Ref
	}
	return ing.Name
}

// effectByHardware is the effect that stands for the hardware the recipe names,
// for a recipe whose class this device does not model.
func (s *sketch) effectByHardware(ing recipe.Ingredient) (cookbook.Ingredient, []xchange.Param, bool) {
	model, match := s.sameHardware(ing, cookbook.KindFX)
	if match < sameHardwareWords {
		return cookbook.Ingredient{}, nil, false
	}
	s.noteEffectHardware(ing, model, match)
	return model, measuredOn(ing, model), true
}

// noteAmpHardware says why an amp was chosen for another device's: two shared
// words name the same hardware, one is usually only the make, and the draft says
// which of the two it is.
func (s *sketch) noteAmpHardware(ing recipe.Ingredient, model cookbook.Ingredient, match int) {
	if match > 1 {
		s.note("the %s %s is %s, which stands for the same hardware", s.deviceName(), cookbook.KindAmp, model.Name)
		return
	}
	s.note("the %s names no such %s, so %s, the nearest by make it has, plays for %s",
		s.deviceName(), cookbook.KindAmp, model.Name, nameOf(ing))
}

// noteEffectHardware says why an effect was chosen. An effect the device carries
// under the same name is the same block and needs no explanation; the rest is
// named as the same hardware or as the nearest by make.
func (s *sketch) noteEffectHardware(ing recipe.Ingredient, model cookbook.Ingredient, match int) {
	if strings.EqualFold(strings.TrimSpace(model.Name), strings.TrimSpace(ing.Name)) {
		return
	}
	if match > 1 {
		s.note("%s plays on %s, which stands for the same hardware", nameOf(ing), model.Name)
		return
	}
	s.note("%s plays on %s, the nearest by make the %s has", nameOf(ing), model.Name, s.deviceName())
}

// sameCabinet reports whether a cabinet standing for the same hardware is the
// speaker the recipe names: the same make with the wrong number of drivers is not
// the speaker that was in the room.
func sameCabinet(ing recipe.Ingredient, model cookbook.Ingredient) bool {
	return ing.Tag == "" || cookbook.CabClass(model.Name, model.Ref) == ing.Tag
}

// reverbRoomMaxS and reverbPlateMaxS are where a decay stops sounding like a
// room and starts sounding like a plate, and where a plate becomes a hall.
const (
	reverbRoomMaxS  = 1.2
	reverbPlateMaxS = 2.2
)

// reverbForDecay is the reverb whose own name matches the tail that was
// measured: the device names its spaces, and the length of the decay is what
// decides between them. Without a measured tail, or on a device whose reverbs
// are not named after spaces, the plain tag match stands.
func (s *sketch) reverbForDecay(ing recipe.Ingredient) (cookbook.Ingredient, bool) {
	seconds, measured := ing.Params[recipe.ParamRT60S]
	if ing.Tag != "reverb" || !measured {
		return cookbook.Ingredient{}, false
	}
	class := reverbClass(seconds)
	for _, candidate := range s.catalog {
		if candidate.Kind == cookbook.KindFX && hasTag(candidate, ing.Tag) && strings.EqualFold(candidate.Name, class) {
			return candidate, true
		}
	}
	return cookbook.Ingredient{}, false
}

// reverbClass is the kind of space a decay time sounds like.
func reverbClass(seconds float64) string {
	switch {
	case seconds < reverbRoomMaxS:
		return "room"
	case seconds < reverbPlateMaxS:
		return "plate"
	default:
		return "hall"
	}
}

// held counts the measured values a model's own knobs take.
func (s *sketch) held(model string, params []xchange.Param) int {
	n := 0
	for _, param := range params {
		if convert.Carries(s.device, model, param) {
			n++
		}
	}
	return n
}

// noteUnset names each measurement the chosen model has no knob for, so a reader
// knows which number is the recording's and which is the device's own default.
func (s *sketch) noteUnset(ing recipe.Ingredient, model cookbook.Ingredient, params []xchange.Param) {
	set := make(map[string]bool, len(params))
	for _, param := range params {
		set[param.Canonical] = true
	}
	for _, name := range recipe.ParamNames() {
		value, measured := ing.Params[name]
		knob, known := effectKnobs[name]
		if !measured || !known || anyCanonical(set, knob.canonicals) {
			continue
		}
		s.note("no knob on %s takes the measured %s (%.0f %s), so it stays where the device has it",
			model.Name, paramHuman[name], value*knob.scale, unitWord(knob.unit))
	}
}

// anyCanonical reports whether the block sets any of the knob names.
func anyCanonical(set map[string]bool, canonicals []string) bool {
	for _, canonical := range canonicals {
		if set[canonical] {
			return true
		}
	}
	return false
}

// paramWords says what a measured knob is, in the words a player uses.
func paramWords(param xchange.Param) string {
	if name, ok := paramHuman[paramNameOf(param)]; ok {
		return name
	}
	return param.Canonical
}

// paramNameOf is the recipe name behind a knob. The unit tells two knobs with one
// name apart: a delay's feedback is a level in decibels, a flanger's is resonance
// in per cent, and calling the second a repeat level would be a lie.
func paramNameOf(param xchange.Param) string {
	for _, name := range recipe.ParamNames() {
		knob, ok := effectKnobs[name]
		if !ok || knob.unit != param.Unit || !anyCanonical(map[string]bool{param.Canonical: true}, knob.canonicals) {
			continue
		}
		return name
	}
	return param.Canonical
}

// unitWord is a unit as a person says it.
func unitWord(unit xchange.Unit) string {
	if word, ok := unitWords[unit]; ok {
		return word
	}
	return string(unit)
}

var unitWords = map[xchange.Unit]string{
	xchange.UnitMillisecond: "ms",
	xchange.UnitSecond:      "s",
	xchange.UnitHertz:       "Hz",
	xchange.UnitDecibel:     "dB",
	xchange.UnitPercent:     "%",
}

// paramHuman names each measurement the way a player would say it.
var paramHuman = map[string]string{
	recipe.ParamTimeMS:     "echo time",
	recipe.ParamFeedbackDB: "repeat level",
	recipe.ParamResonance:  "resonance",
	recipe.ParamWetDB:      "echo level",
	recipe.ParamRT60S:      "room decay",
	recipe.ParamDamping:    "room tone",
	recipe.ParamRateHz:     "wobble rate",
	recipe.ParamDepth:      "wobble depth",
	recipe.ParamFlatness:   "fuzz texture",
}

// cab is the speaker the recording cannot name, so the catalog decides: the
// cabinet of the amp's own make where a cabinet names one, else the catalog's
// first, and the note says which it was. A bass tone takes a bass cabinet, and
// where the catalog names none the cabinet stays as the device sets it.
func (s *sketch) cab() (xchange.Block, bool, error) {
	if strings.TrimSpace(s.cabModel) != "" {
		chosen, err := s.named(s.cabModel, cookbook.KindCab)
		if err != nil {
			return xchange.Block{}, false, err
		}
		return xchange.Block{Model: chosen.Name, BasedOn: chosen.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
	}
	if block, ok := s.cabOfHardware(); ok {
		return block, true, nil
	}
	if s.wantsBass() {
		return s.bassCabinet()
	}
	if class, ok := s.cabClass(); ok {
		return s.cabOfClass(class)
	}
	if chosen, ok := s.cabOfTheAmpMake(); ok {
		s.note("the cab is %s, the %s cabinet of the same make as the amp", chosen.Name, s.deviceName())
		return xchange.Block{Model: chosen.Name, BasedOn: chosen.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
	}
	chosen, ok := s.firstOfKind(cookbook.KindCab)
	if !ok {
		s.note("the %s has no cab block, so the amp's own speaker stays as the device sets it", s.deviceName())
		return xchange.Block{}, false, nil
	}
	s.noteNoCab(chosen)
	return xchange.Block{Model: chosen.Name, BasedOn: chosen.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
}

// cabOfTheAmpMake is the cabinet the catalog names for the same make as the amp
// the draft settled on, which is nearer than the catalog's first cabinet whatever
// that happens to be.
func (s *sketch) cabOfTheAmpMake() (cookbook.Ingredient, bool) {
	if s.ampBlock.Model == "" {
		return cookbook.Ingredient{}, false
	}
	amp := cookbook.Ingredient{Name: s.ampBlock.Model, Ref: s.ampBlock.BasedOn, Kind: s.ampKind}
	return cookbook.CabOfTheAmpMake(amp, s.catalog)
}

// bassCabinet is the speaker a bass draft stands in: a cabinet the catalog calls
// a bass cabinet, failing that one of the amp's own make, failing that none at
// all. A guitar cabinet the catalog does not tie to the amp is the one claim it
// cannot support - and a device that names no bass cabinet leaves its own
// cabinet as it sets it, which is what the THR's own bass presets do.
func (s *sketch) bassCabinet() (xchange.Block, bool, error) {
	if chosen, ok := s.bassCab(); ok {
		s.note("a bass tone takes a bass cabinet, so %s, the %s's first, stands in",
			chosen.Name, s.deviceName())
		return xchange.Block{Model: chosen.Name, BasedOn: chosen.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
	}
	if chosen, ok := s.cabOfTheAmpMake(); ok {
		s.note("the %s names no bass cabinet, so %s, the cabinet of the amp's own make, stands in",
			s.deviceName(), chosen.Name)
		return xchange.Block{Model: chosen.Name, BasedOn: chosen.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
	}
	s.note("the %s names no bass cabinet, so the cabinet stays as the device sets it", s.deviceName())
	return xchange.Block{}, false, nil
}

// namedBassAmp is the first bass amp whose own name says it is one. A model the
// catalog classifies as a bass amp only by the hardware it stands for can be a
// small guitar combo (the GP-200's Foxy 15TB is a 15-watt 1x6), so the name is the
// clearer statement of what the model is for.
func (s *sketch) namedBassAmp() (cookbook.Ingredient, bool) {
	for _, ing := range s.catalog {
		if ing.Kind == cookbook.KindBassAmp && cookbook.HardwareWords(ing.Name)["bass"] {
			return ing, true
		}
	}
	return cookbook.Ingredient{}, false
}

// wantsBass reports whether the draft asks for a bass amplifier, which decides
// what kind of speaker stands in for one.
func (s *sketch) wantsBass() bool {
	if s.ampKind != "" {
		return s.ampKind == cookbook.KindBassAmp
	}
	ing, ok := s.ampIngredient()
	return ok && ing.Kind == cookbook.KindBassAmp
}

// bassCab is the first cabinet the catalog itself names a bass cabinet. Its
// hardware says so, and a guitar 4x12 - or the catalog's first cab, a 1x6 -
// would be the wrong speaker for a bass amp.
func (s *sketch) bassCab() (cookbook.Ingredient, bool) {
	for _, ing := range s.catalog {
		if ing.Kind == cookbook.KindCab && cookbook.IsBassCab(ing.Ref) {
			return ing, true
		}
	}
	return cookbook.Ingredient{}, false
}

// noteNoCab says why the catalogue's first cabinet stood in, which is a different
// admission for a recording than for a recipe.
func (s *sketch) noteNoCab(chosen cookbook.Ingredient) {
	if s.measured {
		s.note("the cab is %s, the catalog's first: a recording does not say which speaker was in the room",
			chosen.Name)
		return
	}
	s.note("the recipe names no cabinet, so %s, the catalog's first, stands in", chosen.Name)
}

// cabOfHardware is the cabinet that stands for the same speaker the recipe was
// harvested from, which is nearer than the right number of speakers of the wrong
// make: a Bassman 4x10 and a modern 4x10 are both 4x10, and only one of them is
// the amp it was played through.
func (s *sketch) cabOfHardware() (xchange.Block, bool) {
	for _, ing := range s.recipe.Ingredients {
		if ing.Kind != cookbook.KindCab {
			continue
		}
		model, ok := s.cabinetFor(ing)
		if !ok {
			continue
		}
		s.note("the %s cab is %s, which stands for the same speaker", s.deviceName(), model.Name)
		return xchange.Block{Model: model.Name, BasedOn: model.Ref, Role: xchange.RoleCab, Enabled: true}, true
	}
	return xchange.Block{}, false
}

// cabinetFor is the cabinet the recipe names. A device that carries it under the
// same name has it, whatever its own documentation says about the speakers; failing
// that, the cabinet standing for the same hardware has to state the configuration
// the recipe carries.
func (s *sketch) cabinetFor(ing recipe.Ingredient) (cookbook.Ingredient, bool) {
	for _, model := range s.catalog {
		if model.Kind == cookbook.KindCab && strings.EqualFold(strings.TrimSpace(model.Name), strings.TrimSpace(ing.Name)) {
			return model, true
		}
	}
	model, match := s.sameHardware(ing, cookbook.KindCab)
	if match < sameHardwareWords || !sameCabinet(ing, model) {
		return cookbook.Ingredient{}, false
	}
	return model, true
}

// cabClass is the speaker configuration the recipe carries, which is what a
// harvested cabinet leaves behind when the model name cannot travel.
func (s *sketch) cabClass() (string, bool) {
	for _, ing := range s.recipe.Ingredients {
		if ing.Kind == cookbook.KindCab && strings.TrimSpace(ing.Tag) != "" {
			return ing.Tag, true
		}
	}
	return "", false
}

// cabOfClass is the catalog's first cabinet that states the class the recipe
// asks for, and the catalog's first cabinet with a note when it states none.
func (s *sketch) cabOfClass(class string) (xchange.Block, bool, error) {
	for _, ing := range s.catalog {
		if ing.Kind == cookbook.KindCab && cookbook.CabClass(ing.Name, ing.Ref) == class {
			return xchange.Block{Model: ing.Name, BasedOn: ing.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
		}
	}
	chosen, ok := s.firstOfKind(cookbook.KindCab)
	if !ok {
		s.note("the %s has no cab block, so a %s cabinet cannot be drafted and the amp's own speaker stays as the device sets it",
			s.deviceName(), class)
		return xchange.Block{}, false, nil
	}
	s.note("the %s catalog names no %s cabinet, so %s, its first, stands in", s.deviceName(), class, chosen.Name)
	return xchange.Block{Model: chosen.Name, BasedOn: chosen.Ref, Role: xchange.RoleCab, Enabled: true}, true, nil
}

// firstOfKind is the catalog's first block of a kind, which is the device's own
// order and so the same choice every run.
func (s *sketch) firstOfKind(kind string) (cookbook.Ingredient, bool) {
	for _, ing := range s.catalog {
		if ing.Kind == kind {
			return ing, true
		}
	}
	return cookbook.Ingredient{}, false
}

// toneParams sets the amp's knobs on the ones the chosen model actually has. A
// recording's panel wins when there is one; without it, a recipe that carries a
// dial of its own - a harvested tone - keeps the numbers it was played at; with
// neither, the device's own defaults stand and the draft says so.
func (s *sketch) toneParams(ing recipe.Ingredient, amp cookbook.Ingredient) []xchange.Param {
	if params := recipeToneParams(ing, amp); len(params) > 0 && s.panel.Device == "" {
		return params
	}
	if s.panel.Device == "" {
		if s.measured {
			s.note("no verified knob row for the %s: its tone knobs stay at the device's own defaults", s.deviceName())
		} else {
			s.note("no recording to set the tone from: the amp's tone knobs stay at the device's own defaults")
		}
		return nil
	}
	out := make([]xchange.Param, 0, len(amp.Params))
	for _, raw := range amp.Params {
		canonical := cookbook.Canonical(raw)
		percent, ok := s.panel.Knobs[canonical]
		if !ok {
			continue
		}
		out = append(out, xchange.Param{
			Name:      raw,
			Canonical: canonical,
			Unit:      xchange.UnitPercent,
			Value:     float64(percent),
			Raw:       dial(float64(percent)),
		})
	}
	if len(out) > 0 {
		// The panel is a tone measurement. How loud the preset comes out is the
		// room's decision and the device's knob, so the draft admits it.
		s.note("a recording sets the tone, not the output level: the amp's level knob stays at the device's default")
	}
	return out
}

// recipeToneParams puts the front panel a recipe carries onto the model's own
// knobs, in per cent.
func recipeToneParams(ing recipe.Ingredient, amp cookbook.Ingredient) []xchange.Param {
	if len(ing.Params) == 0 {
		return nil
	}
	out := make([]xchange.Param, 0, len(amp.Params))
	for _, raw := range amp.Params {
		canonical := cookbook.Canonical(raw)
		value, carried := ing.Params[canonical]
		if !carried || !recipe.IsToneKnob(canonical) {
			continue
		}
		out = append(out, xchange.Param{
			Name:      raw,
			Canonical: canonical,
			Unit:      xchange.UnitPercent,
			Value:     value,
			Raw:       dial(value),
		})
	}
	return out
}

// measuredOn sets the knobs the recipe measured, in the units the measurement is
// in: a delay time travels in milliseconds, a rate in hertz. It is pure, so a
// chooser can ask several models what they would take before settling on one.
func measuredOn(ing recipe.Ingredient, model cookbook.Ingredient) []xchange.Param {
	out := make([]xchange.Param, 0, len(ing.Params))
	for _, name := range recipe.ParamNames() {
		value, measured := ing.Params[name]
		knob, known := effectKnobs[name]
		if !measured || !known {
			continue
		}
		raw, canonical, ok := rawParam(model, knob.canonicals)
		if !ok {
			continue
		}
		set := value * knob.scale
		out = append(out, xchange.Param{
			Name:      raw,
			Canonical: canonical,
			Unit:      knob.unit,
			Value:     set,
			Raw:       noDial(set),
		})
	}
	return out
}

// hintFor records why the block is there, what was measured, and which models
// came close, so a translator can re-choose without re-analysing the audio.
func (s *sketch) hintFor(ing recipe.Ingredient, model cookbook.Ingredient) *xchange.Hint {
	measured := make(map[string]float64, len(ing.Params)+1)
	for name, value := range ing.Params {
		measured[name] = value
	}
	if ing.Confidence > 0 {
		measured["confidence"] = ing.Confidence
	}
	wanted := []string{ing.Tag}
	if ing.Kind == cookbook.KindBassAmp {
		wanted = append(wanted, "bass")
	}
	hint := &xchange.Hint{Ingredient: ing.Tag, Reason: ing.Reason, Measured: measured}
	for _, candidate := range s.candidates(ing.Tag, ing.Kind) {
		hint.Candidates = append(hint.Candidates, xchange.Candidate{
			Model: candidate.Name,
			Score: score(wanted, candidate),
			Tags:  candidate.Tags,
		})
	}
	return hint
}

// maxCandidates is how many alternatives a hint keeps: enough to show the choice
// was a choice, few enough to read.
const maxCandidates = 4

// candidates are the models of kind that carry tag, in the catalog's own order.
// With none, the kind's first models stand in, so a translator still has
// somewhere to start when the catalog does not tag them.
func (s *sketch) candidates(tag, kind string) []cookbook.Ingredient {
	out := make([]cookbook.Ingredient, 0, maxCandidates)
	for _, candidate := range s.catalog {
		if candidate.Kind == kind && hasTag(candidate, tag) && len(out) < maxCandidates {
			out = append(out, candidate)
		}
	}
	if len(out) > 0 {
		return out
	}
	for _, candidate := range s.catalog {
		if candidate.Kind == kind && len(out) < maxCandidates {
			out = append(out, candidate)
		}
	}
	return out
}

// firstTagged is the catalog's first model of a kind that carries a tag: the one
// a draft would reach for if it were not asking what the knobs can hold.
func (s *sketch) firstTagged(tag, kind string) string {
	if ing, ok := s.pick(tag, kind); ok {
		return ing.Name
	}
	return ""
}

// pick returns the first model of kind that carries tag, in the catalog's own
// order: that order is the device's, so the same recording gives the same draft
// every time.
func (s *sketch) pick(tag, kind string) (cookbook.Ingredient, bool) {
	for _, ing := range s.catalog {
		if ing.Kind == kind && hasTag(ing, tag) {
			return ing, true
		}
	}
	// A device whose own catalog states no gain character still carries hardware the
	// rest of the library knows, so the class is read across catalogs before the
	// draft gives up and keeps the first model.
	return s.pickByCharacter(tag, kind)
}

// pickByCharacter is the model of this device that another catalog classes as the
// class asked for. Only a gain class is asked about: a device's own tags are the
// only thing that can place an effect.
func (s *sketch) pickByCharacter(class, kind string) (cookbook.Ingredient, bool) {
	if cookbook.GainOf([]string{class}) == "" {
		return cookbook.Ingredient{}, false
	}
	for _, model := range s.catalog {
		if !containsKind([]string{kind}, model.Kind) {
			continue
		}
		if character, ok := ingredients.CharacterOf(model.Name + " " + model.Ref); ok && character.Gain == class {
			s.note("the %s tags no amp by gain character, so %s, whose hardware the catalogs class %s, stands in",
				s.deviceName(), model.Name, class)
			return model, true
		}
	}
	return cookbook.Ingredient{}, false
}

// verifiedPanel is the device's row of checked knobs, empty when the device has
// none: an unverified row means nobody checked what its panel does, which is not
// the same as it having no knobs.
func (s *sketch) verifiedPanel(suggestion voicing.Suggestion) voicing.DeviceView {
	name := s.device
	if alias, ok := panelName[strings.ToLower(name)]; ok {
		name = alias
	}
	for _, view := range suggestion.Devices {
		if strings.EqualFold(view.Device, name) {
			return view
		}
	}
	return voicing.DeviceView{}
}

// panelName maps a catalog device id to the name the voicing tables use, where
// the two differ: one Mooer row is verified, and the four models this tool writes
// store the same amp module - Gain, Bass, Mid, Treble and Presence - so a
// recording's dial reaches each of them.
var panelName = map[string]string{
	"mooer":    "ge150",
	"ge150pro": "ge150",
	"ge200":    "ge150",
	"ge100pro": "ge150",
	"gp200lt":  "gp200",
}

func (s *sketch) note(format string, args ...any) {
	s.notes = append(s.notes, fmt.Sprintf(format, args...))
}

// effectKnobs says which knobs can take a measured recipe parameter, in order of
// preference, and in what unit. Devices disagree on the label - a delay time is
// "Time" on one block and "Delay" on the next - so the recipe names the
// measurement and this table names the knob.
var effectKnobs = map[string]struct {
	canonicals []string
	unit       xchange.Unit
	scale      float64
}{
	recipe.ParamTimeMS:     {canonicals: []string{"time"}, unit: xchange.UnitMillisecond, scale: 1},
	recipe.ParamFeedbackDB: {canonicals: []string{"feedback"}, unit: xchange.UnitDecibel, scale: 1},
	recipe.ParamResonance:  {canonicals: []string{"feedback"}, unit: xchange.UnitPercent, scale: 1},
	recipe.ParamWetDB:      {canonicals: []string{"mix", "wet", "level"}, unit: xchange.UnitDecibel, scale: 1},
	recipe.ParamRT60S:      {canonicals: []string{"decay", "time"}, unit: xchange.UnitSecond, scale: 1},
	recipe.ParamRateHz:     {canonicals: []string{"rate", "speed"}, unit: xchange.UnitHertz, scale: 1},
	recipe.ParamDepth:      {canonicals: []string{"depth", "intensity"}, unit: xchange.UnitPercent, scale: 100},
}

// pedalRank is where an effect sits on the floor before the amp: a fuzz has to
// see the guitar first and a reverb belongs last. A tag not listed keeps the
// recipe's order after the known ones.
var pedalRank = map[string]int{"fuzz": 0, "drive": 1, "tremolo": 2, "delay": 3, "reverb": 4}

// pedals are the recipe's effects in playing order.
func pedals(ings []recipe.Ingredient) []recipe.Ingredient {
	out := make([]recipe.Ingredient, 0, len(ings))
	for _, ing := range ings {
		if ing.Kind == cookbook.KindFX {
			out = append(out, ing)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return pedalRankOf(out[i].Tag) < pedalRankOf(out[j].Tag) })
	return out
}

func pedalRankOf(tag string) int {
	if rank, ok := pedalRank[tag]; ok {
		return rank
	}
	return len(pedalRank)
}

// score is the share of the tags a model was asked for that it carries, so a
// hint can show how close the models that were not chosen came.
func score(wanted []string, candidate cookbook.Ingredient) float64 {
	found := 0
	for _, tag := range wanted {
		if hasTag(candidate, tag) {
			found++
		}
	}
	return float64(found) / float64(len(wanted))
}

func hasTag(ing cookbook.Ingredient, tag string) bool {
	for _, candidate := range ing.Tags {
		if candidate == tag {
			return true
		}
	}
	return false
}

// rawParam is the device's own label for the first canonical knob of the list
// the model has, so the preset names the knob the way the device's catalog does.
func rawParam(ing cookbook.Ingredient, canonicals []string) (string, string, bool) {
	for _, canonical := range canonicals {
		for _, raw := range ing.Params {
			if cookbook.Canonical(raw) == canonical {
				return raw, canonical, true
			}
		}
	}
	return "", "", false
}

// dial is the raw encoding of a percentage: the sketch's own scale is 0 to 100
// per cent, so the dial position is the value.
func dial(percent float64) xchange.RawValue {
	return xchange.RawValue{Value: percent, Min: 0, Max: 100, Curve: xchange.CurveLinear}
}

// noDial is the raw encoding of a physical value, which the sketch has no dial
// for: the scale is the value itself, so a translator reads the canonical value
// and its unit rather than a position.
func noDial(value float64) xchange.RawValue {
	return xchange.RawValue{Value: value, Min: value, Max: value, Curve: xchange.CurveLinear}
}
