// Package cookbook ports presets across modelers by "ingredients" rather than
// by a one-to-one model table. Every block on every device is reduced to a
// Kind (amp, bassamp, cab or fx) plus a small set of canonical feature tags
// ("delay", "pitch", "tape", …). A source block's tags are then matched
// algorithmically — no agent, no fuzzy AI — against the target device's
// blocks, and a mapping table with coverage percentages is produced. The tag
// vocabulary and the keyword rules are static and live in this source, so a
// fancy delay that also pitch-shifts carries both "delay" and "pitch" and can
// stand in for a harmonizer.
package cookbook

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Kinds are the primary category of a block. KindFX covers every effect.
const (
	KindAmp     = "amp"
	KindBassAmp = "bassamp"
	KindCab     = "cab"
	KindFX      = "fx"
)

// ampGainTags statically map a catalog gain character to a feature tag.
var ampGainTags = map[string]string{
	"bass":            "bass",
	"clean":           "clean",
	"edge of breakup": "edge",
	"crunch":          "crunch",
	"high gain":       "highgain",
}

// keywordTags statically maps a lowercased substring to a feature tag. It is
// applied to a block's name, reference and description, which is how a
// sub-feature ("pitch" inside a delay) is encoded without an agent guessing.
// Entries are ordered so more specific phrases win over generic ones.
var keywordTags = []struct {
	kw  string
	tag string
}{
	{"ping pong", "pingpong"},
	{"ring mod", "ringmod"},
	{"ringmod", "ringmod"},
	{"drop tune", "pitch"},
	{"pitch shifter", "pitch"},
	{"pitch shift", "pitch"},
	{"harmonizer", "pitch"},
	{"whammy", "pitch"},
	{"wham", "pitch"},
	{"octaver", "octave"},
	{"octave", "octave"},
	{"oct fuzz", "octave"},
	{"overdrive", "drive"},
	{"distortion", "drive"},
	{"distort", "drive"},
	{"high gain", "highgain"},
	{"hi gain", "highgain"},
	{"boost", "boost"},
	{"compressor", "comp"},
	{"comp", "comp"},
	{"noise gate", "gate"},
	{"noise", "gate"},
	{"gate", "gate"},
	{"equalizer", "eq"},
	{"equaliser", "eq"},
	{"parametric", "eq"},
	{"graphic", "eq"},
	{"eq", "eq"},
	{"filter", "filter"},
	{"wah", "wah"},
	{"volume pedal", "volume"},
	{"volume", "volume"},
	{"tremolo", "tremolo"},
	{"vibrato", "vibrato"},
	{"rotary", "rotary"},
	{"rotating", "rotary"},
	{"univibe", "univibe"},
	{"uni-vibe", "univibe"},
	{"vibe", "univibe"},
	{"flanger", "flanger"},
	{"flange", "flanger"},
	{"phaser", "phaser"},
	{"phase 90", "phaser"},
	{"phase shifter", "phaser"},
	{"chorus", "chorus"},
	{"doubler", "stereo"},
	{"stereo", "stereo"},
	{"detune", "detune"},
	{"delay", "delay"},
	{"echo", "delay"},
	{"reverb", "reverb"},
	{"verb", "reverb"},
	{"shimmer", "shimmer"},
	{"spring", "spring"},
	{"plate", "plate"},
	{"hall", "hall"},
	{"room", "room"},
	{"tape", "tape"},
	{"analog", "analog"},
	{"digital", "digital"},
	{"ducking", "ducking"},
	{"ducked", "ducking"},
	{"dynamic", "ducking"},
	{"swell", "swell"},
	{"reverse", "reverse"},
	{"acoustic", "acoustic"},
	{"looper", "looper"},
	{"freeze", "freeze"},
	{"hold", "freeze"},
	{"fuzz", "fuzz"},
}

// unspacedHyphens reads a hyphen as the space a manual meant: "high-gain" is the
// same claim as "high gain".
func unspacedHyphens(text string) string {
	return strings.ReplaceAll(text, "-", " ")
}

// CabClass is the speaker configuration a cabinet's name or the hardware it
// emulates states, written the way a musician writes it: "1x12", "4x12", "8x10".
// Only an explicit configuration counts - a model code alone ("SUP ZEP") says
// nothing about its speakers, and an empty answer means exactly that, so a draft
// keeps the catalog's own order rather than guessing.
func CabClass(name, ref string) string {
	for _, text := range []string{ref, name} {
		if class := cabClassIn(text); class != "" {
			return class
		}
	}
	// Mooer names its cabinets compactly - "CITRUS 412", "US DLX 112" - so the
	// same fact sometimes arrives as one three-digit token. It is read only as a
	// standalone word and only for a speaker size that exists, which is what keeps
	// "J-120" (a Jazz Chorus, and a 2x12) from being read as one.
	return compactCabClassIn(name)
}

