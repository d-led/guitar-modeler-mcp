package audio

import "math"

// EstimateHum measures mains hum at 50 Hz or 60 Hz, whichever is stronger,
// relative to the signal's RMS in dB. An unbalanced single coil shows it; a
// humbucker cancels it.
func EstimateHum(s Signal) Measurement {
	if s.SampleRate <= 0 || len(s.Samples) < s.SampleRate/10 {
		return Measurement{}
	}
	signalRMS := s.RMS()
	if signalRMS <= 0 {
		return Measurement{}
	}

	window := hann(len(s.Samples))
	coherentGain := windowSum(window)
	strongest := 0.0
	for _, mains := range []float64{50, 60} {
		strongest = math.Max(strongest, goertzelAmplitude(s.Samples, window, s.SampleRate, mains, coherentGain))
	}
	sineRMS := strongest / math.Sqrt2
	humDB := 20 * math.Log10(sineRMS/signalRMS+1e-12)

	confidence := math.Min(1, s.Duration().Seconds()/2)
	return Measured(humDB, confidence)
}
