package mooer

import (
	"bytes"
	_ "embed"
	"encoding/binary"
	"fmt"
)

// The GE200 .mo format is structurally different from the GE150 Pro Li .mo
// format (which is what the rest of this package was reverse-engineered from).
// The GE200 layout, cross-checked against a real device export and the
// independent implementations (sonnm's mooer.php, sidekickDan/mooerMoConvert,
// MooerManager's MooerParser):
//
//	0x000..0x1FB  header — implementation artifacts of the GE200 editor; a
//	              zeroed header with byte 1 = 8 and byte 8 = 1 loads fine.
//	0x1FC..0x1FD  checksum = sum of bytes 0x200..0x7FF (little-endian u16).
//	0x1FE..0x1FF  0x01 0x00 — the device rejects a preset that carries 0x00 here.
//	0x200..0x209  chain order: 9 module ids (1=FX … 9=REVERB) in signal order,
//	              then a trailing slot the device keeps for the rhythm block (0).
//	0x20A..0x20B  a big-endian size word the device does not interpret.
//	0x20C..0x21B  preset name, 16 bytes null-padded.
//	0x21C..0x263  9 modules × 8 bytes: [type+1, switch, 6 param bytes].
//	0x35E..0x35F  delay time, little-endian u16 milliseconds.
//	0x360..0x361  the two-head delay's second head time, same encoding.
const (
	ge200FileSize    = 0x800 // 2048
	ge200NameSize    = 16
	ge200NameOff     = 524 // 0x20C
	ge200ModulesOff  = 540 // 0x21C
	ge200ModuleSize  = 8
	ge200OrderOff    = 512 // 0x200
	ge200OrderSize   = 10
	ge200ChecksumOff = 508 // 0x1FC
	ge200HeaderOff   = 510 // 0x1FE: 0x01 marks a device-accepted preset
	ge200DelayOff    = 862 // 0x35E
	ge200DelayBOff   = 864 // 0x360
)

// Where the two delay models that carry an extra knob sit in the list. A preset stores
// the index, so a test holds these to the catalogue: a list that grows or reorders
// without them would put a threshold in a two-head preset and a second time in a
// delay that has none.
const (
	delayDynamic uint8 = 7
	delayTwoHead uint8 = 8
)

// delayTimeB is the second head's time as the record keeps it: the model's own value
// for the two-head delay, and zero on every model that has no second head, which is
// what the device's editor leaves in an unused field.
func delayTimeB(d Delay) uint16 {
	if d.Type == delayTwoHead {
		return d.TimeBMS
	}
	return 0
}

// ge200ModuleOrder matches ModuleOrder: the nine modules in their fixed
// on-wire positions (ids 1..9).
var ge200ModuleOrder = []string{"fx", "od", "amp", "cab", "ns", "eq", "mod", "delay", "reverb"}

// ge200DefaultOrder is the GE200's default signal chain: the noise gate first,
// then FX, DS, AMP, CAB, EQ, MOD, DELAY, REVERB, and a trailing 0 in the slot
// the device keeps for the rhythm block (which the chain excludes).
var ge200DefaultOrder = [ge200OrderSize]uint8{5, 1, 2, 3, 4, 6, 7, 8, 9, 0}

// ge200Template is a real GE200 single-preset export ("P133-80S ROCK.mo"),
// kept verbatim so that everything we do not model — the editor's header, the
// flag at 0x1FE, the size word, the bytes after the modules and the tail —
// carries a device-accepted value instead of being invented. A preset written
// from it differs from the device's own output only in the fields we patch
// (name, chain order, modules, delay time, checksum).
//
//go:embed ge200-template.mo
var ge200Template []byte

// ge200Codec is the GE200 .mo layout. Its exports carry the 0x08/0x01 magic
// bytes at the head, which is what Match looks for.
type ge200Codec struct{}

func (ge200Codec) Marshal(p Preset) []byte { return marshalGE200(p) }

func (ge200Codec) Unmarshal(data []byte) (Preset, error) { return unmarshalGE200(data) }

func (ge200Codec) Match(data []byte) bool {
	return len(data) == ge200FileSize && data[1] == 8 && data[8] == 1
}

// ge200ModuleOff returns the file offset of a module's 8-byte record.
func ge200ModuleOff(module string) (int, bool) {
	for i, m := range ge200ModuleOrder {
		if m == module {
			return ge200ModulesOff + i*ge200ModuleSize, true
		}
	}
	return 0, false
}

// marshalGE200 renders a preset in the GE200 .mo format. It patches a
// known-good template in place so unmodeled regions stay device-valid.
func marshalGE200(p Preset) []byte {
	if len(ge200Template) != ge200FileSize {
		return marshalGE200FromScratch(p)
	}
	buf := bytes.Clone(ge200Template)
	patchGE200(buf, p)
	return buf
}