// compactCabClassIn reads the three-digit form of a configuration: speakers,
// then the inches in two digits.
func compactCabClassIn(name string) string {
	for _, token := range strings.FieldsFunc(name, isSeparator) {
		if class := compactClass(token); class != "" {
			return class
		}
	}
	return ""
}

// compactClass decodes one standalone token as a speaker configuration. "412" is
// four twelves; "120" is not a cabinet, which is the whole reason the inches have
// to be a size that exists before the token counts as one.
func compactClass(token string) string {
	if len(token) != 3 {
		return ""
	}
	digits, width := digitsAt(token, 0)
	if width != 3 {
		return ""
	}
	speakers, inches := digits/100, digits%100
	if !knownSpeakerCount(speakers) || !knownCabinetInches(inches) {
		return ""
	}
	return fmt.Sprintf("%dx%d", speakers, inches)
}

func isSeparator(r rune) bool {
	return r == ' ' || r == '-' || r == '\t' || r == '(' || r == ')'
}

// knownSpeakerCount is every speaker count either catalog names a cabinet in.
func knownSpeakerCount(speakers int) bool {
	return speakers == 1 || speakers == 2 || speakers == 4 || speakers == 8
}

// knownCabinetInches is every speaker size either catalog names a cabinet in.
func knownCabinetInches(inches int) bool {
	for _, size := range []int{6, 8, 10, 12, 15, 18} {
		if inches == size {
			return true
		}
	}
	return false
}

// cabClassIn finds the first "NxM" in a text, which is how both the device's own
// documentation and the descriptions we embed spell a speaker configuration.
func cabClassIn(text string) string {
	lower := strings.ToLower(text)
	for i := 0; i < len(lower); i++ {
		class, ok := cabClassAt(lower, i)
		if ok {
			return class
		}
	}
	return ""
}

// cabClassAt reads "NxM" at a position: one to eight speakers of 6, 8, 10, 12 or
// 15 inches, which is every cabinet either catalog names.
func cabClassAt(text string, i int) (string, bool) {
	speakers, width := digitsAt(text, i)
	if speakers < 1 || speakers > 8 || i+width >= len(text) || text[i+width] != 'x' {
		return "", false
	}
	inches, _ := digitsAt(text, i+width+1)
	if !knownCabinetInches(inches) {
		return "", false
	}
	return fmt.Sprintf("%dx%d", speakers, inches), true
}

// digitsAt reads the positive integer at a position, and how many bytes it took.
func digitsAt(text string, i int) (int, int) {
	value, width := 0, 0
	for j := i; j < len(text) && text[j] >= '0' && text[j] <= '9'; j++ {
		value = value*10 + int(text[j]-'0')
		width++
	}
	return value, width
}

// Ingredient is one block reduced to its kind and feature tags.
type Ingredient struct {
	Device string
	Kind   string
	Name   string
	Ref    string // modeled-after / based-on / inspired-by text
	// Aliases are the other names the model goes by: the designation another
	// vendor writes for the same hardware, the name a player types. They say
	// nothing new about it - they are more names for what Ref already names -
	// and are read wherever the hardware is, so a foreign catalog's name and a
	// sloppy query both land on the model.
	Aliases []string
	Tags    []string // canonical, sorted, unique feature tags (Kind excluded)
	// Primary is the feature the catalog itself states for the block - the
	// module, the category, the selector family. It is kept apart from Tags
	// because a word in a blurb is a weaker claim than a category: "Black OP" is
	// a distortion whose description says it is gated, and only the category can
	// tell a noise gate from a fuzz that gates. Placement asks Primary; search
	// and hinting use every tag.
	Primary string
	// Params are the block's editable parameter names (raw, on-device names).
	// Empty when the catalog does not enumerate them.
	Params []string
}

// Hardware is the text a model's hardware is read out of: its name, the
// reference and every alias.
func (i Ingredient) Hardware() string {
	if len(i.Aliases) == 0 {
		return i.Name + " " + i.Ref
	}
	return i.Name + " " + i.Ref + " " + strings.Join(i.Aliases, " ")
}

