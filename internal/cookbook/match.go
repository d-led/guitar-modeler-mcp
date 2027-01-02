package cookbook

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// ParamLink maps one source knob to the target's equivalent knob.
type ParamLink struct {
	Source    string `json:"source"`
	Target    string `json:"target"`
	Canonical string `json:"canonical"`
}

// Match is one source block mapped to its best target block.
type Match struct {
	Kind    string   `json:"kind"`
	Source  string   `json:"source"`
	Target  string   `json:"target,omitempty"`
	Score   float64  `json:"score"`
	Tags    []string `json:"source_tags"`
	Matched bool     `json:"matched"`
	Reason  string   `json:"reason,omitempty"`
	// Note is what moved beyond the model name - a cabinet that travelled as
	// another speaker configuration, say - so a substitution a player hears is
	// not silent.
	Note   string      `json:"note,omitempty"`
	Hints  []string    `json:"hints,omitempty"`
	Params []ParamLink `json:"params,omitempty"`
}

// Plan is the mapping table plus coverage percentages.
type Plan struct {
	Source   string             `json:"source_device"`
	Target   string             `json:"target_device"`
	Matches  []Match            `json:"matches"`
	Coverage float64            `json:"coverage"`
	ByKind   map[string]float64 `json:"coverage_by_kind"`
}

// matchThreshold is the score a target must reach to count as a match. A same
// kind alone scores 0.5, so a block always maps to its own kind, but only
// shared feature tags or a shared reference push it above "best effort".
const matchThreshold = 0.45

// Map maps each named source block to its best target block and reports
// coverage. Unmatched blocks are listed, not silently dropped.
func Map(source []Ingredient, target []Ingredient, targetDevice string, blocks []string) (Plan, error) {
	byName := indexByName(source)
	plan := Plan{Source: deviceOf(source), Target: targetDevice, ByKind: map[string]float64{}}
	// A cabinet inherits the amp's make only when it came from another device's
	// catalog. A preset made for the target itself carries choices already made
	// for it - a person named that cabinet - and the plan must not second-guess
	// them.
	followAmp := !strings.EqualFold(deviceOf(source), targetDevice)
	plan.Matches = matchBlocks(blocks, byName, target, followAmp)

	matched, kindTotal, kindMatched := 0, map[string]int{}, map[string]int{}
	for _, m := range plan.Matches {
		kindTotal[m.Kind]++
		if !m.Matched {
			continue
		}
		matched++
		kindMatched[m.Kind]++
	}
	if len(blocks) > 0 {
		plan.Coverage = float64(matched) / float64(len(blocks))
	}
	for kind, n := range kindTotal {
		plan.ByKind[kind] = float64(kindMatched[kind]) / float64(n)
	}
	return plan, nil
}

// matchBlocks plans every block in the order the preset runs them, so a cabinet
// standing behind an amp can see which amp that is.
func matchBlocks(blocks []string, byName map[string]Ingredient, target []Ingredient, followAmp bool) []Match {
	out := make([]Match, 0, len(blocks))
	var amp Ingredient
	for _, block := range blocks {
		src, ok := byName[strings.ToLower(strings.TrimSpace(block))]
		if !ok {
			out = append(out, Match{Source: block, Matched: false, Reason: "unknown source block"})
			continue
		}
		m, chosen := matchOne(src, target, amp, followAmp)
		if m.Matched && (src.Kind == KindAmp || src.Kind == KindBassAmp) {
			amp = chosen
		}
		out = append(out, m)
	}
	return out
}

