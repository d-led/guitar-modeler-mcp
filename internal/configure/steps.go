package configure

import (
	"fmt"
	"strconv"
	"strings"
)

// The headers are the keys the wizard collects its answers under, and the words
// the person reads. One string serves both, so a question cannot be asked under
// one name and answered under another.
const (
	headerDevice     = "device to write"
	headerInstrument = "instrument"
	headerGain       = "gain character"
	headerRoom       = "space"
	headerEcho       = "echo"
	headerDivision   = "note value for the echo"
	headerTempo      = "tempo, beats per minute"
)

// defaultTempoBPM is the beat offered for an echo in tempo.
const defaultTempoBPM = 120.0

// Step is one question: a header, the options to choose between, or free text
// when there are none, and the answer to start from.
type Step struct {
	Header  string
	Options []string
	Default string
}

// Text reports whether the step is a typed answer rather than a choice.
func (s Step) Text() bool { return len(s.Options) == 0 }

// Flow is the questions still to ask, computed from the answers so far: an echo
// in tempo brings the beat and the note value, and changing it elsewhere takes
// them away again.
type Flow func(answers map[string]string) []Step

// Steps lists what is still open, in the order a player thinks: what to write
// for, what plays it, how hard, in what space, with what echo, and then the
// numbers that echo needs.
func Steps(given Answers, answers map[string]string, devices []string) []Step {
	steps := StepsWithoutDevice(given, answers)
	if answeredAlready(given, answers, headerDevice) {
		return steps
	}
	return append([]Step{{Header: headerDevice, Options: devices}}, steps...)
}

// StepsWithoutDevice is the same questions with the target left to the caller,
// which is what a wizard that asks for the output last needs.
func StepsWithoutDevice(given Answers, answers map[string]string) []Step {
	steps := []Step{
		{Header: headerInstrument, Options: Instruments()},
		{Header: headerGain, Options: Gains()},
		{Header: headerRoom, Options: roomNames()},
		{Header: headerEcho, Options: echoNames()},
	}
	open := steps[:0]
	for _, step := range steps {
		if !answeredAlready(given, answers, step.Header) {
			open = append(open, step)
		}
	}
	return append(open, tempoSteps(given, answers)...)
}

// tempoSteps are the two numbers an echo in tempo needs, and nothing otherwise.
func tempoSteps(given Answers, answers map[string]string) []Step {
	echo := answers[headerEcho]
	if echo == "" {
		echo = given.Echo
	}
	if !echoNeedsTempo(echo) {
		return nil
	}
	var steps []Step
	if normalise(given.Division) == "" && answers[headerDivision] == "" {
		steps = append(steps, Step{Header: headerDivision, Options: divisionNames()})
	}
	if given.TempoBPM <= 0 && answers[headerTempo] == "" {
		steps = append(steps, Step{Header: headerTempo, Default: fmt.Sprintf("%g", defaultTempoBPM)})
	}
	return steps
}

// echoNeedsTempo reports whether a named echo is measured against the beat.
func echoNeedsTempo(name string) bool {
	echo, err := findEcho(name)
	return err == nil && echo.FromTempo()
}

// answeredAlready reports whether a flag or an earlier pass already answered a
// question, so the wizard does not ask it again.
func answeredAlready(given Answers, answers map[string]string, header string) bool {
	if answers[header] != "" {
		return true
	}
	switch header {
	case headerDevice:
		return normalise(given.Device) != ""
	case headerInstrument:
		return normalise(given.Instrument) != ""
	case headerGain:
		return normalise(given.Gain) != ""
	case headerRoom:
		return normalise(given.Room) != ""
	default:
		return normalise(given.Echo) != ""
	}
}

// ApplyAnswers turns what a wizard collected into answers, leaving the flags in
// place for everything it did not ask.
func ApplyAnswers(given Answers, collected map[string]string) (Answers, error) {
	answers := given
	set := func(target *string, header string) {
		if value := collected[header]; value != "" {
			*target = value
		}
	}
	set(&answers.Device, headerDevice)
	set(&answers.Instrument, headerInstrument)
	set(&answers.Gain, headerGain)
	set(&answers.Room, headerRoom)
	set(&answers.Echo, headerEcho)
	set(&answers.Division, headerDivision)
	if text := collected[headerTempo]; text != "" && answers.TempoBPM <= 0 {
		tempo, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return Answers{}, fmt.Errorf("%s wants a number, and %q is not one", headerTempo, text)
		}
		answers.TempoBPM = tempo
	}
	return answers, nil
}

// chosenIndex is the option the cursor starts on: the answer already given, or
// the first one.
func chosenIndex(step Step, answer string) int {
	for i, option := range step.Options {
		if strings.EqualFold(option, answer) {
			return i
		}
	}
	return 0
}
