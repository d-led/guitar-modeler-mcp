package usb

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/thr"
)

var patchSymbolNames = []string{
	"GuitarProc", "Y2GuitarFlow", "FX1EnableState", "FX2EnableState", "FX2MixState",
	"FX3EnableState", "FX3MixState", "FX4EnableState", "FX4WetSendState", "GateEnableState",
	"SpkSimTypeState", "DecayState", "ThreshState",
	"FX1", "RedComp", "LevelState", "SustainState",
	"Amp", "THR10C_Deluxe", "BassState", "DriveState", "MasterState", "MidState", "TrebleState",
	"FX2", "StereoSquareChorus", "DepthState", "FeedbackState", "FreqState", "PreState",
	"FX3", "TapeEcho", "TimeState", "TrebleState",
	"FX4", "StandardSpring", "ToneState", "PreDelayState",
	"LargePlate1",
}

func testSymbolTable(t *testing.T) *SymbolTable {
	t.Helper()
	sym, err := ParseSymbolTable(syntheticSymbolTable(patchSymbolNames...))
	if err != nil {
		t.Fatalf("ParseSymbolTable: %v", err)
	}
	return sym
}

func sampleEnginePreset() thr.EnginePreset {
	return thr.EnginePreset{
		Name:   "Test Patch",
		Tnid:   7,
		Tempo:  120,
		Amp:    thr.EngineAmp{Asset: "THR10C_Deluxe", Drive: 0.5, Bass: 0.25, Mid: 0.5, Treble: 0.75, Master: 1.0},
		Cab:    7,
		Comp:   thr.EngineCompressor{Enabled: true, Sustain: 0.4, Level: 0.6},
		Mod:    thr.EngineMod{Asset: "StereoSquareChorus", Enabled: true, WetDry: 0.3, Depth: 0.4, Feedback: 0.5, Freq: 0.6, Pre: 0.2},
		Echo:   thr.EngineEcho{Asset: "TapeEcho", Enabled: false, WetDry: 0.2, Time: 0.5, Bass: 0.1, Treble: 0.9, Feedback: 0.3},
		Reverb: thr.EngineReverb{Asset: "StandardSpring", Enabled: true, WetDry: 0.4, Time: 0.7, Tone: 0.6},
		Gate:   thr.EngineGate{Enabled: true, Thresh: -32.64, Decay: 0.5},
	}
}

func TestBuildPatchDumpCarriesTheMetaAndUnitStructure(t *testing.T) {
	sym := testSymbolTable(t)
	dump, err := BuildPatchDump(sampleEnginePreset(), sym)
	if err != nil {
		t.Fatalf("BuildPatchDump: %v", err)
	}
	if !bytes.HasPrefix(dump, append(append([]byte{}, tokenStructOpen...), tokenMeta...)) {
		t.Fatalf("dump does not open with the meta structure:\n%x", dump[:24])
	}
	if !bytes.HasSuffix(dump, append(append([]byte{}, tokenUnitClose...), tokenStructClose...)) {
		t.Fatalf("dump does not close with GuitarProcessor + data")
	}
	if !bytes.Contains(dump, append(append([]byte{}, tokenTokenMeta...), 0, 0, 0, 0, 4, 0)) {
		t.Fatal("meta token does not lead into the patch-name string")
	}
	if !bytes.Contains(dump, append([]byte("Test Patch"), 0)) {
		t.Fatal("dump missing the patch name")
	}
}

func TestBuildPatchDumpEncodesParamsWithTheDeviceTypes(t *testing.T) {
	sym := testSymbolTable(t)
	dump, err := BuildPatchDump(sampleEnginePreset(), sym)
	if err != nil {
		t.Fatalf("BuildPatchDump: %v", err)
	}

	assertParam := func(name string, typ, value uint32) {
		t.Helper()
		k, _ := sym.Key(name)
		want := make([]byte, 10)
		binary.LittleEndian.PutUint16(want[0:2], k)
		binary.LittleEndian.PutUint32(want[2:6], typ)
		binary.LittleEndian.PutUint32(want[6:10], value)
		if !bytes.Contains(dump, want) {
			t.Fatalf("param %s (%x) not found with type 0x%08x value 0x%08x", name, k, typ, value)
		}
	}

	assertParam("MasterState", typeNumber, knobBits(1.0))
	assertParam("SpkSimTypeState", typeEnum, 7)
	assertParam("ThreshState", typeNumber, thresholdBits(-32.64))
	assertParam("FX2EnableState", typeBool, 1)
	assertParam("FX3EnableState", typeBool, 0)
	assertParam("FX2MixState", typeNumber, knobBits(0.3))

	ampUnitKey, _ := sym.Key("Amp")
	ampAssetKey, _ := sym.Key("THR10C_Deluxe")
	unit := append([]byte{}, tokenUnitOpen...)
	unit = append(unit, byte(ampUnitKey), byte(ampUnitKey>>8))
	unit = append(unit, tokenUnitType...)
	unit = append(unit, tokenPseudoVal...)
	unit = append(unit, byte(ampAssetKey), byte(ampAssetKey>>8))
	if !bytes.Contains(dump, unit) {
		t.Fatal("dump missing the Amp unit with its asset key")
	}
}

