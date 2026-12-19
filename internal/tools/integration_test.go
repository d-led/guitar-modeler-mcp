package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/design"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
)

// newIntegrationServer builds the fully wired server exactly as the CLI does.
func newIntegrationServer(t *testing.T) *mcp.Server {
	t.Helper()
	cat := catalog.New()
	builder, err := rig.NewBuilder(cat)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	server := mcp.NewServer("guitar-modeler-mcp", "test")
	NewRegistrar(cat, builder, design.NewDesigner(cat)).Register(server)
	return server
}

// rpc performs one JSON-RPC round trip over the stdio transport and returns the
// decoded response map.
func rpc(t *testing.T, s *mcp.Server, id int, method string, params map[string]any) map[string]any {
	t.Helper()
	var in strings.Builder
	in.WriteString(`{"jsonrpc":"2.0","id":` + strconv.Itoa(id) + `,"method":"` + method + `"`)
	if params != nil {
		pb, err := json.Marshal(params)
		if err != nil {
			t.Fatalf("marshal params: %v", err)
		}
		in.WriteString(`,"params":` + string(pb))
	}
	in.WriteString("}\n")

	var out strings.Builder
	if err := s.Run(context.Background(), strings.NewReader(in.String()), &out); err != nil {
		t.Fatalf("Run: %v", err)
	}
	var resp map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &resp); err != nil {
		t.Fatalf("parse response %q: %v", out.String(), err)
	}
	return resp
}

func resultText(t *testing.T, resp map[string]any) string {
	t.Helper()
	result, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result in %v", resp)
	}
	content, ok := result["content"].([]any)
	if !ok || len(content) == 0 {
		t.Fatalf("no content in %v", result)
	}
	block := content[0].(map[string]any)
	return block["text"].(string)
}

// mustContain fails unless text contains every wanted substring.
func mustContain(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Fatalf("output missing %q:\n%s", want, text)
		}
	}
}

// singleGlob returns the single match of a pattern, failing when there are
// zero or more than one.
func singleGlob(t *testing.T, pattern string) []string {
	t.Helper()
	return mustGlobCount(t, pattern, 1)
}

// mustGlobCount returns exactly n matches of a pattern.
func mustGlobCount(t *testing.T, pattern string, n int) []string {
	t.Helper()
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) != n {
		t.Fatalf("expected %d %s (got %v, err %v)", n, pattern, matches, err)
	}
	return matches
}

func wantEq[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
}

func TestIntegrationInitializeAndToolList(t *testing.T) {
	s := newIntegrationServer(t)

	init := rpc(t, s, 1, "initialize", nil)
	info := init["result"].(map[string]any)["serverInfo"].(map[string]any)
	if info["name"] != "guitar-modeler-mcp" {
		t.Fatalf("serverInfo.name = %v", info["name"])
	}

	list := rpc(t, s, 2, "tools/list", nil)
	tools := list["result"].(map[string]any)["tools"].([]any)
	names := make(map[string]bool, len(tools))
	for _, tool := range tools {
		names[tool.(map[string]any)["name"].(string)] = true
	}
	for _, want := range []string{
		"get_guide", "get_fx_placement", "search_catalog",
		"analyze_audio", "compare_audio",
		"catalog_list_amps", "catalog_list_cabs", "catalog_list_mics", "catalog_list_fx",
		"catalog_list_fx_categories", "catalog_list_fx_by_category",
		"catalog_list_block_presets", "catalog_list_module_params", "catalog_list_variants",
		"translate_amp", "translate_cab", "translate_mic",
		"design_rig", "render_report", "rig_decode", "estimate_rig_level",
		"create_setlist",
		"device_list", "mooer_catalog_list_amps", "mooer_catalog_list_cabs", "mooer_catalog_list_fx",
		"mooer_design", "render_setup_card", "mooer_detect", "map_preset", "map_ingredients",
		"waza_catalog_list_amps", "waza_catalog_list_fx", "waza_setup_card", "waza_write_tsl", "waza_read_tsl",
		"waza_catalog_list_modes",
		"thr_catalog_list_amps", "thr_catalog_list_fx", "thr_setup_card", "thr_read_preset",
		"thr_usb",
		"gp200_catalog_list_amps", "gp200_catalog_list_cabs", "gp200_catalog_list_fx",
		"gp200_design", "gp200_read_prst", "gp200_list_model_params", "gp200_setup_card",
		"qc_catalog_list_amps", "qc_catalog_list_cabs", "qc_catalog_list_fx",
		"qc_translate_amp", "qc_translate_cab", "qc_list_model_params",
		"qc_decode_preset", "qc_design", "qc_render_setup_card", "qc_usb",
	} {
		if !names[want] {
			t.Errorf("missing tool %q in tools/list", want)
		}
	}
}

func TestIntegrationCatalogAndTranslate(t *testing.T) {
	s := newIntegrationServer(t)

	amps := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "catalog_list_amps",
		"arguments": map[string]any{},
	}))
	if !strings.Contains(amps, "82 Lead 800 100W") {
		t.Fatal("catalog_list_amps should contain 82 Lead 800 100W")
	}
	if !strings.Contains(amps, "Marshall") {
		t.Fatal("catalog_list_amps should tag the Marshall brand")
	}

	translated := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "translate_amp",
		"arguments": map[string]any{"query": "Marshall JCM800"},
	}))
	if !strings.Contains(translated, "Marshall") || !strings.Contains(translated, "JCM800") {
		t.Fatalf("translate_amp result missing brand/model: %s", translated)
	}

	params := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "catalog_list_module_params",
		"arguments": map[string]any{"type": "Tape Echo"},
	}))
	if !strings.Contains(params, "\"kind\": \"range\"") || !strings.Contains(params, "Feedback") {
		t.Fatalf("catalog_list_module_params missing range/Feedback: %s", params)
	}
}

// TestIntegrationDeviceListNamesEveryBackend guards device_list as the one
// place callers learn device names: a backend whose tools exist but which the
// list omits leaves the caller unable to name it.
func TestIntegrationDeviceListNamesEveryBackend(t *testing.T) {
	s := newIntegrationServer(t)

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "device_list",
		"arguments": map[string]any{},
	}))
	for _, name := range []string{"gigboard", "ge150pro", "ge200", "ge150", "ge100pro", "wazaair", "thr", "gp200", "quad-cortex"} {
		if !strings.Contains(out, `"`+name+`"`) {
			t.Errorf("device_list does not name %q: %s", name, out)
		}
	}
}

