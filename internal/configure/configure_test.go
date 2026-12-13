package configure

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
)

// echoIn returns the delay the recipe names, for the tests that care how far
// apart the repeats are.
func echoIn(t *testing.T, rec recipe.Recipe) recipe.Ingredient {
	t.Helper()
	for _, ingredient := range rec.Ingredients {
		if ingredient.Tag == "delay" {
			return ingredient
		}
	}
	t.Fatalf("the recipe names no echo: %+v", rec.Ingredients)
	return recipe.Ingredient{}
}

// roomIn returns the reverb the recipe names.
func roomIn(t *testing.T, rec recipe.Recipe) recipe.Ingredient {
	t.Helper()
	for _, ingredient := range rec.Ingredients {
		if ingredient.Tag == "reverb" {
			return ingredient
		}
	}
	t.Fatalf("the recipe names no space: %+v", rec.Ingredients)
	return recipe.Ingredient{}
}

// TestAnEchoInTempoIsCalculatedFromTheBeat: an eighth note at 120 bpm is a
// quarter second, and the reason says so rather than leaving a bare number.
func TestAnEchoInTempoIsCalculatedFromTheBeat(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "crunch", Echo: "in tempo", Division: "eighth note", TempoBPM: 120})
	if err != nil {
		t.Fatalf("a crunch with an eighth-note echo should build: %v", err)
	}

	echo := echoIn(t, rec)
	if got := echo.Params[recipe.ParamTimeMS]; got != 250 {
		t.Errorf("an eighth note at 120 bpm is 250 ms, got %g", got)
	}
	if !strings.Contains(echo.Reason, "120 bpm") {
		t.Errorf("the reason should carry the tempo it was calculated from, got %q", echo.Reason)
	}
}

// TestADottedEighthIsThreeQuartersOfABeat: the note value decides the spacing,
// so the same tempo yields a different delay.
func TestADottedEighthIsThreeQuartersOfABeat(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "edge", Echo: "in tempo", Division: "dotted eighth", TempoBPM: 96})
	if err != nil {
		t.Fatalf("a dotted eighth at 96 bpm should build: %v", err)
	}

	if got := echoIn(t, rec).Params[recipe.ParamTimeMS]; got != 469 {
		t.Errorf("a dotted eighth at 96 bpm is 469 ms, got %g", got)
	}
}

// TestAnEchoInTempoCarriesTheTempoItself: the sentence says how the echo is
// played, and the number beside it is what a device with a tempo field stores.
func TestAnEchoInTempoCarriesTheTempoItself(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "crunch", Echo: "in tempo",
		Division: "dotted eighth", TempoBPM: 96})
	if err != nil {
		t.Fatalf("a dotted eighth at 96 bpm should build: %v", err)
	}

	if rec.TempoBPM != 96 {
		t.Errorf("the tempo the echo was measured against should travel with the recipe, got %g", rec.TempoBPM)
	}
}

// TestASlapbackCarriesNoTempoNobodyGave: nothing is played against a beat and
// nobody named one, so the preset claims none.
func TestASlapbackCarriesNoTempoNobodyGave(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "clean", Echo: "slapback"})
	if err != nil {
		t.Fatalf("a slapback should build: %v", err)
	}

	if rec.TempoBPM != 0 {
		t.Errorf("no tempo was given, got %g bpm", rec.TempoBPM)
	}
}

// TestThePresetKeepsASongTempoNoEchoUses: a player who says the song is at 96
// wants the device's own synced effects on it, so the tempo is not thrown away
// when the echo happens to be a fixed slapback.
func TestThePresetKeepsASongTempoNoEchoUses(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "clean", Echo: "slapback", TempoBPM: 96})
	if err != nil {
		t.Fatalf("a slapback at a song tempo should build: %v", err)
	}

	if rec.TempoBPM != 96 {
		t.Errorf("the preset should keep the song's tempo, got %g bpm", rec.TempoBPM)
	}
}

