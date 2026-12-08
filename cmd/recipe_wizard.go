package cmd

import (
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// The wizard's question keys for the recipe entrance.
const (
	headerRecipe = "recipe"
	headerDevice = "device"
	headerModel  = "mooer model"
)

// recipeFlow is the recipe entrance as one stateful wizard: which entry, for
// which device, which model where the device has several, and whether each effect
// the recipe carries is kept. Every step is computed from the answers so far, so
// a model is only asked about for a Mooer and the effects only about for the entry
// that was chosen.
func recipeFlow(entries []recipes.Entry, flags recipeApplyFlags) configure.Flow {
	labels, _ := entryLabels(entries)
	return func(answers map[string]string) []configure.Step {
		steps := []configure.Step{{Header: headerRecipe, Options: labels}}
		if device := pickAnswer(answers, headerDevice, flags.device, true); device == "" {
			labels, _ := deviceChoices(configurableDevices())
			steps = append(steps, configure.Step{Header: headerDevice, Options: labels})
		}
		if needsModel(answers, flags) {
			labels, _ := mooerModelChoices()
			steps = append(steps, configure.Step{Header: headerModel, Options: labels})
		}
		return append(steps, effectSteps(entries, labels, answers[headerRecipe])...)
	}
}

// effectSteps are the keep-or-drop questions for the effects of one entry, named
// by the label the menu offered.
func effectSteps(entries []recipes.Entry, labels []string, picked string) []configure.Step {
	entry, ok := chosenEntry(entries, labels, picked)
	if !ok {
		return nil
	}
	var steps []configure.Step
	for _, ingredient := range entry.Recipe.Ingredients {
		if ingredient.Kind == cookbook.KindFX {
			steps = append(steps, configure.Step{
				Header:  effectHeader(ingredient),
				Options: []string{"keep", "drop"},
			})
		}
	}
	return steps
}

// needsModel reports whether the device chosen asks for a model the flags left
// out.
func needsModel(answers map[string]string, flags recipeApplyFlags) bool {
	device := pickAnswer(answers, headerDevice, flags.device, flags.device != "")
	return device == convert.DeviceMooer && strings.TrimSpace(pickAnswer(answers, headerModel, flags.model, flags.model != "")) == ""
}

// pickAnswer is the answer given so far, else the flag, else nothing.
func pickAnswer(answers map[string]string, header, flag string, flagSet bool) string {
	if answer := answers[header]; answer != "" {
		return answer
	}
	if flagSet {
		return flag
	}
	return ""
}

// effectHeader names one keep-or-drop question, with the recipe's own reason so
// the choice is made on the number and not the word.
func effectHeader(ingredient recipe.Ingredient) string {
	return fmt.Sprintf("keep the %s? %s", ingredient.Tag, ingredient.Reason)
}

// chosenEntry is the shelf entry behind the label the wizard recorded.
func chosenEntry(entries []recipes.Entry, labels []string, picked string) (recipes.Entry, bool) {
	_, names := entryLabels(entries)
	for i, label := range labels {
		if label == picked {
			return recipes.Get(entries, names[i])
		}
	}
	if picked == "" {
		return recipes.Entry{}, false
	}
	return recipes.Get(entries, picked)
}

// entryLabels pairs what the menu offers with the entry it stands for: the gain
// class is beside each name so two similar entries can be told apart, while the
// lookup still uses the name on the shelf.
func entryLabels(entries []recipes.Entry) (labels, names []string) {
	labels = make([]string, len(entries))
	names = make([]string, len(entries))
	for i, entry := range entries {
		labels[i] = fmt.Sprintf("%s (%s)", entry.Name, entry.Recipe.GainClass)
		names[i] = entry.Name
	}
	return labels, names
}

// mooerModelChoices are the Mooer models a preset can be written for, by their
// proper names, with the id each label stands for.
func mooerModelChoices() (labels []string, ids map[string]string) {
	ids = make(map[string]string, len(mooer.Models()))
	for _, model := range mooer.Models() {
		labels = append(labels, model.Display)
		ids[model.Display] = model.Name
	}
	return labels, ids
}

// mooerModelID is the model id behind a label, or the answer itself when a flag
// already named the model.
func mooerModelID(label string) string {
	if _, ids := mooerModelChoices(); ids[label] != "" {
		return ids[label]
	}
	return label
}

// recipeResult turns the collected answers into the entry, device and model to
// draft.
func recipeResult(entries []recipes.Entry, flags recipeApplyFlags, answers map[string]string) (recipes.Entry, string, string, error) {
	labels, _ := entryLabels(entries)
	entry, ok := chosenEntry(entries, labels, answers[headerRecipe])
	if !ok {
		return recipes.Entry{}, "", "", fmt.Errorf("no recipe was chosen; recipe list shows the shelf")
	}
	entry = keepEffects(entry, answers)
	device := deviceID(pickAnswer(answers, headerDevice, flags.device, flags.device != ""))
	model := mooerModelID(pickAnswer(answers, headerModel, flags.model, flags.model != ""))
	return entry, device, model, nil
}

// keepEffects drops the effects the wizard was told to leave out, and keeps the
// amp and the cabinet: a recipe without them is not a tone.
func keepEffects(entry recipes.Entry, answers map[string]string) recipes.Entry {
	kept := entry
	kept.Recipe.Ingredients = nil
	for _, ingredient := range entry.Recipe.Ingredients {
		if ingredient.Kind != cookbook.KindFX || answers[effectHeader(ingredient)] != "drop" {
			kept.Recipe.Ingredients = append(kept.Recipe.Ingredients, ingredient)
		}
	}
	return kept
}