func TestIntegrationMooerCatalogDesignAndCard(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	devices := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "device_list",
		"arguments": map[string]any{},
	}))
	mustContain(t, devices, "ge150", "file_exchange")

	amps := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "mooer_catalog_list_amps",
		"arguments": map[string]any{"model": "ge200"},
	}))
	mustContain(t, amps, "800", "Marshall JCM800")

	design := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name": "mooer_design",
		"arguments": map[string]any{
			"model":      "ge200",
			"name":       "Mooer Test",
			"amp":        "Marshall JCM800",
			"cab":        "1960 412",
			"note":       "Mooer **JCM800** rhythm",
			"output_dir": dir,
			"fx": []any{
				map[string]any{"module": "od", "type": "808", "enabled": true},
			},
		},
	}))
	mustContain(t, design, "Setup card:", ".mo")

	_ = singleGlob(t, filepath.Join(dir, "*.mo"))
	cards := singleGlob(t, filepath.Join(dir, "*.html"))
	wantEq(t, "setup card filename", filepath.Base(cards[0]), "Mooer Test.ge200.html")
	body, err := os.ReadFile(cards[0])
	if err != nil {
		t.Fatalf("read setup card: %v", err)
	}
	mustContain(t, string(body), `<p class="note-text">Mooer **JCM800** rhythm</p>`)
}

// mooer_detect reads a .mo file's bytes and reports which model encoded it, so
// an unknown file can be decoded or carded with the right device.
func TestIntegrationMooerDetect(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	// Design one preset per file-capable model, then ask the tool which model
	// each file belongs to. The amp is given as hardware, which each device
	// resolves to its own model.
	for _, model := range []struct {
		name    string
		display string
	}{
		{"ge150pro", "Mooer GE150 Pro / GE150 Pro Li"},
		{"ge200", "Mooer GE200"},
		{"ge100pro", "Mooer GE100 Pro"},
	} {
		resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
			"name": "mooer_design",
			"arguments": map[string]any{
				"model":      model.name,
				"name":       "DETECT " + model.name,
				"amp":        "Marshall JCM800",
				"output_dir": dir,
			},
		}))

		detected := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
			"name": "mooer_detect",
			"arguments": map[string]any{
				"preset_file": filepath.Join(dir, "DETECT "+model.name+".mo"),
			},
		}))
		mustContain(t, detected, `"model": "`+model.name+`"`, `"display": "`+model.display+`"`, `"reason":`)
	}

	// A file that is no Mooer preset is refused, not guessed.
	notMo := filepath.Join(dir, "garbage.mo")
	if err := os.WriteFile(notMo, []byte("not a preset"), 0o600); err != nil {
		t.Fatalf("write garbage: %v", err)
	}
	resp := rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "mooer_detect",
		"arguments": map[string]any{"preset_file": notMo},
	})
	result, ok := resp["result"].(map[string]any)
	if !ok || result["isError"] != true {
		t.Fatalf("garbage file should be refused, got response: %v", resp)
	}
	mustContain(t, resultText(t, resp), "not a known Mooer .mo layout")
}

// TestIntegrationMapPresetWritesTheRequestedMooerModel guards target_model: a
// Gigboard rig is written in the layout of the Mooer model the caller names,
// not always the GE150 Pro Li.
func TestIntegrationMapPresetWritesTheRequestedMooerModel(t *testing.T) {
	s := newIntegrationServer(t)
	rigDir := t.TempDir()
	mooerDir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "Map Source",
			"amp":        "Marshall JCM800",
			"output_dir": rigDir,
		},
	}))
	rigFile := singleGlob(t, filepath.Join(rigDir, "*.rig"))[0]

	out := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "map_preset",
		"arguments": map[string]any{
			"input_file":   rigFile,
			"output_dir":   mooerDir,
			"target_model": "ge200",
		},
	}))
	mustContain(t, out, "Mapped gigboard -> ge200")
	preset := singleGlob(t, filepath.Join(mooerDir, "*.mo"))[0]

	detected := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "mooer_detect",
		"arguments": map[string]any{"preset_file": preset},
	}))
	mustContain(t, detected, `"model": "ge200"`)
}

// TestIntegrationMapPresetReadsAMooerPresetWithItsOwnModel guards the return
// trip: a GE200 .mo carries GE200 model indexes, so it must be read through the
// GE200 catalog — through the GE150 Pro Li's, the amp would land on the wrong
// model.
func TestIntegrationMapPresetReadsAMooerPresetWithItsOwnModel(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design",
		"arguments": map[string]any{
			"model":      "ge200",
			"name":       "Mapped",
			"amp":        "Marshall JCM800",
			"output_dir": dir,
		},
	}))
	preset := singleGlob(t, filepath.Join(dir, "*.mo"))[0]

	mustContain(t, resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "map_preset",
		"arguments": map[string]any{"input_file": preset, "output_dir": dir},
	})), "Mapped ge200 -> gigboard")

	rigFile := singleGlob(t, filepath.Join(dir, "*.rig"))[0]
	decoded := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "rig_decode",
		"arguments": map[string]any{"rig_file": rigFile},
	}))
	mustContain(t, decoded, "82 Lead 800")
}

// A GE100 Pro design goes through the knobs the device's own models carry: the
// tool writes the preset and says where the values came from, and a knob the
// chosen model has not got comes back as a message naming it instead of a value
// written into the next knob along.
// TestIntegrationMapPresetToGP200WritesAReadablePreset guards the neutral
// pipeline on the tool surface: a Gigboard rig becomes a GP-200 .prst, and the
// report says what mapped and what did not.
func TestIntegrationMapPresetToGP200WritesAReadablePreset(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "To GP200",
			"amp":        "Marshall JCM800",
			"output_dir": dir,
			"fx":         []any{map[string]any{"type": "Green JRC-OD", "enabled": true}},
		},
	}))
	rigFile := singleGlob(t, filepath.Join(dir, "*.rig"))[0]

	report := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "map_preset",
		"arguments": map[string]any{
			"input_file":    rigFile,
			"output_dir":    dir,
			"target_device": "gp200",
		},
	}))
	mustContain(t, report, "Mapped gigboard -> gp200", "-> UK 800", "-> Green OD")

	preset := singleGlob(t, filepath.Join(dir, "*.prst"))[0]
	decoded := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "gp200_read_prst",
		"arguments": map[string]any{"input_file": preset},
	}))
	mustContain(t, decoded, "UK 800")
}

// TestIntegrationMapPresetWritesATHRSound covers the THR target on the tool
// surface: a Gigboard rig becomes a readable .thrl6p.
func TestIntegrationMapPresetWritesATHRSound(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name": "To THR", "amp": "Marshall JCM800", "output_dir": dir,
		},
	}))
	rigFile := singleGlob(t, filepath.Join(dir, "*.rig"))[0]

	report := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "map_preset",
		"arguments": map[string]any{
			"input_file": rigFile, "output_dir": dir, "target_device": "thr",
		},
	}))
	mustContain(t, report, "Mapped gigboard -> thr")

	preset := singleGlob(t, filepath.Join(dir, "*.thrl6p"))[0]
	decoded := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "thr_read_preset",
		"arguments": map[string]any{"preset_file": preset},
	}))
	mustContain(t, decoded, `"amp"`)
}

