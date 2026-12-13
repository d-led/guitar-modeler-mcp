package chat

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
)

// SlotTempo is the one answer that is a number rather than a word: the beat an
// echo in tempo is measured against.
const SlotTempo Slot = "tempo"

// Turn is what one sentence did to the conversation: the answers it added, the
// words that did not land, the nearest answer to one of them, and the question
// still open - empty when the preset can be written.
type Turn struct {
	Heard      []Match
	Missed     []string
	Suggestion string
	Open       Slot
	Options    []string
	Ready      bool
	Answers    configure.Answers
}

// Conversation holds the answers as a person talks. A later sentence overrides
// an earlier one, which is what makes "actually, a plate" work.
type Conversation struct {
	scorer  Scorer
	values  []Value
	answers configure.Answers
}

// NewConversation starts from the answers already given (the flags), which a
// sentence may still change.
func NewConversation(scorer Scorer, values []Value, given configure.Answers) *Conversation {
	return &Conversation{scorer: scorer, values: values, answers: given}
}

// Say takes one sentence, applies the answers it names and reports what is still
// open. A note value implies the tempo echo it can only belong to.
func (c *Conversation) Say(sentence string) Turn {
	matches := c.scorer.Score(sentence)
	division, echo := c.apply(matches)
	if division && !echo && c.answers.Echo == "" {
		c.answers.Echo = "in tempo"
	}
	if tempo, ok := tempoIn(sentence, division || c.answers.Echo == "in tempo"); ok {
		c.answers.TempoBPM = tempo
	}

	turn := c.State()
	turn.Heard = matches
	turn.Missed = c.scorer.Missed(sentence)
	if len(turn.Missed) > 0 {
		turn.Suggestion = c.suggest(turn.Missed)
	}
	return turn
}

// apply writes the answers a sentence named and reports the two that change what
// else is asked: a note value brings the tempo echo, an echo that needs numbers
// brings its questions.
func (c *Conversation) apply(matches []Match) (division, echo bool) {
	for _, match := range matches {
		switch match.Slot {
		case SlotGain:
			c.setGain(match.Value)
		case SlotRoom:
			c.answers.Room = match.Value
		case SlotEcho:
			c.answers.Echo = match.Value
			echo = true
		case SlotDivision:
			c.answers.Division = match.Value
			division = true
		case SlotInstrument:
			c.answers.Instrument = match.Value
			if match.Value == "bass" && c.answers.Gain == "" {
				c.answers.Gain = "bass"
			}
		case SlotDevice:
			c.answers.Device = devices.ID(match.Value)
		}
	}
	return division, echo
}

// setGain is a gain character, and "bass" names the instrument it is played on
// when the sentence did not.
func (c *Conversation) setGain(gain string) {
	c.answers.Gain = gain
	if gain == "bass" && c.answers.Instrument == "" {
		c.answers.Instrument = "bass"
	}
}

// Values is the vocabulary this conversation hears, so a front end can list it
// without keeping its own copy of what the chat knows.
func (c *Conversation) Values() []Value { return append([]Value(nil), c.values...) }

// State is the conversation as it stands, with the next question open.
func (c *Conversation) State() Turn {
	turn := Turn{Answers: c.answers}
	switch {
	case c.answers.Device == "":
		turn.Open = SlotDevice
	case c.answers.Gain == "":
		turn.Open = SlotGain
	case c.answers.Echo == "in tempo" && c.answers.Division == "":
		turn.Open = SlotDivision
	case c.answers.Echo == "in tempo" && c.answers.TempoBPM <= 0:
		turn.Open = SlotTempo
	default:
		turn.Ready = true
		return turn
	}
	if turn.Open != SlotDevice {
		turn.Options = optionWords(turn.Open, c.values)
	}
	return turn
}

// suggest is the nearest answer to the words the vocabulary does not know, so the
// reply can offer one instead of only saying the words were missed. Each unknown
// word is compared on its own: the sentence around it already landed, so scoring
// the whole sentence would only offer that sentence's own answers back.
func (c *Conversation) suggest(missed []string) string {
	best, bestScore := "", 0.0
	for _, word := range missed {
		for _, slot := range slotOrder {
			if slot == SlotDivision && c.answers.Echo != "in tempo" {
				continue
			}
			if slot == SlotDevice || slot == SlotInstrument {
				continue
			}
			value, score, ok := c.scorer.Suggest(word, slot)
			if ok && score > bestScore {
				best, bestScore = value, score
			}
		}
	}
	return best
}

// tempoIn reads "at 90" or "90 bpm" as the song's tempo. Only a number next to
// "bpm" or "at" counts: a bare number is more likely a knob position or a model
// name.
var (
	tempoBPM = regexp.MustCompile(`(?i)\b(\d{2,3})\s*bpm\b`)
	tempoAt  = regexp.MustCompile(`(?i)\bat\s+(\d{2,3})\b`)
)

// tempoIn is the tempo a sentence names, when it names one. "90 bpm" is always
// a tempo; "at 90" only counts beside a note value or an echo in tempo, because
// elsewhere the number is likelier to be a model name or a knob position.
func tempoIn(sentence string, tempoContext bool) (float64, bool) {
	patterns := []*regexp.Regexp{tempoBPM}
	if tempoContext {
		patterns = append(patterns, tempoAt)
	}
	for _, re := range patterns {
		if match := re.FindStringSubmatch(sentence); match != nil {
			value, err := strconv.ParseFloat(match[1], 64)
			if err == nil && value >= 20 && value <= 400 {
				return value, true
			}
		}
	}
	return 0, false
}

// QuestionText is what the chat asks for an open slot, in the words a player
// reads: the same wording serves the console and any other front end.
func QuestionText(slot Slot, options []string) string {
	switch slot {
	case SlotDevice:
		return "which device should it be written for? (guitar-modeler-mcp device list)"
	case SlotGain:
		return "what gain character? " + strings.Join(options, ", ")
	case SlotInstrument:
		return "what instrument? " + strings.Join(options, ", ")
	case SlotRoom:
		return "what space? " + strings.Join(options, ", ")
	case SlotEcho:
		return "what echo? " + strings.Join(options, ", ")
	case SlotDivision:
		return "which note value? " + strings.Join(options, ", ")
	case SlotTempo:
		return "what tempo, in beats per minute? (120 is a common one)"
	}
	return ""
}
