package tools

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
)

func mooerModelName(args map[string]any) string {
	if name := argString(args, "model"); name != "" {
		return name
	}
	return "ge150pro"
}

func mooerModel(args map[string]any) (mooer.Model, error) {
	m, ok := mooer.ModelByName(mooerModelName(args))
	if !ok {
		return mooer.Model{}, fmt.Errorf("unknown Mooer model %q; see device_list", mooerModelName(args))
	}
	return m, nil
}

func filterItems(items []mooer.Item, query string) []catalogItem {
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

func (r *Registrar) mooerListAmps(args map[string]any) (string, error) {
	m, err := mooerModel(args)
	if err != nil {
		return "", err
	}
	return marshal(filterItems(m.Amps, argString(args, "query")))
}

func (r *Registrar) mooerListCabs(args map[string]any) (string, error) {
	m, err := mooerModel(args)
	if err != nil {
		return "", err
	}
	return marshal(filterItems(m.Cabs, argString(args, "query")))
}

func (r *Registrar) mooerListFX(args map[string]any) (string, error) {
	m, err := mooerModel(args)
	if err != nil {
		return "", err
	}
	module := strings.ToLower(strings.TrimSpace(argString(args, "module")))
	if module == "ds" {
		module = "od"
	}
	query := argString(args, "query")

	modules := map[string][]catalogItem{}
	for _, mod := range m.ModuleOrder {
		if mod == "amp" || mod == "cab" {
			continue
		}
		if module != "" && mod != module {
			continue
		}
		modules[mod] = filterItems(m.Effects[mod], query)
	}
	return marshal(modules)
}

func (r *Registrar) mooerDesign(args map[string]any) (string, error) {
	m, err := mooerModel(args)
	if err != nil {
		return "", err
	}
	spec := mooerSpec(args)
	if spec.Name == "" {
		spec.Name = "New Preset"
	}
	p, err := m.BuildPreset(spec)
	if err != nil {
		return "", err
	}
	return r.writeMooerOutput(m, mooerWrite{
		preset:  p,
		outDir:  mooerOutputDir(args),
		note:    argString(args, "note"),
		closing: []string{designedKnobNote, mooerBankHint(m)},
	})
}

func mooerSpec(args map[string]any) mooer.Spec {
	return mooer.Spec{
		Name:      strings.TrimSpace(argString(args, "name")),
		Amp:       argString(args, "amp"),
		AmpParams: argFloatMap(args, "amp_params"),
		Cab:       argString(args, "cab"),
		CabParams: argFloatMap(args, "cab_params"),
		FX:        parseMooerFX(args["fx"]),
	}
}

func mooerOutputDir(args map[string]any) string {
	if dir := argString(args, "output_dir"); dir != "" {
		return dir
	}
	return "."
}

func mooerBankHint(m mooer.Model) string {
	if !m.BankAddressed() {
		return ""
	}
	return fmt.Sprintf("Bank hint: the %s files presets as %s and steps through them with its footswitches, so a song that needs several chains is a bank of presets - see mooer_design_bank.", m.Display, m.BankSpan())
}

func parseMooerFX(raw any) []mooer.FXSpec {
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]mooer.FXSpec, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			continue
		}
		spec := mooer.FXSpec{
			Module:  argString(m, "module"),
			Type:    argString(m, "type"),
			Enabled: argBool(m, "enabled", true),
			Params:  argFloatMap(m, "params"),
		}
		if spec.Module != "" && spec.Type != "" {
			out = append(out, spec)
		}
	}
	return out
}

func sanitizeFileBase(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "preset"
	}
	return strings.ReplaceAll(name, "/", "-")
}

// renderSetupCard draws the printable card for a .mo a caller already has, for
// the devices whose presets travel as files and for a file received from
// someone else.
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

type mooerBankScene struct {
	address string
	spec    mooer.Spec
	note    string
}

