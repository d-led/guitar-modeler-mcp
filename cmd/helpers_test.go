package cmd

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func TestInferDevice(t *testing.T) {
	for _, tc := range []struct {
		path string
		want string
	}{
		{"tone.mo", "mooer"},
		{"TONE.MO", "mooer"},
		{"tone.rig", "gigboard"},
		{"no-ext", "gigboard"},
	} {
		if got := inferDevice(tc.path); got != tc.want {
			t.Fatalf("inferDevice(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}

func TestQueryWords(t *testing.T) {
	if got := queryWords([]string{"foxy", "30"}); got != "foxy 30" {
		t.Fatalf("queryWords = %q, want the words joined", got)
	}
	if got := queryWords(nil); got != "" {
		t.Fatalf("queryWords(nil) = %q, want empty", got)
	}
}

func TestParseFXFlags(t *testing.T) {
	fx, err := parseFXFlags(`[{"type":"Tape Echo","enabled":true}]`)
	if err != nil {
		t.Fatalf("parseFXFlags: %v", err)
	}
	if len(fx) != 1 || fx[0].Type != "Tape Echo" || !fx[0].Enabled {
		t.Fatalf("parseFXFlags = %+v", fx)
	}
	if fx, err := parseFXFlags(""); err != nil || fx != nil {
		t.Fatalf("parseFXFlags(\"\") = %v, %v; want nil, nil", fx, err)
	}
	if _, err := parseFXFlags("not json"); err == nil {
		t.Fatal("parseFXFlags accepted invalid JSON")
	}
}

// TestParseFXFlagsDefaultsEnabled pins that an omitted "enabled" means on,
// matching the MCP design_rig tool's argBool default.
func TestParseFXFlagsDefaultsEnabled(t *testing.T) {
	fx, err := parseFXFlags(`[{"type":"Tape Echo"}]`)
	if err != nil {
		t.Fatalf("parseFXFlags (no enabled): %v", err)
	}
	if len(fx) != 1 || !fx[0].Enabled {
		t.Fatalf("parseFXFlags without enabled should default to on, got %+v", fx)
	}
}

func TestParseFootswitchFlags(t *testing.T) {
	sw, err := parseFootswitchFlags(`[{"module":"Wham"}]`)
	if err != nil {
		t.Fatalf("parseFootswitchFlags: %v", err)
	}
	if len(sw) != 1 || sw[0].Module != "Wham" {
		t.Fatalf("parseFootswitchFlags = %+v", sw)
	}
	if _, err := parseFootswitchFlags("bad"); err == nil {
		t.Fatal("parseFootswitchFlags accepted invalid JSON")
	}
}

func TestSupportedDevices(t *testing.T) {
	byName := make(map[string]devices.Info, 18)
	for _, d := range supportedDevices() {
		byName[d.Name] = d
	}
	if len(byName) != 18 {
		t.Fatalf("supportedDevices returned %d devices, want 18", len(byName))
	}

	tests := []struct {
		name   string
		fileEx bool
		ext    string
		desc   string
	}{
		{"gigboard", true, ".rig", ""},
		{"ge200", true, ".mo", ""},
		{"ge150", true, ".mo", ""},
		{"ge100pro", true, ".mo", ""},
		{"wazaair", true, ".tsl", "BOSS Waza Air"},
		{"thr", true, ".thrl6p", "Yamaha THR-II"},
		{"quad-cortex", false, "", "Neural DSP Quad Cortex"},
		{"gp200", true, ".prst", "Valeton GP-200"},
		{"gp200lt", true, ".prst", "Valeton GP-200 LT"},
		{"mightyplugpro", true, ".mppropatch", "NUX Mighty Plug Pro"},
		{"mightyspace", true, ".mspatch", "NUX Mighty Space"},
		{"mighty40mk2", true, ".nuxqr", "NUX Mighty 40 MKII"},
		{"mightylitemk2", true, ".nuxqr", "NUX Mighty Lite MKII"},
		{"mighty8btmk2", true, ".nuxqr", "NUX Mighty 8BT MKII"},
	}
	for _, tc := range tests {
		g, ok := byName[tc.name]
		if !ok {
			t.Errorf("device %q missing from supportedDevices", tc.name)
			continue
		}
		if g.FileExchange != tc.fileEx || g.FileExt != tc.ext {
			t.Errorf("%s = %+v, want FileExchange=%v FileExt=%q", tc.name, g, tc.fileEx, tc.ext)
		}
		if tc.desc != "" && g.Description != tc.desc {
			t.Errorf("%s Description = %q, want %q", tc.name, g.Description, tc.desc)
		}
	}
}

func TestMapRefusesASourceThatContradictsTheFile(t *testing.T) {
	// given a .mo, which is a Mooer preset, and --from gigboard
	src, dst, err := resolveMapDevices("tone.mo", convert.DeviceGigboard, convert.DeviceTHR)

	// then the contradiction is named instead of surfacing as a parse error
	if err == nil {
		t.Fatalf("resolveMapDevices accepted %q -> %q for a Mooer preset", src, dst)
	}
	if !strings.Contains(err.Error(), "mooer preset") || !strings.Contains(err.Error(), ".mo") {
		t.Fatalf("error %q does not name the file's own device", err)
	}
}

func TestMapAcceptsASourceTheFileAgreesWith(t *testing.T) {
	// given a .prst and matching --from, and an extension that names no device
	cases := []struct{ path, from string }{
		{"tone.prst", convert.DeviceGP200},
		{"tone.txt", convert.DeviceTHR},
	}
	for _, tc := range cases {
		if _, _, err := resolveMapDevices(tc.path, tc.from, convert.DeviceGigboard); err != nil {
			t.Fatalf("resolveMapDevices(%q, %q): %v", tc.path, tc.from, err)
		}
	}
}
