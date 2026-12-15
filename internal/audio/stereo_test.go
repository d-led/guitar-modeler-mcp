package audio

import (
	"context"
	"math"
	"math/rand"
	"testing"
)

func TestEstimateStereoOnAMonoCopy(t *testing.T) {
	channel := sine(220, 1, testRate)
	stereo, err := EstimateStereo(context.Background(), Signal{SampleRate: testRate, Samples: channel, Left: channel, Right: channel}, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}

	if math.Abs(stereo.Correlation.Value-1) > 1e-6 {
		t.Fatalf("correlation = %.6f, want 1", stereo.Correlation.Value)
	}
	if stereo.WidthDB.Value > -20 {
		t.Fatalf("width = %.1f dB, want far below 0 for identical channels", stereo.WidthDB.Value)
	}
}

func TestEstimateStereoOnIndependentNoise(t *testing.T) {
	left := make([]float64, testRate)
	right := make([]float64, testRate)
	leftSource := rand.New(rand.NewSource(1))
	rightSource := rand.New(rand.NewSource(2))
	for i := range left {
		left[i] = leftSource.Float64()*2 - 1
		right[i] = rightSource.Float64()*2 - 1
	}

	correlation, width := stereoCorrelation(Signal{SampleRate: testRate, Samples: left, Left: left, Right: right})
	if math.Abs(correlation.Value) > 0.1 {
		t.Fatalf("correlation = %.2f, want about 0 for independent noise", correlation.Value)
	}
	if math.Abs(width.Value) > 2 {
		t.Fatalf("width = %.1f dB, want about 0 for independent equal-power channels", width.Value)
	}
}

func TestStereoWindowsTellAMonoChordFromAWideTail(t *testing.T) {
	// One whole-file number hides what the take did: here the part is mono and
	// the tail behind it is out of phase, and the windows have to say so.
	mono := sine(220, 1, testRate)
	tailLeft, tailRight := wideTail(testRate)
	left := append(append([]float64{}, mono...), tailLeft...)
	right := append(append([]float64{}, mono...), tailRight...)
	stereo, err := EstimateStereo(context.Background(),
		Signal{SampleRate: testRate, Samples: left, Left: left, Right: right}, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}

	if len(stereo.Windows) != 2 {
		t.Fatalf("windows = %d, want one per second of the take", len(stereo.Windows))
	}
	if stereo.Windows[0].AtSeconds != 0 || stereo.Windows[1].AtSeconds != 1 {
		t.Fatalf("window times = %v, %v, want 0 s and 1 s",
			stereo.Windows[0].AtSeconds, stereo.Windows[1].AtSeconds)
	}
	if math.Abs(stereo.Windows[0].Correlation.Value-1) > 1e-6 {
		t.Fatalf("first window correlation = %.3f, want 1 for the mono part",
			stereo.Windows[0].Correlation.Value)
	}
	if stereo.Windows[1].Correlation.Value > -0.5 {
		t.Fatalf("second window correlation = %.3f, want the out-of-phase tail",
			stereo.Windows[1].Correlation.Value)
	}
}

func TestStereoWindowsNeedTwoChannels(t *testing.T) {
	stereo, err := EstimateStereo(context.Background(),
		signalAt(testRate, sine(220, 2, testRate)), DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}
	if len(stereo.Windows) != 0 {
		t.Fatalf("windows = %+v, want none for a mono signal", stereo.Windows)
	}
}

// wideTail is a second of sound on both channels, mostly out of phase: what a
// stereo reverb returns.
func wideTail(sampleRate int) (left, right []float64) {
	for i := 0; i < sampleRate; i++ {
		sec := float64(i) / float64(sampleRate)
		front := math.Sin(2 * math.Pi * 330 * sec)
		back := 0.5 * math.Sin(2*math.Pi*900*sec)
		left = append(left, front)
		right = append(right, -front+back)
	}
	return left, right
}

func TestEstimateStereoNeedsTwoChannels(t *testing.T) {
	signal := signalAt(testRate, sine(220, 1, testRate))
	stereo, err := EstimateStereo(context.Background(), signal, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}
	if stereo.Correlation.Valid() || stereo.WidthDB.Valid() {
		t.Fatalf("stereo = %+v, want unmeasured for a mono signal", stereo)
	}
}

func TestStereoBandWidthsLocaliseWideContent(t *testing.T) {
	left := sine(80, 1, testRate)
	right := sine(80, 1, testRate)
	for i := range left {
		phase := 2 * math.Pi * 4000 * float64(i) / float64(testRate)
		left[i] += 0.5 * math.Sin(phase)
		right[i] += 0.5 * math.Cos(phase) // quadrature: uncorrelated at 4 kHz
	}

	stereo, err := EstimateStereo(context.Background(), Signal{SampleRate: testRate, Samples: left, Left: left, Right: right}, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("stereo: %v", err)
	}
	if stereo.LowWidthDB.Value > -20 {
		t.Fatalf("low width = %.1f dB, want a centred 80 Hz note", stereo.LowWidthDB.Value)
	}
	if math.Abs(stereo.HighWidthDB.Value) > 2 {
		t.Fatalf("high width = %.1f dB, want wide 4 kHz content", stereo.HighWidthDB.Value)
	}
}
