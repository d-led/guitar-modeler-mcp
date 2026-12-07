package tools

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/waza"
)

func wazaPatchProps() map[string]any {
	return map[string]any{
		"amp":                stringSchema("Amp type: CLEAN, CRUNCH, LEAD, BROWN or FLAT (or a description, e.g. \"Twin Reverb\")."),
		"amp_gain":           numberSchema("Optional amp gain (0-100)."),
		"amp_volume":         numberSchema("Optional amp volume (0-100)."),
		"amp_bass":           numberSchema("Optional amp bass (0-100)."),
		"amp_middle":         numberSchema("Optional amp middle (0-100)."),
		"amp_treble":         numberSchema("Optional amp treble (0-100)."),
		"amp_presence":       numberSchema("Optional amp presence (0-100)."),
		"booster":            stringSchema("Optional BOOSTER effect, e.g. \"T-SCREAM\" or \"TS-808\"."),
		"booster_on":         boolSchema("Optional booster on/off (default: on when a booster is set). Set false to keep the booster assigned but bypassed."),
		"booster_drive":      numberSchema("Optional booster drive (0-120)."),
		"booster_bottom":     numberSchema("Optional booster bottom (-50..+50)."),
		"booster_tone":       numberSchema("Optional booster tone (0-100, 50 = neutral)."),
		"booster_solo":       boolSchema("Optional booster solo switch (true/false)."),
		"booster_solo_level": numberSchema("Optional booster solo level (0-100)."),
		"booster_level":      numberSchema("Optional booster level (0-100)."),
		"booster_direct_mix": numberSchema("Optional booster direct mix (0-100)."),
		"mod":                stringSchema("Optional MOD effect, e.g. \"CHORUS\"."),
		"mod_on":             boolSchema("Optional MOD on/off (default: on when a MOD is set). Set false to keep it assigned but bypassed."),
		"mod_params": objectSchema(map[string]any{
			"rate":         numberSchema("e.g. 35"),
			"depth":        numberSchema("e.g. 60"),
			"effect_level": numberSchema("e.g. 50"),
			"direct_mix":   numberSchema("e.g. 50"),
		}),
		"fx":                stringSchema("Optional FX effect (same list as MOD)."),
		"fx_on":             boolSchema("Optional FX on/off (default: on when an FX is set). Set false to keep it assigned but bypassed."),
		"fx_params":         objectSchema(map[string]any{}),
		"delay":             stringSchema("Optional DELAY effect, e.g. \"TAPE ECHO\"."),
		"delay_on":          boolSchema("Optional DELAY on/off (default: on when a delay is set). Set false to keep it assigned but bypassed."),
		"delay_time":        numberSchema("Optional delay time in milliseconds. The reader reports it as delay_time_ms; either name is accepted."),
		"delay_feedback":    numberSchema("Optional delay feedback (0-100)."),
		"delay_high_cut":    numberSchema("Optional delay high cut (0-14)."),
		"delay_level":       numberSchema("Optional delay wet level (0-120; 100 = unity)."),
		"delay_direct_mix":  numberSchema("Optional delay DRY-signal level (0-100; 50 = noon = dry unity, not 100). To level-match the repeats with the dry signal, use delay_level 100 + delay_direct_mix 50."),
		"reverb":            stringSchema("Optional REVERB effect, e.g. \"HALL REVERB\"."),
		"reverb_on":         boolSchema("Optional REVERB on/off (default: on when a reverb is set). Set false to keep it assigned but bypassed."),
		"reverb_time":       numberSchema("Optional reverb time in seconds (0.1-10.0). The reader reports it as reverb_time_s; either name is accepted."),
		"reverb_pre_delay":  numberSchema("Optional reverb pre-delay in milliseconds (0-500). The reader reports it as reverb_pre_delay_ms; either name is accepted."),
		"reverb_level":      numberSchema("Optional reverb wet level (0-100)."),
		"reverb_direct_mix": numberSchema("Optional reverb DRY-signal level (0-100; 50 = noon = dry unity, not 100)."),
		"cabinet_resonance": stringSchema("Optional: VINTAGE, MODERN or DEEP."),
		"ambience":          stringSchema("Optional: STUDIO or STAGE."),
		"ambience_level":    numberSchema("Optional ambience level (0-100)."),
		"position":          stringSchema("Optional: SURROUND, STATIC or STAGE."),
		"guitar_position":   numberSchema("Optional guitar position in degrees (-180..+180, SURROUND only)."),
		"mode":              stringSchema("Optional: DELAY, DLY+REV or REVERB."),
		"ns_on":             boolSchema("Optional noise suppressor switch (true = on, false = off)."),
		"ns_threshold":      numberSchema("Optional noise suppressor threshold (0-100)."),
		"ns_release":        numberSchema("Optional noise suppressor release (0-100)."),
	}
}