// Reference is the text a model's hardware is written out as: the reference
// the catalog states and every alias the same hardware goes by.
func (i Ingredient) Reference() string {
	if len(i.Aliases) == 0 {
		return i.Ref
	}
	return i.Ref + " " + strings.Join(i.Aliases, " ")
}

// ReferenceSimilarity is how much of one model's hardware the other names, as
// the closest pair of the names either catalog states for it: a model known as
// "Fender '65 Deluxe Reverb" and one named "Fender Deluxe Reverb" are the same
// amp, and a second name for the same hardware says so.
func ReferenceSimilarity(a, b Ingredient) float64 {
	best := 0.0
	for _, left := range append([]string{a.Ref}, a.Aliases...) {
		for _, right := range append([]string{b.Ref}, b.Aliases...) {
			if s := jaccard(tokenize(left), tokenize(right)); s > best {
				best = s
			}
		}
	}
	return best
}

// Compact folds a name to its letters and digits, lowercased, so the ways
// people and catalogs space and hyphenate a model name - "JTM 45", "jtm-45",
// "JTM45" - read alike.
func Compact(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Named reports whether a name a person or a catalog typed is this model: its
// own name or one of its aliases, compared without regard to case or to the
// separators between the words.
func (i Ingredient) Named(name string) bool {
	asked := Compact(name)
	if asked == "" {
		return false
	}
	if Compact(i.Name) == asked {
		return true
	}
	for _, alias := range i.Aliases {
		if Compact(alias) == asked {
			return true
		}
	}
	return false
}

// NewIngredient builds an ingredient, deriving feature tags from the primary
// tag, the amp gain character and the keyword dictionary over name/ref/desc.
func NewIngredient(device, kind, name, ref, primary, gain, desc string) Ingredient {
	tags := map[string]bool{}
	add := func(ts ...string) {
		for _, t := range ts {
			if t = strings.TrimSpace(t); t != "" {
				tags[strings.ToLower(t)] = true
			}
		}
	}
	add(primary)
	gain = strings.TrimSpace(gain)
	if gain == "" && (kind == KindAmp || kind == KindBassAmp) {
		gain = gainFromName(name)
	}
	class := gainClassTag(gain)
	add(class)
	// A gain character the catalog or the model's own name states outranks one a
	// description merely mentions: an amp that is clean by its catalog but whose
	// blurb says it takes a high-gain pedal is still a clean amp.
	for _, tag := range tagsFor(name + " " + ref + " " + desc) {
		if class != "" && isClassTag(tag) {
			continue
		}
		add(tag)
	}

	out := make([]string, 0, len(tags))
	for t := range tags {
		out = append(out, t)
	}
	sort.Strings(out)
	return Ingredient{Device: device, Kind: kind, Name: name, Ref: ref, Tags: out,
		Primary: strings.ToLower(strings.TrimSpace(primary))}
}

// gainClassTag maps the spelling a caller uses to a gain class tag: a measured
// class writes "highgain", the catalog table keys "high gain", and a catalog of
// its own may write "high-gain". All three mean the same amp.
func gainClassTag(gain string) string {
	normal := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(gain)), "-", " ")
	for key, tag := range ampGainTags {
		if tag == normal || strings.ReplaceAll(key, "-", " ") == normal {
			return tag
		}
	}
	return ""
}

// ampGainFromName is how a catalog that carries no gain field still states the
// gain character: the THR's amps are named CLEAN CLASSIC, CRUNCH BOUTIQUE,
// LEAD MODERN and HI GAIN CLASSIC, and its catalog has no other place to say so.
// The prefix is the device's own word, not an inference from the sound.
var ampGainFromName = []struct{ prefix, gain string }{
	{"clean", "clean"},
	{"crunch", "crunch"},
	{"lead", "crunch"},
	{"hi gain", "high gain"},
}

// gainFromName returns the gain character a model's name states, or "" when the
// name says nothing about gain.
func gainFromName(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	for _, entry := range ampGainFromName {
		if strings.HasPrefix(lower, entry.prefix) {
			return entry.gain
		}
	}
	return ""
}

// isClassTag reports whether a tag names a gain character rather than a feature.
func isClassTag(tag string) bool {
	switch tag {
	case "clean", "edge", "crunch", "highgain":
		return true
	}
	return false
}

// GainOf is the gain character a set of tags states, or "" when they state none.
func GainOf(tags []string) string {
	for _, tag := range tags {
		switch tag {
		case "clean", "edge", "crunch", "highgain":
			return tag
		}
	}
	return ""
}