// marshalGE200FromScratch builds a GE200 file without the embedded template.
// It is a fallback used only when the template is unavailable (e.g. in a
// stripped build); the header stays zeroed except the two magic bytes.
func marshalGE200FromScratch(p Preset) []byte {
	buf := make([]byte, ge200FileSize)
	buf[1] = 8
	buf[8] = 1
	patchGE200(buf, p)
	return buf
}

// patchGE200 writes every modeled field of a preset into a GE200 record: the
// chain order, name, nine modules, delay time and the trailing checksum.
// Unmodeled regions (header flags, footswitch assignments, tail) keep whatever
// the buffer already held.
func patchGE200(buf []byte, p Preset) {
	// Chain order: the GE200's reorderable signal chain.
	writeGE200Order(buf, p.ChainOrder)

	// Name, null-padded 16 bytes.
	copy(buf[ge200NameOff:ge200NameOff+ge200NameSize], asciiName(p.Name, ge200NameSize))

	// Modules.
	putGE200Module(buf, "fx", p.FX.Type, p.FX.Enabled, p.FX.Q, p.FX.Position, p.FX.Peak, p.FX.Level)
	putGE200Module(buf, "od", p.Drive.Type, p.Drive.Enabled, p.Drive.Volume, p.Drive.Tone, p.Drive.Gain)
	putGE200Module(buf, "amp", p.Amp.Type, p.Amp.Enabled, p.Amp.Gain, p.Amp.Bass, p.Amp.Mid, p.Amp.Treble, p.Amp.Presence, p.Amp.Master)
	putGE200Module(buf, "cab", p.Cab.Type, p.Cab.Enabled, cabMic(p.Cab.Mic), p.Cab.Center, p.Cab.Distance, cabTube(p.Cab.Tube))
	putGE200Module(buf, "ns", p.NoiseGate.Type, p.NoiseGate.Enabled, p.NoiseGate.Attack, p.NoiseGate.Release, p.NoiseGate.Threshold)
	putGE200Module(buf, "eq", p.EQ.Type, p.EQ.Enabled, ge200EQBand(p.EQ.Bands[0]), ge200EQBand(p.EQ.Bands[1]), ge200EQBand(p.EQ.Bands[2]), ge200EQBand(p.EQ.Bands[3]), ge200EQBand(p.EQ.Bands[4]), ge200EQBand(p.EQ.Bands[5]))
	putGE200Module(buf, "mod", p.Mod.Type, p.Mod.Enabled, p.Mod.Rate, p.Mod.Level, p.Mod.Depth, p.Mod.Param4)
	// The delay record after type and switch is level, feedback, a placeholder
	// (the time is the wide value at 0x35E), the note division at +5, and then a
	// byte each model spends differently: the dynamic delay's threshold at +6 and
	// the two-head delay's second division at +7. The two-head delay's second time
	// is a wide field of its own at 0x360.
	putGE200Module(buf, "delay", p.Delay.Type, p.Delay.Enabled, p.Delay.Level, p.Delay.Feedback, 0, p.Delay.Subdivision, p.Delay.Param5, p.Delay.Param6)
	putGE200Module(buf, "reverb", p.Reverb.Type, p.Reverb.Enabled, p.Reverb.PreDelay, p.Reverb.Level, p.Reverb.Decay, p.Reverb.Tone)

	// The flag after the checksum: every real export carries 0x01 here, and the
	// device refuses a preset that carries 0x00 ("File error!").
	buf[ge200HeaderOff] = 0x01

	// Delay time lives outside the delay module, and the two-head delay's second time
	// has a wide field of its own beside it. Neither field means anything to a model
	// without that head, so both are written whatever the model, and a model that has
	// them reads the two.
	binary.LittleEndian.PutUint16(buf[ge200DelayOff:], p.Delay.TimeMS)
	binary.LittleEndian.PutUint16(buf[ge200DelayBOff:], delayTimeB(p.Delay))

	// Checksum: sum of everything from the effect-order region to the end.
	var sum uint32
	for _, b := range buf[ge200OrderOff:] {
		sum += uint32(b)
	}
	binary.LittleEndian.PutUint16(buf[ge200ChecksumOff:], uint16(sum&0xFFFF))
}

// The cab block's microphone and tube knobs are selectors, not amounts: the
// device lists ten microphones (SM57, U47, U87, NT1, MD421, MD441, MXL2001,
// MXL2003, C3000, C4000B) and four tube types (EL34, EL84, 6L6, 6V6). A value
// outside those ranges means "unset" - the shared preset's noon default, say -
// and is written as the first entry rather than as an out-of-range selector.
const (
	ge200MicCount  = 10
	ge200TubeCount = 4
)

func cabMic(v uint8) uint8  { return inDeviceRange(v, ge200MicCount) }
func cabTube(v uint8) uint8 { return inDeviceRange(v, ge200TubeCount) }
func inDeviceRange(v uint8, count int) uint8 {
	if int(v) >= count {
		return 0
	}
	return v
}

