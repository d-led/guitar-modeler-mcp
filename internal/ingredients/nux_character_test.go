package ingredients

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
)

// TestANUXAmpCarriesTheGainClassItsCatalogStates: the nux-audio amp tables
// classify every model as clean, crunch or high gain, and that class is what
// the NUX ingredient carries — so a Mighty amp never falls back to matching on
// its kind alone.
func TestANUXAmpCarriesTheGainClassItsCatalogStates(t *testing.T) {
	want := map[string]string{
		"Jazz Clean":  "clean",
		"Plexi 100":   "crunch",
		"Brit 800":    "highgain",
		"Fireman HBE": "highgain",
		"Budda":       "clean", // the Mighty's own list of its hidden amps
	}
	for name, class := range want {
		amp, ok := nuxModelNamed(t, name)
		if !ok {
			t.Fatalf("the NUX catalog has no %s", name)
		}
		if gain := cookbook.GainOf(amp.Tags); gain != class {
			t.Errorf("%s carries gain %q, want %q", name, gain, class)
		}
	}
}

// TestANUXModelThatIsNotAGuitarAmpCarriesNoGainClass: a bass amp and an
// acoustic preamp are not guitar gain stages, so a crunch request must not land
// on one.
func TestANUXModelThatIsNotAGuitarAmpCarriesNoGainClass(t *testing.T) {
	for _, name := range []string{"AGL", "Optima Air"} {
		item, ok := nuxModelNamed(t, name)
		if !ok {
			t.Fatalf("the NUX catalog has no %s", name)
		}
		if gain := cookbook.GainOf(item.Tags); gain != "" {
			t.Errorf("%s carries gain %q, want none", name, gain)
		}
	}
}

// TestANUXAmpLandsOnItsHardware: a Mighty amp crosses to another device on the
// hardware it stands for, not on its gain class.
func TestANUXAmpLandsOnItsHardware(t *testing.T) {
	cases := []struct{ amp, device, want string }{
		{"Plexi 100", "gigboard", "69 Plexiglas 100W"},
		{"Plexi 45", "gigboard", "65 J45"},
		{"Plexi 45", "gp200", "UK 45"},
		{"Deluxe Rvb", "gigboard", "64 Black Lux Norm"},
		{"Deluxe Rvb", "gp200", "Dark DLX"},
		{"Super Rvb", "gigboard", "65 Black SR"},
		{"Tweedy", "gigboard", "59 Tweed Deluxe"},
		{"Match D30", "gigboard", "93 MS30"},
		{"Match D30", "thr", "CRUNCH CLASSIC"},
		{"Twin Reverb", "gp200", "Dark Twin"},
		{"Jazz Clean", "gp200", "J-120 CL"},
		{"Brit 800", "gp200", "UK 800"},
		{"Brit Blues", "gp200", "UK 45"},
		{"Slo 100", "gp200", "Solo100 LD"},
		{"DIE VH4", "gp200", "Dizz VH"},
		{"Fireman HBE", "gp200", "Flagman+ 2"},
	}
	nuxCatalog, err := Lookup("mightyplugpro")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	for _, tc := range cases {
		target, err := Lookup(tc.device)
		if err != nil {
			t.Fatalf("Lookup(%s): %v", tc.device, err)
		}
		plan, err := cookbook.Map(nuxCatalog, target, tc.device, []string{tc.amp})
		if err != nil {
			t.Fatalf("Map(%s -> %s): %v", tc.amp, tc.device, err)
		}
		if got := plan.Matches[0].Target; got != tc.want {
			t.Errorf("%s -> %s mapped to %q, want %q", tc.amp, tc.device, got, tc.want)
		}
	}
}

// TestASloppyModelNameFindsTheModel: what a person types - a designation
// without its spacing, the name an amplifier also goes by, a pedal's own name -
// finds the model in the list.
func TestASloppyModelNameFindsTheModel(t *testing.T) {
	cases := []struct {
		kind  string
		words []string
		want  []string
	}{
		{"amp", []string{"jtm45"}, []string{"Plexi 45", "Brit Blues"}},
		{"amp", []string{"matchless dc30"}, []string{"Match D30"}},
		{"amp", []string{"jcm800"}, []string{"Brit 800"}},
		{"fx", []string{"tube screamer"}, []string{"T Screamer"}},
	}
	for _, tc := range cases {
		found, err := Find("mightyplugpro", tc.kind, tc.words)
		if err != nil {
			t.Fatalf("Find(%v): %v", tc.words, err)
		}
		names := map[string]bool{}
		for _, in := range found {
			names[in.Name] = true
		}
		for _, want := range tc.want {
			if !names[want] {
				t.Errorf("%v found no %s (%v)", tc.words, want, names)
			}
		}
	}
}

// nuxModelNamed is the Mighty ingredient a model name stands for.
func nuxModelNamed(t *testing.T, name string) (cookbook.Ingredient, bool) {
	t.Helper()
	items, err := Lookup("mightyplugpro")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	for _, item := range items {
		if item.Name == name {
			return item, true
		}
	}
	return cookbook.Ingredient{}, false
}
