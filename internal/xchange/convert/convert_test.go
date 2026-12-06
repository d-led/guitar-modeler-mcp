package convert

import (
	"os"
	"strings"
	"testing"

	gp "github.com/d-led/guitar-modeler-mcp/internal/gp200"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
)

func TestGigboardRigBecomesAGP200Preset(t *testing.T) {
	// given a Gigboard rig with a JCM800 amp, a cab and a Tube Screamer
	dir := t.TempDir()
	rigPath := writeRig(t, dir)

	// when it is converted
	result, err := GigboardToGP200(rigPath, dir)
	if err != nil {
		t.Fatalf("GigboardToGP200: %v", err)
	}

	// then the file is a readable GP-200 preset with the mapped amp
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("read %s: %v", result.Path, err)
	}
	preset, err := gp.Unmarshal(data)
	if err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	amp := gp.EffectName(preset.Blocks[3].EffectID)
	if !strings.Contains(amp, "800") {
		t.Fatalf("amp = %q, want a GP-200 JCM800", amp)
	}

	// and the report names both the mapping and every block that did not travel
	text := result.ReportText()
	for _, want := range []string{"Mapped gigboard -> gp200", "-> UK 800", "Green OD"} {
		if !strings.Contains(text, want) {
			t.Fatalf("report missing %q:\n%s", want, text)
		}
	}
	if result.Plan.Coverage != 1 {
		t.Fatalf("coverage = %g, want 1 for three mappable blocks", result.Plan.Coverage)
	}
}

func writeRig(t *testing.T, dir string) string {
	t.Helper()
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	file, err := builder.Build(rig.Spec{
		Name: "Converted",
		Blocks: []rig.Block{
			{Type: "Amp", Enabled: true, Params: map[string]any{"Type": "82 Lead 800 100W"}},
			{Type: "Cab", Enabled: true, Params: map[string]any{"CabType": "4x12 Green 25W"}},
			{Type: "Green JRC-OD", Enabled: true, Params: map[string]any{"Drive": 40.0}},
		},
	})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	path, err := file.Write(dir)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	return path
}
