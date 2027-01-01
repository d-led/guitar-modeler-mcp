// Package chat turns a sentence a player types into the answers the
// configurator needs - a gain character, a space, an echo, a device - and learns
// the words from the phrases each answer is said with, instead of matching a
// table of them one row at a time.
package chat

import (
	"github.com/d-led/guitar-modeler-mcp/internal/configure"
	"github.com/d-led/guitar-modeler-mcp/internal/devices"
)

// Slot is one thing the chat fills in: the gain character, the space, the echo
// and its note value, the instrument, or the device to write for.
type Slot string

const (
	SlotDevice     Slot = "device"
	SlotInstrument Slot = "instrument"
	SlotGain       Slot = "gain"
	SlotRoom       Slot = "space"
	SlotEcho       Slot = "echo"
	SlotDivision   Slot = "note value"
)

// Value is one answer a slot takes, with the phrases people reach for it with.
// The phrases are the matcher's training text: the matcher learns character and
// word statistics from them, so "slap back", "slapbackk" and "slapbacks" all
// arrive at the same answer without anyone writing another rule.
type Value struct {
	Slot    Slot
	Name    string
	Phrases []string
}

// Values lists the answers a sentence can name: the configurator's own
// vocabulary, and the devices the tool writes for. The configurator is the one
// source of the gain characters, spaces, echoes, note values and instruments, so
// the chat cannot offer a word the draft would refuse.
func Values() []Value {
	out := []Value{
		value(SlotGain, "clean", "sparkling clean", "warm clean", "glassy", "chimey", "pristine", "bell like", "bell like clean", "crystal clean"),
		value(SlotGain, "edge", "edge of breakup", "on the edge", "just breaking up", "slightly hairy", "not quite clean", "brittle"),
		value(SlotGain, "crunch", "classic rock", "pushed", "medium gain", "gritty", "ac dc", "rock crunch"),
		value(SlotGain, "highgain", "high gain", "heavy", "metal", "saturated", "djent", "fizzy", "hot lead", "tight distortion", "high gain lead"),
		value(SlotGain, "bass", "bass guitar tone", "fat bottom", "low end"),

		value(SlotRoom, "no room", "dry", "no reverb", "upfront", "completely dry", "no space"),
		value(SlotRoom, "small room", "little room", "short room", "ambience", "a bit of space", "small space"),
		value(SlotRoom, "plate", "plate reverb", "studio plate", "smooth plate", "silky plate", "silky reverb"),
		value(SlotRoom, "hall", "hall reverb", "churchy", "church", "large room", "big room"),
		value(SlotRoom, "big hall", "huge hall", "cavernous", "cathedral", "vast space", "massive space", "big reverb", "huge reverb"),

		value(SlotEcho, "no echo", "no delay", "without delay", "dry echo", "no repeats"),
		value(SlotEcho, "slapback", "slap back", "rockabilly", "short slap", "single repeat", "one repeat", "short delay"),
		value(SlotEcho, "in tempo", "in time", "synced", "tempo synced", "rhythmic delay", "to the beat", "on the beat"),
		value(SlotEcho, "wash", "ambient", "swell", "long delay", "cloud", "cavernous echo", "endless repeats"),

		value(SlotDivision, "quarter note", "quarter", "1 4"),
		value(SlotDivision, "dotted eighth", "dotted 8th", "dotted 8", "3 16"),
		value(SlotDivision, "eighth note", "eighth", "1 8"),
		value(SlotDivision, "eighth triplet", "triplet", "1 8t", "triplet feel"),
		value(SlotDivision, "sixteenth note", "sixteenth", "16th", "1 16"),

		value(SlotInstrument, "guitar", "electric guitar", "six string"),
		value(SlotInstrument, "bass", "bass guitar", "on bass", "bass instrument", "four string"),
	}
	return append(out, deviceValues(out)...)
}

// value names one answer and seeds its phrases with the answer itself, so the
// exact word a catalog uses is always the strongest match.
func value(slot Slot, name string, phrases ...string) Value {
	return Value{Slot: slot, Name: name, Phrases: append([]string{name}, phrases...)}
}

// deviceValues are the devices the tool writes for, named the way the tool names
// them. A model's id ("ge200") and its display name ("Mooer GE200") both lead to
// the same answer, because a person repeats whichever the tool printed.
func deviceValues(taken []Value) []Value {
	seen := make(map[string]bool, len(taken))
	for _, v := range taken {
		seen[v.Name] = true
	}
	var out []Value
	for _, info := range devices.All() {
		if seen[info.Name] {
			continue
		}
		seen[info.Name] = true
		out = append(out, value(SlotDevice, info.Name, info.Description))
	}
	for _, family := range []string{
		devices.FamilyGigboard, devices.FamilyMooer, devices.FamilyGP200,
		devices.FamilyTHR, devices.FamilyWaza, devices.FamilyNUX, devices.FamilyQC,
	} {
		if !seen[family] {
			seen[family] = true
			out = append(out, value(SlotDevice, family, devices.Describe(family)))
		}
	}
	return out
}

// slotOrder is the order a conversation fills the slots in, so a reply reads the
// way a player thinks: what plays it, how hard, in what space, with what echo.
var slotOrder = []Slot{SlotDevice, SlotInstrument, SlotGain, SlotRoom, SlotEcho, SlotDivision}

// Slots is the order the conversation fills the answers in, for a matcher that
// reports one answer per slot in a stable order.
func Slots() []Slot { return append([]Slot(nil), slotOrder...) }

// optionWords lists the answers a slot takes, for the question the chat asks
// when the sentence did not name one.
func optionWords(slot Slot, values []Value) []string {
	var words []string
	for _, v := range values {
		if v.Slot == slot {
			words = append(words, v.Name)
		}
	}
	return words
}

// configuredValues is the vocabulary the configurator itself will accept, so a
// matcher test can hold the two lists together.
func configuredValues() []string {
	var out []string
	out = append(out, configure.Gains()...)
	for _, room := range configure.Rooms() {
		out = append(out, room.Name)
	}
	for _, echo := range configure.Echoes() {
		out = append(out, echo.Name)
	}
	for _, division := range configure.Divisions() {
		out = append(out, division.Name)
	}
	return out
}
