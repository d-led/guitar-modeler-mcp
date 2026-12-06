package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/qc"
	"github.com/d-led/guitar-modeler-mcp/internal/qcctl"
)

func qcFXItemSchema() map[string]any {
	return objectSchema(map[string]any{
		"type":           stringSchema("Effect model name or \"based on\" description, e.g. \"TS808\" or \"Tape Delay\"."),
		"params":         floatMapSchema("Knob values in screen units (option index for list parameters)."),
		"encoded_params": floatMapSchema("Knob values already on the device's 0..1 line."),
	})
}

func qcLaneItemSchema() map[string]any {
	return objectSchema(map[string]any{
		"amp":                stringSchema("Lane amp model: device name or \"based on\" description."),
		"cab":                stringSchema("Optional lane cab model name or description."),
		"amp_params":         floatMapSchema("Lane amp knob values in screen units."),
		"amp_encoded_params": floatMapSchema("Lane amp knob values already on the device's 0..1 line."),
		"cab_params":         floatMapSchema("Lane cab knob values in screen units."),
		"cab_encoded_params": floatMapSchema("Lane cab knob values already on the device's 0..1 line."),
		"fx":                 arraySchema("Lane effects after the cab, in signal order.", qcFXItemSchema()),
	})
}

func filterQCItems(items []qc.Item, query string) []catalogItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]catalogItem, 0, len(items))
	for i, it := range items {
		if q != "" && !strings.Contains(strings.ToLower(it.Name+" "+it.InspiredBy), q) {
			continue
		}
		out = append(out, catalogItem{Index: i, ID: it.ID, Name: it.Name, InspiredBy: it.InspiredBy})
	}
	return out
}

func (r *Registrar) qcListAmps(args map[string]any) (string, error) {
	d := qc.Default()
	amps := append(append([]qc.Item{}, d.Amps...), d.BassAmps...)
	return marshal(map[string]any{
		"device": d.Display,
		"amps":   filterQCItems(amps, argString(args, "query")),
	})
}

func (r *Registrar) qcListCabs(args map[string]any) (string, error) {
	d := qc.Default()
	return marshal(map[string]any{
		"device": d.Display,
		"cabs":   filterQCItems(d.Cabs, argString(args, "query")),
	})
}

func (r *Registrar) qcListFX(args map[string]any) (string, error) {
	d := qc.Default()
	category := strings.ToLower(strings.TrimSpace(argString(args, "category")))
	query := argString(args, "query")
	effects := map[string][]catalogItem{}
	for name, items := range d.Effects {
		if category != "" && name != category {
			continue
		}
		effects[name] = filterQCItems(items, query)
	}
	return marshal(map[string]any{"device": d.Display, "effects": effects})
}

func (r *Registrar) qcTranslateAmp(args map[string]any) (string, error) {
	item, err := qc.Default().ResolveAmp(argString(args, "query"))
	if err != nil {
		return "", err
	}
	return marshal(map[string]any{"id": item.ID, "name": item.Name, "based_on": item.InspiredBy})
}

func (r *Registrar) qcTranslateCab(args map[string]any) (string, error) {
	item, err := qc.Default().ResolveCab(argString(args, "query"))
	if err != nil {
		return "", err
	}
	return marshal(map[string]any{"id": item.ID, "name": item.Name, "based_on": item.InspiredBy})
}

type qcParamJSON struct {
	Index     int      `json:"index"`
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Units     string   `json:"units,omitempty"`
	Min       float64  `json:"min,omitempty"`
	Max       float64  `json:"max,omitempty"`
	Default   float64  `json:"default,omitempty"`
	Steps     int      `json:"steps,omitempty"`
	StepNames []string `json:"step_names,omitempty"`
}

func (r *Registrar) qcListModelParams(args map[string]any) (string, error) {
	d := qc.Default()
	m, ok := d.Catalog.Find(argString(args, "model"))
	if !ok {
		return "", fmt.Errorf("no Quad Cortex model matches %q", argString(args, "model"))
	}
	params := make([]qcParamJSON, 0, len(m.Params))
	for i, p := range m.Params {
		params = append(params, qcParamJSON{
			Index: i, Name: p.Name, Type: p.Type, Units: p.Units,
			Min: p.Min, Max: p.Max, Default: p.Default,
			Steps: p.Steps, StepNames: p.StepNames,
		})
	}
	return marshal(map[string]any{
		"id":       m.ID,
		"name":     m.Name,
		"category": m.Category,
		"based_on": m.BasedOn,
		"params":   params,
	})
}

