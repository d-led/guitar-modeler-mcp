package audio

import (
	"context"
	"math"

	"gonum.org/v1/gonum/dsp/fourier"
)

// Reverb damping is the ratio of the high band's decay time to the low band's.
// A dark room, a spring tank or a plate with its top rolled off loses the highs
// first, so the ratio falls below one; a bright tail keeps them and sits near
// one. The bands avoid the guitar's fundamental range so the string's own decay
// cannot be mistaken for the room's.
var (
	reverbLowBandHz  = [2]float64{200, 800}
	reverbHighBandHz = [2]float64{3000, 8000}
)

// dampingFrameSeconds is the analysis window. The bands sit well above the
// 86 Hz that a 12 ms window resolves, and a short window keeps the note-off a
// step instead of smearing it over a tenth of a second.
const dampingFrameSeconds = 0.012

// dampingHopDivisor sets the frame hop as a fraction of the frame length: four
// frames per window gives 3 ms of time resolution at 44.1 kHz.
const dampingHopDivisor = 4

// EstimateReverbDamping compares how fast the high band of the tail falls with
// how fast the low band does, after an abrupt note-off. A tail that decays at
// one rate in both bands, a note without a note-off, or a band too weak to fit
// reports unmeasured.
func EstimateReverbDamping(ctx context.Context, s Signal) (Measurement, error) {
	if s.SampleRate <= 0 || len(s.Samples) == 0 {
		return Measurement{}, nil
	}
	frameLen := int(dampingFrameSeconds * float64(s.SampleRate))
	hop := maxInt(1, frameLen/dampingHopDivisor)
	bands, err := bandLevels(ctx, s, [][2]float64{reverbLowBandHz, reverbHighBandHz}, frameLen, hop)
	if err != nil || len(bands) != 2 {
		return Measurement{}, err
	}

	frameRate := float64(s.SampleRate) / float64(hop)
	noteOff, ok := bandNoteOff(bands, frameRate)
	if !ok {
		return Measurement{}, nil
	}
	low, lowFit := bandDecaySeconds(bands[0], noteOff, frameRate)
	high, highFit := bandDecaySeconds(bands[1], noteOff, frameRate)
	if math.IsNaN(low) || math.IsNaN(high) || low <= 0 || high <= 0 {
		return Measurement{}, nil
	}
	return Measured(high/low, clamp01(math.Min(lowFit, highFit))), nil
}

// bandLevels returns each band's level per frame, linear, one value per hop.
func bandLevels(ctx context.Context, s Signal, ranges [][2]float64, frameLen, hop int) ([][]float64, error) {
	frameLen = usableFrameLength(s, frameLen)
	if frameLen < 8 || hop <= 0 {
		return nil, nil
	}
	window := hann(frameLen)
	scale := sumSquared(window)
	transform := fourier.NewFFT(frameLen)
	frame := make([]float64, frameLen)
	bins := make([]complex128, frameLen/2+1)
	binHz := float64(s.SampleRate) / float64(frameLen)
	out := make([][]float64, len(ranges))

	for start := 0; start+frameLen <= len(s.Samples); start += hop {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for i := range frame {
			frame[i] = s.Samples[start+i] * window[i]
		}
		transform.Coefficients(bins, frame)
		for b, band := range ranges {
			out[b] = append(out[b], math.Sqrt(bandPower(bins, binHz, band)/scale))
		}
	}
	return out, nil
}

// bandPower sums the power of the bins inside a band.
func bandPower(bins []complex128, binHz float64, band [2]float64) float64 {
	sum := 0.0
	for k, c := range bins {
		if hz := float64(k) * binHz; hz >= band[0] && hz < band[1] {
			sum += real(c)*real(c) + imag(c)*imag(c)
		}
	}
	return sum
}

// bandNoteOff finds the frame where the note stops dead, from the two bands
// summed: the room is what is left after the string has gone.
func bandNoteOff(bands [][]float64, frameRate float64) (int, bool) {
	if len(bands) != 2 || len(bands[0]) < 8 {
		return 0, false
	}
	mixed := make([]float64, len(bands[0]))
	for i := range mixed {
		mixed[i] = bands[0][i] + bands[1][i]
	}
	peak, peakIndex := peakOf(mixed)
	if peak < 1e-3 {
		return 0, false
	}
	noteOff, dropDB := sharpestDrop(mixed, peakIndex, maxInt(1, int(noteOffWindowSeconds*frameRate)))
	if noteOff < 0 || dropDB < noteOffMinDropDB {
		return 0, false
	}
	return noteOff, true
}

// bandDecaySeconds fits one band's tail and returns the time to fall 60 dB with
// the fit's R-squared, or NaN when the band has nothing to fit.
func bandDecaySeconds(levels []float64, noteOff int, frameRate float64) (float64, float64) {
	if noteOff < 0 || noteOff >= len(levels) || levels[noteOff] <= 0 {
		return math.NaN(), 0
	}
	floor := levels[noteOff] * 1e-3
	slope, fit := decaySlopeDBPerSecond(levels, noteOff, floor, int(frameRate))
	if slope >= 0 || fit < decayMinFitR2 {
		return math.NaN(), 0
	}
	if span, ok := decaySpanDB(levels, noteOff, floor); !ok || span < reverbMinSpanDB {
		return math.NaN(), 0
	}
	return -60 / slope, fit
}
