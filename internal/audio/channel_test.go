package audio

import (
	"math"
	"strings"
	"testing"
)

func TestTheSideChannelCancelsWhatBothSidesShare(t *testing.T) {
	tone := sine(220, 1, 44100)
	side, err := stereoSignal(tone, tone).Channel(ChannelSide)
	if err != nil {
		t.Fatalf("side channel: %v", err)
	}

	for i, sample := range side.Samples {
		if math.Abs(sample) > 1e-12 {
			t.Fatalf("sample %d = %v, want the shared tone cancelled", i, sample)
		}
	}
}

func TestTheSideChannelKeepsWhatIsPannedOut(t *testing.T) {
	tone := sine(220, 1, 44100)
	inverted := scale(tone, -1)
	side, err := stereoSignal(tone, inverted).Channel(ChannelSide)
	if err != nil {
		t.Fatalf("side channel: %v", err)
	}

	if got := peakOfSlice(side.Samples); math.Abs(got-2) > 0.01 {
		t.Fatalf("side peak = %.3f, want the panned tone at twice its amplitude", got)
	}
	if side.Left != nil || side.Right != nil {
		t.Fatal("an extracted channel must not carry a stereo pair")
	}
}

func TestOneSideReadsWhatThatSideCarries(t *testing.T) {
	left, right := scale(sine(220, 0.5, 44100), 0.8), sine(330, 0.5, 44100)
	chosen, err := stereoSignal(left, right).Channel(ChannelRight)
	if err != nil {
		t.Fatalf("right channel: %v", err)
	}

	spectrum, err := SpectrumOf(t.Context(), chosen, DefaultSpectrumFrame)
	if err != nil {
		t.Fatalf("spectrum: %v", err)
	}
	if got := spectrum.CentroidHz(); math.Abs(got-330)/330 > 0.05 {
		t.Fatalf("centroid = %.0f Hz, want the right side's 330 Hz", got)
	}
}

func TestAMonoSignalHasNoSideToRead(t *testing.T) {
	_, err := signalAt(44100, sine(220, 0.5, 44100)).Channel(ChannelSide)
	if err == nil {
		t.Fatal("a mono signal answered for a side channel")
	}
	if !strings.Contains(err.Error(), "side") {
		t.Fatalf("error does not name the channel: %v", err)
	}
}

func TestAnUnknownChannelIsRefusedWithTheOnesItAccepts(t *testing.T) {
	_, err := ParseChannelKind("middle")
	if err == nil {
		t.Fatal("an unknown channel was accepted")
	}
	for _, want := range ChannelKinds() {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %q: %v", want, err)
		}
	}
}

func TestNoChannelNameMeansTheDownmix(t *testing.T) {
	kind, err := ParseChannelKind("")
	if err != nil || kind != ChannelMix {
		t.Fatalf("empty name = %q, %v; want the downmix", kind, err)
	}
}