func wazaToneProps() map[string]any {
	return mergeMaps(
		map[string]any{"name": stringSchema("Patch name.")},
		wazaPatchProps(),
		map[string]any{"output_dir": stringSchema("Directory to write the output into (default: current directory).")},
	)
}

func wazaCardProps() map[string]any {
	props := wazaToneProps()
	props["note"] = noteSchema()
	props["airstep_mode"] = numberSchema("Optional AIRSTEP BW mode (1-4) whose footswitch mapping is printed on the card.")
	return props
}

func (r *Registrar) wazaListAmps() (string, error) {
	d := waza.Default()
	return marshal(filterWazaItems(d.Amps, ""))
}

func (r *Registrar) wazaListFX(args map[string]any) (string, error) {
	d := waza.Default()
	query := argString(args, "query")
	return marshal(map[string]any{
		"booster": filterWazaItems(d.Boosters, query),
		"mod_fx":  filterWazaItems(d.ModFX, query),
		"delay":   filterWazaItems(d.Delays, query),
		"reverb":  filterWazaItems(d.Reverbs, query),
	})
}

func (r *Registrar) wazaListModes() (string, error) {
	return marshal(waza.DefaultAirStep())
}

func (r *Registrar) wazaSetupCard(args map[string]any) (string, error) {
	spec, err := r.wazaSpec(args)
	if err != nil {
		return "", err
	}
	spec.Note = argString(args, "note")
	if strings.TrimSpace(spec.Name) == "" {
		spec.Name = "New Patch"
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = "."
	}
	d := waza.Default()

	var card string
	if n := int(argFloat(args, "airstep_mode")); n > 0 {
		mode, ok := waza.DefaultAirStep().Mode(n)
		if !ok {
			return "", fmt.Errorf("unknown AIRSTEP BW mode %d (valid: 1-4)", n)
		}
		card = d.SetupCardHTMLWithAirStep(spec, mode)
	} else {
		card = d.SetupCardHTML(spec)
	}

	path := filepath.Join(outDir, sanitizeFileBase(spec.Name)+"."+d.Name+".html")
	if err := fileutil.WriteFile(path, []byte(card)); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote Waza Air setup card to %s", path), nil
}

func (r *Registrar) wazaWriteTSL(args map[string]any) (string, error) {
	tmpl, err := waza.TemplatePatch()
	if err != nil {
		return "", err
	}
	patches, err := r.wazaPatches(tmpl, args)
	if err != nil {
		return "", err
	}

	name := strings.TrimSpace(argString(args, "name"))
	if name == "" {
		name = patches[0].Name
	}
	if name == "" {
		name = "New Patch"
	}

	backup := waza.NewBackup(name)
	backup.SetPatches(patches)

	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = "."
	}
	path := filepath.Join(outDir, sanitizeFileBase(name)+".tsl")
	if err := waza.WriteTSLFile(path, backup); err != nil {
		return "", err
	}

	// Return the decoded patches inline so the caller can verify the written
	// tone without a follow-up waza_read_tsl round trip.
	decoded := make([]map[string]any, 0, len(patches))
	for _, p := range backup.Patches() {
		decoded = append(decoded, wazaPatchJSON(p))
	}
	summary, err := marshal(map[string]any{"file": path, "patches": decoded})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote Waza Air backup (%d patch(es)) to %s\n%s", len(patches), path, summary), nil
}

func (r *Registrar) wazaPatches(tmpl waza.Patch, args map[string]any) ([]waza.Patch, error) {
	if _, multi := args["patches"]; !multi {
		spec, err := r.wazaSpec(args)
		if err != nil {
			return nil, err
		}
		return []waza.Patch{wazaPatch(tmpl, spec)}, nil
	}

	var patches []waza.Patch
	for i, pm := range argObjects(args, "patches") {
		spec, err := r.wazaSpec(pm)
		if err != nil {
			return nil, fmt.Errorf("patches[%d]: %w", i, err)
		}
		patches = append(patches, wazaPatch(tmpl, spec))
	}
	if len(patches) == 0 {
		return nil, fmt.Errorf("patches must contain at least one patch")
	}
	return patches, nil
}

func wazaPatch(tmpl waza.Patch, spec waza.Spec) waza.Patch {
	return waza.ApplySpec(tmpl, spec)
}

