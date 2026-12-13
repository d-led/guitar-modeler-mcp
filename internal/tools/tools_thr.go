package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/thr"
)

func thrKnobProps() map[string]any {
	return map[string]any{
		"gain":            numberSchema("Optional amp gain (0-100)."),
		"master":          numberSchema("Optional amp master volume (0-100)."),
		"bass":            numberSchema("Optional amp bass (0-100)."),
		"mid":             numberSchema("Optional amp middle (0-100)."),
		"treble":          numberSchema("Optional amp treble (0-100)."),
		"guitar_vol":      numberSchema("Optional global guitar input volume (0-100)."),
		"audio_vol":       numberSchema("Optional global audio output volume (0-100)."),
		"comp_sustain":    numberSchema("Optional compressor sustain (0-100)."),
		"comp_level":      numberSchema("Optional compressor level (0-100)."),
		"gate_threshold":  numberSchema("Optional noise gate threshold (0-100)."),
		"gate_decay":      numberSchema("Optional noise gate decay (0-100)."),
		"mod_speed":       numberSchema("Optional EFFECT speed (0-100)."),
		"mod_depth":       numberSchema("Optional EFFECT depth (0-100)."),
		"mod_predelay":    numberSchema("Optional EFFECT pre-delay in milliseconds."),
		"mod_feedback":    numberSchema("Optional EFFECT feedback (0-100)."),
		"mod_mix":         numberSchema("Optional EFFECT mix (0-100)."),
		"echo_time":       numberSchema("Optional ECHO time in milliseconds."),
		"echo_feedback":   numberSchema("Optional ECHO feedback (0-100)."),
		"echo_bass":       numberSchema("Optional ECHO bass (0-100)."),
		"echo_treble":     numberSchema("Optional ECHO treble (0-100)."),
		"echo_mix":        numberSchema("Optional ECHO mix (0-100)."),
		"reverb_decay":    numberSchema("Optional REVERB length (0-100): the spring's Time knob, or Decay on Hall/Plate/Room."),
		"reverb_predelay": numberSchema("Optional REVERB pre-delay in milliseconds (Hall, Plate and Room only)."),
		"reverb_tone":     numberSchema("Optional REVERB tone (0-100)."),
		"reverb_mix":      numberSchema("Optional REVERB mix (0-100). No THR reverb has a Level: the wet amount is Mix."),
	}
}

func thrModelName(args map[string]any) string {
	if name := argString(args, "model"); name != "" {
		return name
	}
	return "thr"
}

func thrModel(args map[string]any) (thr.Device, error) {
	d, ok := thr.ModelByName(thrModelName(args))
	if !ok {
		return thr.Device{}, fmt.Errorf("unknown THR model %q; see device_list", thrModelName(args))
	}
	return d, nil
}

func (r *Registrar) thrListAmps(args map[string]any) (string, error) {
	d, err := thrModel(args)
	if err != nil {
		return "", err
	}
	return marshal(filterThrAmps(d.Amps, argString(args, "query")))
}

func (r *Registrar) thrListFX(args map[string]any) (string, error) {
	d, err := thrModel(args)
	if err != nil {
		return "", err
	}
	query := argString(args, "query")
	return marshal(map[string]any{
		"modulation": filterThrItems(d.Modulation, query),
		"echo":       filterThrItems(d.Echo, query),
		"reverb":     filterThrItems(d.Reverb, query),
		"cabs":       filterThrItems(d.Cabs, query),
	})
}

