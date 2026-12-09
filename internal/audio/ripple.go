package audio

import (
	"math"
	"sort"

	"gonum.org/v1/gonum/dsp/fourier"
)

// A delay leaves a ripple across the spectrum: a sound plus a quieter copy of
// itself τ later have a comb in their magnitude spectrum with a period of 1/τ,
// and that comb survives any amount of playing on top. A riff does not make one:
// its notes arrive at different times with different spectra, and adding them
// does not carve a comb into the spectrum of a single note. So the delay can be
// read from the ripple where no repeat separates out of the envelope, which is
// every part dense enough to hide an echo.
const (
	// rippleFrameSeconds is how much signal one frame holds. A ripple of period
	// 1/τ cannot be resolved from less than τ of signal, so the frame bounds the
	// longest delay this reads at half of its own length.
	rippleFrameSeconds = 0.8
	// rippleMinDelaySeconds and rippleMaxDelaySeconds bound the search. Below
	// 20 ms sits the guitar's own harmonic comb (55 Hz is one period in 18 ms),
	// and past the frame's half length there is no quefrency to read.
	rippleMinDelaySeconds = 0.04
	rippleMaxDelaySeconds = 0.37
	// rippleTrendBins is the width, in FFT bins, of the moving average removed
	// from the log spectrum: it takes the tone's own balance out and leaves the
	// ripple.
	rippleTrendBins = 65
	// rippleMinContrast is the peak over the band's median at which a ripple
	// counts. Measured on one 30 s riff: 66x with a 120 ms echo added, 109x on a
	// synthetic riff with the same echo, against 3.7x and 4.4x for the riff dry,
	// 3.9x for it with a 1.2 s room, and 8.7x to 9.2x for bare pulses. A part
	// that repeats one identical note reads as a delay whatever the threshold is:
	// that waveform is an echo of itself.
	rippleMinContrast = 20
	// rippleFrames caps the work; frames are spread evenly over the signal.
	rippleFrames = 48
)

// EstimateDelayFromRipple reads a delay from the comb its copy carves into the
// spectrum. It sees a delay that the envelope cannot, and it cannot report the
// feedback or the wet mix: those need the repeats to be separate events, which
// is exactly what dense material does not give.
func EstimateDelayFromRipple(s Signal, f0Hz float64) Measurement {
	cepstrum, ok := rippleCepstrum(s)
	if !ok {
		return Measurement{}
	}
	delayMS, contrast := ripplePeak(cepstrum, s.SampleRate)
	if contrast < rippleMinContrast {
		return Measurement{}
	}
	if onHarmonicComb(delayMS, f0Hz) {
		return Measurement{}
	}
	return Measured(delayMS, 1)
}

// combMultipleTolerance is how far a quefrency may sit from a whole multiple of
// the note's harmonic period and still be that period.
// The tolerance is loose because the pitch track reports a median, and a
// harmonic series drifts a few per cent around it.
const combMultipleTolerance = 0.12

// onHarmonicComb reports whether the quefrency the search chose is a whole
// multiple of the note's own harmonic period. A harmonic series spaces its own
// spectrum like a comb, so one clean note offers one at 1/f0 and at every
// multiple of it: a 329 Hz tone peaks at 24.3 ms, which is eight of its 3.03 ms
// periods, and that is the note rather than an echo of the note.
func onHarmonicComb(delayMS, f0Hz float64) bool {
	if f0Hz <= 0 || delayMS <= 0 {
		return false
	}
	periodMS := 1000 / f0Hz
	multiple := math.Round(delayMS / periodMS)
	if multiple < 2 {
		return false
	}
	return math.Abs(delayMS-multiple*periodMS) <= combMultipleTolerance*delayMS
}