// matchOne plans a single block and answers the target model it landed on.
func matchOne(src Ingredient, target []Ingredient, amp Ingredient, followAmp bool) (Match, Ingredient) {
	best, score, found := bestMatch(src, target)
	if found && followAmp && src.Kind == KindCab {
		best = cabBesideItsAmp(src, best, amp, target)
	}
	m := Match{Kind: src.Kind, Source: src.Name, Tags: src.Tags, Hints: hintsFor(src, target, found)}
	if !found {
		m.Reason = "no target block close enough"
		return m, Ingredient{}
	}
	m.Target = best.Name
	m.Score = score
	m.Matched = true
	m.Reason = describe(src, best)
	m.Note = whatMoved(src, best)
	m.Params = linkParams(src, best)
	return m, best
}

// hintRule is a static caveat about a source block whose on-device role does
// not travel: a plain match would copy the name and lose the meaning.
type hintRule struct {
	Device string
	Kind   string
	Name   string
	// Prefer is the ingredient kind the hint points the agent at — the
	// target's own equivalent blocks; Render builds the hint from those
	// blocks' names, which may be empty when the target has none.
	Prefer string
	Render func(preferred []string) string
}

// hintRules holds the translation caveats, one per source block whose name
// would otherwise be copied verbatim onto another device.
var hintRules = []hintRule{
	{Device: "wazaair", Kind: KindAmp, Name: "FLAT", Prefer: KindBassAmp, Render: wazaFlatHint},
}

// wazaFlatHint warns that the Waza Air's FLAT is the Air's bass stand-in, so a
// bass tone must land on the target's own bass amp rather than its neutral
// position (or, failing that, keep the stand-in's booster low-end lift).
func wazaFlatHint(bassVoices []string) string {
	lead := "FLAT is the Waza Air's neutral full-range voice, optimised for guitar and acoustic, " +
		"not a bass amp: a bass tone stands in with FLAT plus a booster low-end lift. "
	if len(bassVoices) == 0 {
		return lead + "This target has no bass amp, so keep lifting the low end yourself " +
			"(booster/EQ) rather than copying FLAT to its neutral position."
	}
	return lead + "For a bass tone use the target's own bass amp (" + strings.Join(bassVoices, ", ") +
		") rather than copying FLAT to the target's neutral position."
}

// hintsFor returns the translation caveats for a source block. They are
// attached whether or not the block finds a target, because the caveat is
// about the source block's role, not about the match.
func hintsFor(src Ingredient, target []Ingredient, matched bool) []string {
	var hints []string
	for _, rule := range hintRules {
		if rule.appliesTo(src) {
			hints = append(hints, rule.Render(namesOfKind(target, rule.Prefer)))
		}
	}
	if !matched && hasAnyTag(src, shaperTags) {
		hints = append(hints, lostShaperHint)
	}
	return hints
}

// shaperTags are the feature tags of a block that shapes the tone's level or
// EQ. Losing such a block in a port is not a cosmetic gap: its level and low
// end have to be recreated somewhere, or the target tone is quiet and thin.
var shaperTags = []string{"boost", "drive", "comp", "volume", "eq"}

// lostShaperHint is attached to an unmatched block that shaped level or tone.
const lostShaperHint = "No counterpart on the target, so this block's level and tone shaping is lost: " +
	"fold it into the target's own amp (gain/master, EQ) and its dynamics/compressor, re-deriving the " +
	"values on the target's scale — the ported tone is quieter and thinner than the source otherwise."

func hasAnyTag(in Ingredient, tags []string) bool {
	for _, t := range tags {
		if hasTag(in, t) {
			return true
		}
	}
	return false
}

func hasTag(in Ingredient, tag string) bool {
	for _, t := range in.Tags {
		if t == tag {
			return true
		}
	}
	return false
}

// appliesTo reports whether the caveat is about this source block.
func (r hintRule) appliesTo(src Ingredient) bool {
	return strings.EqualFold(r.Device, src.Device) && r.Kind == src.Kind && strings.EqualFold(r.Name, src.Name)
}

// namesOfKind returns the names of the target's blocks of one kind, in catalog
// order, so a hint can name the alternatives the target really offers.
func namesOfKind(ingredients []Ingredient, kind string) []string {
	var names []string
	for _, in := range ingredients {
		if in.Kind == kind {
			names = append(names, in.Name)
		}
	}
	return names
}

