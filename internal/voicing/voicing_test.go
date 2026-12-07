package voicing

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// lessonSolo is the profile measured from the Chris Storey lesson solo: the
// octave bands are 63 Hz to 8 kHz, relative to the strongest bin.
func lessonSolo() audio.Profile {
	p := audio.Profile{Provenance: audio.Provenance{Input: audio.InputAmp}}
	p.Gain.HarmonicRichnessDB = audio.Measured(4.9, 1)
	p.Gain.OddEvenDB = audio.Measured(12.7, 1)
	for i, value := range []float64{-27.0, -12.5, -12.1, -5.2, -7.3, -8.0, -6.5, -23.0} {
		p.Tone.OctaveBandsDB[i] = audio.Measured(value, 1)
	}
	p.Tone.CabHighRolloffHz = audio.Measured(5222, 1)
	return p
}

func TestSuggestReproducesTheDialledLessonSolo(t *testing.T) {
	// given the measured solo
	s := Suggest(lessonSolo())

	// then every knob lands on the value we dialled by hand from the same data
	for name, want := range map[string][2]int{
		"gain":     {48, 62}, // dialled 55
		"bass":     {28, 40}, // dialled 30
		"mid":      {55, 62}, // dialled 58
		"treble":   {42, 52}, // dialled 48
		"presence": {50, 60}, // dialled 55
	} {
		knob, ok := s.Knobs[name]
		if !ok {
			t.Fatalf("%s missing from %v", name, s.Knobs)
		}
		if knob.Value < want[0] || knob.Value > want[1] {
			t.Errorf("%s = %d, want within %v (dialled by hand)", name, knob.Value, want)
		}
		if knob.Reason == "" {
			t.Errorf("%s has no reason", name)
		}
	}

	// and the mid control is placed on the strongest band
	if midHz := s.Knobs["mid_hz"].Value; midHz != 500 {
		t.Errorf("mid_hz = %d, want the 500 Hz band", midHz)
	}
}

// A pool of near-ties names a frequency the next measurement moves an octave:
// measured on one track, the downmix put the mid at 250 Hz and a stem of the
// same 30 s at 2000 Hz, on a 0.3 dB margin.
func TestANearTieLeavesTheMidFrequencyToThePlayer(t *testing.T) {
	p := audio.Profile{}
	for i, value := range []float64{-20, -12, -6.0, -6.4, -8.0, -6.6, -15, -25} {
		p.Tone.OctaveBandsDB[i] = audio.Measured(value, 1)
	}

	if _, ok := Suggest(p).Knobs["mid_hz"]; ok {
		t.Fatalf("a 0.4 dB tie named a mid frequency: %v", Suggest(p).Knobs["mid_hz"])
	}
}

func TestAClearPeakPlacesTheMidFrequency(t *testing.T) {
	p := audio.Profile{}
	for i, value := range []float64{-20, -14, -9, -8, -4, -9, -16, -26} {
		p.Tone.OctaveBandsDB[i] = audio.Measured(value, 1)
	}

	if got := Suggest(p).Knobs["mid_hz"].Value; got != 1000 {
		t.Fatalf("mid_hz = %d, want the 1 kHz band that stands 4 dB clear", got)
	}
}

func TestSuggestTurnsARecordingIntoAGainFloor(t *testing.T) {
	caveats := strings.Join(Suggest(lessonSolo()).Caveats, "\n")
	if !strings.Contains(caveats, "gain is a floor") {
		t.Fatalf("caveats = %q, want the recording caveat", caveats)
	}
	if !strings.Contains(caveats, "master is a level") {
		t.Fatalf("caveats = %q, want the master caveat", caveats)
	}
}

func TestSuggestIsQuietAboutAGainFloorForADI(t *testing.T) {
	p := lessonSolo()
	p.Provenance.Input = audio.InputDI
	caveats := strings.Join(Suggest(p).Caveats, "\n")
	if strings.Contains(caveats, "gain is a floor") {
		t.Fatalf("caveats = %q, must not warn about a compressed mix for a DI", caveats)
	}
}

