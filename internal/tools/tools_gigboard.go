package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/assets"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/design"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/htmlreport"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/params"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/setlist"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
)

func (r *Registrar) searchCatalog(_ context.Context, args map[string]any) (string, error) {
	query := argString(args, "query")
	if query == "" {
		return "", fmt.Errorf("a \"query\" is required")
	}
	return marshal(r.cat.Search(query, argString(args, "kind")))
}

func (r *Registrar) catalogListFXByCategory(_ context.Context, args map[string]any) (string, error) {
	category := argString(args, "category")
	if category == "" {
		return "", fmt.Errorf("a \"category\" is required; see catalog_list_fx_categories")
	}
	matches := params.FXListingsByCategory(r.cat, category)
	if len(matches) == 0 {
		return "", fmt.Errorf("unknown effect category %q; see catalog_list_fx_categories", category)
	}
	return marshal(matches)
}

func (r *Registrar) catalogListVariants(_ context.Context, args map[string]any) (string, error) {
	typ := argString(args, "type")
	if typ == "" {
		return "", fmt.Errorf("a module \"type\" is required")
	}
	f, ok := r.cat.FXByName(typ)
	if !ok {
		return "", fmt.Errorf("unknown effect type %q", typ)
	}
	out := make([]params.FXListing, 0)
	for _, v := range params.FXListingsByFamily(r.cat, f.Family) {
		if !strings.EqualFold(v.Name, f.Name) {
			out = append(out, v)
		}
	}
	return marshal(out)
}

func (r *Registrar) catalogListBlockPresets(_ context.Context, args map[string]any) (string, error) {
	typ := argString(args, "type")
	if typ == "" {
		return "", fmt.Errorf("a module \"type\" is required")
	}
	if f, ok := r.cat.FXByName(typ); ok {
		typ = f.Name
	}
	presets, err := assets.Presets(strings.ToUpper(typ))
	if err != nil {
		return "", fmt.Errorf("no presets for module %q: %w", typ, err)
	}
	return marshal(presets)
}

func (r *Registrar) catalogListModuleParams(_ context.Context, args map[string]any) (string, error) {
	names := argStrings(args["types"])
	if len(names) > 0 {
		if len(names) == 1 {
			return r.describeModule(names[0])
		}
		return marshal(params.DescribeMany(r.cat, names))
	}
	typ := argString(args, "type")
	if typ == "" {
		return "", fmt.Errorf("a module \"type\" (or \"types\" list) is required")
	}
	return r.describeModule(typ)
}

func (r *Registrar) estimateRigLevel(_ context.Context, args map[string]any) (string, error) {
	path := argString(args, "rig_file")
	if path == "" {
		return "", fmt.Errorf("rig_file is required")
	}
	file, err := readRigFile(path)
	if err != nil {
		return "", err
	}
	est, err := rig.EstimateLevel(file, argFloat(args, "target_db"))
	if err != nil {
		return "", err
	}
	return marshal(est)
}