// TestATempoOutsideAMetronomesRangeIsRefused: a number a metronome cannot count
// is a typo, and refusing it says so.
func TestATempoOutsideAMetronomesRangeIsRefused(t *testing.T) {
	_, err := Build(Answers{Device: "gigboard", Gain: "clean", Echo: "slapback", TempoBPM: 5000})
	if err == nil {
		t.Fatal("5000 bpm is not a tempo")
	}
	if !strings.Contains(err.Error(), "metronome") {
		t.Errorf("the error should say what a tempo is, got %q", err)
	}
}

// TestASlapbackKeepsItsOwnSpacing: a slapback is a fixed short gap, so it does
// not need - or take - a tempo.
func TestASlapbackKeepsItsOwnSpacing(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "clean", Echo: "slapback"})
	if err != nil {
		t.Fatalf("a slapback should need nothing else: %v", err)
	}

	if got := echoIn(t, rec).Params[recipe.ParamTimeMS]; got != 110 {
		t.Errorf("a slapback is 110 ms among its own words, got %g", got)
	}
	if rec.Playing != "" {
		t.Errorf("a fixed echo is not played against a beat, got %q", rec.Playing)
	}
}

// TestARoomIsNamedNotMeasured: the player picks a space, and the recipe carries
// that space's own tail.
func TestARoomIsNamedNotMeasured(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "clean", Room: "hall", Echo: "no echo"})
	if err != nil {
		t.Fatalf("a clean tone in a hall should build: %v", err)
	}

	if got := roomIn(t, rec).Params[recipe.ParamRT60S]; got != 2.4 {
		t.Errorf("a hall rings for 2.4 s, got %g", got)
	}
}

// TestNoRoomIsNoReverb: "no room" is an answer, not a missing one.
func TestNoRoomIsNoReverb(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "crunch", Room: "no room", Echo: "no echo"})
	if err != nil {
		t.Fatalf("a dry crunch should build: %v", err)
	}

	for _, ingredient := range rec.Ingredients {
		if ingredient.Tag == "reverb" || ingredient.Tag == "delay" {
			t.Fatalf("a dry tone names %s", ingredient.Tag)
		}
	}
}

// TestABassIsDressedWithABassAmp: the instrument decides which amp block the
// recipe names.
func TestABassIsDressedWithABassAmp(t *testing.T) {
	rec, err := Build(Answers{Device: "gigboard", Gain: "bass", Instrument: "bass", Room: "no room", Echo: "no echo"})
	if err != nil {
		t.Fatalf("a bass should build: %v", err)
	}

	if got := rec.Ingredients[0].Kind; got != "bassamp" {
		t.Errorf("a bass goes through a bass amp, got %q", got)
	}
}

// TestNoDeviceSaysWhereTheTargetsAre: a preset has to be written for something,
// and the error points at the list rather than repeating it.
func TestNoDeviceSaysWhereTheTargetsAre(t *testing.T) {
	_, err := Build(Answers{Gain: "crunch"})
	if err == nil {
		t.Fatal("a preset needs a device to be written for")
	}
	if !strings.Contains(err.Error(), "guitar-modeler-mcp device") {
		t.Errorf("the error should say where the targets are listed, got %q", err)
	}
}

// TestAnEchoInTempoWithoutATempoSaysWhatIsMissing: the error names the input and
// a common value, so a scripted caller knows what to pass.
func TestAnEchoInTempoWithoutATempoSaysWhatIsMissing(t *testing.T) {
	_, err := Build(Answers{Device: "gigboard", Gain: "crunch", Echo: "in tempo", Division: "eighth note"})
	if err == nil {
		t.Fatal("an echo measured against a beat needs that beat")
	}
	if !strings.Contains(err.Error(), "beats per minute") || !strings.Contains(err.Error(), "120") {
		t.Errorf("the error should name the tempo and a common value, got %q", err)
	}
}

// TestAnUnknownWordListsTheWordsItKnows: a typo is answered with the vocabulary
// rather than a shrug.
func TestAnUnknownWordListsTheWordsItKnows(t *testing.T) {
	_, err := Build(Answers{Device: "gigboard", Gain: "crunch", Echo: "flanger"})
	if err == nil {
		t.Fatal("flanger is not an echo we know")
	}
	for _, word := range []string{"slapback", "in tempo", "wash"} {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("the error should offer %q, got %q", word, err)
		}
	}
}

