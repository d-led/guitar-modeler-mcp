package recipes

import (
	"fmt"
	"math"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Harvest reads a preset's chain as a recipe, so the library can grow from what
// a person actually plays rather than from a description of it. Every block keeps
// the model it came from and the hardware that model stands for, so the recipe can
// cross devices; the gain class is read from the amp's catalog tags, its own name,
// its hardware and then the catalogs of every other device, in that order, and each
// effect from its block's tags. Whatever cannot be named is listed under uncertain
// rather than guessed, and a preset is never refused for want of a tag.
func Harvest(p xchange.Preset, device, name string) (Entry, error) {
	catalog, err := ingredients.Lookup(device)
	if err != nil {
		return Entry{}, err
	}
	byName := indexCatalog(catalog)
	r := recipe.Recipe{Instrument: "guitar"}
	var uncertain []string
	for _, block := range p.Blocks() {
		entry, known := byName[block.Model]
		if !known {
			uncertain = append(uncertain, fmt.Sprintf(
				"%s is not in the %s catalog, so its character comes from its own name", block.Model, device))
		}
		if isAmp(block.Role) {
			gain, stated := gainOfBlock(block, entry)
			r.GainClass = gain
			r.Ingredients = append(r.Ingredients, ampIngredient(block, entry, gain, stated))
			continue
		}
		if block.Role == xchange.RoleCab {
			r.Ingredients = append(r.Ingredients, cabIngredient(block, entry, &uncertain))
			continue
		}
		r.Ingredients = append(r.Ingredients, fxIngredient(block, entry, &uncertain))
	}
	if r.GainClass == "" {
		// A preset with no amp still converts: the chain is what a recipe carries,
		// and the gain is named as the thing that could not be read.
		r.GainClass = "unknown"
		uncertain = append(uncertain, "gain: no amp in the chain, so the gain character is unread")
	}
	r.Uncertain = uncertain
	return Entry{
		Name:    name,
		Version: CurrentVersion,
		Tags:    tagsOf(r),
		Note:    harvestNote(p, device),
		Recipe:  r,
	}, nil
}

// hardwareOf is what a block says it stands for: the neutral preset's own words
// when it has them, else the catalog's.
func hardwareOf(block xchange.Block, entry cookbook.Ingredient) string {
	if ref := strings.TrimSpace(block.BasedOn); ref != "" {
		return ref
	}
	return entry.Ref
}

// indexCatalog keys the catalog by model name, which is what a preset stores.
func indexCatalog(catalog []cookbook.Ingredient) map[string]cookbook.Ingredient {
	byName := make(map[string]cookbook.Ingredient, len(catalog))
	for _, item := range catalog {
		byName[item.Name] = item
	}
	return byName
}

// cabIngredient carries the speaker configuration a cabinet states, which is the
// part of it that travels: the model name does not survive a change of device.
// A cabinet whose hardware no catalog states is named in uncertain, because then
// a draft keeps the target's first cab and a player should know it.
func cabIngredient(block xchange.Block, entry cookbook.Ingredient, uncertain *[]string) recipe.Ingredient {
	class, reason := cabClassOf(block, entry)
	if class == "" {
		*uncertain = append(*uncertain, fmt.Sprintf(
			"the cabinet, %s, does not say which speakers it has, so a draft keeps the target's own first cab", block.Model))
		return recipe.Ingredient{Kind: cookbook.KindCab, Name: block.Model, Ref: hardwareOf(block, entry),
			Reason: fmt.Sprintf("harvested from %s", block.Model), Confidence: 1}
	}
	return recipe.Ingredient{
		Kind:       cookbook.KindCab,
		Tag:        class,
		Name:       block.Model,
		Ref:        hardwareOf(block, entry),
		Reason:     reason,
		Confidence: 1,
	}
}

// cabClassOf is the speaker configuration the cabinet states, and where it was
// read: this device's own catalog, or the catalog of a device that models the
// same cabinet and says what it is.
func cabClassOf(block xchange.Block, entry cookbook.Ingredient) (class, reason string) {
	if class := cookbook.CabClass(entry.Name, entry.Ref); class != "" {
		return class, fmt.Sprintf("harvested from %s, a %s cabinet", block.Model, class)
	}
	stated, ok := ingredients.CabinetClassOf(block.Model + " " + block.BasedOn)
	if !ok {
		return "", ""
	}
	return stated.Class, fmt.Sprintf("harvested from %s, whose hardware %s states a %s cabinet",
		block.Model, stated.Model, stated.Class)
}

// ampIngredient names the amp by the gain class it states - through its catalog,
// its name or the hardware it stands for - and carries the front panel it was
// dialled to, so the recipe returns the dial and not only the shape of the chain.
func ampIngredient(block xchange.Block, entry cookbook.Ingredient, gain, stated string) recipe.Ingredient {
	kind := cookbook.KindAmp
	if entry.Kind == cookbook.KindBassAmp {
		kind = cookbook.KindBassAmp
	}
	return recipe.Ingredient{
		Kind:       kind,
		Tag:        gain,
		Name:       block.Model,
		Ref:        hardwareOf(block, entry),
		Reason:     fmt.Sprintf("harvested from %s, %s", block.Model, stated),
		Confidence: 1,
		Params:     toneOf(block),
	}
}

// toneOf reads the amp's front panel: the knobs, in per cent of their own range.
// The first knob of each name wins, which on a two-channel amp is its primary
// channel rather than the one sorted last.
func toneOf(block xchange.Block) map[string]float64 {
	tone := map[string]float64{}
	for _, p := range block.Params {
		if p.Unit != xchange.UnitPercent || !recipe.IsToneKnob(p.Canonical) {
			continue
		}
		if _, seen := tone[p.Canonical]; seen {
			continue
		}
		tone[p.Canonical] = p.Value
	}
	if len(tone) == 0 {
		return nil
	}
	return tone
}

// fxIngredient names one effect and the values the preset sets on it.
func fxIngredient(block xchange.Block, entry cookbook.Ingredient, uncertain *[]string) recipe.Ingredient {
	tag := effectTag(entry.Tags)
	if tag == "" {
		tag = effectTag(cookbook.TagsIn(block.Model + " " + block.BasedOn))
	}
	params, unnamed := harvestParams(block, tag)
	*uncertain = append(*uncertain, unnamed...)
	reason := fmt.Sprintf("harvested from %s", entry.Name)
	if tag == "" {
		reason = fmt.Sprintf("harvested from %s, which carries no effect tag we know", entry.Name)
	}
	return recipe.Ingredient{
		Kind:       cookbook.KindFX,
		Tag:        tag,
		Name:       block.Model,
		Ref:        hardwareOf(block, entry),
		Reason:     reason,
		Confidence: 1,
		Params:     params,
	}
}

// harvestParams turns the block's canonical values into the recipe's own names.
// A percentage where the recipe measures decibels is converted, not copied: a
// repeat at 50 % is 6 dB down.
func harvestParams(block xchange.Block, tag string) (map[string]float64, []string) {
	params := map[string]float64{}
	var unnamed []string
	for _, p := range block.Params {
		name, ok := recipeParamFor(p, tag)
		if !ok {
			continue
		}
		value, ok := recripocalValue(p, name)
		if !ok {
			unnamed = append(unnamed, fmt.Sprintf("%s's %s is a knob position, not a measured value", block.Model, p.Name))
			continue
		}
		params[name] = value
	}
	if len(params) == 0 {
		return nil, unnamed
	}
	return params, unnamed
}

// recipeParamFor names the recipe parameter a device knob becomes, or nothing
// when the recipe has no use for it. The tag decides what a time means: a
// delay's is a spacing, a reverb's a tail.
func recipeParamFor(p xchange.Param, tag string) (string, bool) {
	switch p.Canonical {
	case "time":
		if p.Unit == xchange.UnitSecond || tag == "reverb" {
			return recipe.ParamRT60S, true
		}
		return recipe.ParamTimeMS, p.Unit == xchange.UnitMillisecond
	case "feedback":
		if tag == "delay" {
			return recipe.ParamFeedbackDB, true
		}
		// On a flanger or a phaser the same knob is resonance, and its percentage is
		// not a level to convert into decibels.
		return recipe.ParamResonance, p.Unit == xchange.UnitPercent
	case "mix", "wet":
		return recipe.ParamWetDB, true
	case "rate", "speed":
		return recipe.ParamRateHz, p.Unit == xchange.UnitHertz
	case "depth":
		return recipe.ParamDepth, true
	}
	return "", false
}

// recripocalValue converts a device value into the recipe's unit, inverting the
// percentage a level knob means.
func recripocalValue(p xchange.Param, name string) (float64, bool) {
	switch p.Unit {
	case xchange.UnitMillisecond, xchange.UnitSecond, xchange.UnitHertz:
		return p.Value, true
	case xchange.UnitPercent:
		if name == recipe.ParamResonance {
			return p.Value, true
		}
		if name == recipe.ParamDepth {
			return p.Value / 100, true
		}
		return decibelOfPercent(p.Value), true
	}
	return 0, false
}

// decibelOfPercent is the level a percentage knob means, the inverse of the
// conversion the writers use: 50 % is 6 dB down.
func decibelOfPercent(percent float64) float64 {
	return math.Round(20*math.Log10(percent/100)*100) / 100
}

// gainOfBlock is the gain character a block states: the source catalog's tags,
// then the model's own name ("LEAD MODERN", "HI GAIN CLASSIC"), then the hardware
// it emulates. A device whose catalog carries no gain field is still readable, so
// a preset from it can be harvested rather than refused.
func gainOfBlock(block xchange.Block, entry cookbook.Ingredient) (gain, stated string) {
	if gain := cookbook.GainOf(entry.Tags); gain != "" {
		return gain, "whose catalog tags read " + gain
	}
	if gain := cookbook.GainFromName(block.Model); gain != "" {
		return gain, "which states " + gain + " in its own name"
	}
	for _, tag := range cookbook.TagsIn(block.Model + " " + block.BasedOn) {
		if cookbook.GainOf([]string{tag}) != "" {
			return tag, "whose emulated hardware says " + tag
		}
	}
	// Nothing here says what it sounds like, but the hardware it stands for may be
	// classed in another device's catalog, which is this tool's own knowledge.
	if character, ok := ingredients.CharacterOf(block.Model + " " + block.BasedOn); ok {
		return character.Gain, fmt.Sprintf("whose hardware %s states %s", character.Model, character.Gain)
	}
	return "unknown", "which states no gain character this library can read"
}

// effectClass is the first of these tags a recipe carries as an effect, so a
// block travels by what it does rather than by what a device calls it: a device's
// own words ("tape", "plate", "digital") do not leak into the library.
func effectTag(tags []string) string {
	for _, tag := range tags {
		if effectClasses[tag] {
			return tag
		}
	}
	return ""
}

// effectClasses are the effects a recipe names: the cookbook's own feature tags
// minus the ones that describe how a device flavours an effect rather than what
// the effect is.
var effectClasses = map[string]bool{
	"drive": true, "fuzz": true, "boost": true, "comp": true, "gate": true,
	"wah": true, "eq": true, "filter": true,
	"chorus": true, "phaser": true, "flanger": true, "tremolo": true,
	"rotary": true, "univibe": true, "pitch": true, "octave": true,
	"delay": true, "reverb": true,
	"looper": true, "freeze": true,
}

// tagsOf gives the entry what it is for: its gain class and its effects. A class
// nobody could read is left out rather than listed as "unknown", which would read
// like a tag.
func tagsOf(r recipe.Recipe) []string {
	var tags []string
	if r.GainClass != "" && r.GainClass != "unknown" {
		tags = append(tags, r.GainClass)
	}
	for _, ingredient := range r.Ingredients {
		if ingredient.Kind == cookbook.KindFX && ingredient.Tag != "" {
			tags = append(tags, ingredient.Tag)
		}
	}
	return tags
}

// harvestNote says where the recipe came from, which is the one thing a person
// reading the library later cannot reconstruct. The device is named as a person
// says it, so a GE200 file is not filed as a "mooer" one.
func harvestNote(p xchange.Preset, device string) string {
	return fmt.Sprintf("Harvested from %q, a %s preset: the chain and the values it stores, each block kept with the hardware it stands for.",
		p.Name, devices.Describe(device))
}

// isAmp reports whether a role is a guitar or bass amp.
func isAmp(role xchange.Role) bool {
	return role == xchange.RoleAmp || role == xchange.RoleBassAmp
}