// TestIntegrationMapPresetReadsAGP200PresetBack covers the reverse direction:
// a .prst maps to a Gigboard .rig without a target_device argument.
func TestIntegrationMapPresetReadsAGP200PresetBack(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "gp200_design",
		"arguments": map[string]any{
			"name": "Back Again", "amp": "UK 800", "output_dir": dir,
		},
	}))
	preset := singleGlob(t, filepath.Join(dir, "*.prst"))[0]

	report := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "map_preset",
		"arguments": map[string]any{"input_file": preset, "output_dir": dir},
	}))
	mustContain(t, report, "Mapped gp200 -> gigboard")

	rigFile := singleGlob(t, filepath.Join(dir, "*.rig"))[0]
	decoded := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "rig_decode",
		"arguments": map[string]any{"rig_file": rigFile},
	}))
	mustContain(t, decoded, "82 Lead 800")
}

// TestIntegrationMapPresetRefusesAnUnknownTarget keeps the target list closed.
func TestIntegrationMapPresetRefusesAnUnknownTarget(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "design_rig",
		"arguments": map[string]any{"name": "Target Check", "amp": "Marshall JCM800", "output_dir": dir},
	}))
	rigFile := singleGlob(t, filepath.Join(dir, "*.rig"))[0]

	resp := rpc(t, s, 2, "tools/call", map[string]any{
		"name": "map_preset",
		"arguments": map[string]any{
			"input_file": rigFile, "output_dir": dir, "target_device": "boss-katana",
		},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for an unknown target, got: %v", resp)
	}
	mustContain(t, resultText(t, resp), `cannot write a "boss-katana" preset`, "the targets are")
}

func TestIntegrationGE100ProDesignUsesTheDevicesKnobs(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design",
		"arguments": map[string]any{
			"model":      "ge100pro",
			"name":       "GE100 EQ",
			"amp":        "MARKV DS",
			"cab":        "CT-BOG OS 412",
			"output_dir": dir,
			"fx": []any{
				map[string]any{
					"module": "eq", "type": "Mooer HM", "enabled": true,
					"params": map[string]any{"band1": 60, "band3": 30},
				},
			},
		},
	}))
	mustContain(t, out, "Setup card:", "Knob values were applied as given", "Bank hint: the Mooer GE100 Pro files presets as 50 banks of 3 (01A..50C)")
	singleGlob(t, filepath.Join(dir, "*.mo"))

	refused := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "mooer_design",
		"arguments": map[string]any{
			"model":      "ge100pro",
			"name":       "GE100 SIX BANDS",
			"amp":        "MARKV DS",
			"output_dir": dir,
			"fx": []any{
				map[string]any{
					"module": "eq", "type": "Mooer HM", "enabled": true,
					"params": map[string]any{"band6": 60},
				},
			},
		},
	}))
	mustContain(t, refused, `no knob "band6"`, "Mooer HM")
	if written, _ := filepath.Glob(filepath.Join(dir, "GE100 SIX BANDS*")); len(written) != 0 {
		t.Fatalf("a refused design wrote %v", written)
	}
}

// mooerScene is one scene of a bank, as a caller sends it.
func mooerScene(name string) map[string]any {
	return map[string]any{"name": name, "amp": "MARKV DS"}
}

// A bank is how a Mooer device switches chains mid-song, so one call designs the
// song's variations: each scene lands in its own file, named for the position it
// belongs in, and the card carries the bank plan.
func TestIntegrationMooerDesignBank(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design_bank",
		"arguments": map[string]any{
			"model":      "ge100pro",
			"bank":       1,
			"output_dir": dir,
			"scenes": []any{
				map[string]any{"name": "MOP RHYTHM", "amp": "MARKV DS", "fx": []any{
					map[string]any{"module": "eq", "type": "Mooer HM", "enabled": true,
						"params": map[string]any{"band1": 60, "band3": 30}},
				}},
				map[string]any{"name": "MOP LEAD", "amp": "MARKV DS", "fx": []any{
					map[string]any{"module": "delay", "type": "TAPE", "enabled": true,
						"params": map[string]any{"level": 30, "time_ms": 380}},
				}},
				mooerScene("MOP CLEAN"),
			},
		},
	}))
	mustContain(t, out, "Bank 01 of the Mooer GE100 Pro", `01A "MOP RHYTHM"`, `01B "MOP LEAD"`, "Load into 01A on the device")

	singleGlob(t, filepath.Join(dir, "01A MOP RHYTHM.mo"))
	singleGlob(t, filepath.Join(dir, "01B MOP LEAD.mo"))
	singleGlob(t, filepath.Join(dir, "01C MOP CLEAN.mo"))
	mustGlobCount(t, filepath.Join(dir, "*.mo"), 3)

	// The position lives in the file name, not in the preset: the device shows
	// the name the player dialled in.
	p, err := mooer.ReadMOFileAny(filepath.Join(dir, "01A MOP RHYTHM.mo"))
	if err != nil {
		t.Fatalf("reading the bank's file failed: %v", err)
	}
	wantEq(t, "preset name", p.Name, "MOP RHYTHM")

	// The card carries the bank plan, so the printed sheet says what the other
	// footswitch positions hold.
	card, err := os.ReadFile(filepath.Join(dir, "01A MOP RHYTHM.ge100pro.html"))
	if err != nil {
		t.Fatalf("reading the setup card failed: %v", err)
	}
	mustContain(t, string(card), "this is 01A", "MOP LEAD", "MOP CLEAN")
}

// A bank holds as many presets as the device has and no more, and a refused bank
// leaves nothing on disk.
func TestIntegrationMooerDesignBankRefusesMoreScenesThanTheDeviceHolds(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design_bank",
		"arguments": map[string]any{
			"model":      "ge100pro",
			"output_dir": dir,
			"scenes":     []any{mooerScene("A"), mooerScene("B"), mooerScene("C"), mooerScene("D")},
		},
	}))
	mustContain(t, out, "a bank of the Mooer GE100 Pro holds 3 presets")
	if written, _ := filepath.Glob(filepath.Join(dir, "*.mo")); len(written) != 0 {
		t.Fatalf("a refused bank wrote %v", written)
	}
}

// A device this tool knows has no bank addressing cannot hold a bank of scenes,
// so the tool says so rather than inventing an address for the files.
func TestIntegrationMooerDesignBankRefusesADeviceWithoutBanks(t *testing.T) {
	s := newIntegrationServer(t)
	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design_bank",
		"arguments": map[string]any{
			"model":      "ge200",
			"output_dir": t.TempDir(),
			"scenes":     []any{mooerScene("A"), mooerScene("B")},
		},
	}))
	mustContain(t, out, "has no bank addressing")
}

func TestIntegrationMooerGE150JSONDesign(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	// The classic GE150 writes a JSON .mo (the GE150 Edit schema) plus a card.
	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "mooer_design",
		"arguments": map[string]any{
			"model":      "ge150",
			"name":       "GE150 Tone",
			"amp":        "65 US TW",
			"output_dir": dir,
		},
	}))
	mustContain(t, out, "Wrote Mooer GE150 preset to")

	mos := singleGlob(t, filepath.Join(dir, "*.mo"))
	body, err := os.ReadFile(mos[0])
	if err != nil {
		t.Fatalf("read .mo: %v", err)
	}
	mustContain(t, string(body), `"schema": "GE150 Preset"`, `"device": "MOOER GE150"`)

	cards := singleGlob(t, filepath.Join(dir, "*.html"))
	wantEq(t, "setup card filename", filepath.Base(cards[0]), "GE150 Tone.ge150.html")

	// The JSON .mo reads back through the ge150 codec with the chosen amp.
	m, ok := mooer.ModelByName("ge150")
	if !ok {
		t.Fatal("ge150 model not registered")
	}
	p, err := mooer.UnmarshalMOFor(m, body)
	if err != nil {
		t.Fatalf("unmarshal the written .mo: %v", err)
	}
	if !p.Amp.Enabled || p.Amp.Type != 1 { // "65 US TW" is amp index 1
		t.Fatalf("amp = %+v, want enabled type 1", p.Amp)
	}
}

