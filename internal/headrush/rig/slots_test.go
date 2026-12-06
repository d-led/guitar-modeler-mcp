package rig

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
)

func TestChainSerialSlotsRespectPins(t *testing.T) {
	c := chain{
		routing: RoutingSerial,
		serial: []Block{
			{Type: "DynIII Comp"},
			{Type: "Amp"},
			{Type: "Cab"},
			{Type: "Dyn Delay"},
		},
		pins: map[int]Block{1: {Type: "Volume"}},
	}

	want := []string{
		"Volume", "DynIII Comp", "Amp", "Cab", "Dyn Delay",
		"Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot",
	}
	assertSlots(t, c.slots(), want)
}

func TestChainSerialSlotsLeaveGapAtPinnedSlot(t *testing.T) {
	c := chain{
		routing: RoutingSerial,
		serial: []Block{
			{Type: "DynIII Comp"},
			{Type: "Amp"},
			{Type: "Cab"},
			{Type: "Dyn Delay"},
		},
		pins: map[int]Block{11: {Type: "Volume"}},
	}

	want := []string{
		"DynIII Comp", "Amp", "Cab", "Dyn Delay",
		"Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot",
		"Volume",
	}
	assertSlots(t, c.slots(), want)
}

func TestChainSerialSlotsWithoutPinsIsSequential(t *testing.T) {
	c := chain{
		routing: RoutingSerial,
		serial:  []Block{{Type: "Amp"}, {Type: "Cab"}},
	}

	want := []string{"Amp", "Cab", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot"}
	assertSlots(t, c.slots(), want)
}

// The chain layout owns the slots, so a pin the device cannot honour is
// refused rather than quietly dropped or moved.
func TestBuildChainRefusesPinsTheDeviceCannotHold(t *testing.T) {
	for _, tc := range []struct {
		what string
		pin  map[int]Block
		want string
	}{
		{"a slot before the first", map[int]Block{0: {Type: "Volume"}}, "pinned slot 0 is out of range 1..11"},
		{"a slot past the last", map[int]Block{12: {Type: "Volume"}}, "pinned slot 12 is out of range 1..11"},
		{"a module the device does not have", map[int]Block{3: {Type: "Not A Real FX"}}, "unknown module type"},
	} {
		t.Run(tc.what, func(t *testing.T) {
			_, err := buildChain(catalog.New(), Spec{
				Blocks: []Block{{Type: "Amp"}, {Type: "Cab"}},
				Pinned: tc.pin,
			})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("buildChain with %s = %v, want %q", tc.what, err, tc.want)
			}
		})
	}
}

// A pinned module keeps the slot it asked for, under the device's own spelling
// of its name.
func TestBuildChainKeepsAPinnedModuleInItsSlot(t *testing.T) {
	c, err := buildChain(catalog.New(), Spec{
		Blocks: []Block{{Type: "Amp"}, {Type: "Cab"}},
		Pinned: map[int]Block{1: {Type: "vOLUME"}},
	})
	if err != nil {
		t.Fatalf("buildChain: %v", err)
	}

	want := []string{"Volume", "Amp", "Cab", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot", "Empty Slot"}
	assertSlots(t, c.slots(), want)
}

func assertSlots(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("slots = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("slot %d = %q, want %q (slots = %v)", i+1, got[i], want[i], got)
		}
	}
}
