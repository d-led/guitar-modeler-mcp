package audio

import "math"

// A crest factor is the tone's, not the take's: the rests around a note are
// silence, not dynamics, and a one-note take with four seconds of silence would
// otherwise read as an unsquashed performance however hard the amp is driven.
const (
	// crestBlockSeconds is the length of the block the sounding part is found in.
	crestBlockSeconds = 0.05
	// crestSoundingShare is how loud a block has to be to count as sounding: a
	// tenth of the loudest one, 20 dB down.
	crestSoundingShare = 0.1
)

// EstimateCrestFactor is how far the signal's peaks stand above the RMS of the
// part that sounds, in dB. Distortion raises the RMS without lifting the peaks,
// so the crest falls: a clean pick sits well above 10 dB, a driven amp near
// 6 dB, and a hard-clipped one close to the 3 dB of a sine.
func EstimateCrestFactor(s Signal) Measurement {
	if len(s.Samples) == 0 {
		return Measurement{}
	}
	peak := 0.0
	for _, sample := range s.Samples {
		peak = math.Max(peak, math.Abs(sample))
	}
	if peak <= 0 {
		return Measurement{}
	}
	rms, ok := soundingRMS(s)
	if !ok {
		return Measurement{}
	}
	return Measured(20*math.Log10(peak/rms), 1)
}

// soundingRMS is the RMS of the blocks that sit within 20 dB of the loudest
// one. A signal shorter than a block is its own sounding part.
func soundingRMS(s Signal) (float64, bool) {
	block := maxInt(1, int(crestBlockSeconds*float64(s.SampleRate)))
	levels := plainBlockLevels(s.Samples, block)
	if len(levels) == 0 {
		rms := s.RMS()
		return rms, rms > 0
	}
	loudest := 0.0
	for _, level := range levels {
		loudest = math.Max(loudest, level)
	}
	if loudest <= 0 {
		return 0, false
	}
	energy, count := 0.0, 0
	for _, level := range levels {
		if level < crestSoundingShare*loudest {
			continue
		}
		energy += level * level
		count++
	}
	if count == 0 {
		return 0, false
	}
	return math.Sqrt(energy / float64(count)), true
}
