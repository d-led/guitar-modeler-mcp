package cmd

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
)

// TestTheRecipeFlowAsksTheEntryFirst: the shelf is the first thing a person sees,
// and nothing else is asked until an entry is chosen.
func TestTheRecipeFlowAsksTheEntryFirst(t *testing.T) {
	steps := recipeFlow(shelf(t), recipeApplyFlags{})(nil)
	if len(steps) == 0 || steps[0].Header != headerRecipe {
		t.Fatalf("the first question is %+v, want the shelf", steps)
	}
	if len(steps[0].Options) < 2 {
		t.Errorf("the shelf offered %d entries, want the whole library", len(steps[0].Options))
	}
}

// TestTheEffectsAreOnlyAskedAboutOnceAnEntryIsChosen: the keep-or-drop questions
// belong to the entry, so they appear after it is picked and not before.
func TestTheEffectsAreOnlyAskedAboutOnceAnEntryIsChosen(t *testing.T) {
	flow := recipeFlow(shelf(t), recipeApplyFlags{})
	labels := flow(nil)[0].Options

	var chosen string
	for _, label := range labels {
		if strings.HasPrefix(label, "High Gain Lead") {
			chosen = label
		}
	}
	if chosen == "" {
		t.Fatalf("the shelf has no High Gain Lead entry: %v", labels)
	}

	steps := flow(map[string]string{headerRecipe: chosen})
	if !asksEffects(steps) {
		t.Fatalf("after choosing %q the effects are missing from %+v", chosen, steps)
	}
	if asksEffects(flow(nil)) {
		t.Error("with nothing chosen, no effect can be asked about")
	}
}

// TestDroppingAnEffectKeepsTheAmp: the recipe is a starting point, and leaving its
// echo behind must not leave the chain without an amp.
func TestDroppingAnEffectKeepsTheAmp(t *testing.T) {
	answers := map[string]string{headerRecipe: "Classic Crunch (crunch)", headerDevice: "gigboard"}
	for _, step := range recipeFlow(shelf(t), recipeApplyFlags{})(answers) {
		if strings.HasPrefix(step.Header, "keep the") {
			answers[step.Header] = "drop"
		}
	}

	entry, device, _, err := recipeResult(shelf(t), recipeApplyFlags{}, answers)
	if err != nil {
		t.Fatalf("recipe result: %v", err)
	}
	if device != "gigboard" {
		t.Errorf("device = %q, want the one answered", device)
	}
	if amps := ingredientsOfKind(entry, "amp"); len(amps) != 1 {
		t.Errorf("the amp is missing after dropping the effects: %+v", entry.Recipe.Ingredients)
	}
	if effects := ingredientsOfKind(entry, "fx"); len(effects) != 0 {
		t.Errorf("the effect was dropped, so none should remain: %+v", effects)
	}
}

// TestAMooerIsAskedWhichModel: four models share the extension, so the wizard has
// to ask which one before a preset can be written.
func TestAMooerIsAskedWhichModel(t *testing.T) {
	flow := recipeFlow(shelf(t), recipeApplyFlags{})
	answers := map[string]string{headerRecipe: "Classic Crunch (crunch)", headerDevice: "mooer"}

	if !hasHeader(flow(answers), headerModel) {
		t.Fatalf("a Mooer target must ask which model: %+v", flow(answers))
	}
	answers[headerModel] = "ge150"
	if hasHeader(flow(answers), headerModel) {
		t.Error("the model was answered already and must not be asked twice")
	}
}

// shelf is the shipped library, as the command sees it.
func shelf(t *testing.T) []recipes.Entry {
	t.Helper()
	entries, err := recipeShelf()
	if err != nil {
		t.Fatalf("the shelf: %v", err)
	}
	return entries
}

// ingredientsOfKind are the recipe's ingredients of one kind.
func ingredientsOfKind(entry recipes.Entry, kind string) []recipe.Ingredient {
	var found []recipe.Ingredient
	for _, ingredient := range entry.Recipe.Ingredients {
		if ingredient.Kind == kind {
			found = append(found, ingredient)
		}
	}
	return found
}

// asksEffects reports whether any keep-or-drop question is in the steps.
func asksEffects(steps []configure.Step) bool {
	return hasHeaderPrefix(steps, "keep the")
}

// hasHeader reports whether a question with this header is in the steps.
func hasHeader(steps []configure.Step, header string) bool {
	for _, step := range steps {
		if step.Header == header {
			return true
		}
	}
	return false
}

// hasHeaderPrefix reports whether a question starting with this text is asked.
func hasHeaderPrefix(steps []configure.Step, prefix string) bool {
	for _, step := range steps {
		if strings.HasPrefix(step.Header, prefix) {
			return true
		}
	}
	return false
}
