package audio

import (
	"math"
	"testing"
)

func TestGapLevelReadsADryPerformanceAsQuiet(t *testing.T) {
	level := EstimateGapLevel(signalAt(testRate, noteLine(testRate, 0.1)))
	if !level.Valid() {
		t.Fatal("gap level unmeasured, want a reading for a part with gaps")
	}
	if level.Value > -12 {
		t.Fatalf("gap level = %.1f dB, want below -12 dB for a dry part", level.Value)
	}
}

func TestGapLevelReadsAFilledGapAsWet(t *testing.T) {
	dry := EstimateGapLevel(signalAt(testRate, noteLine(testRate, 0.1)))
	filled := EstimateGapLevel(signalAt(testRate, noteLine(testRate, 0.9)))

	if !dry.Valid() || !filled.Valid() {
		t.Fatalf("dry = %+v filled = %+v, want both measured", dry, filled)
	}
	if difference := filled.Value - dry.Value; difference < 6 {
		t.Fatalf("filled gaps read %.1f dB above the dry ones, want at least 6 dB: a room fills them",
			difference)
	}
}

func TestGapLevelIsUnmeasuredWhenTheLevelNeverLeavesTheNotes(t *testing.T) {
	level := EstimateGapLevel(signalAt(testRate, sine(220, 3, testRate)))
	if level.Valid() {
		t.Fatalf("gap level = %.1f dB, want unmeasured for a legato line with no gaps", level.Value)
	}
}

// noteLine is a line of notes struck every 240 ms, each ringing for ringSeconds:
// short rings leave the gaps silent, long rings fill them the way a room does.
func noteLine(sampleRate int, ringSeconds float64) []float64 {
	samples := make([]float64, sampleRate*3)
	strike := int(0.24 * float64(sampleRate))
	for start := 0; start < len(samples); start += strike {
		for k := 0; start+k < len(samples); k++ {
			ring := math.Exp(-6.9 * float64(k) / (ringSeconds * float64(sampleRate)))
			if ring < 1e-4 {
				break
			}
			sec := float64(start+k) / float64(sampleRate)
			samples[start+k] += ring * math.Sin(2*math.Pi*220*sec)
		}
	}
	normalize(samples, 0.8)
	return samples
}