func (r *Registrar) mooerDesignBank(args map[string]any) (string, error) {
	m, err := mooerModel(args)
	if err != nil {
		return "", err
	}
	if !m.BankAddressed() {
		return "", fmt.Errorf("the %s has no bank addressing here (the devices this tool files as bank + position are the GE100 Pro and the GE150 Pro Li), so a song's variations cannot go into one bank; dial each tone with mooer_design", m.Display)
	}
	bank := argInt(args, "bank", 1)
	scenes, err := mooerBankScenes(args["scenes"], m, bank)
	if err != nil {
		return "", err
	}

	// Design every scene before writing anything: a scene the device cannot hold
	// must not leave half a bank on disk.
	presets := make([]mooer.Preset, len(scenes))
	for i, scene := range scenes {
		p, err := m.BuildPreset(scene.spec)
		if err != nil {
			return "", fmt.Errorf("scene %s (%s): %w", scene.address, scene.spec.Name, err)
		}
		presets[i] = p
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Bank %02d of the %s: %s. The footswitches step through the bank, so the song switches chains without re-patching. A .mo does not carry its slot, so import each file into the position its name gives.\n",
		bank, m.Display, mooerBankPositions(scenes))
	for i, scene := range scenes {
		note := mooerBankCardNote(m, bank, scene, scenes)
		if scene.note != "" {
			note = scene.note + "\n\n" + note
		}
		text, err := r.writeMooerOutput(m, mooerWrite{
			preset:   presets[i],
			outDir:   mooerOutputDir(args),
			note:     note,
			fileBase: scene.address + " " + presets[i].Name,
		})
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "\nLoad into %s on the device:\n%s", scene.address, text)
	}
	return b.String(), nil
}

func mooerBankScenes(raw any, m mooer.Model, bank int) ([]mooerBankScene, error) {
	arr, _ := raw.([]any)
	if len(arr) < 2 || len(arr) > m.PositionsPerBank {
		return nil, fmt.Errorf("a bank of the %s holds %d presets: give 2..%d scenes, one per position (got %d)",
			m.Display, m.PositionsPerBank, m.PositionsPerBank, len(arr))
	}
	scenes := make([]mooerBankScene, 0, len(arr))
	for i, item := range arr {
		args, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("scene %d is not an object", i+1)
		}
		address, err := m.PresetAddress(bank, i)
		if err != nil {
			return nil, err
		}
		spec := mooerSpec(args)
		if spec.Name == "" {
			return nil, fmt.Errorf("scene %s has no name; a position needs the name the player reads on the unit", address)
		}
		scenes = append(scenes, mooerBankScene{address: address, spec: spec, note: argString(args, "note")})
	}
	return scenes, nil
}

func mooerBankPositions(scenes []mooerBankScene) string {
	held := make([]string, 0, len(scenes))
	for _, scene := range scenes {
		held = append(held, fmt.Sprintf("%s %q", scene.address, scene.spec.Name))
	}
	return strings.Join(held, ", ")
}

func mooerBankCardNote(m mooer.Model, bank int, scene mooerBankScene, scenes []mooerBankScene) string {
	others := make([]string, 0, len(scenes)-1)
	for _, other := range scenes {
		if other.address != scene.address {
			others = append(others, fmt.Sprintf("%s %q", other.address, other.spec.Name))
		}
	}
	return fmt.Sprintf("Bank %02d of the %s: this is %s %q, alongside %s. The footswitches step through the bank, so the song switches chains without re-patching.",
		bank, m.Display, scene.address, scene.spec.Name, strings.Join(others, " and "))
}

const designedKnobNote = "Knob values were applied as given, on the shared 0-100 scale (50 = noon); the file stores them in the device's own units, which the setup card lists."

type mooerWrite struct {
	preset   mooer.Preset
	outDir   string
	note     string
	fileBase string
	closing  []string
}

