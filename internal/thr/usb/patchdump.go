package usb

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"

	"github.com/d-led/guitar-modeler-mcp/internal/thr"
)

// Patch-dump type words (little-endian 0x000X0000 in the file).
const (
	typeBool   = 0x00010000
	typeEnum   = 0x00020000
	typeNumber = 0x00030000
	typeString = 0x00040000
)

// Patch-dump structural tokens.
var (
	tokenStructOpen  = []byte{0x00, 0x00, 0x00, 0x80, 0x02, 0x00}
	tokenStructClose = []byte{0x02, 0x00, 0x00, 0x80, 0x00, 0x00}
	tokenUnitOpen    = []byte{0x03, 0x00, 0x00, 0x80, 0x07, 0x00}
	tokenUnitClose   = []byte{0x04, 0x00, 0x00, 0x80, 0x00, 0x00}
	tokenData        = []byte{0x01, 0x00, 0x00, 0x00, 0x01, 0x00}
	tokenMeta        = []byte{0x02, 0x00, 0x00, 0x00, 0x01, 0x00}
	tokenTokenMeta   = []byte{0x00, 0x80, 0x02, 0x00, 0x50, 0x53, 0x52, 0x50}
	tokenTokenData   = []byte{0x00, 0x80, 0x02, 0x00, 0x54, 0x52, 0x54, 0x47}
	tokenUnitType    = []byte{0x00, 0x00, 0x05, 0x00}
	tokenParCount    = []byte{0x00, 0x00, 0x06, 0x00}
	tokenPseudoVal   = []byte{0x00, 0x80, 0x07, 0x00}
	tokenPseudoType  = []byte{0x00, 0x80, 0x02, 0x00}
)

// BuildPatchDump renders a .thrl6p's engine preset as the raw patch-dump
// payload the THR-II accepts. The amp's symbol table supplies every key; the
// value encoding matches the device: 0..1 knobs become IEEE-754 float bits
// (small values cut to zero), booleans are 0/1 words, and the gate threshold is
// stored in its dB range.
func BuildPatchDump(ep thr.EnginePreset, sym *SymbolTable) ([]byte, error) {
	b := &patchBuilder{sym: sym}
	b.writeMeta(ep)
	b.writeData(ep)
	if b.err != nil {
		return nil, b.err
	}
	return b.buf.Bytes(), nil
}

// patchBuilder writes the patch dump and records the first missing-key error,
// so each section stays a short, linear sequence of writes.
type patchBuilder struct {
	buf bytes.Buffer
	sym *SymbolTable
	err error
}

func (b *patchBuilder) raw(bs ...byte) { b.buf.Write(bs) }

func (b *patchBuilder) rawBytes(bs []byte) { b.buf.Write(bs) }

func (b *patchBuilder) u16(v uint16) { b.buf.Write(binary.LittleEndian.AppendUint16(nil, v)) }

func (b *patchBuilder) u32(v uint32) { b.buf.Write(binary.LittleEndian.AppendUint32(nil, v)) }

func (b *patchBuilder) key(name string) uint16 {
	if b.err != nil {
		return 0
	}
	k, ok := b.sym.Key(name)
	if !ok {
		b.err = fmt.Errorf("symbol %q missing from the THR symbol table", name)
	}
	return k
}

func (b *patchBuilder) param(name string, typ, value uint32) {
	b.u16(b.key(name))
	b.u32(typ)
	b.u32(value)
}

func (b *patchBuilder) boolParam(name string, on bool) {
	if on {
		b.param(name, typeBool, 1)
		return
	}
	b.param(name, typeBool, 0)
}

