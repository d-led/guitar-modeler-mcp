package convert

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// A chooser must be able to ask the device what its knobs take, so a measured
// time lands on a model that holds it instead of on the first model with the
// right tag.
func TestTheDeviceAnswersWhatAModelTakes(t *testing.T) {
	time := xchange.Param{Name: "Delay", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320,
		Raw: xchange.RawValue{Value: 320, Min: 320, Max: 320, Curve: xchange.CurveLinear}}

	for _, model := range []string{"Tape Echo", "AIR Delay"} {
		if !Carries(DeviceGigboard, model, time) {
			t.Fatalf("the Gigboard's %s takes a time in milliseconds on its free-time face", model)
		}
	}
	if Carries(DeviceGP200, "Tube", time) {
		t.Fatal("a device whose writer does not check values must not claim to carry one")
	}
}

// TestTheTwoDeskAmpsAnswerForTheBlockAModelBelongsTo: neither Yamaha nor Boss
// publishes the knobs of each of their effect programs, so the answer is their
// block's - and it is still an answer, where the chooser used to be told nothing.
func TestTheTwoDeskAmpsAnswerForTheBlockAModelBelongsTo(t *testing.T) {
	repeat := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 320}
	tail := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitSecond, Value: 1.8}

	for _, tc := range []struct {
		what   string
		device string
		model  string
		param  xchange.Param
		want   bool
	}{
		{"the THR's echo plays a repeat in milliseconds", DeviceTHR, "Tape", repeat, true},
		{"the THR's reverb has no repeat to set", DeviceTHR, "Hall", repeat, false},
		{"the Air's delay plays a repeat in milliseconds", DeviceWaza, "DIGITAL DELAY", repeat, true},
		{"the Air's reverb counts its tail in seconds", DeviceWaza, "HALL REVERB", tail, true},
		{"the Air's booster has no repeat to set", DeviceWaza, "RAT", repeat, false},
	} {
		if got := Carries(tc.device, tc.model, tc.param); got != tc.want {
			t.Errorf("%s: Carries(%q, %q) = %v, want %v", tc.what, tc.device, tc.model, got, tc.want)
		}
	}
}