func (r *Registrar) thrSetupCard(args map[string]any) (string, error) {
	d, err := thrModel(args)
	if err != nil {
		return "", err
	}
	spec := thr.NewSpec()
	spec.Name = argString(args, "name")
	spec.Amp = argString(args, "amp")
	spec.Cab = argString(args, "cab")
	spec.Mod = argString(args, "mod")
	spec.Echo = argString(args, "echo")
	spec.Reverb = argString(args, "reverb")
	spec.Compressor = argBool(args, "compressor", false)
	spec.NoiseGate = argBool(args, "noise_gate", false)
	spec.AmpParams.Gain = argInt(args, "gain", thr.Unset)
	spec.AmpParams.Master = argInt(args, "master", thr.Unset)
	spec.AmpParams.Bass = argInt(args, "bass", thr.Unset)
	spec.AmpParams.Mid = argInt(args, "mid", thr.Unset)
	spec.AmpParams.Treble = argInt(args, "treble", thr.Unset)
	spec.ModParams.Speed = argInt(args, "mod_speed", thr.Unset)
	spec.ModParams.Depth = argInt(args, "mod_depth", thr.Unset)
	spec.ModParams.PreDelay = argInt(args, "mod_predelay", thr.Unset)
	spec.ModParams.Feedback = argInt(args, "mod_feedback", thr.Unset)
	spec.ModParams.Mix = argInt(args, "mod_mix", thr.Unset)
	spec.EchoParams.Time = argInt(args, "echo_time", thr.Unset)
	spec.EchoParams.Feedback = argInt(args, "echo_feedback", thr.Unset)
	spec.EchoParams.Bass = argInt(args, "echo_bass", thr.Unset)
	spec.EchoParams.Treble = argInt(args, "echo_treble", thr.Unset)
	spec.EchoParams.Mix = argInt(args, "echo_mix", thr.Unset)
	spec.ReverbParams.Decay = argInt(args, "reverb_decay", thr.Unset)
	spec.ReverbParams.PreDelay = argInt(args, "reverb_predelay", thr.Unset)
	spec.ReverbParams.Tone = argInt(args, "reverb_tone", thr.Unset)
	spec.ReverbParams.Mix = argInt(args, "reverb_mix", thr.Unset)
	spec.CompParams.Sustain = argInt(args, "comp_sustain", thr.Unset)
	spec.CompParams.Level = argInt(args, "comp_level", thr.Unset)
	spec.GateParams.Threshold = argInt(args, "gate_threshold", thr.Unset)
	spec.GateParams.Decay = argInt(args, "gate_decay", thr.Unset)
	spec.Levels.Guitar = argInt(args, "guitar_vol", thr.Unset)
	spec.Levels.Audio = argInt(args, "audio_vol", thr.Unset)
	spec.Note = argString(args, "note")

	resolved, err := d.Resolve(spec)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(resolved.Name) == "" {
		resolved.Name = "New Patch"
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = "."
	}
	path := filepath.Join(outDir, sanitizeFileBase(resolved.Name)+"."+d.Name+".html")
	if err := fileutil.WriteFile(path, []byte(d.SetupCardHTML(resolved))); err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Wrote %s setup card to %s", d.Display, path)

	if d.FileExchange {
		presetPath := filepath.Join(outDir, sanitizeFileBase(resolved.Name)+d.FileExt)
		if err := fileutil.WriteFile(presetPath, thr.MarshalThrl6p(resolved)); err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\nWrote %s preset to %s", d.Display, presetPath)
	}
	for _, caveat := range d.Caveats(resolved) {
		fmt.Fprintf(&b, "\nNote: %s", caveat)
	}
	return b.String(), nil
}

func (r *Registrar) thrReadPreset(args map[string]any) (string, error) {
	path := argString(args, "preset_file")
	if path == "" {
		return "", fmt.Errorf("preset_file is required")
	}
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return "", err
	}
	s, err := thr.UnmarshalThrl6p(data)
	if err != nil {
		return "", err
	}
	return marshal(map[string]any{
		"name":       s.Name,
		"amp":        s.Amp,
		"cab":        s.Cab,
		"mod":        s.Mod,
		"echo":       s.Echo,
		"reverb":     s.Reverb,
		"compressor": s.Compressor,
		"noise_gate": s.NoiseGate,
		// level says where the preset's loudness sits: the .thrl6p has no
		// output level, so Drive, Master and the compressor's Level are all
		// there is, and a preset at their ceiling has nothing left to give.
		"level": thr.LevelBudgetOf(s),
		// parameters is the same preset in the writer's own argument names, so a
		// preset that was read can be handed straight back to thr_setup_card.
		"parameters": thrWriteArgs(s),
		"knobs": map[string]any{
			"amp":        s.AmpParams,
			"mod":        s.ModParams,
			"echo":       s.EchoParams,
			"reverb":     s.ReverbParams,
			"compressor": s.CompParams,
			"gate":       s.GateParams,
		},
	})
}

// thrWriteArgs spells a decoded preset the way thr_setup_card takes it back.
func thrWriteArgs(s thr.Spec) map[string]any {
	return map[string]any{
		"name":            s.Name,
		"amp":             s.Amp,
		"cab":             s.Cab,
		"mod":             s.Mod,
		"echo":            s.Echo,
		"reverb":          s.Reverb,
		"compressor":      s.Compressor,
		"noise_gate":      s.NoiseGate,
		"gain":            s.AmpParams.Gain,
		"master":          s.AmpParams.Master,
		"bass":            s.AmpParams.Bass,
		"mid":             s.AmpParams.Mid,
		"treble":          s.AmpParams.Treble,
		"mod_speed":       s.ModParams.Speed,
		"mod_depth":       s.ModParams.Depth,
		"mod_predelay":    s.ModParams.PreDelay,
		"mod_feedback":    s.ModParams.Feedback,
		"mod_mix":         s.ModParams.Mix,
		"echo_time":       s.EchoParams.Time,
		"echo_feedback":   s.EchoParams.Feedback,
		"echo_bass":       s.EchoParams.Bass,
		"echo_treble":     s.EchoParams.Treble,
		"echo_mix":        s.EchoParams.Mix,
		"reverb_decay":    s.ReverbParams.Decay,
		"reverb_predelay": s.ReverbParams.PreDelay,
		"reverb_tone":     s.ReverbParams.Tone,
		"reverb_mix":      s.ReverbParams.Mix,
		"comp_sustain":    s.CompParams.Sustain,
		"comp_level":      s.CompParams.Level,
		"gate_threshold":  s.GateParams.Threshold,
		"gate_decay":      s.GateParams.Decay,
	}
}