func (r *Registrar) writeMooerOutput(m mooer.Model, w mooerWrite) (string, error) {
	p := w.preset
	base := sanitizeFileBase(w.fileBase)
	if w.fileBase == "" {
		base = sanitizeFileBase(p.Name)
	}
	var b strings.Builder

	if m.FileExchange {
		path := filepath.Join(w.outDir, base+m.FileExt)
		if err := mooer.WriteMOFile(m, path, p); err != nil {
			return "", err
		}
		fmt.Fprintf(&b, "Wrote %s preset to %s\n", m.Display, path)
	} else {
		fmt.Fprintf(&b, "%s does not support preset file transfer; here is a printable setup card.\n", m.Display)
	}

	cardPath := filepath.Join(w.outDir, base+"."+m.Name+".html")
	if err := fileutil.WriteFile(cardPath, []byte(mooer.SetupCardHTML(m, p, w.note))); err != nil {
		return "", err
	}
	fmt.Fprintf(&b, "Setup card: %s\n", cardPath)

	if stored, truncated := mooer.StoredName(p.Name); truncated {
		fmt.Fprintf(&b, "Note: the %s stores preset names up to %d characters; this preset reads as %q on the unit.\n", m.Display, mooer.NameLimit, stored)
	}

	for _, d := range mooer.Describe(p, m) {
		state := "off"
		if d.Enabled {
			state = "on"
		}
		fmt.Fprintf(&b, "- %s: %s (%s)\n", d.Module, d.Effect, state)
	}
	for _, line := range w.closing {
		if line == "" {
			continue
		}
		fmt.Fprintf(&b, "%s\n", line)
	}
	return b.String(), nil
}

type mooerDetectResult struct {
	Model   string `json:"model"`
	Display string `json:"display"`
	Reason  string `json:"reason"`
	FileExt string `json:"file_ext,omitempty"`
}

func (r *Registrar) mooerDetect(args map[string]any) (string, error) {
	path := argString(args, "preset_file")
	if path == "" {
		return "", fmt.Errorf("preset_file is required")
	}
	det, err := mooer.DetectMOFile(path)
	if err != nil {
		return "", err
	}
	return marshal(mooerDetectResult{
		Model:   det.Model.Name,
		Display: det.Model.Display,
		Reason:  det.Reason,
		FileExt: det.Model.FileExt,
	})
}

func mooerFXItemSchema() map[string]any {
	return objectSchema(map[string]any{
		"module":  stringSchema("Target module: fx, od, mod, delay, reverb, ns or eq."),
		"type":    stringSchema("Effect name within the module, e.g. \"808\" in module \"od\"."),
		"enabled": map[string]any{"type": "boolean", "description": "Whether the module is on."},
		"params":  mooerModuleParamsSchema(),
	})
}

func mooerAmpParamsSchema() map[string]any {
	return objectSchema(map[string]any{
		"gain":     numberSchema("Amp gain, raw 0-100 (50 = noon)."),
		"bass":     numberSchema("Amp bass, raw 0-100 (50 = noon)."),
		"mid":      numberSchema("Amp middle, raw 0-100 (50 = noon)."),
		"treble":   numberSchema("Amp treble, raw 0-100 (50 = noon)."),
		"presence": numberSchema("Amp presence, raw 0-100 (50 = noon)."),
		"master":   numberSchema("Amp master volume, raw 0-100 (50 = noon)."),
	})
}

func mooerCabParamsSchema() map[string]any {
	return objectSchema(map[string]any{
		"mic":      numberSchema("Cab microphone index."),
		"center":   numberSchema("Mic position, raw 0-100 (50 = center)."),
		"distance": numberSchema("Mic distance, raw 0-100 (50 = noon)."),
		"tube":     numberSchema("Tube power-amp drive, raw 0-100 (50 = noon)."),
	})
}

