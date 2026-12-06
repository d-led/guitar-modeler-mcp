package recipe

import (
	"reflect"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// A delivery level is not a tone. If it ever leaked into the recipe, a loud
// take and a quiet take of the same playing would design different presets.
func TestTheDeliveryLevelDoesNotChangeTheRecipe(t *testing.T) {
	quiet := audio.Profile{
		Instrument: audio.Instrument{Class: "guitar"},
		Gain:       audio.Gain{HarmonicRichnessDB: audio.Measured(12, 1)},
		Tone:       audio.Tone{OctaveBandsDB: [8]audio.Measurement{audio.Measured(-10, 1)}},
		Loudness:   audio.Loudness{IntegratedLUFS: audio.Measured(-30, 1), TruePeakDBTP: audio.Measured(-12, 1)},
	}
	loud := quiet
	loud.Loudness = audio.Loudness{IntegratedLUFS: audio.Measured(-14, 1), TruePeakDBTP: audio.Measured(-1, 1)}

	recipe := FromProfile(quiet)
	if recipe.GainClass == "" {
		t.Fatal("the fixture produced no recipe, so the comparison proves nothing")
	}
	if !reflect.DeepEqual(recipe, FromProfile(loud)) {
		t.Fatalf("the delivery level changed the recipe:\n quiet %+v\n loud  %+v", recipe, FromProfile(loud))
	}
}