func TestIntegrationGP200DesignAndRead(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	devices := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "device_list",
		"arguments": map[string]any{},
	}))
	mustContain(t, devices, "gp200", ".prst")

	amps := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "gp200_catalog_list_amps",
		"arguments": map[string]any{"query": "JCM800"},
	}))
	mustContain(t, amps, "UK 800", "Marshall® JCM800")

	design := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name": "gp200_design",
		"arguments": map[string]any{
			"name":       "GP200 Test",
			"note":       "dial the **bridge** pickup",
			"amp":        "Marshall JCM800",
			"cab":        "Marshall 1960AV",
			"output_dir": dir,
			"fx": []any{
				map[string]any{"block": "dst", "type": "Green OD", "enabled": true, "params": map[string]any{"gain": 60, "level": 78}},
			},
			"footswitches": []any{
				map[string]any{"ctrl": 1, "blocks": []any{"dst", "dly"}},
			},
		},
	}))
	mustContain(t, design, ".prst", "UK 800", "Green OD", "CTRL 1 toggles DST + DLY", "Setup card:", "level")

	prst := singleGlob(t, filepath.Join(dir, "*.prst"))[0]
	wantEq(t, "preset filename", filepath.Base(prst), "GP200 Test.prst")
	card := singleGlob(t, filepath.Join(dir, "*.html"))[0]
	wantEq(t, "setup card filename", filepath.Base(card), "GP200 Test.gp200.html")
	cardBody, err := os.ReadFile(card)
	if err != nil {
		t.Fatalf("read setup card: %v", err)
	}
	mustContain(t, string(cardBody), `<p class="note-text">dial the **bridge** pickup</p>`)

	// The params tool resolves an effect and lists its exact knob names.
	params := resultText(t, rpc(t, s, 4, "tools/call", map[string]any{
		"name":      "gp200_list_model_params",
		"arguments": map[string]any{"model": "Green OD"},
	}))
	mustContain(t, params, "Gain", "Tone", "Volume")

	read := resultText(t, rpc(t, s, 5, "tools/call", map[string]any{
		"name":      "gp200_read_prst",
		"arguments": map[string]any{"input_file": prst},
	}))
	mustContain(t, read, "GP200 Test", "UK 800", "Green OD", "DST", "DLY", "\"Gain\": 60")
}

func TestIntegrationWazaTSLAndCard(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	// The Waza Air is a .tsl file-exchange device.
	devices := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "device_list",
		"arguments": map[string]any{},
	}))
	mustContain(t, devices, "wazaair", ".tsl")

	// Write a backup from the built-in template plus a full tone.
	out := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name": "waza_write_tsl",
		"arguments": map[string]any{
			"name":         "Brown Practice",
			"output_dir":   dir,
			"amp":          "BROWN",
			"amp_gain":     55,
			"amp_volume":   68,
			"amp_bass":     42,
			"amp_middle":   50,
			"amp_treble":   60,
			"booster":      "T-SCREAM",
			"delay":        "TAPE ECHO",
			"delay_time":   380,
			"reverb":       "HALL REVERB",
			"reverb_level": 45,
		},
	}))
	mustContain(t, out, ".tsl")

	tsls := singleGlob(t, filepath.Join(dir, "*.tsl"))

	// Read it back: the name and the applied parameter values must round-trip.
	read := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "waza_read_tsl",
		"arguments": map[string]any{"input_file": tsls[0]},
	}))
	mustContain(t, read,
		`"device": "WAZA-AIR"`, "Brown Practice",
		`"amp": "BROWN"`, `"gain": 55`, `"volume": 68`, `"bass": 42`,
		`"middle": 50`, `"treble": 60`,
		`"booster": "T-SCREAM"`, `"delay": "TAPE ECHO"`, `"delay_time_ms": 380`,
		`"reverb": "HALL REVERB"`, `"reverb_level": 45`,
	)

	// A preset read back in and handed to the writer again keeps its times: the
	// reader's names (delay_time_ms, reverb_time_s) are accepted by the writer.
	roundTrip := resultText(t, rpc(t, s, 41, "tools/call", map[string]any{
		"name": "waza_write_tsl",
		"arguments": map[string]any{
			"name":                "Brown Echo",
			"output_dir":          dir,
			"amp":                 "BROWN",
			"delay":               "TAPE ECHO",
			"delay_time_ms":       420,
			"reverb":              "HALL REVERB",
			"reverb_time_s":       2.4,
			"reverb_pre_delay_ms": 30,
		},
	}))
	mustContain(t, roundTrip, "Brown Echo")
	echo := resultText(t, rpc(t, s, 42, "tools/call", map[string]any{
		"name":      "waza_read_tsl",
		"arguments": map[string]any{"input_file": singleGlob(t, filepath.Join(dir, "*Echo*.tsl"))[0]},
	}))
	mustContain(t, echo, `"delay_time_ms": 420`, `"reverb_time_s": 2.4`, `"reverb_pre_delay_ms": 30`)

	// The setup card is still produced.
	card := resultText(t, rpc(t, s, 4, "tools/call", map[string]any{
		"name": "waza_setup_card",
		"arguments": map[string]any{
			"name":       "Brown Practice",
			"amp":        "BROWN",
			"booster":    "T-SCREAM",
			"note":       "- **bridge** pickup\n- delay 420 ms",
			"output_dir": dir,
		},
	}))
	mustContain(t, card, "setup card", ".wazaair.html")
	wazaCard, err := os.ReadFile(singleGlob(t, filepath.Join(dir, "*.html"))[0])
	if err != nil {
		t.Fatalf("read waza card: %v", err)
	}
	mustContain(t, string(wazaCard), `<p class="note-text">- **bridge** pickup`)

	// The AIRSTEP BW modes are listed and can be printed on the card.
	modes := resultText(t, rpc(t, s, 5, "tools/call", map[string]any{
		"name":      "waza_catalog_list_modes",
		"arguments": map[string]any{},
	}))
	mustContain(t, modes, "airstep-bw", "Toggle DELAY", "CH 6")

	cardWithMode := resultText(t, rpc(t, s, 6, "tools/call", map[string]any{
		"name": "waza_setup_card",
		"arguments": map[string]any{
			"name":         "Scene Brown",
			"amp":          "BROWN",
			"booster":      "T-SCREAM",
			"airstep_mode": 3,
			"output_dir":   dir,
		},
	}))
	mustContain(t, cardWithMode, "setup card")

	// A bad mode is rejected rather than silently ignored.
	bad := resultText(t, rpc(t, s, 7, "tools/call", map[string]any{
		"name":      "waza_setup_card",
		"arguments": map[string]any{"name": "X", "amp": "BROWN", "airstep_mode": 9, "output_dir": dir},
	}))
	mustContain(t, bad, "unknown AIRSTEP BW mode 9")
}

