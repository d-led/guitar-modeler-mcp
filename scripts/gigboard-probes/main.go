// Command gigboard-probes writes the Gigboard level-probe rig set —
// a clean base rig and one-variable variants that each test one assumption of
// rig.EstimateLevel. The probe files are written into a directory (default
// rigs/probes/gigboard) together with a .setlist that steps through them in
// order, so the player can switch probes inside one continuous reamped
// recording.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/setlist"
)

const (
	ampModel = "67 Black Duo"
	cabModel = "2x12 Black Panel Duo"
	micModel = "Dyn 57"
)

// probe is one generated rig together with the question it answers.
type probe struct {
	spec   rig.Spec
	change string
}

// probes returns the probe set in the order the player steps through it.
// Every probe differs from the base in one knob, block or routing choice.
func probes() []probe {
	return []probe{
		{baseSpec("PB 01 BASE"), "reference: clean amp, GainA 25, Master 100, cab OutGain 0, InputGain 0, RigVolume 0"},
		{withMaster("PB 02 MASTER 50", 50), "amp Master 100 → 50: tests the percent-to-dB conversion"},
		{withCabOutGain("PB 03 CAB OUT -6", -6), "cab OutGain 0 → −6 dB: tests the dB knobs"},
		{withInputGain("PB 04 INPUT +6", 6), "InputGain 0 → +6 dB: tests the input-gain dB knob"},
		{withRigVolume("PB 05 RIGVOL -10", -10), "RigVolume 0 → −10 dB: tests the output trims"},
		{withVolumeBlock("PB 06 VOL 100", 100), "base + Volume block at 100: tests unity at 100%"},
		{withVolumeBlock("PB 07 VOL 50", 50), "same Volume block at 50: tests the percent conversion (expected −6 dB)"},
		{withDrive("PB 08 DRIVE OFF", false), "base + Green JRC-OD bypassed (Drive/Tone/Level 50): tests bypass transparency"},
		{withDrive("PB 09 DRIVE ON", true), "same Green JRC-OD engaged: tests the drive's level/saturation treatment"},
		{withComp("PB 10 COMP 50", 50), "base + Gray Comp at Level 50: tests the compressor's unity at 50"},
		{withComp("PB 11 COMP 100", 100), "same compressor at Level 100: expected +6 dB over Level 50"},
		{withParallel("PB 12 PAR 1 PATH", 0), "SPS-1, one active path (PathB Volume 0): reference for the parallel sum"},
		{withParallel("PB 13 PAR 2 PATHS", 100), "same SPS-1 with PathB Volume 100: tests the “louder path carries the net” sum"},
	}
}

func baseSpec(name string) rig.Spec {
	return rig.Spec{
		Name: name,
		Blocks: []rig.Block{
			{Type: "Amp", Enabled: true, Params: map[string]any{
				"Type": ampModel, "GainA": 25.0, "GainB": 25.0, "Master": 100.0,
			}},
			{Type: "Cab", Enabled: true, Params: map[string]any{
				"CabType": cabModel, "MicType": micModel, "OutGain": 0.0,
			}},
		},
	}
}

func withMaster(name string, master float64) rig.Spec {
	spec := baseSpec(name)
	spec.Blocks[0].Params["Master"] = master
	return spec
}

func withCabOutGain(name string, outGain float64) rig.Spec {
	spec := baseSpec(name)
	spec.Blocks[1].Params["OutGain"] = outGain
	return spec
}

func withInputGain(name string, inputGain float64) rig.Spec {
	spec := baseSpec(name)
	spec.InputGain = inputGain
	return spec
}

func withRigVolume(name string, volume float64) rig.Spec {
	spec := baseSpec(name)
	spec.OutputVolume = volume
	return spec
}

func withVolumeBlock(name string, volume float64) rig.Spec {
	spec := baseSpec(name)
	spec.Blocks = append(spec.Blocks, rig.Block{
		Type:    "Volume",
		Enabled: true,
		Params:  map[string]any{"Volume": volume},
	})
	return spec
}

func withDrive(name string, enabled bool) rig.Spec {
	spec := baseSpec(name)
	spec.Blocks = append([]rig.Block{{
		Type:    "Green JRC-OD",
		Enabled: enabled,
		Params:  map[string]any{"Drive": 50.0, "Tone": 50.0, "Level": 50.0},
	}}, spec.Blocks...)
	return spec
}

func withComp(name string, level float64) rig.Spec {
	spec := baseSpec(name)
	spec.Blocks = append([]rig.Block{{
		Type:    "Gray Comp",
		Enabled: true,
		Params:  map[string]any{"Sustain": 50.0, "Level": level},
	}}, spec.Blocks...)
	return spec
}

// withParallel builds an SPS-1 rig with the shared amp+cab feeding two equal
// Volume paths. pathBVolume 0 mutes path B so only one path is heard.
func withParallel(name string, pathBVolume float64) rig.Spec {
	base := baseSpec(name)
	return rig.Spec{
		Name:       name,
		Routing:    rig.RoutingSPS,
		Prefix:     base.Blocks,
		PathA:      []rig.Block{{Type: "Volume", Enabled: true, Params: map[string]any{"Volume": 100.0}}},
		PathB:      []rig.Block{{Type: "Volume", Enabled: true, Params: map[string]any{"Volume": pathBVolume}}},
		Para1Level: floatPtr(0),
		Para2Level: floatPtr(0),
	}
}

func floatPtr(v float64) *float64 { return &v }

func main() {
	out := flag.String("out", filepath.Join("rigs", "probes", "gigboard"), "output directory")
	flag.Parse()

	if err := write(*out, probes(), os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "gigboard-probes:", err)
		os.Exit(1)
	}
}

func write(dir string, list []probe, out io.Writer) error {
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		return err
	}

	entries := make([]setlist.Entry, 0, len(list))
	if _, err := fmt.Fprintf(out, "%-22s %8s  %s\n", "file", "est dB", "what it tests"); err != nil {
		return err
	}
	for _, p := range list {
		file, err := builder.Build(p.spec)
		if err != nil {
			return fmt.Errorf("%s: %w", p.spec.Name, err)
		}
		est, err := rig.EstimateLevel(file, 0)
		if err != nil {
			return fmt.Errorf("%s: %w", p.spec.Name, err)
		}
		path, err := file.Write(dir)
		if err != nil {
			return err
		}
		entries = append(entries, setlist.Entry{ID: file.ID, Name: file.Name()})
		if _, err := fmt.Fprintf(out, "%-22s %+7.1f  %s\n", filepath.Base(path), est.EstimatedLevelDB, p.change); err != nil {
			return err
		}
	}

	sl, err := setlist.New("PB Level Probes", entries)
	if err != nil {
		return err
	}
	path, err := sl.Write(dir)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "\nsetlist: %s\n", path)
	return err
}
