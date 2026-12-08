package configure

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// The wizard's look. Colour is what tells the cursor, the question and the help
// apart at a glance; on a terminal that cannot show colour the words carry the
// same information.
var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	pickedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	plainStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	typedStyle  = lipgloss.NewStyle().Underline(true).Foreground(lipgloss.Color("214"))
	helpStyle   = lipgloss.NewStyle().Faint(true)
	stepStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// wizard is the whole question set as one program, so a person can step back to a
// question and change it before anything is written.
type wizard struct {
	flow      Flow
	answers   map[string]string
	index     int
	cursor    int
	typed     string
	finished  bool
	cancelled bool
}

// Init starts the wizard with the first question drawn.
func (w wizard) Init() tea.Cmd { return nil }

// Update applies one key to the wizard.
func (w wizard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return w, nil
	}
	if w.finished {
		return w, tea.Quit
	}
	steps := w.flow(w.answers)
	if w.index >= len(steps) {
		return w.review(key)
	}
	return w.answer(steps[w.index], key)
}

// review is the page after the last answer: enter writes the preset, and the left
// arrow goes back to change one of them.
func (w wizard) review(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		w.cancelled = true
		return w, tea.Quit
	case "enter":
		w.finished = true
		return w, tea.Quit
	case "left", "esc":
		w.back()
	}
	return w, nil
}

// answer handles one key against the current question.
func (w wizard) answer(step Step, key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.String() {
	case "ctrl+c", "q":
		w.cancelled = true
		return w, tea.Quit
	case "up", "k":
		w.move(-1, step)
	case "down", "j":
		w.move(1, step)
	case "left", "esc":
		w.back()
	case "enter":
		w.accept(step)
	case "backspace":
		w.typed = trimLast(w.typed)
	default:
		w.typeOrPick(step, key.String())
	}
	return w, nil
}

// move shifts the cursor of a choice, wrapping at both ends.
func (w *wizard) move(delta int, step Step) {
	if step.Text() {
		return
	}
	count := len(step.Options)
	w.cursor = ((w.cursor+delta)%count + count) % count
}

// back returns to the previous question, keeping every answer given so far.
func (w *wizard) back() {
	if w.index == 0 {
		return
	}
	w.index--
	w.typed = ""
	w.cursor = 0
	w.answers = withoutAnswerAfter(w.answers, w.flow(w.answers), w.index)
}

// accept records the answer to this step and moves on, finishing after the last.
func (w *wizard) accept(step Step) {
	if step.Text() {
		text := w.typed
		if text == "" {
			text = step.Default
		}
		w.answers[step.Header] = text
	} else if len(step.Options) > 0 {
		w.answers[step.Header] = step.Options[w.cursor]
	}
	w.typed = ""
	w.cursor = 0
	w.index++
}

// typeOrPick adds a character to a typed answer, or takes a digit as the number
// of the option to pick.
func (w *wizard) typeOrPick(step Step, key string) {
	if step.Text() {
		if len(key) == 1 {
			w.typed += key
		}
		return
	}
	if index, err := strconv.Atoi(key); err == nil && index >= 1 && index <= len(step.Options) {
		w.cursor = index - 1
	}
}

// View draws the current question, the answers already given above it and the
// keys below it, so the wizard reads as one page rather than a stack of prompts.
func (w wizard) View() string {
	steps := w.flow(w.answers)
	if w.index >= len(steps) {
		return titleStyle.Render("ready") + "\n" +
			plainStyle.Render(fmt.Sprintf("%d answers", len(w.answers))) + "\n" +
			helpStyle.Render("enter writes the preset · ← back · q quit") + "\n"
	}
	step := steps[w.index]
	lines := []string{
		titleStyle.Render(step.Header),
		stepStyle.Render(fmt.Sprintf("%d of %d", w.index+1, len(steps))),
	}
	if step.Text() {
		lines = append(lines, "  "+typedStyle.Render(w.textOrDefault(step)))
	} else {
		lines = append(lines, choiceLines(step, w.cursor)...)
	}
	return strings.Join(lines, "\n") + "\n" + helpStyle.Render(w.helpFor(step)) + "\n"
}

// choiceLines are the options, the cursor marked and coloured.
func choiceLines(step Step, cursor int) []string {
	lines := make([]string, 0, len(step.Options))
	for i, option := range step.Options {
		if i == cursor {
			lines = append(lines, pickedStyle.Render("▸ "+option))
			continue
		}
		lines = append(lines, plainStyle.Render("  "+option))
	}
	return lines
}

// textOrDefault is what a typed answer shows: the typing, or the offer.
func (w wizard) textOrDefault(step Step) string {
	if w.typed != "" {
		return w.typed
	}
	return step.Default
}

// helpFor names the keys that apply to the question in front of the person.
func (w wizard) helpFor(step Step) string {
	keys := "↑↓ move · enter next"
	if step.Text() {
		keys = "type a number · enter next"
	}
	if w.index > 0 {
		keys += " · ← back"
	}
	return keys + " · q quit"
}

// withoutAnswerAfter forgets the answers to questions that came after the one a
// person stepped back to, so a changed answer is not silently kept.
func withoutAnswerAfter(answers map[string]string, steps []Step, index int) map[string]string {
	kept := make(map[string]string, len(answers))
	if index+1 > len(steps) {
		index = len(steps) - 1
	}
	for _, step := range steps[:index+1] {
		if answer, ok := answers[step.Header]; ok {
			kept[step.Header] = answer
		}
	}
	return kept
}

// trimLast drops the last character of a typed answer.
func trimLast(text string) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return text
	}
	return string(runes[:len(runes)-1])
}

// AskWizard runs every question as one program on the terminal, and returns what
// was answered. A person can step back to any earlier question, and leaving is
// reported as a cancellation rather than as an answer.
func AskWizard(in io.Reader, out io.Writer, flow Flow) (map[string]string, error) {
	model := wizard{flow: flow, answers: map[string]string{}}
	final, err := tea.NewProgram(model, tea.WithInput(in), tea.WithOutput(out)).Run()
	if err != nil {
		return nil, fmt.Errorf("the wizard: %w", err)
	}
	answered, ok := final.(wizard)
	if !ok || answered.cancelled || !answered.finished {
		return nil, ErrCancelled
	}
	return answered.answers, nil
}

// AskInteractively asks everything the flags left open in one wizard, so the
// answers are made in order and can be taken back.
func AskInteractively(given Answers, devices []string, in io.Reader, out io.Writer) (Answers, error) {
	flow := func(answers map[string]string) []Step { return Steps(given, answers, devices) }
	if len(flow(nil)) == 0 {
		return given, nil
	}
	collected, err := AskWizard(in, out, flow)
	if err != nil {
		return Answers{}, err
	}
	return applyCollected(given, collected)
}
