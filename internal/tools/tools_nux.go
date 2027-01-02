package tools

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/nuxcard"
)

// nuxUnit resolves the NUX Mighty unit a tool call names, the Plug Pro when
// none is named.
func nuxUnit(args map[string]any) (nux.Model, error) {
	name := argString(args, "model")
	if name == "" {
		name = "mightyplugpro"
	}
	m, ok := nux.ModelByName(name)
	if !ok {
		return nux.Model{}, fmt.Errorf("unknown NUX Mighty unit %q; see device_list", name)
	}
	return m, nil
}

// nuxCatalogItem is one model as the catalog tools list it: its wire index,
// the name a design call takes, the hardware it stands for and its knobs.
type nuxCatalogItem struct {
	Index      int      `json:"index"`
	Name       string   `json:"name"`
	InspiredBy string   `json:"based_on,omitempty"`
	Gain       string   `json:"gain,omitempty"`
	Knobs      []string `json:"knobs,omitempty"`
}

func nuxItems(effects []nux.Effect, query string) []nuxCatalogItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]nuxCatalogItem, 0, len(effects))
	for _, e := range effects {
		if q != "" && !strings.Contains(strings.ToLower(e.Name+" "+e.InspiredBy), q) {
			continue
		}
		item := nuxCatalogItem{Index: e.Index, Name: e.Name, InspiredBy: e.InspiredBy, Gain: e.Gain}
		for _, def := range e.Params {
			item.Knobs = append(item.Knobs, def.Name)
		}
		out = append(out, item)
	}
	return out
}

func (r *Registrar) nuxListAmps(args map[string]any) (string, error) {
	u, err := nuxUnit(args)
	if err != nil {
		return "", err
	}
	return marshal(nuxItems(u.Tables().Effects(nux.HeadAmp), argString(args, "query")))
}

// nuxFXHeads are the heads a design call can fill besides the amp.
var nuxFXHeads = []string{nux.HeadComp, nux.HeadEFX, nux.HeadMod, nux.HeadDelay, nux.HeadReverb, nux.HeadCab}

func (r *Registrar) nuxListFX(args map[string]any) (string, error) {
	u, err := nuxUnit(args)
	if err != nil {
		return "", err
	}
	query := argString(args, "query")
	out := map[string][]nuxCatalogItem{}
	for _, head := range nuxFXHeads {
		items := nuxItems(u.Tables().Effects(head), query)
		if len(items) > 0 {
			out[head] = items
		}
	}
	return marshal(out)
}

func (r *Registrar) nuxDesign(args map[string]any) (string, error) {
	u, err := nuxUnit(args)
	if err != nil {
		return "", err
	}
	blocks := nuxBlocks(args)
	name := strings.TrimSpace(argString(args, "name"))
	if name == "" {
		name = "New Preset"
	}
	preset, err := nux.Build(u.Tables(), nux.Spec{Name: name, Tempo: clampUint16(argInt(args, "tempo", 0)), Level: nuxLevel(args), Blocks: blocks})
	if err != nil {
		return "", err
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = "."
	}
	presetPath := filepath.Join(outDir, fileutil.SanitizeName(name)+u.FileExt)
	if err := nux.WriteFor(presetPath, u, preset); err != nil {
		return "", err
	}
	cardPath := filepath.Join(outDir, fileutil.SanitizeName(name)+".nux.html")
	if err := fileutil.WriteFile(cardPath, []byte(nux.SetupCardHTML(u.Tables(), u, preset, argString(args, "note")))); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote %s preset to %s and its setup card to %s", u.Display, presetPath, cardPath), nil
}

// nuxLevel is the patch level a design call names: the 0 dB position when it
// names none.
func nuxLevel(args map[string]any) int {
	if level := argInt(args, "level", nux.UnsetLevel); level >= 0 {
		return level
	}
	return nux.UnsetLevel
}

