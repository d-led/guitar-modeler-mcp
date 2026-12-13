package chat

import (
	"math"
	"sort"
	"strings"
	"unicode"
)

// A Match is one answer the sentence named, and how sure the matcher is. The
// score is a cosine similarity: 1 is the phrase the vocabulary was seeded with,
// and anything the matcher reports has cleared the threshold below.
type Match struct {
	Slot  Slot
	Value string
	Score float64
}

// A Scorer turns a sentence into the answers it names. The chat speaks to this
// interface, so a different matcher - a pure-Go one for the light binary, an
// embedding one for the smarter binary - narrows the same conversation.
type Scorer interface {
	// Score returns at most one answer per slot, the one the sentence names.
	Score(sentence string) []Match
	// Suggest returns the slot's nearest answer whatever its score, for the
	// "did you mean" a person hears after an unknown word. ok is false when the
	// slot has no answers at all.
	Suggest(sentence string, slot Slot) (value string, score float64, ok bool)
	// Missed lists the words the vocabulary does not know, in the order said.
	Missed(sentence string) []string
}

// minScore is where a similarity stops being a coincidence. The features are
// character n-grams and whole words weighted by how rare they are in the
// vocabulary: an exact answer scores far above this, a typo of it stays above
// it, and two words that merely share a few letters fall below it.
const minScore = 0.45

// exemplar is one training phrase: the answer it names and its weighted feature
// vector.
type exemplar struct {
	slot   Slot
	name   string
	phrase string
	words  map[string]bool
	vec    map[string]float64
}

// sharesWord reports whether a window and the phrase have a content word in
// common, which is the evidence a moderate character score may lean on.
func (e exemplar) sharesWord(window string) bool {
	for _, token := range tokensOf(window) {
		if !stopwords[token] && e.words[stem(token)] {
			return true
		}
	}
	return false
}

// NgramScorer learns its vocabulary from the phrases of the answers: character
// trigrams and four-grams (which survive typos, spacing and inflection) together
// with the words themselves (which keep "shall" from being a hall).
type NgramScorer struct {
	exemplars []exemplar
	idf       map[string]float64 // learned rarity of each feature
	values    []Value
}

// trainingPhrase is one vocabulary phrase before the corpus statistics are known.
type trainingPhrase struct {
	slot   Slot
	name   string
	phrase string
	tf     map[string]float64
}

// NewNgramScorer learns the phrases of the given values.
func NewNgramScorer(values []Value) *NgramScorer {
	phrases := trainingPhrases(values)
	idf := inverseDocumentFrequencies(phrases)
	s := &NgramScorer{idf: idf, values: values}
	for _, phrase := range phrases {
		s.exemplars = append(s.exemplars, phrase.exemplar(idf))
	}
	return s
}

// trainingPhrases flattens the vocabulary into the phrases the matcher learns.
func trainingPhrases(values []Value) []trainingPhrase {
	var out []trainingPhrase
	for _, v := range values {
		for _, phrase := range v.Phrases {
			out = append(out, trainingPhrase{v.Slot, v.Name, phrase, termFrequencies(phrase)})
		}
	}
	return out
}

// inverseDocumentFrequencies learns how much a feature says: one shared by many
// phrases says little.
func inverseDocumentFrequencies(phrases []trainingPhrase) map[string]float64 {
	documentFrequency := make(map[string]int)
	for _, phrase := range phrases {
		for feature := range phrase.tf {
			documentFrequency[feature]++
		}
	}
	idf := make(map[string]float64, len(documentFrequency))
	for feature, count := range documentFrequency {
		idf[feature] = math.Log(1 + float64(len(phrases))/(1+float64(count)))
	}
	return idf
}

// knownWords is every content word the vocabulary contains, for the miss list.
func knownWords(values []Value) map[string]bool {
	known := make(map[string]bool)
	for _, v := range values {
		for _, phrase := range v.Phrases {
			for _, token := range tokensOf(phrase) {
				if !stopwords[token] && !isNumber(token) {
					known[stem(token)] = true
				}
			}
		}
	}
	return known
}

