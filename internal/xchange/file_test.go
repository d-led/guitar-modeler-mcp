package xchange

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestAPresetSurvivesAFileRoundTrip(t *testing.T) {
	preset := serialPreset()
	preset.Graph.Nodes[1].Block.Hint = &Hint{
		Ingredient: "highgain",
		Reason:     "harmonic richness 18.6 dB",
		Measured:   map[string]float64{"gain": 68},
		Candidates: []Candidate{{Model: "99 PV51 II Lead", Score: 1, Tags: []string{"highgain"}}},
	}
	path := filepath.Join(t.TempDir(), "brown.ir.json")

	if err := WriteFile(path, preset); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	read, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !reflect.DeepEqual(read, preset) {
		t.Fatalf("read back %+v, want the preset that was written %+v", read, preset)
	}
}

func TestAFileOfAnotherVersionIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "future.ir.json")
	data := `{"version": 9999, "name": "Later"}` + "\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}

	_, err := ReadFile(path)
	if err == nil || !strings.Contains(err.Error(), "version") {
		t.Fatalf("ReadFile = %v, want a version error", err)
	}
}

func TestAFileThatIsNotAPresetIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.ir.json")
	if err := os.WriteFile(path, []byte("not json at all\n"), 0o600); err != nil {
		t.Fatalf("write the fixture: %v", err)
	}

	if _, err := ReadFile(path); err == nil {
		t.Fatal("ReadFile read a file that is not a preset")
	}
}

func TestAPresetThatWouldNotReadBackIsNotWritten(t *testing.T) {
	preset := serialPreset()
	preset.Version = 0
	path := filepath.Join(t.TempDir(), "broken.ir.json")

	if err := WriteFile(path, preset); err == nil {
		t.Fatal("WriteFile wrote a preset this build cannot read back")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("a refused write must leave no file behind, stat err = %v", err)
	}
}