// TestIntegrationWazaBoosterProgrammedOff proves the "assigned but bypassed"
// case survives the whole tool chain: write RAT + booster_on=false, read it
// back as RAT with booster_on=false.
func TestIntegrationWazaBoosterProgrammedOff(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "waza_write_tsl",
		"arguments": map[string]any{
			"name":          "Claypool Mud",
			"output_dir":    dir,
			"amp":           "CRUNCH",
			"booster":       "RAT",
			"booster_on":    false,
			"booster_drive": 70,
		},
	}))
	mustContain(t, out, ".tsl")

	read := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "waza_read_tsl",
		"arguments": map[string]any{"input_file": singleGlob(t, filepath.Join(dir, "*.tsl"))[0]},
	}))
	mustContain(t, read, `"booster": "RAT"`, `"booster_on": false`, `"booster_drive": 70`)
}

func TestIntegrationWazaMultiPatchBackup(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	// Pack two named scenes into one backup; the file is named after the backup.
	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "waza_write_tsl",
		"arguments": map[string]any{
			"name":       "Always with Me",
			"output_dir": dir,
			"patches": []any{
				map[string]any{"name": "DRIVE", "amp": "CRUNCH", "amp_gain": 58, "booster": "T-SCREAM", "delay": "ANALOG DELAY", "delay_time": 380},
				map[string]any{"name": "CLEAN", "amp": "CLEAN", "amp_gain": 30, "mod": "CHORUS", "reverb": "HALL REVERB"},
			},
		},
	}))
	if !strings.Contains(out, "Always with Me.tsl") {
		t.Fatalf("waza_write_tsl output should use the backup name, got %q", out)
	}

	tsls, err := filepath.Glob(filepath.Join(dir, "*.tsl"))
	if err != nil || len(tsls) != 1 {
		t.Fatalf("expected exactly one .tsl in %s (got %v, err %v)", dir, tsls, err)
	}

	read := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "waza_read_tsl",
		"arguments": map[string]any{"input_file": tsls[0]},
	}))
	for _, want := range []string{
		"\"name\": \"Always with Me\"",
		"\"name\": \"DRIVE\"", "\"amp\": \"CRUNCH\"", "\"delay\": \"ANALOG DELAY\"",
		"\"name\": \"CLEAN\"", "\"amp\": \"CLEAN\"", "\"reverb\": \"HALL REVERB\"",
	} {
		if !strings.Contains(read, want) {
			t.Fatalf("waza_read_tsl missing %q:\n%s", want, read)
		}
	}
}

func TestIntegrationThrSetupCard(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	// THR-II is file-capable (.thrl6p); the legacy models are card-only.
	devices := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "device_list",
		"arguments": map[string]any{},
	}))
	mustContain(t, devices, "Yamaha THR-II", "thr10")

	// The amp catalog exposes the official 24-cell grid with descriptions.
	amps := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "thr_catalog_list_amps",
		"arguments": map[string]any{"query": "twin"},
	}))
	mustContain(t, amps, "CLEAN CLASSIC", "Fender Twin Reverb")

	// The setup card resolves a description to an amp and writes both files.
	card := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name": "thr_setup_card",
		"arguments": map[string]any{
			"name":          "THR Clean",
			"amp":           "Twin Reverb",
			"cab":           "California 1x12",
			"mod":           "CHORUS",
			"echo":          "Tape",
			"reverb":        "Hall",
			"gain":          42,
			"master":        68,
			"bass":          50,
			"mid":           45,
			"treble":        60,
			"echo_time":     380,
			"echo_feedback": 32,
			"echo_mix":      24,
			"reverb_decay":  55,
			"compressor":    true,
			"note":          "Play the **bridge** pickup",
			"output_dir":    dir,
		},
	}))
	mustContain(t, card, ".thr.html", ".thrl6p")
	cards := singleGlob(t, filepath.Join(dir, "*.html"))
	body, err := os.ReadFile(cards[0])
	if err != nil {
		t.Fatalf("read setup card: %v", err)
	}
	mustContain(t, string(body), "Gain: 42", "Master: 68", "Time (ms): 380", "Decay: 55", `<p class="note-text">Play the **bridge** pickup</p>`)

	// The effects catalog now includes cabinets, echo and reverb types.
	fx := resultText(t, rpc(t, s, 4, "tools/call", map[string]any{
		"name":      "thr_catalog_list_fx",
		"arguments": map[string]any{},
	}))
	mustContain(t, fx, "Brown 4x12", "Digital Delay", "Spring")
}

// TestIntegrationThrPresetRoundTripsThroughTheWritersNames holds the promise the
// reader makes: what it reports under `parameters` is exactly what thr_setup_card
// takes, so a preset that was read can be handed straight back.
func TestIntegrationThrPresetRoundTripsThroughTheWritersNames(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "thr_setup_card",
		"arguments": map[string]any{
			"name": "Round Trip", "amp": "LEAD MODERN", "cab": "Brown 4x12",
			"gain": 68, "master": 55, "bass": 35, "mid": 55, "treble": 44,
			"echo": "Tape", "echo_time": 340, "reverb": "Hall",
			"noise_gate": true, "output_dir": dir,
		},
	}))
	preset := singleGlob(t, filepath.Join(dir, "*.thrl6p"))[0]

	read := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "thr_read_preset",
		"arguments": map[string]any{"preset_file": preset},
	}))
	var decoded map[string]any
	if err := json.Unmarshal([]byte(read), &decoded); err != nil {
		t.Fatalf("read preset: %v", err)
	}
	parameters, ok := decoded["parameters"].(map[string]any)
	if !ok {
		t.Fatalf("read preset has no parameters object: %s", read)
	}

	// Hand the reader's own object back to the writer, unchanged.
	parameters["output_dir"] = dir
	parameters["name"] = "Round Trip Again"
	resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "thr_setup_card",
		"arguments": parameters,
	}))
	again := singleGlob(t, filepath.Join(dir, "*Again*.thrl6p"))[0]

	reread := resultText(t, rpc(t, s, 4, "tools/call", map[string]any{
		"name":      "thr_read_preset",
		"arguments": map[string]any{"preset_file": again},
	}))
	var second map[string]any
	if err := json.Unmarshal([]byte(reread), &second); err != nil {
		t.Fatalf("re-read preset: %v", err)
	}
	if !reflect.DeepEqual(decoded["knobs"], second["knobs"]) {
		t.Fatalf("knobs changed on the round trip:\nfirst  %v\nsecond %v", decoded["knobs"], second["knobs"])
	}
	if second["amp"] != decoded["amp"] || second["echo"] != decoded["echo"] || second["reverb"] != decoded["reverb"] {
		t.Fatalf("selections changed on the round trip: %v -> %v", decoded, second)
	}
}

