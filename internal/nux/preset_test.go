package nux_test

import (
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/nux"
)

func TestMarshalWritesTheHeadBytesTheDeviceReads(t *testing.T) {
	// given a preset whose amp head is a Brit 800 (wire index 12), switched on,
	// and whose delay head is switched off
	p := nux.New()
	p.Heads[3] = nux.HeadState{Model: 12, On: true}
	p.Heads[7] = nux.HeadState{Model: 2, On: false}

	// when it is marshalled
	payload := p.Marshal()

	// then the amp byte is the model index with no bypass bit, and the delay
	// byte has the bypass bit set
	if got := payload[3]; got != 12 {
		t.Fatalf("amp head byte = %#x, want 12 (on)", got)
	}
	if got := payload[7]; got != 2|0x40 {
		t.Fatalf("delay head byte = %#x, want %#x (bypassed)", got, 2|0x40)
	}
}

func TestUnmarshalReadsAHeadByteAsItsModelAndBypassState(t *testing.T) {
	// given a payload whose amp head byte is 12 (on) and cab head byte is 9|0x40
	var payload [nux.NumBytes]byte
	payload[3] = 12
	payload[9] = 9 | 0x40

	// when it is read
	p, err := nux.Unmarshal(payload[:])
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	// then the head states say model 12 on and model 9 off
	if got := p.Heads[3]; got.Model != 12 || !got.On {
		t.Fatalf("amp head = %+v, want model 12 on", got)
	}
	if got := p.Heads[9]; got.Model != 9 || got.On {
		t.Fatalf("cab head = %+v, want model 9 off", got)
	}
}

func TestPresetRoundTripsThroughItsPayload(t *testing.T) {
	// given a preset with a name, a tempo, a reordered chain and a knob written
	// where the catalog says its byte is
	p := nux.New()
	p.Name = "Brown Sound"
	p.Tempo = 96
	p.Heads[3] = nux.HeadState{Model: 12, On: true}
	p.Heads[9] = nux.HeadState{Model: 4, On: true}
	p.Chain = []int{5, 1, 6, 2, 3, 9, 4, 8, 7}
	amp, _ := nux.EffectOn(nux.HeadAmp, 12)
	gain := paramNamed(t, amp, "Gain")
	p.SetByte(gain.Slot, 70)

	// when it is marshalled and read back
	payload := p.Marshal()
	read, err := nux.Unmarshal(payload)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	// then every modelled field came back
	if read.Name != "Brown Sound" {
		t.Fatalf("name = %q", read.Name)
	}
	if read.Tempo != 96 {
		t.Fatalf("tempo = %d, want 96", read.Tempo)
	}
	if read.Heads[3] != (nux.HeadState{Model: 12, On: true}) {
		t.Fatalf("amp head = %+v", read.Heads[3])
	}
	if got := read.Byte(gain.Slot); got != 70 {
		t.Fatalf("gain byte = %d, want 70", got)
	}
	if len(read.Chain) != 9 || read.Chain[0] != 5 || read.Chain[8] != 7 {
		t.Fatalf("chain = %v", read.Chain)
	}
}

func TestUnmarshalKeepsEveryByteTheStructDoesNotModel(t *testing.T) {
	// given a payload with sentinel bytes in the app's bookkeeping region
	var payload [nux.NumBytes]byte
	for i := 116; i < nux.NumBytes; i++ {
		payload[i] = byte(i)
	}

	// when it is read and written straight back
	p, err := nux.Unmarshal(payload[:])
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	again := p.Marshal()

	// then the sentinels are still there
	for i := 116; i < nux.NumBytes; i++ {
		if again[i] != byte(i) {
			t.Fatalf("byte %d = %d, want %d", i, again[i], i)
		}
	}
}

func TestNameIsStoredInItsSixteenBytes(t *testing.T) {
	// given a name longer than the name field
	long := "A Very Long Preset Name That Will Not Fit"

	// when it is stored
	stored, truncated := nux.StoredName(long)

	// then it is cut at sixteen characters and the truncation is reported
	if !truncated || len(stored) != nux.NameLimit {
		t.Fatalf("StoredName = %q, truncated=%v", stored, truncated)
	}
}

func TestReadChainKeepsTheOrdersTheDeviceWrites(t *testing.T) {
	// given a payload whose LINK bytes hold a chain with the amp first
	var payload [nux.NumBytes]byte
	chain := []int{3, 9, 1, 2, 4, 5, 6, 7, 8}
	for i, head := range chain {
		payload[89+i] = byte(head)
	}

	// when it is read
	p, err := nux.Unmarshal(payload[:])
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	// then the chain is that order
	if len(p.Chain) != len(chain) {
		t.Fatalf("chain length = %d, want %d", len(p.Chain), len(chain))
	}
	for i, head := range chain {
		if p.Chain[i] != head {
			t.Fatalf("chain[%d] = %d, want %d (all: %v)", i, p.Chain[i], head, p.Chain)
		}
	}
}

func TestReadChainFallsBackToTheFactoryOrderForAnEmptyPayload(t *testing.T) {
	// given a payload with no chain written
	var payload [nux.NumBytes]byte

	// when it is read
	p, err := nux.Unmarshal(payload[:])
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}

	// then the chain is the nine modeled heads in factory order
	want := nux.New().Chain
	if len(p.Chain) != len(want) {
		t.Fatalf("chain = %v, want the factory order %v", p.Chain, want)
	}
	for i := range want {
		if p.Chain[i] != want[i] {
			t.Fatalf("chain = %v, want the factory order %v", p.Chain, want)
		}
	}
}

func TestFactoryChainRunsInTheOrderTheManualLists(t *testing.T) {
	// given a fresh preset (when its chain is read), then the heads run in the
	// order NUX's manual lists the blocks: GATE, COMP, EFX, AMP, IR, EQ, MOD,
	// DLY, RVB
	want := []string{"gate", "comp", "efx", "amp", "cab", "eq", "mod", "delay", "reverb"}
	chain := nux.New().Chain
	if len(chain) != len(want) {
		t.Fatalf("chain = %v, want %d heads", chain, len(want))
	}
	for i, key := range want {
		head, ok := nux.HeadByKey(key)
		if !ok {
			t.Fatalf("unknown head %q", key)
		}
		if chain[i] != head.Index {
			t.Fatalf("chain[%d] = %d, want %s (%d)", i, chain[i], key, head.Index)
		}
	}
}

func TestNewPresetStartsEveryHeadAtItsFirstModelSwitchedOff(t *testing.T) {
	// given a fresh preset (when)
	p := nux.New()

	// then every modeled head is at the first model listed on it and off, and
	// the chain is the factory order
	for _, h := range nux.Heads() {
		st := p.Heads[h.Index]
		if st.On {
			t.Fatalf("head %s starts on", h.Key)
		}
		first := nux.Effects(h.Key)[0]
		if st.Model != first.Index {
			t.Fatalf("head %s model = %d, want %d (%s)", h.Key, st.Model, first.Index, first.Name)
		}
	}
	if len(p.Chain) != 9 {
		t.Fatalf("chain = %v, want 9 heads", p.Chain)
	}
}

func paramNamed(t *testing.T, e nux.Effect, name string) nux.ParamDef {
	t.Helper()
	for _, p := range e.Params {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("model %s has no %q knob", e.Name, name)
	return nux.ParamDef{}
}