func indexByName(ingredients []Ingredient) map[string]Ingredient {
	out := make(map[string]Ingredient, len(ingredients))
	for _, in := range ingredients {
		key := strings.ToLower(strings.TrimSpace(in.Name))
		if _, exists := out[key]; !exists {
			out[key] = in
		}
	}
	return out
}

func deviceOf(ingredients []Ingredient) string {
	for _, in := range ingredients {
		if in.Device != "" {
			return in.Device
		}
	}
	return ""
}

// sameModel is the target's block of the same name, when it has one.
func sameModel(src Ingredient, target []Ingredient) (Ingredient, bool) {
	for _, t := range target {
		if src.Kind == t.Kind && strings.EqualFold(strings.TrimSpace(src.Name), strings.TrimSpace(t.Name)) {
			return t, true
		}
	}
	return Ingredient{}, false
}

// sameHardwareModel is the target model that is the same hardware as the source:
// they name the same model designation, a word with a digit in it, the way "800"
// and "82 Lead 800" both name the Marshall JCM800. A designation cannot be prose,
// so a GP-200 delay described as a "tube-driven tape echo" does not become a tape
// echo by its description alone.
//
// A catalog can name that hardware more than once, once per channel - the
// Gigboard lists the Peavey 5150 II as 99 PV51 II Clean, Crunch and Lead, the
// Mooer as PV 5050 CL and DS - so the gain character says which channel was
// played. Where the target has no channel with that gain, the nearest it has is
// taken: a crunch tone on a two-channel 5150 belongs on the drive channel, not on
// the clean one. Between two channels equally close, the one naming more of the
// source's hardware wins, so an EVH-modeled amp reaches the model of an EVH rather
// than of the Peavey it is derived from. A source that states no gain character has
// nothing to choose by, and the target keeps its own order rather than claiming to
// know.
func sameHardwareModel(src Ingredient, target []Ingredient) (Ingredient, bool) {
	wanted := designations(src.Hardware())
	sourceBrands := brandWords(src.Hardware())
	played, told := gainRanks[GainOf(src.Tags)]
	var best Ingredient
	bestDistance, bestShared := 0, 0
	for _, t := range target {
		named := designations(t.Hardware())
		if src.Kind != t.Kind || SharedHardware(wanted, named) == 0 {
			continue
		}
		if !told {
			return t, true
		}
		distance := furthestChannel
		if rank, ok := gainRanks[GainOf(t.Tags)]; ok {
			distance = rankDistance(played, rank)
		}
		shared := SharedHardware(sourceBrands, brandWords(t.Hardware()))
		if best.Name == "" || distance < bestDistance || (distance == bestDistance && shared > bestShared) {
			best, bestDistance, bestShared = t, distance, shared
		}
	}
	return best, best.Name != ""
}

// sameReferenceModel is the target model that names the same hardware the way
// the source names it: both catalogs write "Fender Tweed Deluxe", so they mean
// one amplifier, whatever gain class each attaches to it. A name that is only a
// make ("Fender") names no hardware and answers nothing.
func sameReferenceModel(src Ingredient, target []Ingredient) (Ingredient, bool) {
	wanted := HardwareWords(src.Reference())
	for _, t := range target {
		if t.Kind != src.Kind || ReferenceSimilarity(src, t) < 1 {
			continue
		}
		if SharedModels(wanted, HardwareWords(t.Reference())) == 0 {
			continue
		}
		return t, true
	}
	return Ingredient{}, false
}

// brandWords keeps the words that name a make, however short. "EVH" is three
// letters, and HardwareWords drops those, but it is still who made the amplifier,
// and it is what tells the model of an EVH from the model of the Peavey it derives
// from.
func brandWords(text string) map[string]bool {
	out := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(text), notWord) {
		if IsBrand(word) {
			out[word] = true
		}
	}
	return out
}