func (r *Registrar) qcDecodePreset(args map[string]any) (string, error) {
	path := argString(args, "path")
	if path == "" {
		return "", fmt.Errorf("a preset file path is required")
	}
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return "", fmt.Errorf("read preset: %w", err)
	}
	preset, err := qc.DecodePreset(argString(args, "serial"), data)
	if err != nil {
		return "", err
	}
	d := qc.Default()
	chains := make([]map[string]any, 0, len(preset.Chains))
	for _, c := range preset.Chains {
		chains = append(chains, renderChain(d.Catalog, c))
	}
	return marshal(map[string]any{
		"name":         preset.Name,
		"author":       preset.AuthorName,
		"volume":       preset.Volume,
		"pan":          preset.Pan,
		"date":         preset.Date,
		"tempo":        preset.Tempo,
		"scene_labels": preset.SceneLabels,
		"chains":       chains,
	})
}

func renderChain(cat *qc.Catalog, c *qc.Chain) map[string]any {
	models := make([]map[string]any, 0, len(c.Models))
	for _, model := range c.Models {
		models = append(models, renderModel(cat, model))
	}
	return map[string]any{
		"row":      c.GetRow(),
		"in_port":  c.GetInPortid(),
		"out_port": c.GetOutPortid(),
		"models":   models,
	}
}

func renderModel(cat *qc.Catalog, model *qc.Model) map[string]any {
	name, id := "?", model.GetHash()
	if m, ok := cat.Model(int(model.GetHash())); ok {
		name, id = m.Name, uint32(m.ID) // #nosec G115 -- catalog model IDs fit in uint32
	}
	params := make([]map[string]any, 0, len(model.Params))
	for _, p := range model.Params {
		params = append(params, renderParam(cat, model, p))
	}
	return map[string]any{"id": id, "name": name, "column": model.GetColumn(), "params": params}
}

func renderParam(cat *qc.Catalog, model *qc.Model, p *qc.Param) map[string]any {
	pname := fmt.Sprintf("param %d", p.GetIndex())
	var val any
	if len(p.ParamValues) > 0 {
		val = p.ParamValues[0].GetFloatValue()
	}
	if m, ok := cat.Model(int(model.GetHash())); ok && int(p.GetIndex()) < len(m.Params) {
		spec := m.Params[p.GetIndex()]
		pname = spec.Name
		if f, ok := val.(float32); ok {
			if realVal, err := spec.Denormalize(float64(f)); err == nil {
				val = map[string]any{"wire": f, "real": realVal, "units": spec.Units}
			}
		}
	}
	return map[string]any{"index": p.GetIndex(), "name": pname, "value": val}
}

func (r *Registrar) qcRenderSetupCard(args map[string]any) (string, error) {
	path := argString(args, "path")
	if path == "" {
		return "", fmt.Errorf("a preset file path is required")
	}
	data, err := os.ReadFile(path) // #nosec G304 -- the caller names the preset to read
	if err != nil {
		return "", fmt.Errorf("read preset: %w", err)
	}
	preset, err := qc.DecodePreset(argString(args, "serial"), data)
	if err != nil {
		return "", err
	}
	d := qc.Default()
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = filepath.Dir(path)
	}
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	cardPath := filepath.Join(outDir, stem+".html")
	if err := fileutil.WriteFile(cardPath, []byte(qc.SetupCardHTML(d.Catalog, preset, argString(args, "note")))); err != nil {
		return "", fmt.Errorf("write setup card: %w", err)
	}
	view, err := qc.PresetJSON(d.Catalog, preset)
	if err != nil {
		return "", err
	}
	jsonPath := filepath.Join(outDir, stem+".json")
	if err := fileutil.WriteFile(jsonPath, []byte(view)); err != nil {
		return "", fmt.Errorf("write preset JSON view: %w", err)
	}
	return marshal(map[string]any{"card": cardPath, "json": jsonPath, "name": preset.Name, "caveat": qc.Caveat})
}

func (r *Registrar) qcUSB(args map[string]any) (string, error) {
	if !argBool(args, "confirm", false) {
		return "", fmt.Errorf("live USB control can change the device: ask the user first (USB-connected Quad Cortex, qcctl installed, Cortex Control quit), then call again with confirm: true")
	}
	cmd := qcctl.Command{
		Sub:     argString(args, "command"),
		Slot:    argString(args, "slot"),
		Scene:   argInt(args, "scene", -1),
		Setlist: argString(args, "setlist"),
	}
	argv, err := cmd.Argv()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := qcctl.Run(ctx, cmd)
	if err != nil {
		return "", err
	}
	return marshal(map[string]any{
		"command": strings.Join(argv, " "),
		"output":  out,
	})
}