func (r *Registrar) designRig(args map[string]any) (string, error) {
	req := design.Request{
		Device:       argString(args, "device"),
		Name:         argString(args, "name"),
		Note:         argString(args, "note"),
		Amp:          argString(args, "amp"),
		Cab:          argString(args, "cab"),
		Mic:          argString(args, "mic"),
		AmpParams:    argMap(args, "amp_params"),
		CabParams:    argMap(args, "cab_params"),
		Routing:      rig.Routing(argString(args, "routing")),
		Amp2:         argString(args, "amp2"),
		Cab2:         argString(args, "cab2"),
		Mic2:         argString(args, "mic2"),
		Tempo:        argFloat(args, "tempo"),
		InputGain:    argFloat(args, "input_gain"),
		OutputLevel:  argFloatPtr(args, "output_level"),
		FX:           parseFX(args["fx"]),
		PathAFX:      parseFX(args["path_a_fx"]),
		PathBFX:      parseFX(args["path_b_fx"]),
		Para1Level:   argFloatPtr(args, "para1_level"),
		Para2Level:   argFloatPtr(args, "para2_level"),
		Para1Pan:     argFloatPtr(args, "para1_pan"),
		Para2Pan:     argFloatPtr(args, "para2_pan"),
		ParaDelay:    argFloatPtr(args, "para_delay"),
		Footswitches: parseFootswitches(args["footswitches"]),
		Pedals:       parsePedals(args["pedals"]),
	}
	res, err := r.design.Design(req)
	if err != nil {
		return "", err
	}

	file, err := r.builder.Build(res.Spec)
	if err != nil {
		return "", err
	}
	if stored, truncated := rig.StoredName(res.Spec.Name); truncated {
		res.Notes = append(res.Notes, fmt.Sprintf(
			"preset name %q was truncated to %q — Gigboard names fit %d characters; put the full title in the note field instead",
			res.Spec.Name, stored, rig.NameLimit))
	}

	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = "."
	}
	rigPath, err := file.Write(outDir)
	if err != nil {
		return "", err
	}

	html, err := htmlreport.Render(file, req.Note, r.cat)
	if err != nil {
		return "", err
	}
	htmlPath := filepath.Join(outDir, file.Name()+".gigboard.html")
	if err := fileutil.WriteFile(htmlPath, []byte(html)); err != nil {
		return "", err
	}

	return summarize(file, res.Notes, req.Note, rigPath, htmlPath), nil
}

func (r *Registrar) renderReport(args map[string]any) (string, error) {
	path := argString(args, "rig_file")
	if path == "" {
		return "", fmt.Errorf("rig_file is required")
	}
	file, err := readRigFile(path)
	if err != nil {
		return "", err
	}
	html, err := htmlreport.Render(file, argString(args, "note"), r.cat)
	if err != nil {
		return "", err
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = filepath.Dir(path)
	}
	htmlPath := filepath.Join(outDir, file.Name()+".gigboard.html")
	if err := fileutil.WriteFile(htmlPath, []byte(html)); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote report: %s", fileLink(htmlPath)), nil
}

func (r *Registrar) decodeRig(args map[string]any) (string, error) {
	path := argString(args, "rig_file")
	if path == "" {
		return "", fmt.Errorf("rig_file is required")
	}
	file, err := readRigFile(path)
	if err != nil {
		return "", err
	}
	if argBool(args, "raw", false) {
		raw, err := file.RawContent()
		if err != nil {
			return "", err
		}
		return marshal(raw)
	}
	summary, err := rig.Describe(file)
	if err != nil {
		return "", err
	}
	return marshal(summary)
}

func (r *Registrar) diffRigs(args map[string]any) (string, error) {
	a := argString(args, "rig_file_a")
	b := argString(args, "rig_file_b")
	if a == "" || b == "" {
		return "", fmt.Errorf("rig_file_a and rig_file_b are required")
	}
	fa, err := readRigFile(a)
	if err != nil {
		return "", err
	}
	fb, err := readRigFile(b)
	if err != nil {
		return "", err
	}
	diff, err := rig.DiffRigs(fa, fb)
	if err != nil {
		return "", err
	}
	return marshal(diff)
}

func (r *Registrar) describeModule(typ string) (string, error) {
	spec, err := params.Describe(r.cat, typ)
	if err != nil {
		return "", err
	}
	return marshal(spec)
}

func (r *Registrar) createSetlist(args map[string]any) (string, error) {
	name := argString(args, "name")
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("a setlist name is required")
	}
	paths := argStrings(args["rig_files"])
	if len(paths) == 0 {
		return "", fmt.Errorf("rig_files is required")
	}

	entries := make([]setlist.Entry, 0, len(paths))
	for _, p := range paths {
		file, err := readRigFile(p)
		if err != nil {
			return "", fmt.Errorf("read rig %q: %w", p, err)
		}
		entries = append(entries, setlist.Entry{ID: file.ID, Name: file.Name()})
	}

	sl, err := setlist.New(name, entries)
	if err != nil {
		return "", err
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = filepath.Dir(paths[0])
	}
	path, err := sl.Write(outDir)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Setlist %q written to %s\n", sl.Name(), path)
	for i, e := range entries {
		fmt.Fprintf(&b, "  %d. %s\n", i+1, e.Name)
	}
	return b.String(), nil
}