// gainRanks orders the gain characters from the cleanest to the most driven, so
// one target channel can be read as nearer or further from the one played.
var gainRanks = map[string]int{"clean": 0, "edge": 1, "crunch": 2, "highgain": 3}

// furthestChannel is the distance of a channel that states no gain character at
// all: further than any channel that does, and still choosable when it is the only
// one the target has.
const furthestChannel = 4

// rankDistance is how far apart two gain characters are on the ladder above.
func rankDistance(a, b int) int {
	if a > b {
		return a - b
	}
	return b - a
}

// designations keeps the hardware words that are model designations.
func designations(text string) map[string]bool {
	words := map[string]bool{}
	for word := range HardwareWords(text) {
		if strings.IndexFunc(word, func(r rune) bool { return unicode.IsDigit(r) }) >= 0 {
			words[word] = true
		}
	}
	return words
}

// bestMatch returns the highest-scoring target and whether it clears the bar. A
// model the target already has is that model: scoring by kind, tags and hardware
// alone picked the catalog's first block of a class, so writing a preset for the
// device it came from could swap a named 4x12 for another 4x12.
func bestMatch(src Ingredient, target []Ingredient) (Ingredient, float64, bool) {
	if same, ok := sameModel(src, target); ok {
		return same, 1, true
	}
	// Then the model that stands for the same hardware. A catalog that calls an
	// amp "800" and another that calls it "82 Lead 800" agree on the Marshall
	// JCM800 they emulate, and that is a better answer than whatever else shares
	// the source's gain class.
	if same, ok := sameHardwareModel(src, target); ok {
		return same, 1, true
	}
	// Then a model the target states under the same hardware name. Two catalogs
	// that both write "Fender Tweed Deluxe" mean one amplifier, whatever gain
	// class each of them attaches to it; a name that is only a make is no
	// hardware name and says nothing.
	if same, ok := sameReferenceModel(src, target); ok {
		return same, 1, true
	}
	var best Ingredient
	bestScore := -1.0
	for _, t := range target {
		if s := score(src, t); s > bestScore {
			bestScore = s
			best = t
		}
	}
	if bestScore < matchThreshold {
		return Ingredient{}, bestScore, false
	}
	// Effects must share a feature tag or a real-hardware reference: a plain
	// delay does not "cover" a harmonizer just because both are effects. Amps
	// and cabs map by kind alone (any amp is a real substitution).
	if src.Kind == KindFX {
		if len(intersect(src.Tags, best.Tags)) == 0 && ReferenceSimilarity(src, best) == 0 {
			return Ingredient{}, bestScore, false
		}
	}
	return best, bestScore, true
}

// score rates how well a target block covers a source block. Same kind is the
// dominant signal (0.5); a cabinet's speaker configuration (0.3) and a shared
// real-hardware reference (0.2) refine it. The maximum is 1.0. For a cabinet the
// tag overlap is not asked about, because a cabinet's tags are what its name
// mentions: a 1x12 named after an amp that carries a reverb tag lost to a 4x10
// that shared none, and the speakers are the thing a cabinet has.
func score(src, tgt Ingredient) float64 {
	s := 0.0
	if src.Kind == tgt.Kind {
		s += 0.5
	}
	if src.Kind == KindCab {
		s += 0.3 * cabFit(CabClass(src.Name, src.Reference()), CabClass(tgt.Name, tgt.Reference()))
	} else {
		s += 0.3 * jaccard(src.Tags, tgt.Tags)
	}
	s += 0.2 * ReferenceSimilarity(src, tgt)
	return s
}

