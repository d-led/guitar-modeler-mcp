package audio

import "math"

// EstimateCrestFactor is how far the signal's peaks stand above its RMS, in dB.
// Distortion raises the RMS without lifting the peaks, so the crest falls: a
// clean pick sits well above 10 dB, a driven amp near 6 dB, and a hard-clipped
// one close to the 3 dB of a sine.
func EstimateCrestFactor(s Signal) Measurement {
	if len(s.Samples) == 0 {
		return Measurement{}
	}
	peak, energy := 0.0, 0.0
	for _, sample := range s.Samples {
		peak = math.Max(peak, math.Abs(sample))
		energy += sample * sample
	}
	if peak <= 0 || energy <= 0 {
		return Measurement{}
	}
	rms := math.Sqrt(energy / float64(len(s.Samples)))
	return Measured(20*math.Log10(peak/rms), 1)
}