func TestSuggestSaysWhenTheCaptureWasNotStated(t *testing.T) {
	p := lessonSolo()
	p.Provenance.Input = ""

	caveats := strings.Join(Suggest(p).Caveats, "\n")
	if strings.Contains(caveats, "as , not as a DI") {
		t.Fatalf("caveats = %q, want no hole where the capture kind belongs", caveats)
	}
	if !strings.Contains(caveats, "an unstated capture") {
		t.Fatalf("caveats = %q, want the unstated capture named", caveats)
	}
}

func TestSuggestGivesACleanNoteALowGain(t *testing.T) {
	// given a single clean DI note, whose harmonic envelope is almost bare
	p := audio.Profile{Provenance: audio.Provenance{Input: audio.InputDI}}
	p.Gain.HarmonicRichnessDB = audio.Measured(-11.9, 1)
	p.Gain.OddEvenDB = audio.Measured(-16.3, 1)

	// then the drive sits near the bottom of the knob
	if gain := Suggest(p).Knobs["gain"].Value; gain > 30 {
		t.Fatalf("gain = %d for richness -11.9 dB, want a low setting", gain)
	}
}

func TestSuggestRaisesTheGainFloorForSymmetricClipping(t *testing.T) {
	// given a thin harmonic envelope that is nonetheless clipped symmetrically
	p := audio.Profile{}
	p.Gain.HarmonicRichnessDB = audio.Measured(-4, 1)
	p.Gain.OddEvenDB = audio.Measured(14, 1)

	if gain := Suggest(p).Knobs["gain"].Value; gain < 55 {
		t.Fatalf("gain = %d, want at least the driven floor for +14 dB odd-over-even", gain)
	}
}

func TestSuggestLeavesUnmeasuredKnobsOut(t *testing.T) {
	// given a profile with only a gain measurement
	p := audio.Profile{}
	p.Gain.HarmonicRichnessDB = audio.Measured(12, 1)

	s := Suggest(p)
	if _, ok := s.Knobs["bass"]; ok {
		t.Fatalf("bass = %+v without a tone measurement", s.Knobs["bass"])
	}
	if _, ok := s.Knobs["gain"]; !ok {
		t.Fatalf("gain missing from %v", s.Knobs)
	}
}

func TestSuggestIsMonotone(t *testing.T) {
	// given a deeper low end, then a richer envelope
	deeper := lessonSolo()
	deeper.Tone.OctaveBandsDB[band63] = audio.Measured(-40, 1)
	richer := lessonSolo()
	richer.Gain.HarmonicRichnessDB = audio.Measured(15, 1)

	// then the knobs move in the direction the sound moved
	if bass := Suggest(deeper).Knobs["bass"].Value; bass >= Suggest(lessonSolo()).Knobs["bass"].Value {
		t.Fatalf("bass = %d for a deeper low end, want less than for the flatter one", bass)
	}
	if gain := Suggest(richer).Knobs["gain"].Value; gain <= Suggest(lessonSolo()).Knobs["gain"].Value {
		t.Fatalf("gain = %d for a richer envelope, want more", gain)
	}
}

func TestDeviceViewsDropTheKnobsADeviceDoesNotHave(t *testing.T) {
	s := Suggest(lessonSolo())

	for _, view := range s.Devices {
		switch view.Device {
		case "gigboard":
			if _, ok := view.Knobs["mid_hz"]; !ok {
				t.Errorf("gigboard dropped mid_hz: %v", view.Dropped)
			}
		case "thr", "ge150":
			if _, ok := view.Knobs["mid_hz"]; ok {
				t.Errorf("%s took mid_hz, which it has no control for", view.Device)
			}
			if !contains(view.Dropped, "mid_hz") {
				t.Errorf("%s dropped = %v, want mid_hz named", view.Device, view.Dropped)
			}
		}
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