func TestBuildPatchDumpRefusesAnUnknownEffectAsset(t *testing.T) {
	sym := testSymbolTable(t)
	ep := sampleEnginePreset()
	ep.Mod.Asset = "UnknownPedal"
	if _, err := BuildPatchDump(ep, sym); err == nil {
		t.Fatal("accepted an unknown EFFECT asset")
	}
}

func TestKnobBitsCutsTinyValuesAndKeepsFloatBits(t *testing.T) {
	if got := knobBits(0); got != 0 {
		t.Fatalf("knobBits(0) = %d, want 0", got)
	}
	if got := knobBits(0.0039); got != 0 {
		t.Fatalf("knobBits(0.0039) = %d, want 0 (below the device cutoff)", got)
	}
	if got, want := knobBits(0.5), math.Float32bits(0.5); got != want {
		t.Fatalf("knobBits(0.5) = 0x%08x, want 0x%08x", got, want)
	}
}

func TestBuildPatchDumpWithCachedTableAndARealPreset(t *testing.T) {
	symRaw, err := cachedSymbolTable()
	if err != nil {
		t.Skip("no cached THR symbol table on this machine")
	}
	sym, err := ParseSymbolTable(symRaw)
	if err != nil {
		t.Fatalf("the cached symbol table does not parse: %v", err)
	}
	if sym.Count() < 300 {
		t.Fatalf("cached symbol table has only %d entries", sym.Count())
	}
	data, err := os.ReadFile(filepath.Join("..", "testdata", "kj1.thrl6p"))
	if err != nil {
		t.Skipf("real preset fixture unavailable: %v", err)
	}
	ep, err := thr.UnmarshalThrl6pEngine(data)
	if err != nil {
		t.Fatalf("UnmarshalThrl6pEngine: %v", err)
	}
	dump, err := BuildPatchDump(ep, sym)
	if err != nil {
		t.Fatalf("BuildPatchDump with the device table: %v", err)
	}
	if len(dump) < 300 {
		t.Fatalf("dump is only %d bytes", len(dump))
	}
	for i, frame := range patchUploadFrames(dump, 0xffffffff, 0x00) {
		if len(frame) > 256 {
			t.Fatalf("frame %d is %d bytes, too long for one CoreMIDI packet", i, len(frame))
		}
	}
}

func TestPatchUploadFramesSplitIntoHeaderAnd210ByteBodies(t *testing.T) {
	data := make([]byte, 500)
	frames := patchUploadFrames(data, 0xffffffff, 0x00)
	if len(frames) != 4 {
		t.Fatalf("frames = %d, want 1 header + 3 slices", len(frames))
	}
	header, ok := parseFrame(frames[0])
	if !ok {
		t.Fatal("header frame did not decode")
	}
	if got := binary.LittleEndian.Uint32(header.payload[0:4]); got != 0x0d {
		t.Fatalf("header opcode = %d, want 0x0d", got)
	}
	if got := binary.LittleEndian.Uint32(header.payload[8:12]); got != 0xffffffff {
		t.Fatalf("header slot = 0x%08x, want active settings", got)
	}
	wantLens := []int{210, 210, 80}
	for i, frame := range frames[1:] {
		body, ok := parseFrame(frame)
		if !ok {
			t.Fatalf("body frame %d did not decode", i)
		}
		if int(body.index) != i {
			t.Fatalf("body frame index = %d, want %d", body.index, i)
		}
		if len(body.payload) != wantLens[i] {
			t.Fatalf("body frame %d length = %d, want %d", i, len(body.payload), wantLens[i])
		}
	}
}