func (r *Registrar) qcDesign(args map[string]any) (string, error) {
	spec := qc.DesignSpec{
		Name:   argString(args, "name"),
		Author: argString(args, "author"),
		Volume: argFloat(args, "volume"),
	}

	first, err := qcLaneBlocks(args)
	if err != nil {
		return "", err
	}
	spec.Blocks = first

	for _, raw := range argList(args, "lanes") {
		item, ok := raw.(map[string]any)
		if !ok {
			return "", fmt.Errorf("lanes entries must be objects")
		}
		blocks, err := qcLaneBlocks(item)
		if err != nil {
			return "", err
		}
		spec.Lanes = append(spec.Lanes, qc.LaneSpec{Blocks: blocks})
	}

	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = "."
	}
	pbPath, cardPath, jsonPath, err := qc.WritePresetWithCard(argString(args, "serial"), spec, argString(args, "note"), outDir)
	if err != nil {
		return "", err
	}
	return marshal(map[string]any{
		"path":   pbPath,
		"card":   cardPath,
		"json":   jsonPath,
		"name":   spec.Name,
		"blocks": len(first) + len(spec.Lanes),
		"caveat": qc.Caveat,
	})
}

func qcLaneBlocks(args map[string]any) ([]qc.BlockSpec, error) {
	blocks := []qc.BlockSpec{}
	for _, kind := range []string{"amp", "cab"} {
		if model := argString(args, kind); model != "" {
			blocks = append(blocks, qc.BlockSpec{
				Model:         model,
				Params:        argFloatMap(args, kind+"_params"),
				EncodedParams: argFloatMap(args, kind+"_encoded_params"),
			})
		}
	}
	for _, raw := range argList(args, "fx") {
		item, ok := raw.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("fx entries must be objects")
		}
		model := argString(item, "type")
		if model == "" {
			return nil, fmt.Errorf("an fx entry needs a \"type\"")
		}
		blocks = append(blocks, qc.BlockSpec{
			Model:         model,
			Params:        argFloatMap(item, "params"),
			EncodedParams: argFloatMap(item, "encoded_params"),
		})
	}
	return blocks, nil
}

