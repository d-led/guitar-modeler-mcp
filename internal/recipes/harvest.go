package recipes

import (
	"fmt"
	"math"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Harvest reads a preset's chain as a recipe, so the library can grow from what
// a person actually plays rather than from a description of it. The gain class
// comes from the amp's own catalog tags, each effect from its block's tags, and
// every value that has a canonical unit is carried into the recipe's own names;
// whatever cannot be named is listed under uncertain instead of guessed.
func Harvest(p xchange.Preset, device, name string) (Entry, error) {
	catalog, err := ingredients.Lookup(device)
	if err != nil {
		return Entry{}, err
	}
	byName := indexCatalog(catalog)
	r := recipe.Recipe{Instrument: "guitar"}
	var uncertain []string
	for _, block := range p.Blocks() {
		entry, ok := byName[block.Model]
		if !ok {
			uncertain = append(uncertain, fmt.Sprintf("%s is not in the %s catalog, so its character is unknown", block.Model, device))
			continue
		}
		if isAmp(block.Role) {
			r.GainClass = gainOf(entry.Tags)
			r.Ingredients = append(r.Ingredients, ampIngredient(block, entry, r.GainClass))
			continue
		}
		if block.Role == xchange.RoleCab {
			r.Ingredients = append(r.Ingredients, cabIngredient(block, entry, &uncertain))
			continue
		}
		r.Ingredients = append(r.Ingredients, fxIngredient(block, entry, &uncertain))
	}
	if r.GainClass == "" {
		return Entry{}, fmt.Errorf("%s names no amp this library can tag, so it is not a recipe yet", p.Name)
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
// A cabinet whose own documentation says nothing is named in uncertain, because
// then a draft keeps the target's first cab and a player should know it.
func cabIngredient(block xchange.Block, entry cookbook.Ingredient, uncertain *[]string) recipe.Ingredient {
	class := cookbook.CabClass(entry.Name, entry.Ref)
	if class == "" {
		*uncertain = append(*uncertain, fmt.Sprintf(
			"the cabinet, %s, does not say which speakers it has, so a draft keeps the target's own first cab", block.Model))
		return recipe.Ingredient{Kind: cookbook.KindCab, Reason: fmt.Sprintf("harvested from %s", entry.Name), Confidence: 1}
	}
	return recipe.Ingredient{
		Kind:       cookbook.KindCab,
		Tag:        class,
		Reason:     fmt.Sprintf("harvested from %s, a %s cabinet", entry.Name, class),
		Confidence: 1,
	}
}

// ampIngredient names the amp by the gain class its catalog tags give it, and
// carries the front panel it was dialled to, so the recipe returns the dial and
// not only the shape of the chain.
func ampIngredient(block xchange.Block, entry cookbook.Ingredient, gain string) recipe.Ingredient {
	kind := cookbook.KindAmp
	if entry.Kind == cookbook.KindBassAmp {
		kind = cookbook.KindBassAmp
	}
	return recipe.Ingredient{
		Kind:       kind,
		Tag:        gain,
		Reason:     fmt.Sprintf("harvested from %s, whose tags read %s", entry.Name, strings.Join(entry.Tags, ", ")),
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
	params, unnamed := harvestParams(block, tag)
	*uncertain = append(*uncertain, unnamed...)
	reason := fmt.Sprintf("harvested from %s", entry.Name)
	if tag == "" {
		reason = fmt.Sprintf("harvested from %s, which carries no effect tag we know", entry.Name)
	}
	return recipe.Ingredient{
		Kind:       cookbook.KindFX,
		Tag:        tag,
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
		return recipe.ParamFeedbackDB, true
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

// gainOf reads the gain character the catalog's tags give an amp.
func gainOf(tags []string) string {
	for _, tag := range tags {
		switch tag {
		case "clean", "edge", "crunch", "highgain":
			return tag
		}
	}
	return "unknown"
}

// effectTag is the first tag the recipe vocabulary knows, so a device's own
// words ("tape", "plate") do not leak into the library.
func effectTag(tags []string) string {
	for _, tag := range tags {
		switch tag {
		case "delay", "reverb", "tremolo", "fuzz", "drive", "chorus", "phaser", "flanger":
			return tag
		}
	}
	return ""
}

// tagsOf gives the entry what it is for: its gain class and its effects.
func tagsOf(r recipe.Recipe) []string {
	tags := []string{r.GainClass}
	for _, ingredient := range r.Ingredients {
		if ingredient.Kind == cookbook.KindFX && ingredient.Tag != "" {
			tags = append(tags, ingredient.Tag)
		}
	}
	return tags
}

// harvestNote says where the recipe came from, which is the one thing a person
// reading the library later cannot reconstruct.
func harvestNote(p xchange.Preset, device string) string {
	return fmt.Sprintf("Harvested from %q, a %s preset: the chain and the values it stores, with the gain class taken from the amp's catalog tags.",
		p.Name, device)
}

// isAmp reports whether a role is a guitar or bass amp.
func isAmp(role xchange.Role) bool {
	return role == xchange.RoleAmp || role == xchange.RoleBassAmp
}