// cabFit grades one speaker configuration standing in for another, from 1 for the
// same box down to 0 for a different size in a different count. The order is what
// a player would choose: the same configuration, then the same speaker size (a
// 12" stays a 12"), then the same number of speakers, and a 1x8 combo next to
// whatever the catalogue's smallest is rather than next to a bass 4x10.
func cabFit(src, tgt string) float64 {
	if src == "" || tgt == "" {
		return 0
	}
	if src == tgt {
		return 1
	}
	speakers, size, okSrc := splitCabClass(src)
	tSpeakers, tSize, okTgt := splitCabClass(tgt)
	if !okSrc || !okTgt {
		return 0
	}
	switch {
	case size == tSize:
		return 0.7
	case speakers == tSpeakers:
		return 0.5
	}
	return 0
}

// splitCabClass reads a configuration back into its count and its speaker size.
func splitCabClass(class string) (speakers, size int, ok bool) {
	left, right, found := strings.Cut(class, "x")
	if !found {
		return 0, 0, false
	}
	speakers, errSpeakers := strconv.Atoi(left)
	size, errSize := strconv.Atoi(right)
	return speakers, size, errSpeakers == nil && errSize == nil
}

// cabBesideItsAmp picks the cabinet the preset's own amp implies. A catalog can
// name a cabinet only by its count - "American 2x12" against one that calls
// every 2x12 a 2x12 - and then the shared count makes any of them the same
// hardware. In that case the amp behind it decides the make: a Fender-modeled
// amp takes the cabinet modeled after a Fender, not the first 2x12 in the list.
func cabBesideItsAmp(src, chosen, amp Ingredient, target []Ingredient) Ingredient {
	if amp.Kind == "" || sharesMake(src, chosen) {
		return chosen
	}
	class := CabClass(src.Name, src.Reference())
	best, bestShared := chosen, 0
	for _, t := range target {
		if t.Kind != KindCab || CabClass(t.Name, t.Reference()) != class {
			continue
		}
		if n := countShared(makeWords(amp.Hardware()), makeWords(t.Hardware())); n > bestShared {
			best, bestShared = t, n
		}
	}
	return best
}

// CabOfTheAmpMake is the cabinet a draft's amp implies, from the cabinets the
// target catalog names. The amp states the hardware it stands for, so the cabinet
// that names the same make is the speaker it was played through, and the one that
// shares a model word as well is nearer still. The amp's own speaker count breaks
// what is left.
//
// False when no cabinet names a make the amp names, which is not a failure to
// look hard enough: a catalog can call its cabinets by voicing only - the THR's
// "American 2x12" - and then nothing in it says whose speaker is in the box.
// "American" is not the word "Fender", and reading it as one would be inventing
// the pairing the catalog declined to state.
func CabOfTheAmpMake(amp Ingredient, cabinets []Ingredient) (Ingredient, bool) {
	ampWords := HardwareWords(amp.Hardware())
	class := CabClass(amp.Name, amp.Reference())
	var best Ingredient
	bestShared := 0
	for _, cab := range cabinets {
		if cab.Kind != KindCab {
			continue
		}
		cabWords := HardwareWords(cab.Hardware())
		if !namesSharedMake(ampWords, cabWords) {
			continue
		}
		shared := SharedHardware(ampWords, cabWords)
		if class != "" && CabClass(cab.Name, cab.Reference()) == class {
			shared++
		}
		if shared > bestShared {
			best, bestShared = cab, shared
		}
	}
	if best.Name == "" {
		return Ingredient{}, false
	}
	return best, true
}

// namesSharedMake reports whether two descriptions name a common make, which is
// the claim a cabinet is picked on. A shared model word alone is not enough: two
// catalogs can call an unrelated speaker "vintage" without naming a maker.
func namesSharedMake(left, right map[string]bool) bool {
	for word := range left {
		if right[word] && IsBrand(word) {
			return true
		}
	}
	return false
}

// sharesMake reports whether a cabinet and the model it matched state a common
// make, which means the match already knows whose speaker it is.
func sharesMake(src, chosen Ingredient) bool {
	return countShared(cabMakeWords(src), cabMakeWords(chosen)) > 0
}

