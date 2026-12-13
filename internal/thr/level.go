package thr

import "fmt"

// LevelBudgetOf says where a THR preset's loudness sits. The .thrl6p carries no
// output level, so this is not a prediction in decibels: it reports the three
// knobs loudness is built from - the amp's Drive and Master and the app
// compressor's Level - and which of them still have room.
//
// The rules are the verified ones from docs/thr-loudness.md: Master 100 and the
// compressor's Level 100 are the file's ceiling, and a Drive under noon (50) is
// short of level as well as of drive, because the model is being starved rather
// than turned down.
func LevelBudgetOf(s Spec) LevelBudget {
	b := LevelBudget{Drive: s.AmpParams.Gain, Master: s.AmpParams.Master, CompressorOn: s.Compressor}
	if s.Compressor {
		b.CompressorLevel = s.CompParams.Level
	}
	if b.Master < 0 {
		// An unfilled Spec has no values to report; a preset read from a file
		// always carries all three.
		b.Note = "no master value was set, so there is nothing to report about the level"
		return b
	}
	b.AtCeiling = knobsAt(100, "master", b.Master)
	if s.Compressor {
		b.AtCeiling = append(b.AtCeiling, knobsAt(100, "compressor_level", b.CompressorLevel)...)
	}
	if b.Drive >= 0 && b.Drive < noonUnder {
		b.Short = append(b.Short, "drive")
	}
	b.AtCeiling = append(b.AtCeiling, knobsAt(100, "drive", b.Drive)...)
	b.Note = levelNote(b)
	return b
}

// LevelBudget is the answer: the three knobs, the ones with no room left, the
// ones that starve the model, and one sentence saying what that means.
type LevelBudget struct {
	Drive           int      `json:"drive"`
	Master          int      `json:"master"`
	CompressorOn    bool     `json:"compressor_on"`
	CompressorLevel int      `json:"compressor_level,omitempty"`
	AtCeiling       []string `json:"at_ceiling,omitempty"`
	Short           []string `json:"short,omitempty"`
	Note            string   `json:"note"`
}

// noonUnder is where the Drive stops starving the model: the verified data point
// is 43 quiet and 60 healthy on the bass group, and 50 is the knob's own noon.
const noonUnder = 50

func knobsAt(ceiling int, name string, value int) []string {
	if value >= ceiling {
		return []string{name}
	}
	return nil
}

// levelNote says what the numbers mean, in the order a player would act on.
func levelNote(b LevelBudget) string {
	if len(b.Short) > 0 {
		return fmt.Sprintf("the drive is %d, under noon: the model is short of level as well as drive, so a quiet patch here is starving, not a Master problem", b.Drive)
	}
	if b.Master >= 100 || b.Drive >= 100 || (b.CompressorOn && b.CompressorLevel >= 100) {
		return "the level knobs are at the file's ceiling: nothing left in the preset, so any further loudness has to come from the amp's Drive at the price of a grittier tone"
	}
	if b.CompressorOn {
		return fmt.Sprintf("master %d and compressor level %d leave room before the file's ceiling of 100", b.Master, b.CompressorLevel)
	}
	return fmt.Sprintf("master %d leaves room before the file's ceiling of 100; the compressor is off", b.Master)
}
