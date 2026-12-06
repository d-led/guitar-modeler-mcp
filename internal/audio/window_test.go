package audio

import (
	"strings"
	"testing"
	"time"
)

// burst then silence: the first half second plays, the rest is digital zero.
func burstThenSilence(t *testing.T) Signal {
	t.Helper()
	burst := scale(sine(220, 0.5, 44100), 0.5)
	return signalAt(44100, append(burst, make([]float64, 22050)...))
}

func TestAWindowIsWhatTheAnalysisSees(t *testing.T) {
	signal := burstThenSilence(t)

	windowed, err := signal.Window(600*time.Millisecond, 0)
	if err != nil {
		t.Fatalf("window: %v", err)
	}
	if EstimateLoudness(windowed).IntegratedLUFS.Valid() {
		t.Fatal("a window over the silence still reported loudness")
	}
}

func TestAWindowOfThePlayingPartKeepsItsLoudness(t *testing.T) {
	signal := burstThenSilence(t)

	windowed, err := signal.Window(0, 400*time.Millisecond)
	if err != nil {
		t.Fatalf("window: %v", err)
	}
	if got := EstimateLoudness(windowed).IntegratedLUFS.Value; got > -3 || got < -30 {
		t.Fatalf("loudness of the playing window = %.1f LUFS, want the burst", got)
	}
}

func TestAWindowPastTheEndIsRefused(t *testing.T) {
	_, err := burstThenSilence(t).Window(5*time.Second, 0)
	if err == nil {
		t.Fatal("a window past the end was accepted")
	}
	for _, want := range []string{"5.00 s", "1.00 s"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not name %q: %v", want, err)
		}
	}
}

func TestAWindowKeepsTheStereoPairSoAChannelCanBePickedAfterIt(t *testing.T) {
	tone := sine(220, 1, 44100)
	trimmed, err := stereoSignal(tone, tone).Window(100*time.Millisecond, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("window: %v", err)
	}

	side, err := trimmed.Channel(ChannelSide)
	if err != nil {
		t.Fatalf("side channel: %v", err)
	}
	if len(side.Samples) != len(trimmed.Samples) {
		t.Fatalf("side has %d samples, window has %d", len(side.Samples), len(trimmed.Samples))
	}
	if got := peakOfSlice(side.Samples); got > 1e-12 {
		t.Fatalf("side peak = %v, want the shared tone cancelled", got)
	}
}
