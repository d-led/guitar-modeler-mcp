package convert

import (
	"strings"
	"testing"

	mk2 "github.com/d-led/guitar-modeler-mcp/internal/nuxmk2"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
)

// A preset written for a Mighty Amp unit is the QR link the app scans, stamped
// with the unit it was written for, and its payload ends at the patch level:
// the unit carries no chain order, no name and no tempo.
func TestAMightyAmpPresetIsTheQRCodeLinkTheAppScans(t *testing.T) {
	// given a rig and the 8BT MKII as the target
	rigPath := rigFixture(t, t.TempDir())
	out := t.TempDir()

	// when it is converted
	result, err := Convert(DeviceGigboard, DeviceNUXMK2, rigPath, out, "mighty8btmk2", "")
	if err != nil {
		t.Fatalf("Convert: %v", err)
	}

	// then the file is the link, stamped with the unit that wrote it
	preset, unit, err := mk2.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("the written file is not a Mighty Amp link: %v", err)
	}
	if unit.Name != "mighty8btmk2" {
		t.Errorf("the link names %s, want the 8BT MKII", unit.Display)
	}
	if !strings.HasSuffix(result.Path, ".nuxqr") {
		t.Errorf("the preset was written to %s, want a .nuxqr link", result.Path)
	}

	// and the payload stops where the unit's does
	for slot := 85; slot < mk2.NumBytes; slot++ {
		if got := preset.Byte(slot); got != 0 {
			t.Errorf("byte %d carries %d, want nothing: a MKII payload ends at the patch level", slot, got)
		}
	}
	// and the amp landed on one of the shared Mighty models
	head, _ := mk2.HeadByKey(mk2.HeadAmp)
	state := preset.Heads[head.Index]
	if !state.On {
		t.Error("the amp block the rig carries did not land on the unit")
	}
	if _, ok := mk2.EffectOn(mk2.HeadAmp, state.Model); !ok {
		t.Errorf("the amp head holds model %d, which is not a Mighty amp", state.Model)
	}
}

// A Mighty Amp link reads back into the neutral preset its heads name: the
// amplifier and the cabinet the link carries reach the chain.
func TestAMightyAmpLinkReadsIntoTheNeutralPreset(t *testing.T) {
	// given a link written from a rig
	written, err := Convert(DeviceGigboard, DeviceNUXMK2, rigFixture(t, t.TempDir()), t.TempDir(), "", "")
	if err != nil {
		t.Fatalf("Convert onto the MKII: %v", err)
	}

	// when the link is read on its own
	neutral, err := Read(DeviceNUXMK2, written.Path, "")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}

	// then the amp and the cab it holds are Mighty models in the chain
	byRole := blocksByRole(neutral)
	for _, role := range []xchange.Role{xchange.RoleAmp, xchange.RoleCab} {
		model := byRole[role]
		if model == "" {
			t.Fatalf("the link read with no %s block; it holds %v", role, byRole)
		}
		if _, ok := mk2.EffectByName(model); !ok {
			t.Errorf("the %s block is %q, which is not a Mighty Amp model", role, model)
		}
	}
}

// blocksByRole is the model each role's block carries in the neutral preset.
func blocksByRole(p xchange.Preset) map[xchange.Role]string {
	out := map[xchange.Role]string{}
	for _, node := range p.Graph.Nodes {
		if node.Block != nil {
			out[node.Block.Role] = node.Block.Model
		}
	}
	return out
}
