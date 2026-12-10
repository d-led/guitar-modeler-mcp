package mooer

// ge150pro is the Mooer GE150 Pro / GE150 Pro Li. This is the device the binary
// .mo preset record was reverse-engineered from, so it supports file exchange.
//
// Its 55 amplifiers, 26 cabinets and 151 effects are the GE150 family's tables
// (mooerAmps, mooerCabs and the classic GE150's ge150Effects): the GE150 Pro /
// Pro Li manual's annex prints exactly those models, counts and hardware, and
// the two units of the family store them in the same order. Only the .mo layout
// differs.
func ge150pro() Model {
	return Model{
		Name:         "ge150pro",
		Display:      "Mooer GE150 Pro / GE150 Pro Li",
		FileExchange: true,
		FileExt:      ".mo",
		ModuleOrder:  append([]string(nil), ModuleOrder...),
		// The GE150 Pro addresses its 200 presets as 50 banks of four (01A..50D).
		Banks:            50,
		PositionsPerBank: 4,
		codec:            recordCodec{},
		Amps:             mooerAmps,
		Cabs:             ge200Cabs, // the factory 26, then its ten IR slots
		Effects:          ge150Effects(),
	}
}
