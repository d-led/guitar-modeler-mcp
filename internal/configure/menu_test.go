package configure

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// TestTheCursorWrapsAtBothEnds: a person holds one arrow key, so the menu must
// never trap them at the last option or the first.
func TestTheCursorWrapsAtBothEnds(t *testing.T) {
	menu := NewMenu("space", []string{"no room", "small room", "hall"})

	menu.Up()
	if picked := menu.Pick(); picked != "hall" {
		t.Errorf("up from the first option picked %q, want the last", picked)
	}
	menu.Down()
	if picked := menu.Pick(); picked != "no room" {
		t.Errorf("down from the last option picked %q, want the first", picked)
	}
}

// TestTheViewMarksWhereTheCursorIs: the menu is read by a person, not parsed, so
// the current option has to be visible without colour.
func TestTheViewMarksWhereTheCursorIs(t *testing.T) {
	menu := NewMenu("space", []string{"no room", "hall"})
	menu.Down()

	view := menu.View()
	if marked := lineWith(view, "▸"); !strings.Contains(marked, "hall") {
		t.Errorf("the arrow is on %q, want the option under the cursor:\n%s", marked, view)
	}
	if !strings.Contains(view, "no room") {
		t.Errorf("every option should stay on screen:\n%s", view)
	}
}

// TestAPipeAnswersWithNumbers: with no terminal there are no arrow keys, so the
// same question is answered by the number beside an option.
func TestAPipeAnswersWithNumbers(t *testing.T) {
	out := &bytes.Buffer{}
	wizard := NewTUI(strings.NewReader("2\n"), out)

	answer, err := wizard.Choose("space", []string{"no room", "hall"})
	if err != nil {
		t.Fatalf("choose: %v", err)
	}
	if answer != "hall" {
		t.Errorf("answered %q, want hall", answer)
	}
	if !strings.Contains(out.String(), "2) hall") {
		t.Errorf("the options should be numbered:\n%s", out.String())
	}
}

// TestASecondQuestionWaitsForItsOwnAnswer: the wizard asks several questions in
// a row, and a pipe sends them all at once.
func TestASecondQuestionWaitsForItsOwnAnswer(t *testing.T) {
	wizard := NewTUI(strings.NewReader("1\n2\n"), &bytes.Buffer{})

	if first, err := wizard.Choose("space", []string{"hall", "no room"}); err != nil || first != "hall" {
		t.Fatalf("first answer = %q, %v", first, err)
	}
	if second, err := wizard.Choose("gain", []string{"crunch", "clean"}); err != nil || second != "clean" {
		t.Fatalf("second answer = %q, %v", second, err)
	}
}

// TestANumberOutOfRangeIsRefused: a pipe answered by hand can send anything, and
// a menu of three options cannot be answered with seven.
func TestANumberOutOfRangeIsRefused(t *testing.T) {
	wizard := NewTUI(strings.NewReader("7\n"), &bytes.Buffer{})

	if _, err := wizard.Choose("space", []string{"no room", "hall"}); err == nil {
		t.Fatal("seven is not one of two options")
	}
}

// TestANumberQuestionKeepsItsDefault: enter alone means the number offered.
func TestANumberQuestionKeepsItsDefault(t *testing.T) {
	wizard := NewTUI(strings.NewReader("\n"), &bytes.Buffer{})

	value, err := wizard.Number("tempo", 96)
	if err != nil {
		t.Fatalf("number: %v", err)
	}
	if value != 96 {
		t.Errorf("tempo = %g, want the default 96", value)
	}
}

// TestCancellingTheWizardIsNotAFailure: leaving the questions is a choice, and
// the caller can tell it apart from a broken answer.
func TestCancellingTheWizardIsNotAFailure(t *testing.T) {
	wizard := NewTUI(strings.NewReader("q\n"), &bytes.Buffer{})
	keyed := &scriptedKeys{keys: []string{"down", "quit"}, terminal: true}

	_, err := TUI{In: keyed, Out: &bytes.Buffer{}}.Choose("space", []string{"no room", "hall"})
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("err = %v, want the wizard reported as left", err)
	}
	if _, err := wizard.Choose("space", []string{"no room"}); err == nil {
		t.Error("a number menu given q should refuse it rather than pick")
	}
}

// TestTheArrowKeysPickAnOption: on a terminal the cursor moves and enter takes
// what it is on.
func TestTheArrowKeysPickAnOption(t *testing.T) {
	keys := &scriptedKeys{terminal: true, keys: []string{"down", "enter"}}

	answer, err := TUI{In: keys, Out: &bytes.Buffer{}}.Choose("space", []string{"no room", "hall"})
	if err != nil {
		t.Fatalf("choose: %v", err)
	}
	if answer != "hall" {
		t.Errorf("answered %q, want the option the cursor was moved to", answer)
	}
}

// TestANumberKeyPicksInOnePress: the menu shows its options, so pressing 3 has
// to mean the third one.
func TestANumberKeyPicksInOnePress(t *testing.T) {
	keys := &scriptedKeys{terminal: true, keys: []string{"3"}}

	answer, err := TUI{In: keys, Out: &bytes.Buffer{}}.Choose("space", []string{"a", "b", "c"})
	if err != nil {
		t.Fatalf("choose: %v", err)
	}
	if answer != "c" {
		t.Errorf("answered %q, want the third option", answer)
	}
}

// lineWith is the first line of a view that holds the marker.
func lineWith(view, marker string) string {
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, marker) {
			return line
		}
	}
	return ""
}

// scriptedKeys is a terminal that answers from a list, so the keys can be tested
// without one.
type scriptedKeys struct {
	keys     []string
	terminal bool
	next     int
}

func (s *scriptedKeys) ReadKey() (string, error) {
	if s.next >= len(s.keys) {
		return "", errors.New("the script ran out of keys")
	}
	key := s.keys[s.next]
	s.next++
	return key, nil
}

func (s *scriptedKeys) Read(p []byte) (int, error) { return 0, errors.New("unused") }

func (s *scriptedKeys) IsTerminal() bool { return s.terminal }
