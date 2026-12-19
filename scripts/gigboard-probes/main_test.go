package main

import (
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"
	"github.com/d-led/guitar-modeler-mcp/internal/headrush/rig"
)

type builtProbe struct {
	file  *rig.RigFile
	level rig.LevelEstimate
}

func buildProbes(t *testing.T) map[string]builtProbe {
	t.Helper()
	builder, err := rig.NewBuilder(catalog.New())
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	built := make(map[string]builtProbe)
	for _, p := range probes() {
		file, err := builder.Build(p.spec)
		if err != nil {
			t.Fatalf("build %q: %v", p.spec.Name, err)
		}
		level, err := rig.EstimateLevel(file, 0)
		if err != nil {
			t.Fatalf("estimate %q: %v", p.spec.Name, err)
		}
		built[file.Name()] = builtProbe{file: file, level: level}
	}
	return built
}

func TestProbesMatchTheEstimatorsExpectedDeltas(t *testing.T) {
	built := buildProbes(t)

	cases := []struct {
		from, to string
		want     float64 // dB, the estimator's predicted change
	}{
		{"PB 01 BASE", "PB 02 MASTER 50", -6.0},
		{"PB 01 BASE", "PB 03 CAB OUT -6", -6.0},
		{"PB 01 BASE", "PB 04 INPUT +6", 6.0},
		{"PB 01 BASE", "PB 05 RIGVOL -10", -10.0},
		{"PB 01 BASE", "PB 06 VOL 100", 0.0},
		{"PB 06 VOL 100", "PB 07 VOL 50", -6.0},
		{"PB 01 BASE", "PB 08 DRIVE OFF", 0.0},
		{"PB 08 DRIVE OFF", "PB 09 DRIVE ON", -6.0},
		{"PB 01 BASE", "PB 10 COMP 50", 0.0},
		{"PB 10 COMP 50", "PB 11 COMP 100", 6.0},
		{"PB 12 PAR 1 PATH", "PB 13 PAR 2 PATHS", 0.0},
	}
	for _, c := range cases {
		got := built[c.to].level.EstimatedLevelDB - built[c.from].level.EstimatedLevelDB
		if math.Abs(got-c.want) > 0.15 {
			t.Errorf("%s → %s: estimated delta = %+.1f dB, want %+.1f dB", c.from, c.to, got, c.want)
		}
	}
}

func TestBaseCarriesOnlyTheCleanAmpAndCab(t *testing.T) {
	base := describe(t, buildProbes(t)["PB 01 BASE"].file)

	if base.InputGain != 0 || base.OutputVolume != 0 {
		t.Fatalf("base levels = input %v dB, output %v dB; want 0/0", base.InputGain, base.OutputVolume)
	}
	if len(base.Modules) != 2 || base.Modules[0].Name != "Amp" || base.Modules[1].Name != "Cab" {
		t.Fatalf("base modules = %v, want [Amp Cab]", moduleNames(base))
	}
	amp := base.Modules[0].Params
	if amp["GainA"] != 25.0 || amp["GainB"] != 25.0 || amp["Master"] != 100.0 {
		t.Fatalf("base amp = %v, want GainA/GainB 25, Master 100", amp)
	}
	if got := base.Modules[1].Params["OutGain"]; got != 0.0 {
		t.Fatalf("base cab OutGain = %v, want 0", got)
	}
}

