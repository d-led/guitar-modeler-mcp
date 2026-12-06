package audio

import (
	"math"
	"sort"
)

// cutoffSmoothingBins is the moving-average width for the spectral envelope;
// it removes comb notches from the -6 dB crossing search.
const cutoffSmoothingBins = 5

// EstimateCabCutoffs returns the low and high -6 dB points of the spectrum,
// relative to the 300-800 Hz and 800-2000 Hz reference levels. They describe
// the speaker's usable band: a closed 4x12 cuts lower and rolls off earlier
// than an open 1x12, and an FRFR cabinet extends both ends.
func EstimateCabCutoffs(spectrum Spectrum) (lowHz, highHz Measurement) {
	if spectrum.empty() {
		return Measurement{}, Measurement{}
	}
	envelopeDB := spectrum.smoothedDB(cutoffSmoothingBins)
	lowRef, lowOK := bandMedian(envelopeDB, spectrum.BinHz, 300, 800)
	highRef, highOK := bandMedian(envelopeDB, spectrum.BinHz, 800, 2000)

	if lowOK {
		if freq, ok := firstAtLeastFrequency(envelopeDB, spectrum.BinHz, 40, lowRef-6); ok {
			lowHz = Measured(freq, 1)
		}
	}
	if highOK {
		if freq, ok := lastAtLeastFrequency(envelopeDB, spectrum.BinHz, 16000, highRef-6); ok {
			highHz = Measured(freq, 1)
		}
	}
	return lowHz, highHz
}

// smoothedDB averages linear power over a centred window.
func (s Spectrum) smoothedDB(window int) []float64 {
	if window < 1 {
		window = 1
	}
	out := make([]float64, len(s.PowerDB))
	for bin := range s.PowerDB {
		low := maxInt(1, bin-window/2)
		high := minInt(len(s.PowerDB)-1, bin+window/2)
		sum := 0.0
		count := 0
		for k := low; k <= high; k++ {
			sum += s.power(k)
			count++
		}
		if count == 0 {
			continue
		}
		out[bin] = 10 * math.Log10(sum/float64(count)+1e-20)
	}
	return out
}

// bandMedian is the median level of the bins inside a frequency band.
func bandMedian(levels []float64, binHz, lowHz, highHz float64) (float64, bool) {
	var values []float64
	for bin := 1; bin < len(levels); bin++ {
		if freq := float64(bin) * binHz; freq >= lowHz && freq < highHz {
			values = append(values, levels[bin])
		}
	}
	if len(values) == 0 {
		return 0, false
	}
	sort.Float64s(values)
	return median(values), true
}

// firstAtLeastFrequency scans up from lowHz for the first bin at or above the
// threshold.
func firstAtLeastFrequency(levels []float64, binHz, lowHz, threshold float64) (float64, bool) {
	for bin := 1; bin < len(levels); bin++ {
		freq := float64(bin) * binHz
		if freq < lowHz {
			continue
		}
		if levels[bin] >= threshold {
			return freq, true
		}
	}
	return 0, false
}

// lastAtLeastFrequency scans down from highHz for the last bin at or above the
// threshold.
func lastAtLeastFrequency(levels []float64, binHz, highHz, threshold float64) (float64, bool) {
	start := minInt(len(levels)-1, int(highHz/binHz))
	for bin := start; bin >= 1; bin-- {
		if levels[bin] >= threshold {
			return float64(bin) * binHz, true
		}
	}
	return 0, false
}
