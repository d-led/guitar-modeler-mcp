package audio

import "testing"

func TestPitchSupportedChecksTheFundamentalBin(t *testing.T) {
	spectrum := spectrumOf(t, signalAt(testRate, sine(220, 1, testRate)), DefaultSpectrumFrame)

	if !pitchSupported(spectrum, 220) {
		t.Fatal("a 220 Hz tone must support 220 Hz")
	}
	if pitchSupported(spectrum, 110) {
		t.Fatal("an octave error at 110 Hz must be rejected")
	}
	if !pitchSupported(Spectrum{}, 220) {
		t.Fatal("an empty spectrum cannot disprove a pitch")
	}
}