// exemplar turns a training phrase into its weighted vector and word set.
func (p trainingPhrase) exemplar(idf map[string]float64) exemplar {
	words := make(map[string]bool)
	for _, token := range tokensOf(p.phrase) {
		if !stopwords[token] && !isNumber(token) {
			words[stem(token)] = true
		}
	}
	return exemplar{slot: p.slot, name: p.name, phrase: normalise(p.phrase), words: words, vec: weighted(p.tf, idf)}
}

// DefaultScorer learns the configurator's own vocabulary.
func DefaultScorer() *NgramScorer { return NewNgramScorer(Values()) }

// Score finds, per slot, the answer the sentence comes closest to. The sentence
// is scored window by window - a phrase, two words, three - so "a warm clean
// with a big hall" finds "clean" and "big hall" without anyone cutting the
// sentence up first.
func (s *NgramScorer) Score(sentence string) []Match {
	tokens := tokensOf(sentence)
	if len(tokens) == 0 {
		return nil
	}
	best := make(map[Slot]Match)
	for start := range tokens {
		for length := 1; length <= maxWindow && start+length <= len(tokens); length++ {
			window := strings.Join(tokens[start:start+length], " ")
			vec := weighted(termFrequencies(window), s.idf)
			for _, ex := range s.exemplars {
				score := cosine(vec, ex.vec)
				if !ex.sharesWord(window) && score < typoFloor {
					continue
				}
				if better(score, ex, best[ex.slot]) {
					best[ex.slot] = Match{Slot: ex.slot, Value: ex.name, Score: score}
				}
			}
		}
	}
	return s.sorted(best, minScore)
}

// Suggest is the nearest answer in a slot, whatever its score: the "did you
// mean" a person hears after a word the vocabulary does not know.
func (s *NgramScorer) Suggest(sentence string, slot Slot) (string, float64, bool) {
	match, ok := s.best(sentence, slot)
	if !ok {
		return "", 0, false
	}
	return match.Value, match.Score, true
}

// Missed lists the content words no phrase in the vocabulary contains, so a
// person hears which of their words did not land.
func (s *NgramScorer) Missed(sentence string) []string {
	return MissedWords(sentence, s.values)
}

// MissedWords lists the content words the vocabulary does not know, in the order
// said. Both matchers share it: what the vocabulary contains does not depend on
// how two phrases are compared.
func MissedWords(sentence string, values []Value) []string {
	known := knownWords(values)
	seen := make(map[string]bool)
	var missed []string
	for _, token := range tokensOf(sentence) {
		if stopwords[token] || seen[token] || isNumber(token) || known[stem(token)] {
			continue
		}
		seen[token] = true
		missed = append(missed, token)
	}
	return missed
}

// best is the nearest answer in one slot, ignoring the reporting threshold. The
// shared-word gate does not apply here: a suggestion is offered as a question, so
// the nearest answer is what a person wants to hear even when it is only close.
func (s *NgramScorer) best(sentence string, slot Slot) (Match, bool) {
	tokens := tokensOf(sentence)
	if len(tokens) == 0 {
		return Match{}, false
	}
	best := Match{Slot: slot}
	for start := range tokens {
		for length := 1; length <= maxWindow && start+length <= len(tokens); length++ {
			vec := weighted(termFrequencies(strings.Join(tokens[start:start+length], " ")), s.idf)
			for _, ex := range s.exemplars {
				if ex.slot != slot {
					continue
				}
				if score := cosine(vec, ex.vec); better(score, ex, best) {
					best = Match{Slot: slot, Value: ex.name, Score: score}
				}
			}
		}
	}
	return best, best.Score > 0
}