// cabMakeWords is an ingredient's hardware words with the speaker configuration
// left out, because every cabinet of a size shares that and it says nothing
// about who made the speaker.
func cabMakeWords(ing Ingredient) map[string]bool {
	return makeWords(ing.Hardware())
}

// makeWords keeps the hardware words that are not a speaker configuration.
func makeWords(text string) map[string]bool {
	out := map[string]bool{}
	for word := range HardwareWords(text) {
		if _, _, isConfig := splitCabClass(strings.ToLower(word)); isConfig {
			continue
		}
		out[word] = true
	}
	return out
}

// countShared counts the words two sets have in common.
func countShared(a, b map[string]bool) int {
	shared := 0
	for word := range a {
		if b[word] {
			shared++
		}
	}
	return shared
}

// whatMoved says what a matched block changed besides its model. A cabinet that
// travelled as another speaker configuration is one: a tone played through a 1x8
// and one played through a 1x12 are not the same tone. It is not a finding; it
// is the trade the conversion made.
func whatMoved(src, tgt Ingredient) string {
	if src.Kind != KindCab {
		return ""
	}
	from, to := CabClass(src.Name, src.Reference()), CabClass(tgt.Name, tgt.Reference())
	if from == "" || to == "" || from == to {
		return ""
	}
	return fmt.Sprintf("the speaker configuration moved: %s became %s", from, to)
}

// describe explains a match in one line: the shared tags that carried it.
func describe(src, tgt Ingredient) string {
	if strings.EqualFold(strings.TrimSpace(src.Name), strings.TrimSpace(tgt.Name)) {
		return "same model"
	}
	shared := intersect(src.Tags, tgt.Tags)
	if len(shared) == 0 {
		if src.Kind == tgt.Kind {
			return fmt.Sprintf("same kind (%s)", src.Kind)
		}
		return "best effort"
	}
	return "shared tags: " + strings.Join(shared, ", ")
}

func intersect(a, b []string) []string {
	set := make(map[string]bool, len(a))
	for _, t := range a {
		set[t] = true
	}
	var out []string
	for _, t := range b {
		if set[t] {
			out = append(out, t)
			delete(set, t)
		}
	}
	return out
}

// linkParams maps a source block's knobs to the target block's knobs by their
// canonical names ("GAIN" and "DRIVE" both canonicalise to "gain"). Only knobs
// both blocks actually expose are linked; the result is a starting point for
// the agent to carry the values across, not a value conversion.
func linkParams(src, tgt Ingredient) []ParamLink {
	srcByCanon := map[string]string{}
	for _, p := range src.Params {
		if c := canonicalParam(p); srcByCanon[c] == "" {
			srcByCanon[c] = p
		}
	}
	tgtByCanon := map[string]string{}
	for _, p := range tgt.Params {
		if c := canonicalParam(p); tgtByCanon[c] == "" {
			tgtByCanon[c] = p
		}
	}
	if isAmp(src.Kind) && isAmp(tgt.Kind) {
		linkAmpOutput(tgtByCanon)
	}

	var out []ParamLink
	for canon, sp := range srcByCanon {
		tp, ok := tgtByCanon[canon]
		if !ok {
			continue
		}
		out = append(out, ParamLink{Source: sp, Target: tp, Canonical: canon})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Canonical < out[j].Canonical })
	return out
}

// isAmp reports whether a block kind carries an amplifier's output level.
func isAmp(kind string) bool { return kind == "amp" || kind == "bassamp" }

// linkAmpOutput lets an amp's Volume answer to Master. The two names are the
// same knob inside an amplifier, but a pedal's Volume canonicalises to "level"
// so it can link to another pedal's Level, which is a different job.
func linkAmpOutput(tgtByCanon map[string]string) {
	if tgtByCanon["master"] != "" {
		return
	}
	if volume, ok := tgtByCanon["level"]; ok {
		tgtByCanon["master"] = volume
	}
}