func (b *patchBuilder) writeMeta(ep thr.EnginePreset) {
	b.rawBytes(tokenStructOpen)
	b.rawBytes(tokenMeta)
	b.rawBytes(tokenTokenMeta)
	b.u16(0)
	b.u32(typeString)
	b.u32(metaWord(len(ep.Name) + 1))
	b.buf.WriteString(ep.Name)
	b.raw(0)
	b.u16(1)
	b.u32(typeEnum)
	b.u32(metaWord(ep.Tnid))
	b.u16(2)
	b.u32(typeEnum)
	b.u32(0)
	b.u16(3)
	b.u32(typeNumber)
	b.u32(metaWord(ep.Tempo))
	b.rawBytes(tokenStructClose)
}

// metaWord turns a non-negative preset meta value into its device word.
func metaWord(v int) uint32 {
	if v < 0 {
		return 0
	}
	return uint32(v) // #nosec G115 -- v is checked non-negative
}

func (b *patchBuilder) writeData(ep thr.EnginePreset) {
	b.rawBytes(tokenStructOpen)
	b.rawBytes(tokenData)
	b.rawBytes(tokenTokenData)
	b.openUnit("GuitarProc", "Y2GuitarFlow", 11)
	b.writeGuitarProcParams(ep)
	b.writeCompressor(ep.Comp)
	b.writeAmp(ep.Amp)
	b.writeEffect(ep.Mod)
	b.writeEcho(ep.Echo)
	b.writeReverb(ep.Reverb)
	b.rawBytes(tokenUnitClose) // close GuitarProcessor
	b.rawBytes(tokenStructClose)
}

func (b *patchBuilder) openUnit(unit, typ string, count uint32) {
	b.rawBytes(tokenUnitOpen)
	b.u16(b.key(unit))
	b.rawBytes(tokenUnitType)
	b.rawBytes(tokenPseudoVal)
	b.u16(b.key(typ))
	b.rawBytes(tokenParCount)
	b.rawBytes(tokenPseudoType)
	b.u32(count)
}

func (b *patchBuilder) writeGuitarProcParams(ep thr.EnginePreset) {
	b.boolParam("FX1EnableState", ep.Comp.Enabled)
	b.boolParam("FX2EnableState", ep.Mod.Enabled)
	b.param("FX2MixState", typeNumber, knobBits(ep.Mod.WetDry))
	b.boolParam("FX3EnableState", ep.Echo.Enabled)
	b.param("FX3MixState", typeNumber, knobBits(ep.Echo.WetDry))
	b.boolParam("FX4EnableState", ep.Reverb.Enabled)
	b.param("FX4WetSendState", typeNumber, knobBits(ep.Reverb.WetDry))
	b.boolParam("GateEnableState", ep.Gate.Enabled)
	b.param("SpkSimTypeState", typeEnum, metaWord(ep.Cab))
	b.param("DecayState", typeNumber, knobBits(ep.Gate.Decay))
	b.param("ThreshState", typeNumber, thresholdBits(ep.Gate.Thresh))
}

func (b *patchBuilder) writeCompressor(c thr.EngineCompressor) {
	b.openUnit("FX1", "RedComp", 2)
	b.param("LevelState", typeNumber, knobBits(c.Level))
	b.param("SustainState", typeNumber, knobBits(c.Sustain))
	b.rawBytes(tokenUnitClose)
}

func (b *patchBuilder) writeAmp(a thr.EngineAmp) {
	b.openUnit("Amp", a.Asset, 5)
	b.param("BassState", typeNumber, knobBits(a.Bass))
	b.param("DriveState", typeNumber, knobBits(a.Drive))
	b.param("MasterState", typeNumber, knobBits(a.Master))
	b.param("MidState", typeNumber, knobBits(a.Mid))
	b.param("TrebleState", typeNumber, knobBits(a.Treble))
	b.rawBytes(tokenUnitClose)
}

