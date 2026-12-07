package convert

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// A chooser must be able to ask the device what its knobs take, so a measured
// time lands on a model that holds it instead of on the first model with the
// right tag.
func TestTheDeviceAnswersWhatAModelTakes(t *testing.T) {
	time := xchange.Param{Name: "Delay", Canonical: "delay", Unit: xchange.UnitMillisecond, Value: 320,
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
