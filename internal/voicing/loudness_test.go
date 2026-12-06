package voicing

import (
	"reflect"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// A delivery level is not a tone. If it ever reached the knobs, the same
// playing at a different loudness would be dialled in differently.
func TestTheDeliveryLevelDoesNotChangeTheKnobs(t *testing.T) {
	quiet := lessonSolo()
	quiet.Loudness = audio.Loudness{IntegratedLUFS: audio.Measured(-30, 1), TruePeakDBTP: audio.Measured(-12, 1)}
	loud := lessonSolo()
	loud.Loudness = audio.Loudness{IntegratedLUFS: audio.Measured(-14, 1), TruePeakDBTP: audio.Measured(-1, 1)}

	suggestion := Suggest(quiet)
	if len(suggestion.Knobs) == 0 {
		t.Fatal("the fixture produced no knobs, so the comparison proves nothing")
	}
	if !reflect.DeepEqual(suggestion, Suggest(loud)) {
		t.Fatalf("the delivery level changed the knobs:\n quiet %+v\n loud  %+v", suggestion, Suggest(loud))
	}
}
