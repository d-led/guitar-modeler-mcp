package thr

import (
	"testing"

	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

func TestDecodeWalksTheFixedChainInPlaybackOrder(t *testing.T) {
	// given a THR preset with every block switched on
	d := device.Default()
	spec := device.NewSpec()
	spec.Name = "THR Tone"
	spec.Amp = d.Amps[0].Name
	spec.Cab = d.Cabs[0].Name
	spec.NoiseGate = true
	spec.Compressor = true
	spec.Mod = d.Modulation[0].Name
	spec.Echo = d.Echo[0].Name
	spec.Reverb = d.Reverb[0].Name
	spec.EchoParams.Time = 350
	spec.AmpParams.Gain = 70

	// when it is decoded
	preset, err := Decode(spec)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then the blocks play gate → comp → amp → cab → mod → echo → reverb
	want := []string{"Noise Gate", "Compressor", spec.Amp, spec.Cab, spec.Mod, spec.Echo, spec.Reverb}
	if got := models(preset); !equal(got, want) {
		t.Fatalf("models = %v, want %v", got, want)
	}

	// and the times are milliseconds while the knobs are percents
	echo := blockNamed(t, preset, spec.Echo)
	if got := paramNamed(t, echo, "time"); got.Unit != xchange.UnitMillisecond || got.Value != 350 {
		t.Fatalf("echo time = %g %s, want 350 ms", got.Value, got.Unit)
	}
	amp := blockNamed(t, preset, spec.Amp)
	if got := paramNamed(t, amp, "gain"); got.Unit != xchange.UnitPercent || got.Value != 70 {
		t.Fatalf("amp gain = %g %s, want the 70 percent", got.Value, got.Unit)
	}
}

func TestDecodeOmitsBlocksThatAreOff(t *testing.T) {
	// given only the amp and cab
	d := device.Default()
	spec := device.NewSpec()
	spec.Name = "Dry"
	spec.Amp = d.Amps[0].Name
	spec.Cab = d.Cabs[0].Name

	preset, err := Decode(spec)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}

	// then no effect block is invented
	if got := models(preset); !equal(got, []string{spec.Amp, spec.Cab}) {
		t.Fatalf("models = %v, want only the amp and cab", got)
	}
}

func models(p xchange.Preset) []string {
	var out []string
	for _, n := range p.Graph.Nodes {
		if n.Kind == xchange.KindBlock && n.Block != nil {
			out = append(out, n.Block.Model)
		}
	}
	return out
}

func blockNamed(t *testing.T, p xchange.Preset, model string) xchange.Block {
	t.Helper()
	for _, n := range p.Graph.Nodes {
		if n.Block != nil && n.Block.Model == model {
			return *n.Block
		}
	}
	t.Fatalf("block %q is not in the decoded preset", model)
	return xchange.Block{}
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

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