func filterThrAmps(cells []thr.AmpCell, query string) []thr.AmpCell {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]thr.AmpCell, 0, len(cells))
	for _, c := range cells {
		if q != "" && !strings.Contains(strings.ToLower(c.Name+" "+c.Type+" "+c.Mode+" "+c.InspiredBy+" "+c.Description), q) {
			continue
		}
		out = append(out, c)
	}
	return out
}

func filterThrItems(items []thr.Item, query string) []thr.Item {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]thr.Item, 0, len(items))
	for _, it := range items {
		if q != "" && !strings.Contains(strings.ToLower(it.Name+" "+it.InspiredBy), q) {
			continue
		}
		out = append(out, it)
	}
	return out
}

func (r *Registrar) registerThrTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "thr_catalog_list_amps",
		Description: "List a Yamaha THR model's amp-selector positions (type x mode) with Yamaha's official description and the community-inferred real amplifier.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("THR model: thr (THR-II, default), thr10, thr10c or thr10x."),
			"query": stringSchema("Optional case-insensitive filter over name, type, mode, description or inspired_by."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.thrListAmps(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "thr_catalog_list_fx",
		Description: "List a Yamaha THR model's effects and cabinets: the EFFECT knob (chorus/flanger/phaser/tremolo), the ECHO delay types, the REVERB types, and the THR-II cabinet list.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("THR model (default: thr)."),
			"query": stringSchema("Optional case-insensitive filter."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.thrListFX(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "thr_setup_card",
		Description: "Write a printable HTML setup card for a Yamaha THR tone, and for the THR-II also a .thrl6p preset file (the JSON format THR Remote imports). The legacy THR10/THR10C/THR10X have no preset file format, so the card is their only output. Take the amp knob values from analyze_audio with suggest: the THR has no presence and no mid-frequency control, so those suggestions are dropped rather than invented. The .thrl6p carries no output level: a THR tone's loudness is the amp's Drive and Master plus the compressor's Level, so derive those for the THR instead of copying another device's gain values, or the ported tone stays quiet (the app compressor is Dyna-Comp style — Sustain down, Level up). The result lists every caveat that applies to the tone (FLAT/FRFR, a modelling amp with no cabinet, the absent output level, a level-eating compressor, a starved Drive).",
		InputSchema: objectSchema(mergeMaps(map[string]any{
			"name":       stringSchema("Patch name."),
			"note":       noteSchema(),
			"model":      stringSchema("THR model: thr (default), thr10, thr10c or thr10x."),
			"amp":        stringSchema("Amp: CLEAN/CRUNCH/LEAD/HI GAIN/SPECIAL/BASS/ACOUSTIC/FLAT, optionally with CLASSIC/BOUTIQUE/MODERN (e.g. \"CLEAN BOUTIQUE\" or \"Twin Reverb\"). A bass tone uses the BASS group (BASS CLASSIC/BOUTIQUE/MODERN) — FLAT is an FRFR bypass (no amp or speaker modelling), not a bass amp."),
			"cab":        stringSchema("Optional cabinet, e.g. \"Brown 4x12\" or \"American 1x12\" (THR-II only)."),
			"mod":        stringSchema("Optional EFFECT knob: CHORUS, FLANGER, PHASER or TREMOLO."),
			"echo":       stringSchema("Optional ECHO type: Tape or Digital Delay."),
			"reverb":     stringSchema("Optional REVERB type: Plate, Hall, Spring or Room."),
			"compressor": map[string]any{"type": "boolean", "description": "Optional app-only compressor on/off."},
			"noise_gate": map[string]any{"type": "boolean", "description": "Optional app-only noise gate on/off."},
			"output_dir": stringSchema("Directory to write the HTML card (and the .thrl6p file) into (default: current directory)."),
		}, thrKnobProps())),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.thrSetupCard(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "thr_read_preset",
		Description: "Decode a Yamaha THR-II .thrl6p preset file into its amp, cabinet, effect selections and knob values, so an existing preset can be analyzed or fixed. Its `parameters` object is the same preset spelled in thr_setup_card's own argument names: hand it back unchanged (plus name and output_dir) and the preset is rewritten as it was.",
		InputSchema: objectSchema(map[string]any{
			"preset_file": stringSchema("Path to the .thrl6p file."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.thrReadPreset(args)
		},
	})
}
