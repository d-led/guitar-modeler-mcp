package audio

import "testing"

func TestEstimateHumFindsMainsHum(t *testing.T) {
	mains := sine(60, 1, 44100)
	normalize(mains, 0.1)
	note := sine(440, 1, 44100)
	normalize(note, 0.9)
	for i := range mains {
		mains[i] += note[i]
	}

	hum := EstimateHum(signalAt(44100, mains))
	if !hum.Valid() {
		t.Fatal("hum must be measurable on a one-second signal")
	}
	if hum.Value < -30 || hum.Value > -10 {
		t.Fatalf("hum = %.1f dB, want between -30 and -10", hum.Value)
	}
	if hum.Confidence < 0.4 {
		t.Fatalf("confidence = %.2f, want at least 0.4", hum.Confidence)
	}
}

func TestEstimateHumOnAPureMainsTone(t *testing.T) {
	tone := sine(60, 1, 44100)
	normalize(tone, 0.5)

	hum := EstimateHum(signalAt(44100, tone))
	if hum.Value < -3 || hum.Value > 3 {
		t.Fatalf("hum = %.1f dB, want about 0 dB for a pure mains tone", hum.Value)
	}
}

func TestEstimateHumNeedsASecondOfSignal(t *testing.T) {
	short := signalAt(44100, sine(440, 0.05, 44100))
	if hum := EstimateHum(short); hum.Valid() {
		t.Fatalf("hum = %+v, want unmeasured for a 50 ms signal", hum)
	}
}