// rippleCepstrum averages the absolute cepstrum over frames spread across the
// signal: the comb is in every frame, and averaging leaves it while the notes
// that differ from frame to frame fall away.
func rippleCepstrum(s Signal) ([]float64, bool) {
	frameLen := rippleFrameLen(s)
	if frameLen <= 0 {
		return nil, false
	}
	frames := (len(s.Samples)-frameLen)/(frameLen/2) + 1
	stride := maxInt(1, frames/rippleFrames)

	window := hann(frameLen)
	transform := fourier.NewFFT(frameLen)
	coeffs := make([]complex128, frameLen/2+1)
	cepstrum := make([]float64, frameLen/2)
	used := 0
	for frame := 0; frame < frames; frame += stride {
		buffer := rippleFrame(s, frame*frameLen/2, window)
		transform.Coefficients(coeffs, buffer)
		addFrameCepstrum(cepstrum, coeffs, transform)
		used++
	}
	if used == 0 {
		return nil, false
	}
	for i := range cepstrum {
		cepstrum[i] /= float64(used)
	}
	return cepstrum, true
}

// rippleFrameLen is the power of two that holds one frame of this signal, or 0
// when the signal is shorter than a frame.
func rippleFrameLen(s Signal) int {
	if s.SampleRate <= 0 {
		return 0
	}
	wanted := int(rippleFrameSeconds * float64(s.SampleRate))
	frameLen := 1
	for frameLen < wanted {
		frameLen *= 2
	}
	if frameLen > len(s.Samples) {
		return 0
	}
	return frameLen
}

// rippleFrame is one windowed frame of the signal.
func rippleFrame(s Signal, offset int, window []float64) []float64 {
	buffer := make([]float64, len(window))
	copy(buffer, s.Samples[offset:offset+len(window)])
	for i := range buffer {
		buffer[i] *= window[i]
	}
	return buffer
}

// addFrameCepstrum adds one frame's absolute cepstrum to the sum. The cepstrum
// is the inverse transform of the log magnitude with its own trend removed, so
// what is left is the ripple and not the tone.
func addFrameCepstrum(sum []float64, coeffs []complex128, transform *fourier.FFT) {
	logMagnitude := make([]float64, len(coeffs))
	for i, c := range coeffs {
		logMagnitude[i] = math.Log(math.Hypot(real(c), imag(c)) + 1e-12)
	}
	removeTrend(logMagnitude, rippleTrendBins)
	for i := range coeffs {
		coeffs[i] = complex(logMagnitude[i], 0)
	}
	cepstrum := make([]float64, 2*len(sum))
	transform.Sequence(cepstrum, coeffs)
	for i := range sum {
		sum[i] += math.Abs(cepstrum[i])
	}
}

// removeTrend subtracts a moving average of the given width, clamped at the ends
// so a short frame does not read as a ripple.
func removeTrend(values []float64, width int) {
	if width <= 1 || len(values) == 0 {
		return
	}
	trend := make([]float64, len(values))
	half := width / 2
	for i := range values {
		low, high := maxInt(0, i-half), minInt(len(values), i+half+1)
		trend[i] = meanRange(values, low, high)
	}
	for i := range values {
		values[i] -= trend[i]
	}
}

// ripplePeak is the strongest quefrency in the search band and how far it stands
// above the band's median.
func ripplePeak(cepstrum []float64, sampleRate int) (delayMS, contrast float64) {
	low := int(rippleMinDelaySeconds * float64(sampleRate))
	high := minInt(int(rippleMaxDelaySeconds*float64(sampleRate)), len(cepstrum)-1)
	if high <= low {
		return 0, 0
	}
	peak, peakIndex := 0.0, low
	band := make([]float64, 0, high-low)
	for i := low; i <= high; i++ {
		band = append(band, cepstrum[i])
		if cepstrum[i] > peak {
			peak, peakIndex = cepstrum[i], i
		}
	}
	median := medianOf(band)
	if median <= 0 {
		return 0, 0
	}
	return 1000 * float64(peakIndex) / float64(sampleRate), peak / median
}

// medianOf is the median of a slice, which it sorts in place.
func medianOf(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sort.Float64s(values)
	return percentileSorted(values, 0.5)
}