// TestAPresetIsNamedAfterTheGainAndTheSpace: the default name reads like
// something a player would have called it, and a file can carry it unchanged.
func TestAPresetIsNamedAfterTheGainAndTheSpace(t *testing.T) {
	got := Name(Answers{Gain: "crunch", Room: "hall"})
	if got != "Crunch hall" {
		t.Errorf("expected a name a player would recognise, got %q", got)
	}

	if dry := Name(Answers{Gain: "clean"}); dry != "Clean" {
		t.Errorf("a dry tone is named for its gain alone, got %q", dry)
	}
}

// fakeAsker answers like a person working through the menu, and records what it
// was asked.
type fakeAsker struct {
	answers map[string]string
	numbers map[string]float64
	asked   []string
}

func (f *fakeAsker) Choose(header string, options []string) (string, error) {
	f.asked = append(f.asked, header)
	return f.answers[header], nil
}

func (f *fakeAsker) Number(header string, def float64) (float64, error) {
	f.asked = append(f.asked, header)
	if value, ok := f.numbers[header]; ok {
		return value, nil
	}
	return def, nil
}

// TestTheQuestionsFillInWhatTheFlagsLeftOpen: a flag already answers its
// question, and the rest are put to the person.
func TestTheQuestionsFillInWhatTheFlagsLeftOpen(t *testing.T) {
	asker := &fakeAsker{answers: map[string]string{
		"instrument":              "guitar",
		"gain character":          "crunch",
		"space":                   "hall",
		"echo":                    "in tempo",
		"note value for the echo": "eighth note",
	}}
	answers, err := Ask(asker, []string{"gigboard"}, Answers{Device: "gigboard"})
	if err != nil {
		t.Fatalf("the questions should answer themselves: %v", err)
	}

	if answers.TempoBPM != 120 {
		t.Errorf("the tempo should default to 120, got %g", answers.TempoBPM)
	}
	for _, header := range asker.asked {
		if header == "device to write" {
			t.Error("the device was given as a flag, so it should not be asked")
		}
	}
}

// TestNoAskerLeavesTheAnswersAlone: without a terminal the flags have to carry
// everything, and Build says what is missing.
func TestNoAskerLeavesTheAnswersAlone(t *testing.T) {
	given := Answers{Device: "gigboard"}
	answers, err := Ask(nil, []string{"gigboard"}, given)
	if err != nil || answers != given {
		t.Fatalf("nothing to ask, nothing to change: %v %+v", err, answers)
	}
	if _, err := Build(answers); err == nil {
		t.Fatal("with no gain character Build should say so")
	}
}

// TestAFixedEchoDoesNotAskForATempo: only an echo measured against the beat
// asks for it.
func TestAFixedEchoDoesNotAskForATempo(t *testing.T) {
	asker := &fakeAsker{answers: map[string]string{
		"instrument": "guitar", "gain character": "clean", "space": "plate", "echo": "slapback",
	}}
	answers, err := Ask(asker, []string{"gigboard"}, Answers{Device: "gigboard"})
	if err != nil {
		t.Fatalf("a slapback needs no tempo: %v", err)
	}

	if _, err := Build(answers); err != nil {
		t.Fatalf("the answers should build: %v", err)
	}
	for _, header := range asker.asked {
		if strings.Contains(header, "tempo") || strings.Contains(header, "note value") {
			t.Errorf("a slapback is a fixed gap, but %q was asked", header)
		}
	}
}

// TestABassGainIsPlayedOnABass: "bass" is one of the gain characters, and asking
// for it while the instrument flag still says guitar drafted a guitar amp for a
// bass tone - the draft then reported "names no bass amp" and stood the first
// guitar amp in.
func TestABassGainIsPlayedOnABass(t *testing.T) {
	rec, err := Build(Answers{Device: "mooer", Gain: "bass", Instrument: "guitar"})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if rec.GainClass != "bass" {
		t.Fatalf("gain class = %q, want bass", rec.GainClass)
	}
	if got := rec.Ingredients[0].Kind; got != "bassamp" {
		t.Fatalf("amp kind = %q, want bassamp", got)
	}
}