func readRigFile(path string) (*rig.RigFile, error) {
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the rig to read
	if err != nil {
		return nil, err
	}
	var file rig.RigFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("parse rig file: %w", err)
	}
	return &file, nil
}

func summarize(file *rig.RigFile, notes []string, note, rigPath, htmlPath string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Rig %q written.\n", file.Name())
	if note != "" {
		fmt.Fprintf(&b, "Note: %s\n", note)
	}
	for _, n := range notes {
		fmt.Fprintf(&b, "- %s\n", n)
	}

	// Report the hardware assignments and levels so the caller can confirm the
	// switches and gain staging at a glance.
	if summary, err := rig.Describe(file); err == nil {
		fmt.Fprintf(&b, "Footswitches: %s.\n", rig.FootswitchLine(summary.Footswitches))
		fmt.Fprintf(&b, "Levels: input %+g dB, output %+g dB.\n", summary.InputGain, summary.OutputVolume)
	}

	fmt.Fprintf(&b, "Rig file: %s\n", fileLink(rigPath))
	fmt.Fprintf(&b, "Report:  %s\n", fileLink(htmlPath))
	return b.String()
}

func fileURL(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return "file://" + filepath.ToSlash(abs)
}

func fileLink(path string) string {
	return fmt.Sprintf("[%s](%s)", filepath.Base(path), fileURL(path))
}

func parseFX(raw any) []design.FXBlock {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]design.FXBlock, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		fx := design.FXBlock{
			Type:     argString(m, "type"),
			Enabled:  argBool(m, "enabled", true),
			Colour:   argString(m, "colour"),
			Position: argString(m, "position"),
			Slot:     argIntPtr(m, "slot"),
		}
		if p, ok := m["params"].(map[string]any); ok {
			fx.Params = p
		}
		if fx.Type != "" {
			out = append(out, fx)
		}
	}
	return out
}

func parseFootswitches(raw any) []rig.Footswitch {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]rig.Footswitch, 0, len(arr))
	for _, item := range arr {
		if s, ok := item.(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				out = append(out, rig.Footswitch{Module: s})
			}
			continue
		}
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		sw := rig.Footswitch{
			Module:    argString(m, "module"),
			Operation: argString(m, "operation"),
			Mode:      argString(m, "mode"),
			Label:     argString(m, "label"),
			Scene:     footswitchScene(m),
		}
		if keepFootswitch(sw) {
			out = append(out, sw)
		}
	}
	return out
}

func footswitchScene(m map[string]any) *rig.SceneSnapshot {
	scene, ok := m["scene"].(map[string]any)
	if !ok {
		return nil
	}
	snap := &rig.SceneSnapshot{
		On:  argStrings(scene["on"]),
		Off: argStrings(scene["off"]),
	}
	if len(snap.On) == 0 && len(snap.Off) == 0 {
		return nil
	}
	return snap
}

func keepFootswitch(sw rig.Footswitch) bool {
	return sw.Module != "" || (strings.EqualFold(sw.Mode, "Scene") && sw.Scene != nil)
}

func parsePedals(raw any) []rig.Pedal {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]rig.Pedal, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		p := rig.Pedal{
			Module: argString(m, "module"),
			Param:  argString(m, "param"),
			Min:    argFloat(m, "min"),
			Max:    argFloat(m, "max"),
		}
		if p.Module != "" && p.Param != "" {
			out = append(out, p)
		}
	}
	return out
}

// deviceList is the shared device registry, so the CLI and this tool agree.
func deviceList() []devices.Info {
	return devices.All()
}

