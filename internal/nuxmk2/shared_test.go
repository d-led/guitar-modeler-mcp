package nuxmk2

import (
	"reflect"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

// A MKII preset read through the shared Mighty layout is the same patch: the
// unit's own blocks are where the shared reader looks for them, in the unit's
// fixed chain.
func TestTheSharedLayoutReadsTheMKIIPresetAsItStands(t *testing.T) {
	p := New()
	p.Heads[headIndex(t, HeadAmp)] = HeadState{Model: 12, On: true}
	p.Heads[headIndex(t, HeadDelay)] = HeadState{Model: 4, On: true}

	shared, err := Shared(p)
	if err != nil {
		t.Fatalf("Shared: %v", err)
	}
	if got := shared.Heads[headIndex(t, HeadAmp)]; got.Model != 12 || !got.On {
		t.Errorf("the amp head reads %+v, want model 12 playing", got)
	}
	// the chain names the unit's blocks in the order it runs them, with the
	// shared heads the unit has no block for left out
	want := []int{5, 2, 3, 9, 6, 7, 8}
	if got := mightyHeadsIn(shared.Chain); !reflect.DeepEqual(got, want) {
		t.Errorf("the shared view runs its blocks as %v, want the unit's order %v", got, want)
	}
}

// mightyHeadsIn is the chain a MKII unit plays: the heads the unit has, in the
// order the chain names them.
func mightyHeadsIn(chain []int) []int {
	out := make([]int, 0, len(chain))
	for _, head := range chain {
		if _, ok := HeadAt(head); ok {
			out = append(out, head)
		}
	}
	return out
}

// What the MKII payload does not carry reads as empty in the shared layout:
// no name, no tempo, and the heads a MKII unit does not have are silent.
func TestTheSharedLayoutCarriesWhatTheMKIIPayloadDoesNot(t *testing.T) {
	p := New()
	// a payload from somewhere else may carry junk where the Plug Pro keeps its
	// chain, name and tempo
	for slot := masterSlot + 1; slot < NumBytes; slot++ {
		p.SetByte(slot, 0x7f)
	}

	shared, err := Shared(p)
	if err != nil {
		t.Fatalf("Shared: %v", err)
	}
	if shared.Name != "" || shared.Tempo != 0 {
		t.Errorf("the shared view names %q at %d BPM, want no name and no tempo",
			shared.Name, shared.Tempo)
	}
	for _, head := range sharedOnlyHeads {
		if got := shared.Heads[head]; got.Model != 0 || !got.On {
			t.Errorf("shared head %d reads %+v, want the empty byte a MKII payload carries there", head, got)
		}
		if effect, ok := Mighty.EffectOn(headKey(t, head), shared.Heads[head].Model); ok {
			t.Errorf("the MKII catalog reads %s on head %d, which the unit does not have", effect.Name, head)
		}
	}
}

// headKey is the shared Mighty head key of a head byte offset.
func headKey(t *testing.T, index int) string {
	t.Helper()
	h, ok := nux.HeadAt(index)
	if !ok {
		t.Fatalf("no head at byte %d", index)
	}
	return h.Key
}

// The other direction: the shared payload a writer builds is the MKII preset
// the unit takes, with the plugs the unit has no blocks for left empty.
func TestTheSharedPayloadReadsBackAsTheMKIIPreset(t *testing.T) {
	// given a shared payload with a MKII amp, a cabinet and a delay
	shared := nux.New()
	amp, _ := nux.EffectByName("Plexi 100")
	cab, _ := nux.EffectByName("HIWIRE412")
	delay, _ := nux.EffectByName("Phi Delay")
	for _, e := range []nux.Effect{amp, cab, delay} {
		h, ok := nux.HeadByKey(e.Head)
		if !ok {
			t.Fatalf("no %s head", e.Head)
		}
		shared.Heads[h.Index] = nux.HeadState{Model: e.Index, On: true}
	}

	// when it is read as the MKII preset
	p, err := FromShared(shared)
	if err != nil {
		t.Fatalf("FromShared: %v", err)
	}

	// then the unit's heads hold the same models and the rest of the payload is
	// empty
	for _, e := range []nux.Effect{amp, cab, delay} {
		head, _ := HeadByKey(e.Head)
		if got := p.Heads[head.Index]; got.Model != e.Index || !got.On {
			t.Errorf("%s head = %+v, want model %d on", e.Head, got, e.Index)
		}
	}
	for slot := masterSlot + 1; slot < NumBytes; slot++ {
		if got := p.Byte(slot); got != 0 {
			t.Errorf("byte %d is %d, want it empty: the unit's payload ends at the patch level", slot, got)
		}
	}
}