func (r *Registrar) registerQcTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "qc_catalog_list_amps",
		Description: "List the Neural DSP Quad Cortex guitar amp models (and bass amps) with the real hardware each is based on.",
		InputSchema: objectSchema(map[string]any{
			"query": stringSchema("Optional case-insensitive filter over name or based-on."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcListAmps(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_catalog_list_cabs",
		Description: "List the Quad Cortex guitar cabinet (cabsim) models with the real cabinet each is based on.",
		InputSchema: objectSchema(map[string]any{
			"query": stringSchema("Optional case-insensitive filter over name or based-on."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcListCabs(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_catalog_list_fx",
		Description: "List the Quad Cortex effect models in one category: drive, compressor, equalizer, delay, modulation, reverb, wah, pitch, filter or gate.",
		InputSchema: objectSchema(map[string]any{
			"category": stringSchema("Effect category: drive, compressor, equalizer, delay, modulation, reverb, wah, pitch, filter or gate."),
			"query":    stringSchema("Optional case-insensitive filter over name or based-on."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcListFX(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_translate_amp",
		Description: "Translate a real-world amplifier description into the closest Quad Cortex amp model (e.g. \"Marshall JCM800\" or \"Fender Twin Reverb\").",
		InputSchema: objectSchema(map[string]any{
			"query": stringSchema("Free-form hardware description."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcTranslateAmp(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_translate_cab",
		Description: "Translate a cabinet description into the closest Quad Cortex cabinet model.",
		InputSchema: objectSchema(map[string]any{
			"query": stringSchema("Free-form cabinet description."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcTranslateCab(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_list_model_params",
		Description: "List one Quad Cortex model's editable parameters with their scale (min, max, default, steps and option names), so a value can be set on the screen's own line. Resolves the model by name or \"based on\" description.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("Model name or \"based on\" description, e.g. \"JCM800\" or \"Mesa Rectifier\"."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcListModelParams(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_decode_preset",
		Description: "Decrypt and decode a Quad Cortex .pb reference archive into a readable summary: the grid rows, each block's model name and each parameter's name with its real (screen) value. The serial is the unit's 9-character serial (empty for cloud files). The .pb is this tool's own storage format, not a file the unit imports.",
		InputSchema: objectSchema(map[string]any{
			"path":   stringSchema("Path to the encrypted .pb preset file."),
			"serial": stringSchema("The unit's 9-character serial number, or empty for cloud files."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcDecodePreset(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_design",
		Description: "Build a Quad Cortex preset — one serial chain per lane (row): amp, then cab, then the effects in the order given — and write a self-contained HTML setup card, a .pb reference archive, and a human-readable .json view. For a dual-amp or stacked-parallel rig, pass `lanes` (each with its own amp/cab/fx); the top-level amp/cab/fx form lane 1 (row 1). The HTML card is the dial-in instructions; the .pb is for saving and reloading the tone in this tool, NOT a file the unit imports; the .json is this tool's own readable view of the same preset (also not a device or upload format). To put the tone on the unit, dial it in from the card or place a preset in a slot with Cortex Control — qc_usb (qcctl) can recall that slot but cannot upload the .pb. Parameter values are on the screen's own line (GAIN 5 on a 0..10 knob, a dB or % value); list parameters take the option index. Knob names are case-insensitive, and common synonyms resolve automatically (GAIN→VOLUME, MIDDLE→MID, DRIVE→OVERDRIVE, LEVEL→OUTPUT, TIME→DELAY TIME, RATE→CHR RATE, DEPTH→VIB DEPTH); if a model rejects a name, run qc_list_model_params to see its exact knob list. The serial is the unit's 9-character serial (empty for cloud).",
		InputSchema: objectSchema(map[string]any{
			"name":               stringSchema("Preset name (becomes the file name)."),
			"note":               noteSchema(),
			"serial":             stringSchema("The unit's 9-character serial number, or empty for cloud files."),
			"amp":                stringSchema("Amp model: device name or \"based on\" description, e.g. \"Marshall JCM800\"."),
			"cab":                stringSchema("Optional cab model name or description."),
			"amp_params":         floatMapSchema("Amp knob values in screen units (e.g. {\"GAIN\": 5, \"OUTPUT\": 0})."),
			"amp_encoded_params": floatMapSchema("Amp knob values already on the device's 0..1 line."),
			"cab_params":         floatMapSchema("Cab knob values in screen units."),
			"cab_encoded_params": floatMapSchema("Cab knob values already on the device's 0..1 line."),
			"fx":                 arraySchema("Effects after the cab, in signal order.", qcFXItemSchema()),
			"lanes":              arraySchema("Optional additional lanes (rows 2..N), each a full amp→cab→fx chain — for a dual-amp or stacked-parallel rig.", qcLaneItemSchema()),
			"author":             stringSchema("Optional author name."),
			"volume":             numberSchema("Optional preset output level (default 1.0 = unity)."),
			"output_dir":         stringSchema("Directory to write the .pb and card into (default: current directory)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcDesign(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_render_setup_card",
		Description: "Decode a Quad Cortex .pb reference archive and write a printable HTML setup card plus a human-readable .json view next to it. The serial is the unit's 9-character serial (empty for cloud files).",
		InputSchema: objectSchema(map[string]any{
			"path":       stringSchema("Path to the encrypted .pb preset file."),
			"serial":     stringSchema("The unit's 9-character serial number, or empty for cloud files."),
			"note":       noteSchema(),
			"output_dir": stringSchema("Directory to write the card into (default: next to the preset)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcRenderSetupCard(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "qc_usb",
		Description: "Control a connected Quad Cortex over USB by shelling out to the user's qcctl (pyquadcortex). qcctl has only four subcommands — version, recall --setlist --slot, scene --index, dump-preset --setlist --slot — so it reads the firmware version, recalls a preset already in a slot on the unit, switches scenes, and dumps the preset in a slot. It does NOT upload a .pb file: the .pb is only a reference archive; to put a tone on the unit, dial it in from the HTML card or place a preset in a slot with Cortex Control, then recall it. Prerequisites: install qcctl once (`pip install pyquadcortex`; macOS also `brew install hidapi`), and quit the official Cortex Control desktop app first — it holds an exclusive lock on the USB interface and blocks qcctl while running (device Wi-Fi may stay on). Ask the user first: it needs a USB-connected Quad Cortex and it can change the device — only set confirm:true after they agree.",
		InputSchema: objectSchema(map[string]any{
			"command": stringSchema("qcctl command: version, recall, scene or dump-preset."),
			"slot":    stringSchema("Slot name for recall/dump-preset, e.g. 28C."),
			"scene":   numberSchema("Scene number for scene (e.g. 3)."),
			"setlist": stringSchema("Optional setlist path for recall/dump-preset."),
			"confirm": boolSchema("Set true only after the user has confirmed live USB control."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.qcUSB(args)
		},
	})
}