func (r *Registrar) renderSetupCard(args map[string]any) (string, error) {
	m, err := mooerModel(args)
	if err != nil {
		return "", err
	}
	path := argString(args, "preset_file")
	if path == "" {
		return "", fmt.Errorf("preset_file is required")
	}
	p, err := mooer.ReadMOFile(m, path)
	if err != nil {
		return "", err
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = filepath.Dir(path)
	}
	cardPath := filepath.Join(outDir, sanitizeFileBase(p.Name)+"."+m.Name+".html")
	if err := fileutil.WriteFile(cardPath, []byte(mooer.SetupCardHTML(m, p, argString(args, "note")))); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote setup card to %s", cardPath), nil
}

func (r *Registrar) registerGigboardTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "get_fx_placement",
		Description: "Return the effect-placement guidance: which effect categories go before vs after the amp, and how each routing topology's sections map onto the available slots (so you know how many effects fit where).",
		InputSchema: objectSchema(map[string]any{}),
		Handler: func(_ context.Context, _ map[string]any) (string, error) {
			return marshal(design.PlacementGuide())
		},
	})
	s.Register(mcp.Tool{
		Name:        "search_catalog",
		Description: "Fuzzy-search every amp, cab, mic and effect by device name, the real hardware it emulates (modeled_after), category or description. Works in both directions: \"JCM800\" finds \"82 Lead 800 100W\" and vice versa. Use kind to restrict to amp/cab/mic/fx.",
		InputSchema: objectSchema(map[string]any{
			"query": stringSchema("Search text, e.g. \"JCM800\", \"Tube Screamer\", \"Twin Reverb\", \"SM57\" or \"Tape Echo\"."),
			"kind":  stringSchema("Optional: restrict to \"amp\", \"cab\", \"mic\" or \"fx\"."),
		}),
		Handler: r.searchCatalog,
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_amps",
		Description: "List every amp model available on the HeadRush Gigboard, with the real hardware each emulates. Use the optional query to filter.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Optional case-insensitive filter over brand/model/style.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			query := argString(args, "query")
			return marshal(params.AmpListings(r.cat, query))
		},
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_cabs",
		Description: "List every cabinet model available on the HeadRush Gigboard.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Optional case-insensitive filter.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			query := argString(args, "query")
			return marshal(r.cat.CabsMatching(query))
		},
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_mics",
		Description: "List every microphone model available for cabinet emulation.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Optional case-insensitive filter.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			query := argString(args, "query")
			return marshal(r.cat.MicsMatching(query))
		},
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_fx",
		Description: "List effect modules that can be placed in a rig chain. Pass a query to filter by name, category, description or capability (e.g. query=\"pitch shift\" or query=\"delay\"); without a query the full list is returned.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Optional filter over name/category/description/capabilities, e.g. \"pitch shift\" or \"reverb\".")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return marshal(params.FXListingsMatching(r.cat, argString(args, "query")))
		},
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_fx_categories",
		Description: "List the effect categories (distortion, dynamics, eq, expression, modulation, delay, reverb, utility) with module counts, so you can pick a category before listing its effects.",
		InputSchema: objectSchema(map[string]any{}),
		Handler: func(_ context.Context, _ map[string]any) (string, error) {
			return marshal(params.FXCategories(r.cat))
		},
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_fx_by_category",
		Description: "List the effect modules in one category (e.g. category=\"delay\" or \"reverb\"). See catalog_list_fx_categories for the valid category names.",
		InputSchema: objectSchema(map[string]any{"category": stringSchema("Effect category, e.g. \"delay\", \"reverb\", \"distortion\", \"modulation\", \"dynamics\", \"eq\", \"expression\", \"utility\".")}),
		Handler:     r.catalogListFXByCategory,
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_variants",
		Description: "List the other models in the same family as an effect (e.g. type=\"Chorus\" returns Multi Chorus, Dim Chorus and Detune), so you can compare and swap among versions instead of always taking the first match.",
		InputSchema: objectSchema(map[string]any{"type": stringSchema("Effect module display name, e.g. \"Chorus\", \"DynIII Comp\" or \"Tape Echo\".")}),
		Handler:     r.catalogListVariants,
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_block_presets",
		Description: "List the named factory presets for an effect module (e.g. type=\"Tape Echo\").",
		InputSchema: objectSchema(map[string]any{"type": stringSchema("The effect module display name.")}),
		Handler:     r.catalogListBlockPresets,
	})
	s.Register(mcp.Tool{
		Name:        "catalog_list_module_params",
		Description: "Describe one or more modules' editable parameters: kind (range/toggle/set), label, unit and the allowed values/range, so only valid inputs are produced.",
		InputSchema: objectSchema(map[string]any{
			"type":  stringSchema("Module display name, e.g. \"Tape Echo\", \"Amp\" or \"Cab\"."),
			"types": arraySchema("Optional list of module names to describe in one call (alternative to type).", stringSchema("A module display name.")),
		}),
		Handler: r.catalogListModuleParams,
	})
	s.Register(mcp.Tool{
		Name:        "translate_amp",
		Description: "Translate a real-world amplifier description (e.g. \"Marshall JCM800\" or \"blackface deluxe reverb\") into the closest HeadRush amp models.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Free-form hardware description.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return marshal(r.cat.TranslateAmp(argString(args, "query")))
		},
	})
	s.Register(mcp.Tool{
		Name:        "translate_cab",
		Description: "Translate a cabinet description into the closest HeadRush cabinet models.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Free-form cabinet description.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return marshal(r.cat.TranslateCab(argString(args, "query")))
		},
	})
	s.Register(mcp.Tool{
		Name:        "translate_mic",
		Description: "Translate a microphone description into the closest HeadRush microphone models.",
		InputSchema: objectSchema(map[string]any{"query": stringSchema("Free-form microphone description.")}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return marshal(r.cat.TranslateMic(argString(args, "query")))
		},
	})
	s.Register(mcp.Tool{
		Name:        "design_rig",
		Description: "Dial in a tone: translate hardware into device models, order the effects into a signal chain, write a .rig file and a human-readable HTML report. The chain can be serial (default) or parallel: pass routing=\"SPS-1\" (serial → two parallel paths → serial) with amp2 for a dual-amp rig, or routing=\"PS-1\" (parallel from the input).",
		InputSchema: objectSchema(map[string]any{
			"device":     stringSchema("Target hardware modeler. Currently only \"gigboard\" (default) is supported."),
			"name":       stringSchema("Rig/patch name."),
			"note":       stringSchema("Optional free-form note shown on the report (e.g. the tone's character, artist or song)."),
			"amp":        stringSchema("Amp: device model or real-hardware description."),
			"cab":        stringSchema("Optional cab: device model or description."),
			"mic":        stringSchema("Optional mic: device model or description."),
			"amp_params": paramMapSchema("Amp knob overrides, keyed by parameter name (e.g. \"GainA\", \"Master\"); values are numbers, booleans or strings."),
			"cab_params": paramMapSchema("Cab knob overrides, keyed by parameter name (e.g. \"Breakup\", \"OutGain\", \"OnAxis\"); values are numbers, booleans or strings."),
			"routing":    stringSchema("Signal-chain topology: \"S\" (serial, default), \"SPS-1\" (serial → parallel → serial) or \"PS-1\" (parallel from the input)."),
			"amp2":       stringSchema("Optional second amp for a dual-amp parallel rig (device model or description). Same model as amp = same amp on both channels."),
			"cab2":       stringSchema("Optional cab for the second amp path."),
			"mic2":       stringSchema("Optional mic for the second amp path."),
			"tempo":      numberSchema("Optional tempo in BPM."),
			"input_gain": numberSchema("Optional input gain in dB."), "output_level": numberSchema("Optional overall rig output level in dB (RigVolume; default +6 dB to compensate the amp master's −6 dB)."), "output_dir": stringSchema("Directory to write the files into (default: current directory)."),
			"fx":           arraySchema("Optional effects, in any order; they are placed sensibly by category (see get_fx_placement). Each item may pin itself with \"slot\" (absolute 1-based serial slot) or \"position\": \"pre\"/\"post\" to override its category's default.", fxItemSchema()),
			"path_a_fx":    arraySchema("Optional effects for parallel path A (shared-amp SPS-1).", fxItemSchema()),
			"path_b_fx":    arraySchema("Optional effects for parallel path B (shared-amp SPS-1).", fxItemSchema()),
			"para1_level":  numberSchema("Optional level of path A in dB (default -6)."),
			"para2_level":  numberSchema("Optional level of path B in dB (default -6)."),
			"para1_pan":    numberSchema("Optional pan of path A, -100..100 (default 0; -100 = hard left)."),
			"para2_pan":    numberSchema("Optional pan of path B, -100..100 (default 0; 100 = hard right)."),
			"para_delay":   numberSchema("Optional delay of path B in ms (default 0)."),
			"footswitches": arraySchema("Optional assignments for the 4 stomp switches (FS5..FS8), in order. Each toggles a module on/off, e.g. [{\"module\":\"Wham\"}] puts the whammy on switch 5.", footswitchItemSchema()),
			"pedals":       arraySchema("Optional expression-pedal assignments (Pedal1, Pedal2), in order. Each wires a module parameter to a pedal, e.g. [{\"module\":\"Black Wah\",\"param\":\"Pedal\"}] sweeps a wah. A wah/whammy/volume is auto-assigned to Pedal1 when this is omitted.", pedalItemSchema()),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.designRig(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "render_report",
		Description: "Render the human-readable HTML report for an existing .rig file.",
		InputSchema: objectSchema(map[string]any{
			"rig_file":   stringSchema("Path to the .rig file."),
			"note":       stringSchema("Optional note annotation."),
			"output_dir": stringSchema("Directory to write the HTML file into (default: same as rig file)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.renderReport(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "rig_decode",
		Description: "Decode an existing .rig file into its signal chain, parallel-path mixer (levels, pans, delay) and per-module parameter values, so you can analyze or verify a preset.",
		InputSchema: objectSchema(map[string]any{
			"rig_file": stringSchema("Path to the .rig file to decode."),
			"raw":      boolSchema("When true, return the full raw document (FootSwitch/Pedal/Patch sections with every childorder/children pair) instead of the summarized chain."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.decodeRig(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "rig_diff",
		Description: "Diff two .rig files field by field, keyed by each changed field's JSON path. Use it to compare a generated rig against a device-saved rig and find exactly which fields differ.",
		InputSchema: objectSchema(map[string]any{
			"rig_file_a": stringSchema("Path to the first .rig file."),
			"rig_file_b": stringSchema("Path to the second .rig file."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.diffRigs(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "estimate_rig_level",
		Description: "Estimate a rig's output level: sum the input gain, amp master, cab out gain, volume pedals, parallel-path mixer and output RigVolume into a net dB figure, and recommend the RigVolume to reach a target level. Use this when a rig sounds too quiet or too loud.",
		InputSchema: objectSchema(map[string]any{
			"rig_file":  stringSchema("Path to the .rig file to analyze."),
			"target_db": numberSchema("Optional target output level in dB (default 0 = unity)."),
		}),
		Handler: r.estimateRigLevel,
	})
	s.Register(mcp.Tool{
		Name:        "create_setlist",
		Description: "Write a device .setlist file that steps through the given rig files in order, so one song can use several incompatible chains (e.g. clean, drive, solo). Reads each .rig file's id and name, and writes <output_dir>/<name>.setlist.",
		InputSchema: objectSchema(map[string]any{
			"name":       stringSchema("Setlist name (becomes the .setlist file name)."),
			"rig_files":  arraySchema("Paths to the .rig files, in setlist order.", stringSchema("Path to a .rig file.")),
			"output_dir": stringSchema("Directory to write the .setlist into (default: the first rig file's directory)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.createSetlist(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "device_list",
		Description: "List the supported target devices, whether each supports preset file exchange (file_ext) or only a printable setup card, and how each files its presets: a device with banks and positions_per_bank addresses them as bank + position (the GE100 Pro's 01A..50C), which is what mooer_design_bank designs into.",
		InputSchema: objectSchema(map[string]any{}),
		Handler: func(_ context.Context, _ map[string]any) (string, error) {
			return marshal(deviceList())
		},
	})
}