func mooerModuleParamsSchema() map[string]any {
	return objectSchema(map[string]any{
		"gain":        numberSchema("Drive/effect gain, raw 0-100 (50 = noon)."),
		"volume":      numberSchema("Output volume, raw 0-100 (50 = noon)."),
		"tone":        numberSchema("Tone, raw 0-100 (50 = noon)."),
		"level":       numberSchema("Effect level, raw 0-100 (50 = noon)."),
		"rate":        numberSchema("Modulation rate, raw 0-100 (50 = noon)."),
		"depth":       numberSchema("Modulation depth, raw 0-100 (50 = noon)."),
		"feedback":    numberSchema("Delay feedback, raw 0-100 (50 = noon)."),
		"time_ms":     numberSchema("Delay time in milliseconds."),
		"subdivision": numberSchema("Delay subdivision index."),
		"decay":       numberSchema("Reverb decay, raw 0-100 (50 = noon)."),
		"pre_delay":   numberSchema("Reverb pre-delay, raw 0-100 (50 = noon)."),
		"threshold":   numberSchema("Noise-gate threshold, raw 0-100."),
		"attack":      numberSchema("Attack, raw 0-100 (50 = noon)."),
		"release":     numberSchema("Release, raw 0-100 (50 = noon)."),
		"q":           numberSchema("Q, raw 0-100 (50 = noon)."),
		"position":    numberSchema("Position, raw 0-100 (50 = noon)."),
		"peak":        numberSchema("Peak, raw 0-100 (50 = noon)."),
		"band1":       numberSchema("EQ band 1, raw 0-100 (50 = flat)."),
		"band2":       numberSchema("EQ band 2, raw 0-100 (50 = flat)."),
		"band3":       numberSchema("EQ band 3, raw 0-100 (50 = flat)."),
		"band4":       numberSchema("EQ band 4, raw 0-100 (50 = flat)."),
		"band5":       numberSchema("EQ band 5, raw 0-100 (50 = flat)."),
		"band6":       numberSchema("EQ band 6, raw 0-100 (50 = flat)."),
		"band7":       numberSchema("EQ band 7, raw 0-100 (50 = flat)."),
		"band8":       numberSchema("EQ band 8, raw 0-100 (50 = flat)."),
		"band9":       numberSchema("EQ band 9, raw 0-100 (50 = flat)."),
		"band10":      numberSchema("EQ band 10, raw 0-100 (50 = flat)."),
		"band11":      numberSchema("EQ band 11, raw 0-100 (50 = flat)."),
		"band12":      numberSchema("EQ band 12, raw 0-100 (50 = flat)."),
	})
}

