package audio

import "math"

// EstimateStereo measures how much of the signal is shared between the two
// channels. Correlation 1 is mono, 0 is uncorrelated stereo, -1 is out of
// phase; width is the side-to-mid power ratio in dB (0 dB for uncorrelated
// equal-power channels, far below 0 for mono). A mono source reports empty
// measurements.
func EstimateStereo(s Signal) (correlation, widthDB Measurement) {
	if len(s.Left) == 0 || len(s.Left) != len(s.Right) {
		return Measurement{}, Measurement{}
	}

	var sumLR, sumLL, sumRR, midPower, sidePower float64
	for i, left := range s.Left {
		right := s.Right[i]
		mid := (left + right) / 2
		side := (left - right) / 2
		sumLR += left * right
		sumLL += left * left
		sumRR += right * right
		midPower += mid * mid
		sidePower += side * side
	}
	if sumLL <= 0 || sumRR <= 0 || midPower <= 0 {
		return Measurement{}, Measurement{}
	}

	correlation = Measured(sumLR/math.Sqrt(sumLL*sumRR), 1)
	widthDB = Measured(10*math.Log10(sidePower/midPower+1e-12), 1)
	return correlation, widthDB
}
