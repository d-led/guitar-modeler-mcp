package mooer

import "strings"

// The GE200's gain character is Mooer's own, and it is written in the model names
// and in the owner's manual's amp table: the manual gives each amp a clean (CL),
// overdrive (OD) or distortion (DS) channel, and the manual's starting settings
// group the single-channel models by what they are played for — Jazz 120 and
// 65 US TW under clean, 65 US DX and UK30 OD under edge of breakup, J800, PLX 100,
// HWT 4103 and CITRUS 50 under classic rock, POWERBELL DS, TRI REC DS, PV 5050 DS
// and EV 5050 DS under metal, MARK V DS and SLOW 100 DS under lead
// (see NOTICE.md).
//
// The GE100 Pro's amp table says the same thing in prose - each model is "Based
// on the clean/drive/overdrive/crunch/lead/distortion preamp channel of ..." - and
// its model names carry the channel the same way (CL, OD, CR, DS, or CH1 to CH3
// for a three-channel head). Drive and overdrive are the edge of breakup, a lead
// or distortion channel is high gain, and a channel the manual calls crunch is
// crunch.
//
// A model whose name and manual say nothing about its gain is left out rather than
// guessed, so a caller can tell "clean" from "nobody documented this". The keys
// are the model names the device shows, which are the manuals' own spellings.
var ampGainClass = map[string]string{
	// Fender, from the manual's table and the starting settings.
	"65 US DLX":   "edge of breakup",
	"65 US TW":    "clean",
	"US BLUES CL": "clean",
	"US BLUES OD": "edge of breakup",
	// British, from the starting settings' classic-rock group.
	"J800":      "crunch",
	"PLX 100":   "crunch",
	"HWT 103":   "crunch",
	"CITRUS 50": "crunch",
	// Two-channel models: the manual names the channel in the model's own name.
	"E650 CL":       "clean",
	"E650 DS":       "high gain",
	"POWERBELL CL":  "clean",
	"POWERBELL DS":  "high gain",
	"BLACKNIGHT CL": "clean",
	"BLACKNIGHT DS": "high gain",
	"MARK III CL":   "clean",
	"MARK III DS":   "high gain",
	"MARK V CL":     "clean",
	"MARK V DS":     "high gain",
	"TRI REC CL":    "clean",
	"TRI REC DS":    "high gain",
	"ROCK VERB CL":  "clean",
	"ROCK VERB DS":  "high gain",
	"JET 100H CL":   "clean",
	"JET 100H OD":   "edge of breakup",
	"UK 30 CL":      "clean",
	"UK 30 OD":      "edge of breakup",
	"PV 5050 CL":    "clean",
	"PV 5050 DS":    "high gain",
	"EV 5050 CL":    "clean",
	"EV 5050 DS":    "high gain",
	"HT CLUB CL":    "clean",
	"HT CLUB DS":    "high gain",
	"HUGEN CL":      "clean",
	"HUGEN OD":      "edge of breakup",
	"HUGEN DS":      "high gain",
	"KOCHE OD":      "edge of breakup",
	"KOCHE DS":      "high gain",
	// Three-channel and crunch-labelled models.
	"SLOW 100 CR":    "crunch",
	"SLOW 100 DS":    "high gain",
	"REGAL TONE CL":  "clean",
	"REGAL TONE OD1": "edge of breakup",
	"REGAL TONE OD2": "crunch",
	"CAROL CL":       "clean",
	"CAROL OD":       "edge of breakup",
	"JAZZ 120":       "clean",
	// The GE100 Pro's own names, from the same manual's amp table: the two
	// Fenders the starting settings group under edge of breakup, then the
	// channel markers of its two- and three-channel models. Where its naming
	// coincides with the GE150 family's (J800, HWT 103, E650) the entry above
	// already says the same thing.
	"65 US DX":       "edge of breakup",
	"62 US DLX":      "edge of breakup",
	"MATCHBOX 30 CL": "clean",
	"MATCHBOX 30 OD": "edge of breakup",
	"CAA OD100 CH1":  "clean",
	"CAA OD100 CH2":  "edge of breakup",
	"CAA OD100 CH3":  "high gain",
	"SPT 100 CL":     "clean",
	"SPT 100 DS":     "high gain",
	"POWER BELL CL":  "clean",
	"POWER BELL DS":  "high gain",
	"MARKIII CL":     "clean",
	"MARKIII DS":     "high gain",
	"MARKV CL":       "clean",
	"MARKV DS":       "high gain",
	"CALI BLD CL":    "clean",
	"CALI BLD CR":    "crunch",
	"CALI BLD DS":    "high gain",
	"AMPOG B18 CL":   "clean",
	"AMPOG B18 DS":   "high gain",
	// The GE100 Pro's editor spells a few of the same models its own way, so the
	// table carries both spellings: an index is read back under the name the
	// device it came from uses.
	"ROCK VRB CL": "clean",
	"ROCK VRB DS": "high gain",
	"UK30 CL":     "clean",
	"UK30 OD":     "edge of breakup",
}

// unreadAmps are the models neither their name nor the manual's own tables place:
// the acoustic simulators are not amps at all, the bass preamps are not guitar
// gain stages, and the rest are single-voiced models the manual lists by name
// only. They stay unread on purpose.
var unreadAmps = map[string]bool{
	"59 US BASS": true, "US SONIC": true, "J900": true, "CITRUS 30": true,
	"DR ZEE 18 JR": true, "DR ZEE RECK": true, "CARDEFF": true,
	"ACOUSTIC 1": true, "ACOUSTIC 2": true, "ACOUSTIC 3": true,
	// The GE100 Pro's single-voiced guitar amps and spellings, and its bass
	// preamps.
	"55 US TD": true, "DR.ZEE 18 JR": true, "DR.ZEE RECK": true,
	"AMPOG SVT 4": true, "AKUILA 750": true, "MVRKBASS 500": true,
	"G-BASE 700+": true, "KARVIN B1500": true, "HNK BASS POWER": true,
}

// GainClass is the gain character the GE200's own documentation gives an amp, or
// "" when it documents none. The words are the catalogs' own - clean, edge of
// breakup, crunch, high gain - which cookbook turns into the recipe's tags.
func GainClass(amp string) string {
	return ampGainClass[strings.ToUpper(strings.TrimSpace(amp))]
}

// bassAmps are the models that stand for a bass amplifier, which is a kind of
// block rather than a gain class. Mooer's naming cannot be trusted for it - the
// GE150's plain "BASS" is an Ampeg SVT and "Bassman" is a Fender guitar amp,
// and the GE100 Pro's "59 US BASS" is that same Bassman - so each one is listed
// from the hardware the manuals' amp tables state.
var bassAmps = map[string]bool{
	"AMPOG SVT 4":    true,
	"AMPOG B18 CL":   true,
	"AMPOG B18 DS":   true,
	"AKUILA 750":     true,
	"MVRKBASS 500":   true,
	"G-BASE 700+":    true,
	"KARVIN B1500":   true,
	"HNK BASS POWER": true,
}

// IsBassAmp reports whether a model stands for a bass amplifier rather than a
// guitar amp.
func IsBassAmp(amp string) bool {
	return bassAmps[strings.ToUpper(strings.TrimSpace(amp))]
}

// UnreadGain reports whether an amp is a model the documentation places nowhere,
// which is not the same as one this package has not got round to.
func UnreadGain(amp string) bool {
	return unreadAmps[strings.ToUpper(strings.TrimSpace(amp))]
}