// sorted keeps the best answer per slot, drops the ones below the threshold and
// orders the rest the way the conversation fills them in.
func (s *NgramScorer) sorted(best map[Slot]Match, floor float64) []Match {
	var out []Match
	for _, slot := range slotOrder {
		if match, ok := best[slot]; ok && match.Score >= floor {
			out = append(out, match)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

// maxWindow is how many words a single answer may be said in ("an echo in
// tempo", "edge of breakup").
const maxWindow = 5

// typoFloor is the similarity character evidence alone may stand on: letters
// shared without a shared word count only when the two strings are nearly the
// same, which is what carries a typo ("slapbackk") and not a coincidence
// ("shall" against "hall").
const typoFloor = 0.85

// termFrequencies counts the character and word features of a phrase:
// "c:..." for a lowercase run of letters and digits, "w:..." for a whole word,
// so a shared word weighs more than a shared snippet of one.
func termFrequencies(phrase string) map[string]float64 {
	normalised := normalise(phrase)
	if normalised == "" {
		return nil
	}
	out := make(map[string]float64)
	for _, token := range strings.Fields(normalised) {
		if stopwords[token] || isNumber(token) {
			continue
		}
		out["w:"+stem(token)]++
	}
	joined := "_" + strings.ReplaceAll(normalised, " ", "") + "_"
	runes := []rune(joined)
	for size := 3; size <= 4; size++ {
		for i := 0; i+size <= len(runes); i++ {
			out["c:"+string(runes[i:i+size])]++
		}
	}
	return out
}

// normalise lowercases a phrase and lays its letters and digits out with single
// spaces, so "Ping-Pong" and "ping pong!" are the same words.
func normalise(phrase string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(phrase) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}

// tokensOf is the phrase as words.
func tokensOf(phrase string) []string { return strings.Fields(normalise(phrase)) }

// stem drops the endings that make "halls" and "slapbacks" separate words. It is
// deliberately small: character n-grams already carry morphology, and a stemmer
// that invents words would only make the miss list lie.
func stem(word string) string {
	for _, suffix := range []string{"ing", "ed", "es", "s"} {
		if len(word) > len(suffix)+2 && strings.HasSuffix(word, suffix) {
			return word[:len(word)-len(suffix)]
		}
	}
	return word
}

// weighted scales the term frequencies by how rare each feature is among the
// vocabulary's phrases and normalises the vector, so a cosine is a comparison of
// directions rather than of lengths.
func weighted(tf map[string]float64, idf map[string]float64) map[string]float64 {
	if len(tf) == 0 {
		return nil
	}
	features := sortedKeys(tf)
	out := make(map[string]float64, len(tf))
	var sum float64
	for _, feature := range features {
		value := tf[feature] * idf[feature]
		out[feature] = value
		sum += value * value
	}
	if sum == 0 {
		return nil
	}
	norm := math.Sqrt(sum)
	for _, feature := range features {
		out[feature] /= norm
	}
	return out
}

// sortedKeys is a map's keys in order: floating-point sums are not associative,
// so summing over a map's own order would let a score wobble with each run and a
// value near the threshold could flip.
func sortedKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// cosine is the dot product of two normalised vectors.
func cosine(a, b map[string]float64) float64 {
	if len(a) > len(b) {
		a, b = b, a
	}
	var dot float64
	for _, feature := range sortedKeys(a) {
		dot += a[feature] * b[feature]
	}
	return dot
}

// better reports whether a phrase beats the current best: a higher similarity,
// or the same similarity within floating noise and the more specific phrase -
// "big hall" over the "hall" its own phrase contains.
func better(score float64, candidate exemplar, current Match) bool {
	if score > current.Score+1e-9 {
		return true
	}
	if math.Abs(score-current.Score) > 1e-9 {
		return false
	}
	return len(strings.Fields(candidate.phrase)) > len(strings.Fields(current.Value))
}

// isNumber reports whether a word is a digit run, which is a knob position or a
// tempo rather than a word the vocabulary should know.
func isNumber(word string) bool {
	for _, r := range word {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return word != ""
}

// stopwords are the words that carry no answer. They are kept out of the
// features and out of the miss list, so "a warm clean with a hall" complains
// about nothing.
var stopwords = map[string]bool{
	"a": true, "an": true, "and": true, "any": true, "are": true, "as": true,
	"at": true, "be": true, "been": true, "bit": true, "but": true, "by": true,
	"can": true, "could": true, "do": true, "for": true, "from": true,
	"give": true, "i": true, "in": true, "into": true, "is": true, "it": true,
	"its": true, "just": true, "like": true, "make": true, "me": true, "more": true,
	"my": true, "of": true, "on": true, "or": true, "please": true, "should": true,
	"some": true, "something": true, "that": true, "the": true, "then": true,
	"this": true, "to": true, "tone": true, "want": true, "with": true, "would": true,
	"sound": true, "sounds": true, "sounding": true, "write": true, "preset": true,
	"bpm": true, "beats": true, "tempo": true, "note": true, "value": true,
}