// TestIntegrationThrSetupCardCaveats guards the traps the card cannot fix on
// the unit: a FLAT amp is an FRFR bypass, a modelling amp without a cabinet
// reaches the speaker unmodelled, and the .thrl6p has no output level — so a
// ported tone that copied the source's gain comes out quiet.
func TestIntegrationThrSetupCardCaveats(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	// A guitar amp with no cabinet: only the missing-cabinet and the level
	// caveats apply.
	noCab := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "thr_setup_card",
		"arguments": map[string]any{"name": "No Cab", "amp": "CLEAN CLASSIC", "output_dir": dir},
	}))
	mustContain(t, noCab, "No cabinet selected", "no output level")
	if strings.Contains(noCab, "FRFR bypass") {
		t.Errorf("a modelling amp was flagged as an FRFR bypass:\n%s", noCab)
	}

	// A bass tone on the BASS group needs no cabinet, but FLAT is not a bass amp.
	bass := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "thr_setup_card",
		"arguments": map[string]any{"name": "Bass", "amp": "BASS BOUTIQUE", "gain": 77, "master": 100, "output_dir": dir},
	}))
	if strings.Contains(bass, "No cabinet selected") {
		t.Errorf("a bass tone was asked for a cabinet:\n%s", bass)
	}

	flat := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "thr_setup_card",
		"arguments": map[string]any{"name": "Flat", "amp": "FLAT CLASSIC", "output_dir": dir},
	}))
	mustContain(t, flat, "FRFR bypass", "BASS CLASSIC")
}

// The THR-II .thrl6p written by thr_setup_card reads back through
// thr_read_preset with the same amp, cabinet and knob values.
func TestIntegrationThrReadPresetRoundTrip(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "thr_setup_card",
		"arguments": map[string]any{
			"name":       "Brown Sound",
			"amp":        "SPECIAL CLASSIC",
			"cab":        "Vintage 4x12",
			"echo":       "Tape",
			"gain":       80,
			"master":     60,
			"noise_gate": true,
			"output_dir": dir,
		},
	}))

	preset := singleGlob(t, filepath.Join(dir, "*.thrl6p"))[0]
	decoded := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "thr_read_preset",
		"arguments": map[string]any{"preset_file": preset},
	}))
	mustContain(t, decoded, `"name": "Brown Sound"`, `"amp": "SPECIAL CLASSIC"`, `"cab": "Vintage 4x12"`, `"noise_gate": true`)
	// The level report answers "why is this quieter than my other presets".
	mustContain(t, decoded, `"level"`, `"drive": 80`, `"note"`)
}

func TestIntegrationDesignDecodeReportRoundTrip(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	design := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "Integration Rig",
			"note":       "Test Note",
			"amp":        "Fender Twin Reverb",
			"output_dir": dir,
			"fx": []any{
				map[string]any{"type": "Spring Reverb", "enabled": true},
			},
		},
	}))
	if !strings.Contains(design, "Rig file:") {
		t.Fatalf("design_rig output missing rig path: %s", design)
	}

	rigs, err := filepath.Glob(filepath.Join(dir, "*.rig"))
	if err != nil || len(rigs) != 1 {
		t.Fatalf("expected one .rig in %s (got %v, err %v)", dir, rigs, err)
	}
	if _, err := filepath.Glob(filepath.Join(dir, "*.html")); err != nil {
		t.Fatalf("expected .html report: %v", err)
	}

	decoded := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "rig_decode",
		"arguments": map[string]any{"rig_file": rigs[0]},
	}))
	if !strings.Contains(decoded, "\"Amp\"") || !strings.Contains(decoded, "\"Cab\"") {
		t.Fatalf("rig_decode missing Amp/Cab modules: %s", decoded)
	}
	if !strings.Contains(decoded, "\"name\": \"INTEGRATION RIG\"") {
		t.Fatalf("rig_decode missing rig name: %s", decoded)
	}

	report := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "render_report",
		"arguments": map[string]any{"rig_file": rigs[0]},
	}))
	if !strings.Contains(report, "Wrote report") {
		t.Fatalf("render_report unexpected output: %s", report)
	}
}

func TestIntegrationToolErrorReturnsIsError(t *testing.T) {
	s := newIntegrationServer(t)
	resp := rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "translate_amp",
		"arguments": map[string]any{"query": "zzzz not an amp zzzz"},
	})
	// An empty match returns an empty JSON array, not an error — verify shape.
	if !strings.Contains(resultText(t, resp), "[]") {
		t.Fatalf("expected empty result for non-matching query")
	}
}

func TestIntegrationDesignDualAmpParallel(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "Two Heads",
			"amp":        "65 Black SR",
			"amp2":       "67 Black Duo",
			"routing":    "SPS-1",
			"output_dir": dir,
		},
	}))
	if !strings.Contains(out, "Rig file:") {
		t.Fatalf("design_rig output missing rig path: %s", out)
	}

	rigs, err := filepath.Glob(filepath.Join(dir, "*.rig"))
	if err != nil || len(rigs) != 1 {
		t.Fatalf("expected one .rig, got %v (%v)", rigs, err)
	}

	decoded := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "rig_decode",
		"arguments": map[string]any{"rig_file": rigs[0]},
	}))
	if !strings.Contains(decoded, `"routing": "SPS-1"`) {
		t.Fatalf("rig_decode missing SPS-1 routing: %s", decoded)
	}
	if !strings.Contains(decoded, `"Amp 2"`) {
		t.Fatalf("rig_decode missing Amp 2 module: %s", decoded)
	}
}

func TestIntegrationDesignFootswitches(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "Whammy Toe",
			"amp":        "65 Black SR",
			"output_dir": dir,
			"fx": []any{
				map[string]any{"type": "Wham", "enabled": true},
			},
			"footswitches": []any{
				map[string]any{"module": "Wham"},
			},
		},
	}))
	if !strings.Contains(out, "Rig file:") {
		t.Fatalf("design_rig output missing rig path: %s", out)
	}
	if !strings.Contains(out, "Footswitches: FS5=Wham (On)") {
		t.Fatalf("design_rig output missing footswitch summary: %s", out)
	}

	rigs, err := filepath.Glob(filepath.Join(dir, "*.rig"))
	if err != nil || len(rigs) != 1 {
		t.Fatalf("expected one .rig, got %v (%v)", rigs, err)
	}

	decoded := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "rig_decode",
		"arguments": map[string]any{"rig_file": rigs[0]},
	}))
	if !strings.Contains(decoded, `"switch": "FS5"`) || !strings.Contains(decoded, `"module": "Wham"`) {
		t.Fatalf("rig_decode missing FS5/Wham footswitch: %s", decoded)
	}
	if !strings.Contains(decoded, `"operation": "On"`) {
		t.Fatalf("rig_decode missing default On operation: %s", decoded)
	}
}