func (r *Registrar) wazaReadTSL(args map[string]any) (string, error) {
	path := argString(args, "input_file")
	if path == "" {
		return "", fmt.Errorf("input_file is required")
	}
	b, err := waza.ReadTSLFile(path)
	if err != nil {
		return "", err
	}
	decoded := make([]map[string]any, 0, len(b.Patches()))
	for _, p := range b.Patches() {
		decoded = append(decoded, wazaPatchJSON(p))
	}
	return marshal(map[string]any{
		"name":       b.Name,
		"device":     b.Device,
		"format_rev": b.FormatRev,
		"patches":    decoded,
	})
}

func wazaPatchJSON(p waza.Patch) map[string]any {
	params := p.ReadParams()
	return map[string]any{
		"name":                p.Name,
		"amp":                 params.AmpType,
		"gain":                params.AmpGain,
		"volume":              params.AmpVolume,
		"bass":                params.AmpBass,
		"middle":              params.AmpMiddle,
		"treble":              params.AmpTreble,
		"presence":            params.AmpPresence,
		"booster":             params.BoosterType,
		"booster_on":          params.BoosterOn != nil && *params.BoosterOn,
		"booster_drive":       params.BoosterDrive,
		"booster_bottom":      params.BoosterBottom,
		"booster_tone":        params.BoosterTone,
		"booster_solo":        params.BoosterSolo,
		"booster_solo_level":  params.BoosterSoloLevel,
		"booster_level":       params.BoosterLevel,
		"booster_direct_mix":  params.BoosterDirectMix,
		"mod":                 params.ModType,
		"mod_on":              params.ModOn != nil && *params.ModOn,
		"mod_params":          params.ModParams,
		"fx":                  params.FXType,
		"fx_on":               params.FXOn != nil && *params.FXOn,
		"fx_params":           params.FXParams,
		"delay":               params.DelayType,
		"delay_on":            params.DelayOn != nil && *params.DelayOn,
		"delay_time_ms":       params.DelayTime,
		"delay_feedback":      params.DelayFeedback,
		"delay_high_cut":      params.DelayHighCut,
		"delay_level":         params.DelayLevel,
		"delay_direct_mix":    params.DelayDirectMix,
		"reverb":              params.ReverbType,
		"reverb_on":           params.ReverbOn != nil && *params.ReverbOn,
		"reverb_time_s":       params.ReverbTime,
		"reverb_pre_delay_ms": params.ReverbPreDelay,
		"reverb_level":        params.ReverbLevel,
		"reverb_direct_mix":   params.ReverbDirectMix,
		"position":            params.Position,
		"guitar_position":     params.GuitarPosition,
		"ambience":            params.Ambience,
		"ambience_level":      params.AmbienceLevel,
		"mode":                params.Mode,
		"ns_on":               params.NSOn != nil && *params.NSOn,
		"ns_threshold":        params.NSThreshold,
		"ns_release":          params.NSRelease,
	}
}