func (r *Registrar) registerMooerTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "mooer_catalog_list_amps",
		Description: "List amp models for a Mooer device (ge150pro, ge200, ge150, ge100pro). Returns the effect_type index, screen name and the real amp it emulates (inspired_by).",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("Mooer model: ge150pro, ge200, ge150 or ge100pro. 'ge150' (classic, card-only) and 'ge150pro' (Pro Li, writes .mo) are different devices — use the exact one the user asked for; default ge150pro only when they name none."),
			"query": stringSchema("Optional case-insensitive filter over name or inspired_by."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mooerListAmps(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "mooer_catalog_list_cabs",
		Description: "List cabinet models for a Mooer device, with the real cabinet each emulates.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("Mooer model: ge150pro, ge200, ge150 or ge100pro. 'ge150' (classic, card-only) and 'ge150pro' (Pro Li, writes .mo) are different devices — use the exact one the user asked for; default ge150pro only when they name none."),
			"query": stringSchema("Optional case-insensitive filter over name or inspired_by."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mooerListCabs(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "mooer_catalog_list_fx",
		Description: "List effect modules for a Mooer device, per module (fx, od, mod, delay, reverb, ns, eq).",
		InputSchema: objectSchema(map[string]any{
			"model":  stringSchema("Mooer model: ge150pro, ge200, ge150 or ge100pro. 'ge150' (classic, card-only) and 'ge150pro' (Pro Li, writes .mo) are different devices — use the exact one the user asked for; default ge150pro only when they name none."),
			"module": stringSchema("Optional module filter: fx, od, mod, delay, reverb, ns or eq."),
			"query":  stringSchema("Optional case-insensitive filter over name or inspired_by."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mooerListFX(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "mooer_design",
		Description: "Dial in a tone for a Mooer device: resolve the amp/cab/effects to model indices, then write a .mo file (file-capable models) and a printable HTML setup card. A device that files presets as bank + position can hold a song's variations in one bank (see mooer_design_bank). Take the amp knob values from analyze_audio with suggest, which names the measurement behind each one and which controls this device lacks.",
		InputSchema: objectSchema(map[string]any{
			"model":      stringSchema("Mooer model: ge150pro, ge200, ge150 or ge100pro. 'ge150' (classic, card-only) and 'ge150pro' (Pro Li, writes .mo) are different devices — use the exact one the user asked for; default ge150pro only when they name none."),
			"name":       stringSchema("Preset name."),
			"note":       noteSchema(),
			"amp":        stringSchema("Amp: device model name or a real-hardware description, e.g. \"Marshall JCM800\"."),
			"amp_params": mooerAmpParamsSchema(),
			"cab":        stringSchema("Optional cab: device model name or description."),
			"cab_params": mooerCabParamsSchema(),
			"fx":         arraySchema("Optional effects; each names a module and an effect within it.", mooerFXItemSchema()),
			"output_dir": stringSchema("Directory to write the files into (default: current directory)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mooerDesign(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "mooer_design_bank",
		Description: "Design a song's variations as the presets of one bank on a Mooer device that files presets as bank + position (the GE100 Pro's 50 banks of 3, the GE150 Pro Li's 50 of 4). Its footswitches step through a bank, so a bank is how a Mooer device switches chains mid-song the way a Gigboard switches scenes. Each scene is a whole design; each is written as its own .mo named for its position (e.g. \"01A RHYTHM.mo\") with a setup card carrying the bank plan.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("Mooer model: ge150pro, ge200, ge150 or ge100pro. 'ge150' (classic, card-only) and 'ge150pro' (Pro Li, writes .mo) are different devices — use the exact one the user asked for; default ge150pro only when they name none."),
			"bank":  numberSchema("Bank number to design into (1..the device's banks, default 1)."),
			"scenes": arraySchema("One design per bank position, in order: the first becomes position A. Give 2..the device's positions (3 on the GE100 Pro, 4 on the GE150 Pro Li).", objectSchema(map[string]any{
				"name":       stringSchema("Preset name shown on the device (up to 16 characters)."),
				"note":       noteSchema(),
				"amp":        stringSchema("Amp: device model name or a real-hardware description."),
				"amp_params": mooerAmpParamsSchema(),
				"cab":        stringSchema("Optional cab: device model name or description."),
				"cab_params": mooerCabParamsSchema(),
				"fx":         arraySchema("Optional effects; each names a module and an effect within it.", mooerFXItemSchema()),
			})),
			"output_dir": stringSchema("Directory to write the files into (default: current directory)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mooerDesignBank(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "render_setup_card",
		Description: "Render the printable HTML setup card for an existing Mooer .mo preset file.",
		InputSchema: objectSchema(map[string]any{
			"model":       stringSchema("Mooer model that produced the .mo file (default ge150pro)."),
			"preset_file": stringSchema("Path to the .mo file."),
			"note":        noteSchema(),
			"output_dir":  stringSchema("Directory to write the HTML card into (default: same as the .mo file)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.renderSetupCard(args)
		},
	})
	s.Register(mcp.Tool{
		Name:        "mooer_detect",
		Description: "Detect which Mooer model a .mo preset file was encoded for (ge150pro, ge200 or ge100pro). The three file-capable models write different layouts, so the file's bytes identify the device; use this before decoding, rendering a setup card or mapping a .mo file whose device is unknown.",
		InputSchema: objectSchema(map[string]any{
			"preset_file": stringSchema("Path to the .mo file."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return r.mooerDetect(args)
		},
	})
}
