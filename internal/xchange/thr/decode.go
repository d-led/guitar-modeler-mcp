// Package thr decodes a Yamaha THR preset into the neutral preset.
//
// The THR's chain is fixed: a gate and a compressor ahead of the amp, then the
// modulation, echo and reverb blocks after it. The decode walks that physical
// order and includes only the blocks the preset has switched on.
package thr

import (
	"fmt"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	device "github.com/d-led/guitar-modeler-mcp/internal/thr"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// Device is the source identifier a decoded preset carries.
const Device = "thr"

// Decode turns a THR preset into the neutral preset.
func Decode(spec device.Spec) (xchange.Preset, error) {
	preset := xchange.Preset{Version: xchange.CurrentVersion, Name: spec.Name, Source: Device,
		TempoBPM: float64(spec.Tempo), Graph: graphOf(spec)}
	if err := preset.Validate(); err != nil {
		return xchange.Preset{}, fmt.Errorf("decode %q: %w", spec.Name, err)
	}
	return preset, nil
}

func graphOf(spec device.Spec) xchange.Graph {
	c, last := xchange.NewChain()
	if spec.NoiseGate {
		last = c.Block(last, gateBlock(spec.GateParams))
	}
	if spec.Compressor {
		last = c.Block(last, compBlock(spec.CompParams))
	}
	if spec.Amp != "" {
		last = c.Block(last, ampBlock(spec))
	}
	if spec.Cab != "" {
		last = c.Block(last, xchange.Block{Model: spec.Cab, Role: xchange.RoleCab, Enabled: true})
	}
	last = c.Effect(last, spec.Mod, true, effectParams(spec.Mod, spec.ModParams))
	last = c.Effect(last, spec.Echo, true, effectParams(spec.Echo, spec.EchoParams))
	last = c.Effect(last, spec.Reverb, true, effectParams(spec.Reverb, spec.ReverbParams))
	return c.Graph(last)
}

func ampBlock(spec device.Spec) xchange.Block {
	role := xchange.RoleAmp
	if isBassCell(spec.Amp) {
		role = xchange.RoleBassAmp
	}
	// The amp's own catalog entry says which hardware it models. It is what the
	// neutral form can be paired on, so a preset read here can be planned onto
	// another device by the amp it stands for rather than by its name.
	basedOn := ""
	if cell, ok := device.Default().Cell(spec.Amp); ok {
		basedOn = cell.InspiredBy
	}
	return xchange.Block{
		Model: spec.Amp, BasedOn: basedOn, Role: role, Enabled: true,
		Params: []xchange.Param{
			percent("Gain", spec.AmpParams.Gain),
			percent("Master", spec.AmpParams.Master),
			percent("Bass", spec.AmpParams.Bass),
			percent("Mid", spec.AmpParams.Mid),
			percent("Treble", spec.AmpParams.Treble),
		},
	}
}

func compBlock(p device.CompressorParams) xchange.Block {
	return xchange.Block{
		Model: "Compressor", Role: xchange.RoleFX, Enabled: true,
		Params: []xchange.Param{percent("Sustain", p.Sustain), percent("Level", p.Level)},
	}
}

func gateBlock(p device.GateParams) xchange.Block {
	return xchange.Block{
		Model: "Noise Gate", Role: xchange.RoleFX, Enabled: true,
		Params: []xchange.Param{percent("Threshold", p.Threshold), percent("Decay", p.Decay)},
	}
}

// effectParams lists a model's own knobs with the values it was given, in THR
// Remote's order. The model decides which exist: a Hall carries a Pre-Delay and
// a Spring does not, a flanger has no feedback, and no THR effect has a Level.
func effectParams(model string, v device.Values) []xchange.Param {
	spec, ok := device.ModelKnobs(model)
	if !ok {
		return nil
	}
	out := make([]xchange.Param, 0, len(spec))
	for _, k := range spec {
		if k.Millis {
			out = append(out, millis(irName(k.Canonical), v.ValueOf(k.Canonical)))
			continue
		}
		out = append(out, percent(irName(k.Canonical), v.ValueOf(k.Canonical)))
	}
	return out
}

// irNames are the names each knob has carried in the neutral form, so a preset
// keeps reading the same after the knob table moved to the device.
var irNames = map[string]string{
	"speed":    "Speed",
	"depth":    "Depth",
	"predelay": "PreDelay",
	"feedback": "Feedback",
	"mix":      "Mix",
	"time":     "Time",
	"bass":     "Bass",
	"treble":   "Treble",
	"decay":    "Decay",
	"tone":     "Tone",
}

// irName is the name a knob carries in the neutral form.
func irName(canonical string) string {
	if name, ok := irNames[canonical]; ok {
		return name
	}
	return canonical
}

// isBassCell reports whether the amp selector position belongs to the BASS
// group, whose models are real bass amps.
func isBassCell(name string) bool {
	for _, a := range device.Default().Amps {
		if a.Name == name {
			return a.Type == "BASS"
		}
	}
	return false
}

// percent builds a 0-100 knob, or nothing when the preset left it unset.
func percent(name string, value int) xchange.Param {
	return knob(name, value, xchange.UnitPercent)
}

// millis builds a millisecond knob, or nothing when the preset left it unset.
func millis(name string, value int) xchange.Param {
	return knob(name, value, xchange.UnitMillisecond)
}

func knob(name string, value int, unit xchange.Unit) xchange.Param {
	if value < 0 {
		value = device.Noon
	}
	return xchange.Param{
		Name: name, Canonical: cookbook.Canonical(name), Unit: unit, Value: float64(value),
		Raw: xchange.RawValue{Value: float64(value), Min: 0, Max: 100, Curve: xchange.CurveLinear},
	}
}