func (r *Registrar) wazaSpec(args map[string]any) (waza.Spec, error) {
	d := waza.Default()
	return d.Resolve(waza.Spec{
		Name:             argString(args, "name"),
		Amp:              argString(args, "amp"),
		Booster:          argString(args, "booster"),
		BoosterOn:        argBoolPtr(args, "booster_on"),
		Mod:              argString(args, "mod"),
		ModOn:            argBoolPtr(args, "mod_on"),
		FX:               argString(args, "fx"),
		FXOn:             argBoolPtr(args, "fx_on"),
		Delay:            argString(args, "delay"),
		DelayOn:          argBoolPtr(args, "delay_on"),
		Reverb:           argString(args, "reverb"),
		ReverbOn:         argBoolPtr(args, "reverb_on"),
		CabResonance:     argString(args, "cabinet_resonance"),
		Ambience:         argString(args, "ambience"),
		Position:         argString(args, "position"),
		Mode:             argString(args, "mode"),
		Gain:             int(argFloat(args, "amp_gain")),
		Volume:           int(argFloat(args, "amp_volume")),
		Bass:             int(argFloat(args, "amp_bass")),
		Middle:           int(argFloat(args, "amp_middle")),
		Treble:           int(argFloat(args, "amp_treble")),
		Presence:         int(argFloat(args, "amp_presence")),
		BoosterDrive:     int(argFloat(args, "booster_drive")),
		BoosterBottom:    int(argFloat(args, "booster_bottom")),
		BoosterTone:      int(argFloat(args, "booster_tone")),
		BoosterSolo:      argBool(args, "booster_solo", false),
		BoosterSoloLevel: int(argFloat(args, "booster_solo_level")),
		BoosterLevel:     int(argFloat(args, "booster_level")),
		BoosterDirectMix: int(argFloat(args, "booster_direct_mix")),
		ModParams:        argFloatMap(args, "mod_params"),
		FXParams:         argFloatMap(args, "fx_params"),
		DelayTime:        int(argFloatFirst(args, "delay_time", "delay_time_ms")),
		DelayFeedback:    int(argFloat(args, "delay_feedback")),
		DelayHighCut:     int(argFloat(args, "delay_high_cut")),
		DelayLevel:       int(argFloat(args, "delay_level")),
		DelayDirectMix:   int(argFloat(args, "delay_direct_mix")),
		ReverbTime:       argFloatFirst(args, "reverb_time", "reverb_time_s"),
		ReverbPreDelay:   int(argFloatFirst(args, "reverb_pre_delay", "reverb_pre_delay_ms")),
		ReverbLevel:      int(argFloat(args, "reverb_level")),
		ReverbDirectMix:  int(argFloat(args, "reverb_direct_mix")),
		GuitarPosition:   int(argFloat(args, "guitar_position")),
		AmbienceLevel:    int(argFloat(args, "ambience_level")),
		NSOn:             argBoolPtr(args, "ns_on"),
		NSThreshold:      int(argFloat(args, "ns_threshold")),
		NSRelease:        int(argFloat(args, "ns_release")),
	})
}

func filterWazaItems(items []waza.Item, query string) []catalogItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]catalogItem, 0, len(items))
	for i, it := range items {
		if q != "" && !strings.Contains(strings.ToLower(it.Name+" "+it.InspiredBy), q) {
			continue
		}
		out = append(out, catalogItem{Index: i, Name: it.Name, InspiredBy: it.InspiredBy})
	}
	return out
}

func (r *Registrar) registerWazaTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "waza_catalog_list_amps",
		Description: "List the five amp types of the Boss Waza Air, with the real hardware each emulates. FLAT is the neutral full-range amp optimised for guitar and acoustic — for bass, add low-end EQ via the booster.",
		InputSchema: objectSchema(map[string]any{}),
		Handler: func(_ context.Context, _ map[string]any) (string, error) {
			return r.wazaListAmps()
		},
	})
	s.Register(mcp.Tool{
		Name:        "waza_catalog_list_fx",
		Description: "List the Boss Waza Air effects (booster, mod/fx, delay, reverb) with the real hardware each emulates.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Optional case-insensitive filter over name or inspired_by.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.wazaListFX(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "waza_catalog_list_modes",
		Description: "List the four XSONIC AIRSTEP BW footswitch modes for the Boss Waza Air: which footswitch toggles which effect or channel in each mode.",
		InputSchema: objectSchema(map[string]any{}),
		Handler: func(_ context.Context, _ map[string]any) (string, error) {
			return r.wazaListModes()
		},
	})
	s.Register(mcp.Tool{
		Name:        "waza_setup_card",
		Description: "Write a printable HTML setup card for a Boss Waza Air tone, optionally including the AIRSTEP BW footswitch mapping (airstep_mode 1-4).",
		InputSchema: objectSchema(wazaCardProps()),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.wazaSetupCard(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "waza_write_tsl",
		Description: "Write a BOSS TONE STUDIO backup (.tsl) for the Boss Waza Air. Starts from a neutral CLEAN template and applies the chosen amp/effect types and knob values; unspecified effects stay off. Pass a `patches` array to pack several named patches into one backup.",
		InputSchema: objectSchema(mergeMaps(map[string]any{
			"name":       stringSchema("Backup name (becomes the .tsl file name)."),
			"output_dir": stringSchema("Directory to write the .tsl into (default: current directory)."),
			"patches": arraySchema("Optional list of patches (each with `name` plus the tone fields below); when given, all are written into this one backup instead of a single top-level patch.",
				objectSchema(mergeMaps(map[string]any{"name": stringSchema("Patch name (up to 16 characters).")}, wazaPatchProps()))),
		}, wazaPatchProps())),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.wazaWriteTSL(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "waza_read_tsl",
		Description: "Read a Boss Waza Air .tsl backup and report its name, device and each patch's decoded amp/effect parameters.",
		InputSchema: objectSchema(map[string]any{
			"input_file": stringSchema("Path to the .tsl backup."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.wazaReadTSL(args)
		},
	})
}
