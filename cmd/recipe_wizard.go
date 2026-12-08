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

// askRecipe is the librarian: which recipe, for which device, and which of the
// recipe's effects to keep. A question that was already answered on the command
// line is not asked again.
func askRecipe(speaker configure.Asker, entries []recipes.Entry, device string, deviceGiven bool) (recipes.Entry, string, error) {
	labels, names := entryLabels(entries)
	picked, err := speaker.Choose("recipe", labels)
	if err != nil {
		return recipes.Entry{}, "", err
	}
	entry, ok := recipes.Get(entries, nameOfPicked(labels, names, picked))
	if !ok {
		return recipes.Entry{}, "", fmt.Errorf("no recipe named %q; recipe list shows the shelf", picked)
	}
	if !deviceGiven {
		if device, err = speaker.Choose("device", configurableDevices()); err != nil {
			return recipes.Entry{}, "", err
		}
	}
	kept, err := chooseIngredients(speaker, entry)
	if err != nil {
		return recipes.Entry{}, "", err
	}
	return kept, device, nil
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

// nameOfPicked is the shelf name behind a menu label.
func nameOfPicked(labels, names []string, picked string) string {
	for i, label := range labels {
		if label == picked {
			return names[i]
		}
	}
	return picked
}

// askModel fills in the model a device has more than one of: the Mooer line names
// four, and a preset cannot be written without knowing which one plays it.
func askModel(speaker configure.Asker, device, model string) (string, error) {
	if strings.TrimSpace(model) != "" || device != convert.DeviceMooer {
		return model, nil
	}
	names := make([]string, 0, len(mooer.Models()))
	for _, candidate := range mooer.Models() {
		names = append(names, candidate.Name)
	}
	return speaker.Choose("mooer model", names)
}

// chooseIngredients asks about every effect the recipe carries, so a person can
// take the amp and leave the wash behind. The amp and the cabinet are not asked
// about: a recipe without them is not a tone.
func chooseIngredients(speaker configure.Asker, entry recipes.Entry) (recipes.Entry, error) {
	kept := entry
	kept.Recipe.Ingredients = nil
	for _, ingredient := range entry.Recipe.Ingredients {
		keep, err := keepIngredient(speaker, ingredient)
		if err != nil {
			return recipes.Entry{}, err
		}
		if keep {
			kept.Recipe.Ingredients = append(kept.Recipe.Ingredients, ingredient)
		}
	}
	return kept, nil
}

// keepIngredient asks whether one ingredient stays, with the recipe's own reason
// beside it so the choice is made on the number, not the name.
func keepIngredient(speaker configure.Asker, ingredient recipe.Ingredient) (bool, error) {
	if ingredient.Kind != cookbook.KindFX {
		return true, nil
	}
	answer, err := speaker.Choose(fmt.Sprintf("keep the %s? %s", ingredient.Tag, ingredient.Reason),
		[]string{"keep", "drop"})
	if err != nil {
		return false, err
	}
	return answer == "keep", nil
}
