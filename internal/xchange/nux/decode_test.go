package nux

import (
	"strings"
	"testing"

	device "github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestDecodeKeepsEveryHeadInTheChainOrder(t *testing.T) {
	// given a preset with a Brit 800 amp and a Digital Delay, amp first
	p := presetWith(t,
		headModel{head: device.HeadAmp, model: "Brit 800", on: true},
		headModel{head: device.HeadDelay, model: "Digital Delay", on: true},
	)

	// when it is decoded
	neutral, err := Decode(p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the chain plays the amp first and the delay next, with their roles
	// and the hardware each emulates
	blocks := neutral.Blocks()
	if len(blocks) < 2 {
		t.Fatalf("decoded %d blocks, want the whole chain", len(blocks))
	}
	if blocks[0].Model != "Brit 800" || blocks[0].Role != xchange.RoleAmp {
		t.Fatalf("block 0 = %q (%s), want the amp", blocks[0].Model, blocks[0].Role)
	}
	if !strings.Contains(blocks[0].BasedOn, "JCM800") {
		t.Fatalf("amp based_on = %q, want the JCM800 it emulates", blocks[0].BasedOn)
	}
	if blocks[1].Model != "Digital Delay" || blocks[1].Role != xchange.RoleFX {
		t.Fatalf("block 1 = %q (%s), want the delay", blocks[1].Model, blocks[1].Role)
	}
}

func TestDecodeKeepsABypassedHeadInThePatch(t *testing.T) {
	// given a preset whose delay head is switched off
	p := presetWith(t,
		headModel{head: device.HeadAmp, model: "Jazz Clean", on: true},
		headModel{head: device.HeadDelay, model: "Tape Echo", on: false},
	)

	// when it is decoded
	neutral, err := Decode(p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the bypassed delay is still a block, switched off
	delay := blockNamed(t, neutral, "Tape Echo")
	if delay.Enabled {
		t.Fatal("the bypassed delay decoded as switched on")
	}
}

func TestDecodeReadsKnobsInTheirOwnUnits(t *testing.T) {
	// given a preset with an amp, a cab and a delay whose knobs were written
	// where the catalog says their bytes are
	p := presetWith(t,
		headModel{head: device.HeadAmp, model: "Jazz Clean", on: true},
		headModel{head: device.HeadCab, model: "JZ120", on: true},
		headModel{head: device.HeadDelay, model: "Digital Delay", on: true},
	)
	setKnob(t, &p, "Jazz Clean", "Gain", 70)
	setKnob(t, &p, "JZ120", "Low Cut", 50) // 160 Hz in the 20..300 range
	setKnob(t, &p, "Digital Delay", "Time", 50)

	// when it is decoded
	neutral, err := Decode(p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then each knob reads as what it is: a percent, hertz, milliseconds
	amp := blockNamed(t, neutral, "Jazz Clean")
	if got := paramNamed(t, amp, "gain"); got.Unit != xchange.UnitPercent || got.Value != 70 {
		t.Fatalf("gain = %g %s, want 70 %%", got.Value, got.Unit)
	}
	cab := blockNamed(t, neutral, "JZ120")
	if got := paramNamed(t, cab, "lowcut"); got.Unit != xchange.UnitHertz || got.Value != 160 {
		t.Fatalf("low cut = %g %s, want 160 Hz", got.Value, got.Unit)
	}
	delay := blockNamed(t, neutral, "Digital Delay")
	if got := paramNamed(t, delay, "time"); got.Unit != xchange.UnitMillisecond || got.Value < 490 || got.Value > 510 {
		t.Fatalf("time = %g %s, want about 500 ms", got.Value, got.Unit)
	}
}

func TestDecodeNamesABassAmpAsABassAmp(t *testing.T) {
	// given a preset whose amp head holds the Bass Mate
	p := presetWith(t, headModel{head: device.HeadAmp, model: "Bass Mate", on: true})

	// when it is decoded
	neutral, err := Decode(p)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the block is a bass amp
	if got := blockNamed(t, neutral, "Bass Mate").Role; got != xchange.RoleBassAmp {
		t.Fatalf("Bass Mate role = %q, want bassamp", got)
	}
}

// headModel is one head's state to place in a test preset.
type headModel struct {
	head  string
	model string
	on    bool
}

// presetWith builds a device preset with the named heads switched to their
// models and the chain ordered as given, ahead of the untouched factory heads.
func presetWith(t *testing.T, heads ...headModel) device.Preset {
	t.Helper()
	p := device.New()
	chain := make([]int, 0, 9)
	for _, hm := range heads {
		head, ok := device.HeadByKey(hm.head)
		if !ok {
			t.Fatalf("unknown head %q", hm.head)
		}
		effect, ok := device.EffectByName(hm.model)
		if !ok {
			t.Fatalf("unknown model %q", hm.model)
		}
		p.Heads[head.Index] = device.HeadState{Model: effect.Index, On: hm.on}
		chain = append(chain, head.Index)
	}
	for _, head := range p.Chain {
		if !containsInt(chain, head) {
			chain = append(chain, head)
		}
	}
	p.Chain = chain
	return p
}

func setKnob(t *testing.T, p *device.Preset, model, knob string, value byte) {
	t.Helper()
	effect, ok := device.EffectByName(model)
	if !ok {
		t.Fatalf("unknown model %q", model)
	}
	for _, def := range effect.Params {
		if def.Name == knob {
			p.SetByte(def.Slot, value)
			return
		}
	}
	t.Fatalf("model %s has no %q knob", model, knob)
}

func containsInt(list []int, value int) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

func blockNamed(t *testing.T, p xchange.Preset, model string) xchange.Block {
	t.Helper()
	for _, n := range p.Graph.Nodes {
		if n.Block != nil && n.Block.Model == model {
			return *n.Block
		}
	}
	t.Fatalf("block %q not in the decoded preset (%v)", model, blockModels(p))
	return xchange.Block{}
}

func blockModels(p xchange.Preset) []string {
	var out []string
	for _, n := range p.Graph.Nodes {
		if n.Block != nil {
			out = append(out, n.Block.Model)
		}
	}
	return out
}

func paramNamed(t *testing.T, b xchange.Block, canonical string) xchange.Param {
	t.Helper()
	for _, p := range b.Params {
		if p.Canonical == canonical {
			return p
		}
	}
	t.Fatalf("block %q has no %q knob", b.Model, canonical)
	return xchange.Param{}
}
