package nux

import (
	"strings"
	"testing"
)

// A built preset carries the blocks the spec names, each at its model's
// defaults with the named knobs over them.
func TestBuildSetsTheBlocksAndTheirKnobs(t *testing.T) {
	// given a spec with an amp and an effect
	preset, err := Build(Mighty, Spec{
		Name:  "Built",
		Tempo: 75,
		Blocks: []Block{
			{Model: "Tweedy", Params: map[string]float64{"Gain": 55}},
			{Model: "Rose Comp", Params: map[string]float64{"Level": 75}},
			{Model: "Room", Off: true},
		},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// then the amp plays at the gain it was given
	amp, ok := Mighty.EffectByName("Tweedy")
	if !ok {
		t.Fatal("Tweedy is not in the catalog")
	}
	head := headIndex(t, amp.Head)
	if !preset.Heads[head].On || preset.Heads[head].Model != amp.Index {
		t.Fatalf("the amp head holds %+v, want Tweedy switched on", preset.Heads[head])
	}
	if got := preset.Byte(knobSlot(t, amp, "Gain")); got != 55 {
		t.Errorf("the amp gain is stored at %d, want 55", got)
	}

	// the named effect knob is set and its unnamed sibling keeps the default
	comp, _ := Mighty.EffectByName("Rose Comp")
	if got := preset.Byte(knobSlot(t, comp, "Level")); got != 75 {
		t.Errorf("the compressor level is stored at %d, want 75", got)
	}
	sustain := comp.Params[knobIndex(t, comp, "Sustain")]
	if got := preset.Byte(sustain.Slot); got != sustain.Byte(sustain.Default) {
		t.Errorf("the compressor sustain is stored at %d, want its default %v", got, sustain.Default)
	}

	// a block the spec switched off is stored bypassed
	room, _ := Mighty.EffectByName("Room")
	if preset.Heads[headIndex(t, room.Head)].On {
		t.Error("the reverb the spec switched off plays")
	}
}

// One head holds one block: a second model on the same head is refused rather
// than overwriting the first.
func TestBuildRefusesASecondBlockOnOneHead(t *testing.T) {
	_, err := Build(Mighty, Spec{Blocks: []Block{{Model: "Tweedy"}, {Model: "Plexi 100"}}})
	if err == nil {
		t.Fatal("two amps went onto one amp head; the second overwrote the first")
	}
}

// A knob the model does not have is refused, naming the knobs it does.
func TestBuildRefusesAKnobTheModelHasNot(t *testing.T) {
	_, err := Build(Mighty, Spec{Blocks: []Block{{Model: "Tweedy", Params: map[string]float64{"Presence": 50}}}})
	if err == nil {
		t.Fatal("a knob the model has not was accepted")
	}
	if !strings.Contains(err.Error(), "Gain") {
		t.Errorf("the error %q does not name the knobs the model has", err)
	}
}

func knobIndex(t *testing.T, e Effect, name string) int {
	t.Helper()
	for i, def := range e.Params {
		if def.Name == name {
			return i
		}
	}
	t.Fatalf("%s has no knob %q", e.Name, name)
	return 0
}

func knobSlot(t *testing.T, e Effect, name string) int {
	t.Helper()
	return e.Params[knobIndex(t, e, name)].Slot
}