// HardwareWords is what a description says about which hardware a model stands
// for. Short words ("to", "2") say nothing, and neither do the words every
// description of a kind carries - every cabinet's text ends in "cabinet", so on
// its own it would pair two unrelated speakers - nor a speaker count, which the
// cabinet class already says.
func HardwareWords(text string) map[string]bool {
	words := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(text), notWord) {
		if len(word) > 3 && !genericGearWords[word] && !isSpeakerCount(word) {
			words[word] = true
		}
	}
	return words
}

// SharedHardware counts the hardware words two descriptions hold in common.
func SharedHardware(left, right map[string]bool) int {
	count := 0
	for word := range left {
		if right[word] {
			count++
		}
	}
	return count
}

// gearBrands are the makes our catalogs name. A shared make says the same
// manufacturer, not the same amp - "Mesa Boogie Lone Star" and "Mesa Boogie Mark
// IIc+" share only the make - so a claim about what a piece of hardware sounds like
// needs a shared model word as well.
var gearBrands = map[string]bool{
	"marshall": true, "fender": true, "mesa": true, "boogie": true, "vox": true,
	"orange": true, "peavey": true, "soldano": true, "bogner": true, "diezel": true,
	"engl": true, "hiwatt": true, "matchless": true, "dumble": true, "suhr": true,
	"friedman": true, "evh": true, "blackstar": true, "roland": true, "ampeg": true,
	"eden": true, "markbass": true, "swr": true, "aguilar": true, "hartke": true,
	"ashdown": true, "gibson": true, "gretsch": true, "rickenbacker": true,
	"epiphone": true, "ibanez": true, "yamaha": true, "boss": true, "line": true,
	"neural": true, "supro": true, "magnatone": true, "laney": true, "rivera": true,
	"budda": true, "carr": true, "badcat": true, "fuchs": true, "victoria": true,
	"jackson": true, "charvel": true, "guild": true, "taylor": true, "martin": true,
	"celestion": true, "jensen": true, "eminence": true, "electrovoice": true,
	"greenback": true, "creamback": true, "valeton": true, "mooer": true, "headrush": true,
}

// IsBrand reports whether a hardware word is a make rather than a model.
func IsBrand(word string) bool { return gearBrands[word] }

// SharedModels counts the words two descriptions hold in common that name a model
// rather than a make.
func SharedModels(left, right map[string]bool) int {
	count := 0
	for word := range left {
		if right[word] && !IsBrand(word) {
			count++
		}
	}
	return count
}

// ModelWords are the words of a model name, lowercased and in order, the way the
// name is written: "Dizz VH+ S" is dizz, vh+ and s. HardwareWords drops the short,
// the generic and the punctuation because they say nothing about which hardware;
// these keep them all, because they are exactly what says which model of that
// hardware - without the plus, a Knights CL+ is the words of a Knights CL.
func ModelWords(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

// IsBassCab reports whether a cabinet's hardware text says it is a bass cabinet.
// The catalogs write it out - a David Eden 1x15 "bass cabinet" - while a cab that
// merely bears a bass amplifier's name, like a 4x10 Tweed Bass standing for the
// Fender Bassman, is a guitar cabinet.
func IsBassCab(ref string) bool {
	return strings.Contains(strings.ToLower(ref), "bass cabinet")
}

// channelMarkers are the short words a model name uses to say which channel of
// an amp it is: the GP-200 lists one amp's clean, drive and lead channels as
// "L-Star CL", "L-Star OD" and "Solo100 LD".
var channelMarkers = map[string]bool{"cl": true, "od": true, "ld": true, "tb": true}

// ChannelMarker is the channel a model's name states, or "" when it states
// none. Hardware words answer what hardware a model stands for; the channel
// answers which model of that hardware, and it is all two siblings differ in.
func ChannelMarker(name string) string {
	for _, word := range strings.FieldsFunc(strings.ToLower(name), notWord) {
		if channelMarkers[word] {
			return word
		}
	}
	return ""
}

// romanNumerals are how amp makers number the models of a family, against the
// digits the digital modellers use for the same amp: a Mesa/Boogie "Mark IV" is
// the GP-200's "Mess4".
var romanNumerals = map[string]string{
	"i": "1", "ii": "2", "iii": "3", "iv": "4", "v": "5",
	"vi": "6", "vii": "7", "viii": "8", "ix": "9", "x": "10",
}

// ModelNumbers are the numbers a model's name states, roman or arabic. Two
// models of one family are told apart by them - a Mark IIC+ is not a Mark IV -
// and both spellings mean the same amp.
func ModelNumbers(name string) map[string]bool {
	numbers := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(name), notWord) {
		if digit, ok := romanNumerals[word]; ok {
			numbers[digit] = true
			continue
		}
		for _, run := range strings.FieldsFunc(word, func(r rune) bool { return r < '0' || r > '9' }) {
			numbers[run] = true
		}
	}
	return numbers
}