func (b *patchBuilder) writeEffect(m thr.EngineMod) {
	switch m.Asset {
	case "Phaser":
		b.openUnit("FX2", m.Asset, 2)
		b.param("FeedbackState", typeNumber, knobBits(m.Feedback))
		b.param("FreqState", typeNumber, knobBits(m.Speed))
	case "BiasTremolo":
		b.openUnit("FX2", m.Asset, 2)
		b.param("DepthState", typeNumber, knobBits(m.Depth))
		b.param("SpeedState", typeNumber, knobBits(m.Speed))
	case "L6Flanger":
		b.openUnit("FX2", m.Asset, 2)
		b.param("DepthState", typeNumber, knobBits(m.Depth))
		b.param("FreqState", typeNumber, knobBits(m.Freq))
	case "StereoSquareChorus":
		b.openUnit("FX2", m.Asset, 4)
		b.param("DepthState", typeNumber, knobBits(m.Depth))
		b.param("FeedbackState", typeNumber, knobBits(m.Feedback))
		b.param("FreqState", typeNumber, knobBits(m.Freq))
		b.param("PreState", typeNumber, knobBits(m.Pre))
	default:
		b.err = fmt.Errorf("unknown EFFECT asset %q", m.Asset)
		return
	}
	b.rawBytes(tokenUnitClose)
}

func (b *patchBuilder) writeEcho(e thr.EngineEcho) {
	b.openUnit("FX3", e.Asset, 4)
	b.param("BassState", typeNumber, knobBits(e.Bass))
	b.param("FeedbackState", typeNumber, knobBits(e.Feedback))
	b.param("TimeState", typeNumber, knobBits(e.Time))
	b.param("TrebleState", typeNumber, knobBits(e.Treble))
	b.rawBytes(tokenUnitClose)
}

func (b *patchBuilder) writeReverb(r thr.EngineReverb) {
	switch r.Asset {
	case "StandardSpring":
		b.openUnit("FX4", r.Asset, 2)
		b.param("TimeState", typeNumber, knobBits(r.Time))
		b.param("ToneState", typeNumber, knobBits(r.Tone))
	case "LargePlate1", "ReallyLargeHall", "SmallRoom1":
		b.openUnit("FX4", r.Asset, 3)
		b.param("DecayState", typeNumber, knobBits(r.Decay))
		b.param("PreDelayState", typeNumber, knobBits(r.PreDelay))
		b.param("ToneState", typeNumber, knobBits(r.Tone))
	default:
		b.err = fmt.Errorf("unknown REVERB asset %q", r.Asset)
		return
	}
	b.rawBytes(tokenUnitClose)
}

// knobBits is the device's normalized-value encoding: the IEEE-754 bits of a
// 0..1 value, with values below the device's own cutoff stored as zero.
func knobBits(v float64) uint32 {
	bits := math.Float32bits(float32(v))
	if bits < 999277251 {
		return 0
	}
	return bits
}

// thresholdBits encodes the gate threshold from its .thrl6p decibel value into
// the device's [-96..0] dB float range, with the same 0.4 offset and clamping
// the reference implementation uses.
func thresholdBits(threshDB float64) uint32 {
	ui := 100.0 + (100.0/96.0)*threshDB
	v := float32(-(100.0-ui)*96.0/100.0 + 0.4)
	bits := math.Float32bits(v)
	if bits < 0xbe500000 {
		return 0
	}
	if bits > 0xc2c00000 {
		return 0xc2c00000
	}
	return bits
}

// patchUploadFrames wraps a patch dump in the B-command upload sequence: one
// header frame carrying the total lengths and the target slot, then 210-byte
// body frames. The body frames all share counter 7, matching the device's
// upload expectations.
func patchUploadFrames(data []byte, slot uint32, model byte) [][]byte {
	header := wordPayload(0x0d, metaWord(len(data)+20), slot, metaWord(len(data)+12), 0, 1, 0)
	frames := [][]byte{encodeFrame(model, familyCommand, requestRead, 0x06, 0, header)}

	const sliceSize = 210
	for i, idx := 0, byte(0); i < len(data); i, idx = i+sliceSize, idx+1 {
		end := i + sliceSize
		if end > len(data) {
			end = len(data)
		}
		frames = append(frames, encodeFrame(model, familyCommand, requestRead, 7, idx%128, data[i:end]))
	}
	return frames
}
