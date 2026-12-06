package audio

import "testing"

func TestHarmonicitySeparatesANoteFromAChord(t *testing.T) {
	note := spectrumOf(t, signalAt(testRate, sine(220, 1, testRate)), DefaultSpectrumFrame)
	if got := harmonicity(note, 220, note.BinHz*1.5); got < 0.9 {
		t.Fatalf("harmonicity of a single note = %.2f, want at least 0.9", got)
	}

	// Two simultaneous notes: half the power is off the 220 Hz series.
	chord := make([]float64, testRate)
	first, second := sine(220, 1, testRate), sine(330, 1, testRate)
	for i := range chord {
		chord[i] = 0.5*first[i] + 0.5*second[i]
	}
	spectrum := spectrumOf(t, signalAt(testRate, chord), DefaultSpectrumFrame)
	if got := harmonicity(spectrum, 220, spectrum.BinHz*1.5); got >= minHarmonicity {
		t.Fatalf("harmonicity of a fifth = %.2f, want below %.2f", got, minHarmonicity)
	}
}