// genericGearWords are what a description says about the kind of thing rather
// than about which one it is.
var genericGearWords = map[string]bool{
	"cabinet": true, "speaker": true, "speakers": true, "combo": true,
	"vintage": true, "custom": true, "channel": true, "normal": true,
	"amplifier": true, "pedal": true, "module": true, "emulation": true,
}

// notWord splits a description on anything that is not part of a model name, so
// "JMP50 (Jumper)" gives the words "jmp50" and "jumper".
func notWord(r rune) bool { return !isWordRune(r) }

// isWordRune is the alphabet a model name is written in, once lowercased.
func isWordRune(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'z'
}

// isSpeakerCount reports whether a word is a cabinet's configuration, as in
// "4x10": two cabinets of the same configuration are the same kind of cabinet,
// which is what the class already says.
func isSpeakerCount(word string) bool {
	if strings.Count(word, "x") != 1 {
		return false
	}
	drivers, inches, _ := strings.Cut(word, "x")
	return isDigits(drivers) && isDigits(inches)
}

// isDigits reports whether a word is a number and nothing else.
func isDigits(word string) bool {
	for _, r := range word {
		if r < '0' || r > '9' {
			return false
		}
	}
	return word != ""
}

// GainFromName is the gain character a model's own name states, or "" when the
// name says nothing about gain. A catalog that carries no gain field still names
// its amps CLEAN, CRUNCH, LEAD or HI GAIN, and a harvest reads that name.
func GainFromName(name string) string { return gainFromName(name) }

// TagsIn is the feature tags a model's name and hardware imply, so a block can be
// classified from what it says it is rather than from its catalog's tags.
func TagsIn(text string) []string { return tagsFor(text) }

// tagsFor returns the feature tags a text implies, via the static keyword
// dictionary. It deliberately only applies the more specific entries so a
// block named "delay" does not also claim "pitch".
func tagsFor(text string) []string {
	tokens := strings.FieldsFunc(unspacedHyphens(strings.ToLower(text)), notWord)
	var out []string
	used := map[string]bool{}
	for _, k := range keywordTags {
		if used[k.kw] || !startsWithWord(tokens, unspacedHyphens(strings.ToLower(k.kw))) {
			continue
		}
		used[k.kw] = true
		out = append(out, k.tag)
	}
	return out
}

// startsWithWord reports whether some word of the text starts where the keyword
// starts. A keyword is a word prefix and not a substring: "Distortion" is a
// drive and "Octaver" an octave, while "hall" inside "Marshall" is not a reverb.
func startsWithWord(tokens []string, keyword string) bool {
	words := strings.FieldsFunc(keyword, notWord)
	if len(words) == 0 || len(tokens) < len(words) {
		return false
	}
	for i := 0; i+len(words) <= len(tokens); i++ {
		if wordsMatchAt(tokens[i:], words) {
			return true
		}
	}
	return false
}

// wordsMatchAt reports whether every keyword word is a prefix of the token at
// the same position.
func wordsMatchAt(tokens, words []string) bool {
	for j, word := range words {
		if !strings.HasPrefix(tokens[j], word) {
			return false
		}
	}
	return true
}