func TestEachProbeCarriesItsOneNamedChange(t *testing.T) {
	built := buildProbes(t)

	cases := []struct {
		name  string
		check func(t *testing.T, s rig.Summary)
	}{
		{"PB 02 MASTER 50", func(t *testing.T, s rig.Summary) {
			wantParam(t, module(t, s, "Amp"), "Master", 50.0)
		}},
		{"PB 03 CAB OUT -6", func(t *testing.T, s rig.Summary) {
			wantParam(t, module(t, s, "Cab"), "OutGain", -6.0)
		}},
		{"PB 04 INPUT +6", func(t *testing.T, s rig.Summary) {
			if s.InputGain != 6 {
				t.Fatalf("input_gain = %v, want 6", s.InputGain)
			}
		}},
		{"PB 05 RIGVOL -10", func(t *testing.T, s rig.Summary) {
			if s.OutputVolume != -10 {
				t.Fatalf("output_volume = %v, want -10", s.OutputVolume)
			}
		}},
		{"PB 06 VOL 100", func(t *testing.T, s rig.Summary) {
			wantParam(t, module(t, s, "Volume"), "Volume", 100.0)
		}},
		{"PB 07 VOL 50", func(t *testing.T, s rig.Summary) {
			wantParam(t, module(t, s, "Volume"), "Volume", 50.0)
		}},
		{"PB 08 DRIVE OFF", func(t *testing.T, s rig.Summary) {
			wantOff(t, module(t, s, "Green JRC-OD"))
		}},
		{"PB 09 DRIVE ON", func(t *testing.T, s rig.Summary) {
			drive := module(t, s, "Green JRC-OD")
			if !drive.On {
				t.Fatal("Green JRC-OD is bypassed, want engaged")
			}
		}},
		{"PB 10 COMP 50", func(t *testing.T, s rig.Summary) {
			wantParam(t, module(t, s, "Gray Comp"), "Level", 50.0)
		}},
		{"PB 11 COMP 100", func(t *testing.T, s rig.Summary) {
			wantParam(t, module(t, s, "Gray Comp"), "Level", 100.0)
		}},
		{"PB 12 PAR 1 PATH", func(t *testing.T, s rig.Summary) {
			wantParallel(t, s, 0.0)
		}},
		{"PB 13 PAR 2 PATHS", func(t *testing.T, s rig.Summary) {
			wantParallel(t, s, 100.0)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			c.check(t, describe(t, built[c.name].file))
		})
	}
}

func TestProbeNamesAreNotTruncatedOnTheDevice(t *testing.T) {
	built := buildProbes(t)
	for _, p := range probes() {
		name := built[strings.ToUpper(p.spec.Name)].file.Name()
		if name != strings.ToUpper(p.spec.Name) {
			t.Errorf("stored name = %q, want %q (truncated?)", name, strings.ToUpper(p.spec.Name))
		}
		if len(name) > rig.NameLimit {
			t.Errorf("%q is %d chars, limit %d", name, len(name), rig.NameLimit)
		}
	}
}

func TestWriteEmitsEveryRigAndASetlist(t *testing.T) {
	dir := t.TempDir()
	if err := write(dir, probes(), io.Discard); err != nil {
		t.Fatalf("write: %v", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	rigs, setlists := 0, 0
	for _, e := range entries {
		switch filepath.Ext(e.Name()) {
		case ".rig":
			rigs++
		case ".setlist":
			setlists++
		}
	}
	if rigs != len(probes()) {
		t.Errorf("wrote %d .rig files, want %d", rigs, len(probes()))
	}
	if setlists != 1 {
		t.Errorf("wrote %d .setlist files, want 1", setlists)
	}
}

func describe(t *testing.T, file *rig.RigFile) rig.Summary {
	t.Helper()
	s, err := rig.Describe(file)
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	return s
}

func module(t *testing.T, s rig.Summary, name string) rig.SummaryModule {
	t.Helper()
	for _, m := range s.Modules {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("module %q missing from %v", name, moduleNames(s))
	return rig.SummaryModule{}
}

func wantParam(t *testing.T, m rig.SummaryModule, key string, want float64) {
	t.Helper()
	if got := m.Params[key]; got != want {
		t.Fatalf("%s %s = %v, want %v", m.Name, key, got, want)
	}
}

func wantOff(t *testing.T, m rig.SummaryModule) {
	t.Helper()
	if m.On {
		t.Fatalf("%s is engaged, want bypassed", m.Name)
	}
}

func wantParallel(t *testing.T, s rig.Summary, pathBVolume float64) {
	t.Helper()
	if s.Routing != "SPS-1" {
		t.Fatalf("routing = %q, want SPS-1", s.Routing)
	}
	if s.Mixer.Para1Level != 0 || s.Mixer.Para2Level != 0 {
		t.Fatalf("mixer levels = %v/%v, want 0/0", s.Mixer.Para1Level, s.Mixer.Para2Level)
	}
	wantParam(t, module(t, s, "Volume"), "Volume", 100.0)
	wantParam(t, module(t, s, "Volume 2"), "Volume", pathBVolume)
}

func moduleNames(s rig.Summary) []string {
	names := make([]string, 0, len(s.Modules))
	for _, m := range s.Modules {
		names = append(names, m.Name)
	}
	return names
}
