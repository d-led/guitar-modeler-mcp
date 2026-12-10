package gp200

// ampTypes is the AMP picker's own category for each model: Clean, Drive,
// Hi Gain, Bass or Acoustic, transcribed from the Type column of the GP-200
// manual's effect list (firmware V1.7.4, the AMP section). The manual's own
// totals hold a test in place: 64 guitar amps, 5 bass amps and 2 acoustic
// preamps. A NAM slot (SnapTone 1-5) has no category, because it holds
// whatever model the player imports.
var ampTypes = map[string]string{
	"Tweedy":      "Clean",
	"Bellman 59N": "Clean",
	"Dark Twin":   "Clean",
	"Dark DLX":    "Clean",
	"Dark Vibra":  "Clean",
	"Silver Twin": "Clean",
	"SUPDual CL":  "Clean",
	// The one entry whose description disagrees with its type: the manual's text
	// for it repeats the VOX AC-100 bass amp's paragraph, while its Type column
	// says Clean and the model is a 15-watt guitar combo. The type is the
	// statement about the model, so this is a clean guitar amp - a published
	// reading of the same manual says the same and calls the entry unclear only
	// about the description.
	"Foxy 15TB":    "Clean",
	"Foxy 30N":     "Clean",
	"J-120 CL":     "Clean",
	"Match CL":     "Clean",
	"L-Star CL":    "Clean",
	"BogSV CL":     "Clean",
	"Z38 CL":       "Clean",
	"Knights CL":   "Clean",
	"Bad-KT CL":    "Clean",
	"Solo100 CL":   "Clean",
	"Bellman 59B":  "Drive",
	"Foxy 30TB":    "Drive",
	"SUPDual OD":   "Drive",
	"UK 45":        "Drive",
	"UK 45+":       "Drive",
	"UK 45JP":      "Drive",
	"UK 50":        "Drive",
	"UK 50+":       "Drive",
	"UK 50JP":      "Drive",
	"UK SLP":       "Drive",
	"UK 800":       "Drive",
	"Mess2C+ 1":    "Drive",
	"Mess2C+ 2":    "Drive",
	"Mess2C+ 3":    "Drive",
	"BogSV OD":     "Drive",
	"Juice30 OD":   "Drive",
	"Flagman 1":    "Drive",
	"Flagman 2":    "Drive",
	"Bog BlueV":    "Drive",
	"Bog BlueM":    "Drive",
	"Solo100 OD":   "Drive",
	"Match OD":     "Drive",
	"Z38 OD":       "Drive",
	"L-Star OD":    "Drive",
	"Bad-KT OD":    "Drive",
	"UK 900":       "Hi Gain",
	"Juice R100":   "Hi Gain",
	"Mess4 LD":     "Hi Gain",
	"Mess4 LD 2":   "Hi Gain",
	"Mess4 LD 3":   "Hi Gain",
	"Solo100 LD":   "Hi Gain",
	"EV 51":        "Hi Gain",
	"Flagman+ 1":   "Hi Gain",
	"Flagman+ 2":   "Hi Gain",
	"Eagle 120":    "Hi Gain",
	"Eagle 120+":   "Hi Gain",
	"Power LD":     "Hi Gain",
	"Dizz VH":      "Hi Gain",
	"Dizz VH S":    "Hi Gain",
	"Mess DualV":   "Hi Gain",
	"Mess DualM":   "Hi Gain",
	"Dizz VH+":     "Hi Gain",
	"Dizz VH+ S":   "Hi Gain",
	"Bog RedV":     "Hi Gain",
	"Bog RedM":     "Hi Gain",
	"Classic Bass": "Bass",
	"Foxy Bass":    "Bass",
	"Mess Bass":    "Bass",
	"Knights CL+":  "Clean",
	"Knights OD":   "Drive",
	"Mini Bass":    "Bass",
	"Bass Pre":     "Bass",
	"AC Pre":       "Acoustic",
	"AC Pre 2":     "Acoustic",
}

// AmpType is the manual's category for an AMP model. The second result is false
// for a model the manual does not list, such as a NAM slot.
func AmpType(name string) (string, bool) {
	category, ok := ampTypes[name]
	return category, ok
}

// IsBassAmp reports whether a model stands for a bass amplifier, which is what
// the manual's own Type column says: five models are filed under Bass. The model
// names are no guide - two Bassman models are guitar amps whose maker's name
// starts with the word, and "Foxy 15TB" carries the bass-amp description of a
// different model while its type says Clean - so the type decides and the text
// never overrules it.
func IsBassAmp(name string) bool {
	category, ok := AmpType(name)
	return ok && category == "Bass"
}
