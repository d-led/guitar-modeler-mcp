package devices

import "testing"

func TestEveryDeviceIsListedOnce(t *testing.T) {
	// given the registry both the CLI and device_list publish
	all := All()

	// then no device id appears twice
	seen := map[string]bool{}
	for _, info := range all {
		if seen[info.Name] {
			t.Fatalf("%s is listed twice", info.Name)
		}
		seen[info.Name] = true
	}
}

func TestTheRegistryStartsWithTheGigboardAndCoversEveryBackend(t *testing.T) {
	// given the registry
	all := All()

	// then the Gigboard opens it and each backend answers for its own models
	creators := []string{"gigboard", "wazaair", "thr", "gp200", "quad-cortex"}
	for _, name := range creators {
		if !listed(all, name) {
			t.Fatalf("%s is missing from %v", name, all)
		}
	}
	if all[0].Name != "gigboard" {
		t.Fatalf("first device is %q, want the Gigboard", all[0].Name)
	}
}

func TestAFileExchangingDeviceReportsItsExtensionAndFormat(t *testing.T) {
	// given the GE200, which writes a .mo preset
	info := find(t, "ge200")

	// then it says so, so a caller knows a preset can be written
	if !info.FileExchange || info.FileExt != ".mo" || info.Description == "" {
		t.Fatalf("ge200 = %+v, want file exchange as .mo", info)
	}
}

func TestABankAddressedDeviceReportsItsPresetCount(t *testing.T) {
	// given the GE100 Pro, which files 50 banks of 3
	info := find(t, "ge100pro")

	// then the bank shape and the number of presets are both readable
	if info.Banks != 50 || info.PositionsPerBank != 3 || info.PresetCount != 150 {
		t.Fatalf("ge100pro = %+v, want 50 banks of 3 = 150 presets", info)
	}
}

func TestAFilelessDeviceSaysItExchangesNothing(t *testing.T) {
	// given the Quad Cortex, which takes presets through Cortex Cloud
	info := find(t, "quad-cortex")

	// then no file extension is claimed for it
	if info.FileExchange || info.FileExt != "" {
		t.Fatalf("quad-cortex = %+v, want no file exchange", info)
	}
}

func find(t *testing.T, name string) Info {
	t.Helper()
	for _, info := range All() {
		if info.Name == name {
			return info
		}
	}
	t.Fatalf("%s is not in the registry", name)
	return Info{}
}

func listed(all []Info, name string) bool {
	for _, info := range all {
		if info.Name == name {
			return true
		}
	}
	return false
}

// TestAModelIdResolvesToItsWriteFamily: `guitar-modeler-mcp device list` offers model ids, and
// every surface that names a target - the sketch, the map command, map_preset -
// must resolve one to the family the writer speaks, or a draft promises a file
// the writer refuses.
func TestAModelIdResolvesToItsWriteFamily(t *testing.T) {
	cases := []struct{ device, model, wantFamily, wantModel string }{
		{"ge100pro", "", "mooer", "ge100pro"},
		{"ge100pro", "ge200", "mooer", "ge200"}, // an explicit model wins
		{"mooer", "", "mooer", ""},              // a family leaves the model to its caller
		{"gp200", "", "gp200", "gp200"},
		{"boss-katana", "", "boss-katana", ""}, // unknown: the writer refuses by name
	}
	for _, c := range cases {
		family, model := WriteTarget(c.device, c.model)
		if family != c.wantFamily || model != c.wantModel {
			t.Errorf("WriteTarget(%q, %q) = (%q, %q), want (%q, %q)",
				c.device, c.model, family, model, c.wantFamily, c.wantModel)
		}
	}
}

// TestADisplayNameIsADeviceName: every message the tool prints names a device the
// way a person says it ("Valeton GP-200"), and a person repeats that name back, so
// it has to resolve wherever a device is asked for.
func TestADisplayNameIsADeviceName(t *testing.T) {
	for _, info := range All() {
		family, model, ok := Family(info.Description)
		if !ok {
			t.Fatalf("%q: the display name the tool prints did not resolve", info.Description)
		}
		if family != info.Name && model != info.Name {
			t.Fatalf("%q resolved to %s/%s, want the device %s", info.Description, family, model, info.Name)
		}
	}
}

// TestTheGigboardIsTheOneChainOfFreeSlots: every other device's preset has one
// slot per block, which is what the chain rule that refuses a model twice speaks
// for. The Gigboard's eleven chain slots are free, so a second delay there is a rig
// a player meant, not a mistake.
func TestTheGigboardIsTheOneChainOfFreeSlots(t *testing.T) {
	for _, info := range All() {
		if info.Name == "gigboard" {
			if info.FixedChain {
				t.Error("the Gigboard's chain slots are free")
			}
			continue
		}
		if !info.FixedChain {
			t.Errorf("%s has one slot per block, and should say so", info.Name)
		}
	}
	if FixedChain("no-such-device") {
		t.Error("a device this registry does not know cannot be claimed fixed")
	}
	// A person repeats the name the tool printed, so that name answers too.
	for _, info := range All() {
		if info.FixedChain && !FixedChain(info.Description) {
			t.Errorf("%q should answer like its id %q", info.Description, info.Name)
		}
	}
}