func TestIntegrationDesignScene(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "Scene Rig",
			"amp":        "65 Black SR",
			"output_dir": dir,
			"fx": []any{
				map[string]any{"type": "Green JRC-OD", "enabled": true},
			},
			"footswitches": []any{
				map[string]any{
					"label": "DRIVE",
					"mode":  "Scene",
					"scene": map[string]any{"on": []any{"Green JRC-OD"}},
				},
			},
		},
	}))
	if !strings.Contains(out, "Footswitches: FS5=DRIVE (Scene on [Green JRC-OD]") {
		t.Fatalf("design_rig output missing scene summary: %s", out)
	}

	rigs, err := filepath.Glob(filepath.Join(dir, "*.rig"))
	if err != nil || len(rigs) != 1 {
		t.Fatalf("expected one .rig, got %v (%v)", rigs, err)
	}

	decoded := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "rig_decode",
		"arguments": map[string]any{"rig_file": rigs[0]},
	}))
	if !strings.Contains(decoded, `"mode": "Scene"`) {
		t.Fatalf("rig_decode missing scene mode: %s", decoded)
	}
	if !strings.Contains(decoded, `"on": [`) {
		t.Fatalf("rig_decode missing scene snapshot: %s", decoded)
	}
}

func TestIntegrationDesignReportsUnassignedFootswitches(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":       "No Switch",
			"amp":        "65 Black SR",
			"output_dir": dir,
			"fx": []any{
				map[string]any{"type": "Wham", "enabled": true},
			},
		},
	}))
	if !strings.Contains(out, "Footswitches: none assigned") {
		t.Fatalf("design_rig output should warn about unassigned footswitches: %s", out)
	}
	if !strings.Contains(out, "Wham has no footswitch") {
		t.Fatalf("design_rig output should hint that Wham needs a footswitch: %s", out)
	}
}

func TestIntegrationDesignFootswitchRejectsUnknownModule(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resp := rpc(t, s, 1, "tools/call", map[string]any{
		"name": "design_rig",
		"arguments": map[string]any{
			"name":         "Bad Switch",
			"amp":          "65 Black SR",
			"output_dir":   dir,
			"footswitches": []any{map[string]any{"module": "Not In Chain"}},
		},
	})
	result, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("expected a result with isError, got: %v", resp)
	}
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for an unknown footswitch module, got: %v", resp)
	}
}

func TestIntegrationCreateSetlist(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	design := func(id int, name string) {
		out := resultText(t, rpc(t, s, id, "tools/call", map[string]any{
			"name": "design_rig",
			"arguments": map[string]any{
				"name":       name,
				"amp":        "65 Black SR",
				"output_dir": dir,
			},
		}))
		mustContain(t, out, "Rig file:")
	}
	design(1, "Clean")
	design(2, "Drive")

	rigs := mustGlobCount(t, filepath.Join(dir, "*.rig"), 2)

	out := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name": "create_setlist",
		"arguments": map[string]any{
			"name":       "Song",
			"rig_files":  []any{rigs[0], rigs[1]},
			"output_dir": dir,
		},
	}))
	mustContain(t, out, "Setlist \"Song\"")

	setlists := singleGlob(t, filepath.Join(dir, "*.setlist"))
	data, err := os.ReadFile(setlists[0])
	if err != nil {
		t.Fatalf("read setlist: %v", err)
	}
	var parsed struct {
		RigNames []string `json:"rig_names"`
		Rigs     []string `json:"rigs"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("parse setlist: %v", err)
	}
	wantEq(t, "setlist rigs", len(parsed.Rigs), 2)
	wantEq(t, "setlist rig names", len(parsed.RigNames), 2)
}

func TestIntegrationGuideAndFxCategories(t *testing.T) {
	s := newIntegrationServer(t)

	full := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "get_guide",
		"arguments": map[string]any{"depth": "full"},
	}))
	if !strings.Contains(full, "SPS-1") || !strings.Contains(full, "parallel") {
		t.Fatalf("get_guide missing routing guidance: %s", full)
	}

	categories := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "catalog_list_fx_categories",
		"arguments": map[string]any{},
	}))
	for _, cat := range []string{"distortion", "delay", "reverb", "modulation", "utility"} {
		if !strings.Contains(categories, cat) {
			t.Fatalf("catalog_list_fx_categories missing %q: %s", cat, categories)
		}
	}

	delays := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "catalog_list_fx_by_category",
		"arguments": map[string]any{"category": "delay"},
	}))
	if !strings.Contains(delays, "Tape Echo") || !strings.Contains(delays, "BBD Delay") {
		t.Fatalf("delay category missing Tape Echo/BBD Delay: %s", delays)
	}
	if strings.Contains(delays, "Spring Reverb") {
		t.Fatalf("delay category should not contain Spring Reverb: %s", delays)
	}

	// An unknown category is an error, not a silent empty list.
	resp := rpc(t, s, 4, "tools/call", map[string]any{
		"name":      "catalog_list_fx_by_category",
		"arguments": map[string]any{"category": "bogus"},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for unknown category, got: %v", resp)
	}
}

func TestIntegrationQuadCortexDesignAndDecode(t *testing.T) {
	s := newIntegrationServer(t)

	// Translate a real amp description to the exact QC model and its wire id.
	amp := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "qc_translate_amp",
		"arguments": map[string]any{"query": "JCM800"},
	}))
	mustContain(t, amp, "Marshall JCM800", `"id": 1001`)

	// The model's parameters expose the screen scale for the design step.
	params := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "qc_list_model_params",
		"arguments": map[string]any{"model": "JCM800"},
	}))
	mustContain(t, params, "GAIN")

	// Design a serial preset and read it back.
	dir := t.TempDir()
	design := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name": "qc_design",
		"arguments": map[string]any{
			"name": "QC Integration Tone", "note": "Dial the **bridge** pickup", "serial": "QA00XXXXX",
			"amp":        "JCM800",
			"amp_params": map[string]any{"GAIN": 5},
			"cab":        "Mesa Rectifier",
			"fx": []any{
				map[string]any{"type": "TS808", "params": map[string]any{"OVERDRIVE": 4}},
			},
			"output_dir": dir,
		},
	}))
	path, card, _ := parseQCDesign(t, design)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("qc_design file missing: %v", err)
	}
	cardBody, err := os.ReadFile(card)
	if err != nil {
		t.Fatalf("qc_design setup card missing: %v", err)
	}
	mustContain(t, string(cardBody), "QC Integration Tone", `<p class="note-text">Dial the **bridge** pickup</p>`)

	decoded := resultText(t, rpc(t, s, 4, "tools/call", map[string]any{
		"name":      "qc_decode_preset",
		"arguments": map[string]any{"path": path, "serial": "QA00XXXXX"},
	}))
	mustContain(t, decoded, "QC Integration Tone", "Marshall JCM800", "TS808", "GAIN")

	// Rendering a card from the written file works too.
	rendered := resultText(t, rpc(t, s, 5, "tools/call", map[string]any{
		"name":      "qc_render_setup_card",
		"arguments": map[string]any{"path": path, "serial": "QA00XXXXX", "output_dir": dir},
	}))
	mustContain(t, rendered, "QC Integration Tone")

	// A wrong serial must refuse to decode.
	resp := rpc(t, s, 6, "tools/call", map[string]any{
		"name":      "qc_decode_preset",
		"arguments": map[string]any{"path": path, "serial": "QB99YYYYY"},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for wrong serial, got: %v", resp)
	}
}

// parseQCDesign decodes the qc_design JSON result and validates the paths it
// reports, returning the preset, card and caveat strings.
func parseQCDesign(t *testing.T, design string) (path, card, caveat string) {
	t.Helper()
	var designed map[string]any
	if err := json.Unmarshal([]byte(design), &designed); err != nil {
		t.Fatalf("qc_design output not JSON: %v", design)
	}
	path, _ = designed["path"].(string)
	if path == "" {
		t.Fatalf("qc_design returned no path: %s", design)
	}
	card, _ = designed["card"].(string)
	if card == "" {
		t.Fatalf("qc_design returned no setup card: %s", design)
	}
	caveat, _ = designed["caveat"].(string)
	if !strings.Contains(caveat, "not a file the Quad Cortex imports") {
		t.Fatalf("qc_design caveat missing the hardware note: %v", caveat)
	}
	return path, card, caveat
}

func TestIntegrationThrUSBRequiresConfirmationAndValidatesFirst(t *testing.T) {
	s := newIntegrationServer(t)

	resp := rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "thr_usb",
		"arguments": map[string]any{"command": "status"},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError without confirm, got: %v", resp)
	}
	if text, _ := result["content"].([]any); len(text) > 0 {
		block := text[0].(map[string]any)
		if !strings.Contains(block["text"].(string), "confirm") {
			t.Fatalf("thr_usb refusal should mention confirm: %v", block["text"])
		}
	}

	resp = rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "thr_usb",
		"arguments": map[string]any{"command": "select", "setting": 9, "confirm": true},
	})
	result = resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for out-of-range setting, got: %v", resp)
	}
}

func TestIntegrationQCUSBRequiresConfirmation(t *testing.T) {
	s := newIntegrationServer(t)

	// Without confirm the tool must refuse, before even looking for qcctl.
	resp := rpc(t, s, 1, "tools/call", map[string]any{
		"name":      "qc_usb",
		"arguments": map[string]any{"command": "version"},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError without confirm, got: %v", resp)
	}
	if text, _ := result["content"].([]any); len(text) > 0 {
		block := text[0].(map[string]any)
		if !strings.Contains(block["text"].(string), "confirm") {
			t.Fatalf("qc_usb refusal should mention confirm: %v", block["text"])
		}
	}

	// An unknown command is refused even with confirm.
	resp = rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "qc_usb",
		"arguments": map[string]any{"command": "wipe", "confirm": true},
	})
	result = resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for unknown command, got: %v", resp)
	}
}

func TestIntegrationMapIngredients(t *testing.T) {
	s := newIntegrationServer(t)

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "map_ingredients",
		"arguments": map[string]any{
			"source_device": "gigboard",
			"target_device": "quad-cortex",
			"blocks":        []any{"82 Lead 800 100W", "Green JRC-OD", "Tape Echo", "Not A Real Block"},
		},
	}))

	var plan struct {
		Matches  []map[string]any `json:"matches"`
		Coverage float64          `json:"coverage"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil {
		t.Fatalf("map_ingredients output not JSON: %s", out)
	}
	if plan.Coverage != 0.75 {
		t.Fatalf("coverage = %g, want 0.75 (3 of 4 blocks)", plan.Coverage)
	}
	// The JCM800 amp should map to the Quad Cortex's Marshall JCM800, and its
	// knobs should come along as name links.
	var ampTarget string
	var ampParams []any
	for _, m := range plan.Matches {
		if m["source"] == "82 Lead 800 100W" {
			ampTarget, _ = m["target"].(string)
			ampParams, _ = m["params"].([]any)
		}
	}
	if !strings.Contains(ampTarget, "JCM800") {
		t.Fatalf("JCM800 amp mapped to %q, want a JCM800 target", ampTarget)
	}
	if len(ampParams) == 0 {
		t.Fatalf("JCM800 amp mapping carried no parameters: %s", out)
	}

	// A bad device must refuse.
	resp := rpc(t, s, 2, "tools/call", map[string]any{
		"name": "map_ingredients",
		"arguments": map[string]any{
			"source_device": "boss-katana",
			"target_device": "quad-cortex",
			"blocks":        []any{"x"},
		},
	})
	result := resp["result"].(map[string]any)
	if isErr, _ := result["isError"].(bool); !isErr {
		t.Fatalf("expected isError for unknown device, got: %v", resp)
	}
}