// putGE200Module writes one 8-byte module record: type is stored as type+1,
// the switch byte is 1 when enabled, and the remaining bytes are the module's
// parameters left-to-right (unsupplied trailing bytes stay zero).
func putGE200Module(buf []byte, module string, typ uint8, enabled bool, params ...uint8) {
	off, ok := ge200ModuleOff(module)
	if !ok {
		return
	}
	dst := buf[off : off+ge200ModuleSize]
	dst[0] = typ + 1
	dst[1] = boolByte(enabled)
	copy(dst[2:], params)
}

// ge200EQBand maps an internal EQ band (0–100, 50 = flat) to the GE200's
// stored scale (12 = flat, roughly 0..24).
func ge200EQBand(v uint8) uint8 {
	return uint8((uint16(v)*24 + 50) / 100) // #nosec G115 -- 0..100 × 24 / 100 fits in a byte
}

// ge200EQBandInverse maps a GE200 stored band back to the internal 0–100 scale.
func ge200EQBandInverse(v uint8) uint8 {
	return uint8((uint16(v)*100 + 12) / 24) // #nosec G115 -- 0..24 × 100 / 24 fits in a byte
}

// writeGE200Order writes the GE200's chain order. A preset that has no order
// (its ChainOrder is all zero) falls back to the device's default chain.
func writeGE200Order(buf []byte, order [ge200OrderSize]uint8) {
	if order == [ge200OrderSize]uint8{} {
		order = ge200DefaultOrder
	}
	copy(buf[ge200OrderOff:ge200OrderOff+ge200OrderSize], order[:])
}

// unmarshalGE200 parses a GE200 .mo file.
func unmarshalGE200(data []byte) (Preset, error) {
	if len(data) != ge200FileSize {
		return Preset{}, fmt.Errorf(".mo file is %d bytes, need %d", len(data), ge200FileSize)
	}
	var p Preset
	p.Name = trimName(data[ge200NameOff : ge200NameOff+ge200NameSize])
	copy(p.ChainOrder[:], data[ge200OrderOff:ge200OrderOff+ge200OrderSize])

	read := func(module string) [6]uint8 {
		off, _ := ge200ModuleOff(module)
		var out [6]uint8
		copy(out[:], data[off+2:off+ge200ModuleSize])
		return out
	}
	typ := func(module string) uint8 {
		off, _ := ge200ModuleOff(module)
		if data[off] == 0 {
			return 0
		}
		return data[off] - 1
	}
	on := func(module string) bool {
		off, _ := ge200ModuleOff(module)
		return data[off+1] != 0
	}

	fx := read("fx")
	p.FX = FX{Enabled: on("fx"), Type: typ("fx"), Q: fx[0], Position: fx[1], Peak: fx[2], Level: fx[3]}
	dr := read("od")
	p.Drive = Drive{Enabled: on("od"), Type: typ("od"), Volume: dr[0], Tone: dr[1], Gain: dr[2]}
	am := read("amp")
	p.Amp = Amp{Enabled: on("amp"), Type: typ("amp"), Gain: am[0], Bass: am[1], Mid: am[2], Treble: am[3], Presence: am[4], Master: am[5]}
	cb := read("cab")
	p.Cab = Cab{Enabled: on("cab"), Type: typ("cab"), Mic: cb[0], Center: cb[1], Distance: cb[2], Tube: cb[3]}
	ns := read("ns")
	p.NoiseGate = NoiseGate{Enabled: on("ns"), Type: typ("ns"), Attack: ns[0], Release: ns[1], Threshold: ns[2]}
	eq := read("eq")
	for i := range p.EQ.Bands {
		p.EQ.Bands[i] = ge200EQBandInverse(eq[i])
	}
	p.EQ.Enabled = on("eq")
	p.EQ.Type = typ("eq")
	md := read("mod")
	p.Mod = Mod{Enabled: on("mod"), Type: typ("mod"), Rate: md[0], Level: md[1], Depth: md[2], Param4: md[3], Param5: noon}
	dl := read("delay")
	p.Delay = Delay{
		Enabled:     on("delay"),
		Type:        typ("delay"),
		Level:       dl[0],
		Feedback:    dl[1],
		Subdivision: dl[3],
		Param5:      dl[4],
		Param6:      dl[5],
		TimeMS:      binary.LittleEndian.Uint16(data[ge200DelayOff:]),
	}
	// The two-head delay keeps its second head's time in the wide field at 0x360.
	if p.Delay.Type == delayTwoHead {
		p.Delay.TimeBMS = binary.LittleEndian.Uint16(data[ge200DelayBOff:])
	}
	rv := read("reverb")
	p.Reverb = Reverb{Enabled: on("reverb"), Type: typ("reverb"), PreDelay: rv[0], Level: rv[1], Decay: rv[2], Tone: rv[3]}
	return p, nil
}
