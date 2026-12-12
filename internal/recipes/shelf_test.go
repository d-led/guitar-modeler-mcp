package recipes

import (
	"fmt"
	"sort"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// One echo and one room per recipe: most targets have a single block of each
// kind, so a second delay or a second amp in one recipe would be reported as
// not placed on nearly every device it reached. A part that wants two of a kind
// is written by hand in the neutral preset, which is why this shelf holds one of
// each and why a contribution that asks for more fails here rather than in
// somebody's editor.
func TestNoRecipeInTheShelfAsksForTwoOfOneKind(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if offenders := twoOfOneKind(entries); len(offenders) > 0 {
		t.Fatalf("these recipes name two of one kind: %v", offenders)
	}
}

func TestTwoOfOneKindNamesTheRecipeAndTheKind(t *testing.T) {
	dualDelay := Entry{Name: "Bouncing Pair", Recipe: recipe.Recipe{Ingredients: []recipe.Ingredient{
		{Kind: cookbook.KindFX, Tag: "delay", Reason: "a slapback"},
		{Kind: cookbook.KindFX, Tag: "delay", Reason: "a longer echo"},
		{Kind: cookbook.KindFX, Tag: "reverb", Reason: "the room"},
	}}}
	if got, want := twoOfOneKind([]Entry{dualDelay}), []string{"Bouncing Pair: delay"}; !equal(got, want) {
		t.Fatalf("twoOfOneKind(...) = %v, want %v", got, want)
	}
}

// twoOfOneKind names every recipe and kind it asks for more than once: two
// effects of one kind (two delays), two amplifiers, or two cabinets.
func twoOfOneKind(entries []Entry) []string {
	var found []string
	for _, entry := range entries {
		counts := map[string]int{}
		for _, ingredient := range entry.Recipe.Ingredients {
			counts[oneOfKind(ingredient)]++
		}
		repeated := make([]string, 0, len(counts))
		for kind, n := range counts {
			if n > 1 {
				repeated = append(repeated, kind)
			}
		}
		sort.Strings(repeated)
		for _, kind := range repeated {
			found = append(found, fmt.Sprintf("%s: %s", entry.Name, kind))
		}
	}
	return found
}

// oneOfKind is the unit a recipe holds one of: an effect is counted by its kind
// (one delay, one reverb, and so one of each is fine together), a bass amp is an
// amplifier like any other, and everything else is its own block kind.
func oneOfKind(ingredient recipe.Ingredient) string {
	switch ingredient.Kind {
	case cookbook.KindFX:
		if ingredient.Tag == "" {
			return "effect"
		}
		return ingredient.Tag
	case cookbook.KindBassAmp:
		return cookbook.KindAmp
	default:
		return ingredient.Kind
	}
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
