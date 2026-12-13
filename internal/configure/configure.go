// Package configure turns the words a player uses into the recipe a preset is
// drafted from: a gain character, a space, an echo. It asks for nothing that
// has a unit - a space is named, an echo is named, and the milliseconds and
// seconds are calculated from beats per minute - because the numbers a device
// takes are the tool's business, not the player's.
package configure

import (
	"fmt"
	"math"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cookbook"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// Gains lists the gain characters a player picks by ear, in the vocabulary the
// device catalogs tag their amps with.
func Gains() []string {
	return []string{"clean", "edge", "crunch", "highgain", "bass"}
}

// Instruments lists the instrument classes the tool knows how to dress.
func Instruments() []string {
	return []string{"guitar", "bass"}
}

// A Division is a note value a musician names, and the share of a beat it
// lasts. It is how an echo is asked for: "an eighth note behind the beat",
// never "250 milliseconds".
type Division struct {
	Name  string
	Beats float64
}

// Divisions lists the note values an echo can sit on, slowest first.
func Divisions() []Division {
	return []Division{
		{"quarter note", 1},
		{"dotted eighth", 0.75},
		{"eighth note", 0.5},
		{"eighth triplet", 1.0 / 3},
		{"sixteenth note", 0.25},
	}
}

// A Room is a space a musician names, and the tail it leaves. The times are
// ours: a plate is not a hall, and neither is measured from anything.
type Room struct {
	Name        string
	RT60Seconds float64
}

// Rooms lists the spaces, dry first. A zero time means no reverb at all.
func Rooms() []Room {
	return []Room{
		{"no room", 0},
		{"small room", 0.9},
		{"plate", 1.6},
		{"hall", 2.4},
		{"big hall", 3.5},
	}
}

// An Echo is a repeat a musician names. Beats zero means the spacing is the
// word's own rather than the tempo's; a positive value means the spacing is
// calculated from the tempo and the note value chosen beside it.
type Echo struct {
	Name         string
	Beats        float64
	Milliseconds float64
	FeedbackDB   float64
	WetDB        float64
}

// FromTempo reports whether this echo needs a tempo and a note value.
func (e Echo) FromTempo() bool { return e.Beats > 0 }

// Echoes lists the repeats, driest first. A slapback is a fixed short spacing
// because that is what makes it one; a wash ignores the beat for the same
// reason.
func Echoes() []Echo {
	return []Echo{
		{Name: "no echo"},
		{Name: "slapback", Milliseconds: 110, FeedbackDB: -9, WetDB: -6},
		{Name: "in tempo", Beats: 1, FeedbackDB: -6, WetDB: -6},
		{Name: "wash", Milliseconds: 600, FeedbackDB: -3, WetDB: -6},
	}
}

// Answers are what a person chose, in the words above. Every field but Device
// may be left empty, and Build names what it is missing.
type Answers struct {
	Device     string
	Instrument string
	Gain       string
	Room       string
	Echo       string
	Division   string
	TempoBPM   float64
	Name       string
}

// Build turns the words into the recipe a preset is drafted from. Every number
// it writes is either a named space's own time or a spacing calculated from the
// tempo, and the reason beside each one says which.
func Build(a Answers) (recipe.Recipe, error) {
	if normalise(a.Device) == "" {
		return recipe.Recipe{}, fmt.Errorf("no device chosen to write the preset for; --device takes one of the targets `guitar-modeler-mcp device` lists")
	}
	gain, err := gainOf(a)
	if err != nil {
		return recipe.Recipe{}, err
	}
	room, err := roomOf(a.Room)
	if err != nil {
		return recipe.Recipe{}, err
	}
	echo, err := echoOf(a)
	if err != nil {
		return recipe.Recipe{}, err
	}
	tempo, err := tempoOf(a)
	if err != nil {
		return recipe.Recipe{}, err
	}
	instrument := playedOn(a.Instrument, gain)
	rec := recipe.Recipe{
		GainClass:  gain,
		Instrument: instrument,
		TempoBPM:   tempo,
		Ingredients: []recipe.Ingredient{{
			Kind:       ampKind(instrument),
			Tag:        gain,
			Reason:     "chosen by the player, not measured",
			Confidence: 1,
		}},
	}
	rec.Ingredients = append(rec.Ingredients, echoIngredients(echo, a)...)
	if room.RT60Seconds > 0 {
		rec.Ingredients = append(rec.Ingredients, recipe.Ingredient{
			Kind:       cookbook.KindFX,
			Tag:        "reverb",
			Reason:     fmt.Sprintf("a %s rings for %.1f s", room.Name, room.RT60Seconds),
			Confidence: 1,
			Params:     map[string]float64{recipe.ParamRT60S: room.RT60Seconds},
		})
	}
	if echo.FromTempo() {
		rec.Playing = fmt.Sprintf("echo on the %s at %g bpm", chosenDivision(a.Division).Name, a.TempoBPM)
	}
	return rec, nil
}

// The tempos a metronome offers. A song is played in this range, and a number
// outside it is a typo rather than a tempo.
const (
	minTempoBPM = 20
	maxTempoBPM = 400
)

// tempoOf validates the tempo a person gave. It is kept even when no echo is
// measured against it: the preset's own tempo is what a synced effect on the
// device counts by.
func tempoOf(a Answers) (float64, error) {
	if a.TempoBPM <= 0 {
		return 0, nil
	}
	if a.TempoBPM < minTempoBPM || a.TempoBPM > maxTempoBPM {
		return 0, fmt.Errorf("a tempo of %g bpm is outside the %d to %d a metronome offers; --bpm takes the song's tempo",
			a.TempoBPM, minTempoBPM, maxTempoBPM)
	}
	return a.TempoBPM, nil
}

// Name is what to call a preset made from these words, naming the two things a
// player picked first: the gain and the space. It stays a name a file can carry
// unchanged, so no punctuation goes in it.
func Name(a Answers) string {
	name := title(gainOf2(a))
	if room, err := roomOf(a.Room); err == nil && room.RT60Seconds > 0 {
		name += " " + room.Name
	}
	return name
}

// gainOf2 is the chosen gain character as a person wrote it, for the name.
func gainOf2(a Answers) string {
	if gain, err := gainOf(a); err == nil {
		return gain
	}
	return normalise(a.Gain)
}

// title capitalises a word so it reads as a preset name.
func title(word string) string {
	if word == "" {
		return ""
	}
	return strings.ToUpper(word[:1]) + word[1:]
}

// echoIngredients names the delay, with the spacing the echo's words or the
// tempo imply.
func echoIngredients(echo Echo, a Answers) []recipe.Ingredient {
	if echo.Name == "no echo" {
		return nil
	}
	spacing, reason := echo.Milliseconds, fmt.Sprintf("a %s is a fixed %.0f ms", echo.Name, echo.Milliseconds)
	if echo.FromTempo() {
		spacing = spacingOf(a)
		reason = fmt.Sprintf("a %s at %g bpm is %.0f ms", chosenDivision(a.Division).Name, a.TempoBPM, spacing)
	}
	return []recipe.Ingredient{{
		Kind:       cookbook.KindFX,
		Tag:        "delay",
		Reason:     reason,
		Confidence: 1,
		Params: map[string]float64{
			recipe.ParamTimeMS:     spacing,
			recipe.ParamFeedbackDB: echo.FeedbackDB,
			recipe.ParamWetDB:      echo.WetDB,
		},
	}}
}

// spacingOf calculates the gap between repeats: a beat is 60/bpm seconds, and
// the note value says how much of the beat the gap is.
func spacingOf(a Answers) float64 {
	secondsPerBeat := 60 / a.TempoBPM
	return math.Round(secondsPerBeat * chosenDivision(a.Division).Beats * 1000)
}

// gainOf validates the chosen gain character.
func gainOf(a Answers) (string, error) {
	gain := normalise(a.Gain)
	if gain == "" {
		return "", fmt.Errorf("no gain character chosen; --gain takes one of %s", strings.Join(Gains(), ", "))
	}
	for _, known := range Gains() {
		if gain == known {
			return gain, nil
		}
	}
	return "", fmt.Errorf("no gain character %q; --gain takes one of %s", a.Gain, strings.Join(Gains(), ", "))
}

// roomOf finds the named space. A player who names none wants the dry tone, so
// no space is the default rather than an error.
func roomOf(name string) (Room, error) {
	if normalise(name) == "" {
		return Rooms()[0], nil
	}
	for _, room := range Rooms() {
		if normalise(room.Name) == normalise(name) {
			return room, nil
		}
	}
	return Room{}, fmt.Errorf("no space called %q; --room takes one of %s", name, roomWords())
}

// echoOf finds the named repeat, and holds it to having the tempo and note
// value it is measured against.
func echoOf(a Answers) (Echo, error) {
	echo, err := findEcho(a.Echo)
	if err != nil {
		return Echo{}, err
	}
	return echo.checked(a)
}

// findEcho finds the named repeat without asking anything of it, so a caller
// can learn whether the word needs a tempo at all. Naming no echo means none.
func findEcho(name string) (Echo, error) {
	if normalise(name) == "" {
		return Echoes()[0], nil
	}
	for _, echo := range Echoes() {
		if normalise(echo.Name) == normalise(name) {
			return echo, nil
		}
	}
	return Echo{}, fmt.Errorf("no echo called %q; --echo takes one of %s", name, echoWords())
}

// checked holds an echo that needs a tempo and a note value to having them.
func (e Echo) checked(a Answers) (Echo, error) {
	if !e.FromTempo() {
		return e, nil
	}
	if a.TempoBPM <= 0 {
		return Echo{}, fmt.Errorf("an echo %s needs the tempo in beats per minute; --bpm takes one, and 120 is a common one", e.Name)
	}
	for _, division := range Divisions() {
		if normalise(division.Name) == normalise(a.Division) {
			return e, nil
		}
	}
	return Echo{}, fmt.Errorf("no note value called %q; --division takes one of %s", a.Division, divisionWords())
}

// chosenDivision finds the note value, having been validated by checked.
func chosenDivision(name string) Division {
	for _, division := range Divisions() {
		if normalise(division.Name) == normalise(name) {
			return division
		}
	}
	return Division{}
}

// playedOn is the instrument a tone is played on: the one the player named, and a
// bass whenever the gain character itself is bass - a bass gain asked for while
// the instrument still says guitar drafted a guitar amp for a bass tone.
func playedOn(instrument, gain string) string {
	if normalise(gain) == "bass" {
		return "bass"
	}
	return instrumentOf(instrument)
}

// instrumentOf defaults to the guitar, which is what most takes are.
func instrumentOf(name string) string {
	if normalise(name) == "bass" {
		return "bass"
	}
	return "guitar"
}

// ampKind is the bass amp for a bass, the guitar amp otherwise.
func ampKind(instrument string) string {
	if normalise(instrument) == "bass" {
		return cookbook.KindBassAmp
	}
	return cookbook.KindAmp
}

// normalise compares words the way a person types them: case and surrounding
// spaces do not matter.
func normalise(word string) string { return strings.ToLower(strings.TrimSpace(word)) }

// roomWords, echoWords and divisionWords list the vocabulary for an error.
func roomWords() string { return OrList(roomNames()) }

func echoWords() string { return OrList(echoNames()) }

func divisionWords() string { return OrList(divisionNames()) }

// OrList reads like a person lists things: comma separated, and with "or"
// before the last. The words a flag offers and the words an error offers come
// from the same vocabulary, so they are written the same way.
func OrList(words []string) string {
	if len(words) < 2 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:len(words)-1], ", ") + " or " + words[len(words)-1]
}
