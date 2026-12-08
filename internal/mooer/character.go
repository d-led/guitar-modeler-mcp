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
// A model whose name and manual say nothing about its gain is left out rather than
// guessed, so a caller can tell "clean" from "nobody documented this".
var ampGainClass = map[string]string{
	// Fender, from the manual's table and the starting settings.
	"65 US DLX":   "edge of breakup",
	"65 US TW":    "clean",
	"US BLUES CL": "clean",
	"US BLUES OD": "edge of breakup",
	// British, from the starting settings' classic-rock group.
	"800":       "crunch",
	"PLX 100":   "crunch",
	"HWT 4103":  "crunch",
	"CITRUS 50": "crunch",
	// Two-channel models: the manual names the channel in the model's own name.
	"650 CL":        "clean",
	"650 DS":        "high gain",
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
	"ROCK VRB CL":   "clean",
	"ROCK VRB DS":   "high gain",
	"JET 100H CL":   "clean",
	"JET 100H OD":   "edge of breakup",
	"UK30 CL":       "clean",
	"UK30 OD":       "edge of breakup",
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
}

// unreadAmps are the models neither their name nor the manual's own tables place:
// the acoustic simulators are not amps at all, and the rest are single-voiced
// models the manual lists by name only. They stay unread on purpose.
var unreadAmps = map[string]bool{
	"59 US BASS": true, "US SONIC": true, "900": true, "CITRUS 30": true,
	"DR.ZEE 18": true, "DR.ZEE RECK": true, "CARDEFF": true,
	"ACOUSTIC 1": true, "ACOUSTIC 2": true, "ACOUSTIC 3": true,
}

// GainClass is the gain character the GE200's own documentation gives an amp, or
// "" when it documents none. The words are the catalogs' own - clean, edge of
// breakup, crunch, high gain - which cookbook turns into the recipe's tags.
func GainClass(amp string) string {
	return ampGainClass[strings.ToUpper(strings.TrimSpace(amp))]
}

// UnreadGain reports whether an amp is a model the documentation places nowhere,
// which is not the same as one this package has not got round to.
func UnreadGain(amp string) bool {
	return unreadAmps[strings.ToUpper(strings.TrimSpace(amp))]
}