// tokenize splits text into lowercase word tokens.
func tokenize(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// paramAliases maps raw on-device parameter names to a canonical knob name, so
// the same knob is recognised across devices: "GAIN", "DRIVE" and "OVERDRIVE"
// are all "gain". The table is deliberately conservative — ambiguous names are
// left out rather than mapped wrongly.
var paramAliases = map[string]string{
	"GAIN":          "gain",
	"GAINA":         "gain",
	"GAINB":         "gain",
	"GAIN A":        "gain",
	"GAIN B":        "gain",
	"DRIVE":         "gain",
	"OVERDRIVE":     "gain",
	"DISTORTION":    "gain",
	"DIST":          "gain",
	"SATURATION":    "gain",
	"SUSTAIN":       "gain",
	"LEVEL":         "level",
	"VOLUME":        "level",
	"OUTPUT":        "level",
	"OUT":           "level",
	"OUTPUT LEVEL":  "level",
	"MASTER":        "master",
	"MASTER VOLUME": "master",
	"BASS":          "bass",
	"MID":           "mid",
	"MIDDLE":        "mid",
	"MIDRANGE":      "mid",
	"MIDS":          "mid",
	"TREBLE":        "treble",
	"PRESENCE":      "presence",
	"TONE":          "tone",
	"MIX":           "mix",
	"DIRECT MIX":    "mix",
	"WET":           "mix",
	"BLEND":         "mix",
	"FEEDBACK":      "feedback",
	"REPEATS":       "feedback",
	"REGEN":         "feedback",
	"REGENERATION":  "feedback",
	"TIME":          "time",
	"DELAY TIME":    "time",
	"DELAY":         "time",   // a knob called Delay is the time, never the block
	"TIME A":        "time",   // a dual delay's first head is the delay's own time
	"TIME B":        "time b", // ... and its second head is a knob of its own
	"SUB A":         "sub-d",  // the first head's division, the knob a single-head delay calls Sub-D
	"SUB B":         "sub b",
	"SUBDIVISION":   "sub-d", // the label the shared delay record uses for the same knob
	"RATE":          "rate",
	"SPEED":         "rate",
	"FREQUENCY":     "rate",
	"FREQ":          "rate",
	"DEPTH":         "depth",
	"INTENSITY":     "depth",
	"THRESHOLD":     "threshold",
	"RATIO":         "ratio",
	"ATTACK":        "attack",
	"RELEASE":       "release",
	"DECAY":         "decay",
	"TAIL":          "decay",
	"LENGTH":        "decay",
	"LOW CUT":       "lowcut",
	"HIGH PASS":     "lowcut",
	"HPF":           "lowcut",
	"HIGH CUT":      "highcut",
	"LOW PASS":      "highcut",
	"LPF":           "highcut",
	"PRE DELAY":     "predelay",
	"PRE-DELAY":     "predelay", // the reverb knob a HeadRush block spells with a hyphen
	"PREDELAY":      "predelay",
	"RESONANCE":     "resonance",
	"RESO":          "resonance",
	"SPREAD":        "spread",
	"WIDTH":         "spread",
}

// canonicalParam maps a raw parameter name to its canonical knob name. Unknown
// names fall back to the normalised raw name, so "GAIN" and "DRIVE" meet at
// "gain" while "FLUTTER" stays "flutter".
func canonicalParam(raw string) string {
	name := strings.Join(strings.Fields(strings.ToUpper(strings.TrimSpace(raw))), " ")
	if c, ok := paramAliases[name]; ok {
		return c
	}
	return strings.ToLower(name)
}

// Canonical returns the shared knob name for a device's parameter label, so a
// decoder can carry knob identity across devices ("GAIN", "DRIVE" and
// "OVERDRIVE" all become "gain").
func Canonical(raw string) string { return canonicalParam(raw) }

// jaccard returns the Jaccard similarity of two token sets.
func jaccard(a, b []string) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	set := map[string]bool{}
	for _, t := range a {
		set[t] = true
	}
	inter := 0
	union := len(set)
	seen := map[string]bool{}
	for _, t := range b {
		if set[t] {
			if !seen[t] {
				inter++
				seen[t] = true
			}
		} else if !seen[t] {
			union++
			seen[t] = true
		}
	}
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// primaryFX maps a device's own category/module name to the canonical primary
// feature tag. Empty means "derive from the name via the keyword dictionary".
func PrimaryFX(category string) string {
	return primaryFXTags[strings.ToLower(strings.TrimSpace(category))]
}

var primaryFXTags = map[string]string{
	"distortion":       "drive",
	"od":               "drive",
	"drive":            "drive",
	"overdrive":        "drive",
	"boost":            "boost",
	"booster":          "boost",
	"compressor":       "comp",
	"comp":             "comp",
	"gate":             "gate",
	"ns":               "gate",
	"noise suppressor": "gate",
	"equalizer":        "eq",
	"eq":               "eq",
	"filter":           "filter",
	"wah":              "wah",
	"pitch":            "pitch",
	"delay":            "delay",
	"echo":             "delay",
	"reverb":           "reverb",
	"reverbs":          "reverb",
	"modulation":       "mod",
	"mod":              "mod",
	// GP-200 fixed blocks: DST holds drives, DLY delays, RVB reverbs, NR
	// the noise gates and VOL the volume block.
	"dst": "drive",
	"dly": "delay",
	"rvb": "reverb",
	"nr":  "gate",
	"vol": "volume",
}