// nuxBlocks collects the amp, the cabinet and the effects a design call names.
func nuxBlocks(args map[string]any) []nux.Block {
	var blocks []nux.Block
	if amp := argString(args, "amp"); amp != "" {
		blocks = append(blocks, nux.Block{Model: amp, Params: argFloatMap(args, "amp_params")})
	}
	if cab := argString(args, "cab"); cab != "" {
		blocks = append(blocks, nux.Block{Model: cab, Params: argFloatMap(args, "cab_params")})
	}
	for _, fx := range argObjects(args, "fx") {
		model := argString(fx, "type")
		if model == "" {
			continue
		}
		blocks = append(blocks, nux.Block{Model: model, Off: !argBool(fx, "enabled", true), Params: argFloatMap(fx, "params")})
	}
	return blocks
}

func (r *Registrar) nuxSetupCard(args map[string]any) (string, error) {
	path := argString(args, "preset_file")
	if path == "" {
		return "", fmt.Errorf("preset_file is required")
	}
	outDir := argString(args, "output_dir")
	if outDir == "" {
		outDir = filepath.Dir(path)
	}
	card, err := nuxcard.ForFile(path, argString(args, "model"), argString(args, "note"))
	if err != nil {
		return "", err
	}
	cardPath := filepath.Join(outDir, sanitizeFileBase(presetBase(path))+".nux.html")
	if err := fileutil.WriteFile(cardPath, []byte(card.HTML)); err != nil {
		return "", err
	}
	return fmt.Sprintf("Wrote %s setup card to %s", card.Unit, cardPath), nil
}

// presetBase is the file's own name: a MKII payload carries no preset name.
func presetBase(path string) string {
	return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
}

func (r *Registrar) registerNuxTools(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "nux_catalog_list_amps",
		Description: "List a NUX Mighty unit's amplifier models with wire index, the hardware they stand for and their knobs.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("Unit: mightyplugpro (default), mightyspace or mighty40mk2."),
			"query": stringSchema("Optional case-insensitive filter over name and based_on."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) { return r.nuxListAmps(args) },
	})
	s.Register(mcp.Tool{
		Name:        "nux_catalog_list_fx",
		Description: "List a NUX Mighty unit's effects and cabinets per block (comp, efx, mod, delay, reverb, cab) with wire index, hardware and knobs.",
		InputSchema: objectSchema(map[string]any{
			"model": stringSchema("Unit: mightyplugpro (default), mightyspace or mighty40mk2."),
			"query": stringSchema("Optional case-insensitive filter over name and based_on."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) { return r.nuxListFX(args) },
	})
	s.Register(mcp.Tool{
		Name:        "nux_design",
		Description: "Dial a tone into a NUX Mighty preset (.mppropatch for the Plug Pro and Space, a .nuxqr link for the 40 MKII) and write its printable setup card, which carries the preset as a scannable QR code. Unnamed knobs keep their model's default.",
		InputSchema: objectSchema(map[string]any{
			"name":       stringSchema("Preset name (16 characters are stored; a QR link carries 13)."),
			"model":      stringSchema("Unit: mightyplugpro (default), mightyspace or mighty40mk2."),
			"amp":        stringSchema("Amp model, e.g. \"Tweedy\" (see nux_catalog_list_amps)."),
			"cab":        stringSchema("Cabinet model, e.g. \"DR112\" (units with cabinets)."),
			"amp_params": floatMapSchema("Amp knobs by name, e.g. {\"Gain\": 55, \"Master\": 70}."),
			"cab_params": floatMapSchema("Cabinet knobs by name."),
			"fx":         arraySchema("Effects to switch on, each {type, enabled, params}.", fxItemSchema()),
			"tempo":      numberSchema("Preset tempo in BPM."),
			"level":      numberSchema("Patch level position 0-100; 50 is 0 dB, the default."),
			"note":       noteSchema(),
			"output_dir": stringSchema("Directory to write the preset and the card into (default: current directory)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) { return r.nuxDesign(args) },
	})
	s.Register(mcp.Tool{
		Name:        "nux_setup_card",
		Description: "Render the printable setup card of an existing NUX preset (.mppropatch, .mspatch or a .nuxqr link of any supported unit), the preset embedded as a QR code.",
		InputSchema: objectSchema(map[string]any{
			"preset_file": stringSchema("Path to the preset."),
			"model":       stringSchema("Unit for a .mppropatch or .mspatch patch, which does not carry it; a .nuxqr link says."),
			"note":        noteSchema(),
			"output_dir":  stringSchema("Directory to write the card into (default: the preset's own)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) { return r.nuxSetupCard(args) },
	})
}