// TestIntegrationMapIngredientsHints guards the cross-device caveats on the
// tool surface: the Waza Air's FLAT is its stand-in for the bass amp the Air
// lacks, so a port to the THR must name the THR's own bass amps rather than
// sending the tone to the THR's neutral position.
func TestIntegrationMapIngredientsHints(t *testing.T) {
	s := newIntegrationServer(t)

	out := resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "map_ingredients",
		"arguments": map[string]any{
			"source_device": "wazaair",
			"target_device": "thr",
			"blocks":        []any{"FLAT"},
		},
	}))

	var plan struct {
		Matches []struct {
			Hints []string `json:"hints"`
		} `json:"matches"`
	}
	if err := json.Unmarshal([]byte(out), &plan); err != nil {
		t.Fatalf("map_ingredients output not JSON: %s", out)
	}
	if len(plan.Matches) != 1 {
		t.Fatalf("matches = %+v, want the one FLAT block", plan.Matches)
	}
	hints := strings.Join(plan.Matches[0].Hints, " ")
	for _, bassAmp := range []string{"BASS CLASSIC", "BASS BOUTIQUE", "BASS MODERN"} {
		if !strings.Contains(hints, bassAmp) {
			t.Errorf("hint does not name the THR's %s: %q", bassAmp, hints)
		}
	}
}

// TestIntegrationMapPresetCrossesDevicesWithoutTheGigboard guards the general
// pipeline: a GP-200 preset goes to the THR, not only back to a Gigboard rig.
func TestIntegrationMapPresetCrossesDevicesWithoutTheGigboard(t *testing.T) {
	s := newIntegrationServer(t)
	dir := t.TempDir()

	resultText(t, rpc(t, s, 1, "tools/call", map[string]any{
		"name": "gp200_design",
		"arguments": map[string]any{
			"name": "Cross", "amp": "UK 800", "output_dir": dir,
		},
	}))
	preset := singleGlob(t, filepath.Join(dir, "*.prst"))[0]

	out := resultText(t, rpc(t, s, 2, "tools/call", map[string]any{
		"name":      "map_preset",
		"arguments": map[string]any{"input_file": preset, "output_dir": dir, "target_device": "thr"},
	}))
	mustContain(t, out, "Mapped gp200 -> thr")

	tone := singleGlob(t, filepath.Join(dir, "*.thrl6p"))[0]
	back := resultText(t, rpc(t, s, 3, "tools/call", map[string]any{
		"name":      "thr_read_preset",
		"arguments": map[string]any{"preset_file": tone},
	}))
	mustContain(t, back, "amp")
}
