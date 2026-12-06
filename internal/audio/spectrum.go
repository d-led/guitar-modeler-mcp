package audio

import (
	"context"
	"math"

	"gonum.org/v1/gonum/dsp/fourier"
)

// DefaultSpectrumFrame is the Welch window length in samples. 4096 samples at
// 44.1 kHz gives 10.8 Hz bins, fine enough to separate the octave bands.
const DefaultSpectrumFrame = 4096

// Spectrum is a Welch-averaged power spectrum. PowerDB is relative to the
// strongest non-DC bin, so the spectrum is level-invariant.
type Spectrum struct {
	SampleRate int
	BinHz      float64
	PowerDB    []float64
}

// SpectrumOf averages Hann-windowed power spectra over 50%-overlapping
// frames. A signal shorter than one frame is analysed as a single frame.
func SpectrumOf(ctx context.Context, s Signal, frameLen int) (Spectrum, error) {
	frameLen = usableFrameLength(s, frameLen)
	if frameLen < 2 {
		return Spectrum{SampleRate: s.SampleRate}, nil
	}

	window := hann(frameLen)
	accumulated, frames, err := accumulatePower(ctx, s, frameLen, window)
	if err != nil {
		return Spectrum{}, err
	}
	binHz := float64(s.SampleRate) / float64(frameLen)
	if frames == 0 {
		return Spectrum{SampleRate: s.SampleRate, BinHz: binHz}, nil
	}
	return Spectrum{
		SampleRate: s.SampleRate,
		BinHz:      binHz,
		PowerDB:    powerToDB(accumulated, float64(frames)*sumSquared(window)),
	}, nil
}

// usableFrameLength clamps the requested frame to what the signal can provide.
func usableFrameLength(s Signal, frameLen int) int {
	if s.SampleRate <= 0 || len(s.Samples) < 2 {
		return 0
	}
	if frameLen <= 0 || frameLen > len(s.Samples) {
		return len(s.Samples)
	}
	return frameLen
}

// accumulatePower sums the power spectrum over 50%-overlapping frames.
func accumulatePower(ctx context.Context, s Signal, frameLen int, window []float64) ([]float64, int, error) {
	transform := fourier.NewFFT(frameLen)
	accumulated := make([]float64, frameLen/2+1)
	frame := make([]float64, frameLen)
	bins := make([]complex128, frameLen/2+1)
	frames := 0
	for start := 0; start+frameLen <= len(s.Samples); start += frameLen / 2 {
		if err := ctx.Err(); err != nil {
			return nil, 0, err
		}
		for i := range frame {
			frame[i] = s.Samples[start+i] * window[i]
		}
		transform.Coefficients(bins, frame)
		for k, c := range bins {
			accumulated[k] += real(c)*real(c) + imag(c)*imag(c)
		}
		frames++
	}
	return accumulated, frames, nil
}

// powerToDB converts power to dB relative to the strongest non-DC bin.
func powerToDB(power []float64, scale float64) []float64 {
	strongest := 0.0
	for k := 1; k < len(power) && scale > 0; k++ {
		strongest = math.Max(strongest, power[k]/scale)
	}
	powerDB := make([]float64, len(power))
	if strongest <= 0 {
		return powerDB
	}
	for k, value := range power {
		powerDB[k] = 10 * math.Log10(value/scale/strongest+1e-20)
	}
	return powerDB
}

// sumSquared is the energy of a window.
func sumSquared(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value * value
	}
	return sum
}

// FreqHz returns the centre frequency of a bin.
func (s Spectrum) FreqHz(bin int) float64 {
	return float64(bin) * s.BinHz
}

// power is the linear power of a bin.
func (s Spectrum) power(bin int) float64 {
	if bin < 0 || bin >= len(s.PowerDB) {
		return 0
	}
	return math.Pow(10, s.PowerDB[bin]/10)
}

// empty reports whether the spectrum carries no bins.
func (s Spectrum) empty() bool { return len(s.PowerDB) < 2 }

// CentroidHz is the power-weighted mean frequency.
func (s Spectrum) CentroidHz() float64 {
	weighted, total := 0.0, 0.0
	for bin := 1; bin < len(s.PowerDB); bin++ {
		power := s.power(bin)
		weighted += s.FreqHz(bin) * power
		total += power
	}
	if total <= 0 {
		return 0
	}
	return weighted / total
}

// OctaveBandsDB returns the power in each octave band around the given
// centres, relative to the total power, in dB.
func (s Spectrum) OctaveBandsDB(centres []float64) []float64 {
	bands := make([]float64, len(centres))
	total := 0.0
	for bin := 1; bin < len(s.PowerDB); bin++ {
		total += s.power(bin)
	}
	if total <= 0 {
		return bands
	}
	for band, centre := range centres {
		low, high := centre/math.Sqrt2, centre*math.Sqrt2
		sum := 0.0
		for bin := 1; bin < len(s.PowerDB); bin++ {
			if freq := s.FreqHz(bin); freq >= low && freq < high {
				sum += s.power(bin)
			}
		}
		bands[band] = 10 * math.Log10(sum/total+1e-20)
	}
	return bands
}

// Flatness is the Wiener entropy of the 100 Hz to 10 kHz power spectrum:
// near zero for a tone, near one for white noise.
func (s Spectrum) Flatness() float64 {
	sum, logSum, count := 0.0, 0.0, 0
	for bin := 1; bin < len(s.PowerDB); bin++ {
		freq := s.FreqHz(bin)
		if freq < 100 || freq > 10000 {
			continue
		}
		power := s.power(bin)
		sum += power
		logSum += math.Log(power)
		count++
	}
	if count == 0 || sum <= 0 {
		return 0
	}
	arithmetic := sum / float64(count)
	geometric := math.Exp(logSum / float64(count))
	return geometric / arithmetic
}

// SlopeDBPerOctave is the least-squares tilt of the 200 Hz to 6 kHz spectrum.
func (s Spectrum) SlopeDBPerOctave() float64 {
	var count, sumX, sumY, sumXX, sumXY float64
	for bin := 1; bin < len(s.PowerDB); bin++ {
		freq := s.FreqHz(bin)
		if freq < 200 || freq > 6000 || s.PowerDB[bin] < -60 {
			continue
		}
		x := math.Log2(freq)
		y := s.PowerDB[bin]
		count++
		sumX += x
		sumY += y
		sumXX += x * x
		sumXY += x * y
	}
	denominator := count*sumXX - sumX*sumX
	if count < 2 || denominator == 0 {
		return 0
	}
	return (count*sumXY - sumX*sumY) / denominator
}

// Peak returns the strongest non-DC bin's frequency, its quality factor and
// its share of the total power in dB. ok is false for an empty spectrum or a
// peak outside the audio band.
func (s Spectrum) Peak() (hz, q, shareDB float64, ok bool) {
	if len(s.PowerDB) < 4 {
		return 0, 0, 0, false
	}
	peak := strongestBin(s.PowerDB)
	hz = s.FreqHz(peak)
	if hz < 60 || hz > 12000 {
		return 0, 0, 0, false
	}
	return hz, s.qualityFactor(peak), s.binShareDB(peak), true
}

// strongestBin is the index of the largest non-DC bin.
func strongestBin(powerDB []float64) int {
	peak := 1
	for bin := 2; bin < len(powerDB); bin++ {
		if powerDB[bin] > powerDB[peak] {
			peak = bin
		}
	}
	return peak
}

// binShareDB is one bin's share of the total power in dB.
func (s Spectrum) binShareDB(bin int) float64 {
	total := 0.0
	for k := 1; k < len(s.PowerDB); k++ {
		total += s.power(k)
	}
	if total <= 0 {
		return 0
	}
	return 10 * math.Log10(s.power(bin)/total+1e-20)
}

// qualityFactor is the peak frequency divided by its half-power bandwidth,
// or 0 when the band does not close inside the spectrum.
func (s Spectrum) qualityFactor(bin int) float64 {
	half := s.power(bin) / 2
	left := s.firstBelow(bin-1, -1, half)
	right := s.firstBelow(bin+1, 1, half)
	if left < 0 || right < 0 {
		return 0
	}
	bandwidth := s.FreqHz(right) - s.FreqHz(left)
	if bandwidth <= 0 {
		return 0
	}
	return s.FreqHz(bin) / bandwidth
}

// firstBelow walks from start in the given direction and returns the first bin
// whose power drops below threshold, or -1.
func (s Spectrum) firstBelow(start, direction int, threshold float64) int {
	for bin := start; bin >= 1 && bin < len(s.PowerDB); bin += direction {
		if s.power(bin) < threshold {
			return bin
		}
	}
	return -1
}

// hann is a Hann window; it keeps spectral leakage from smearing adjacent
// harmonics and bands.
func hann(n int) []float64 {
	window := make([]float64, n)
	if n == 1 {
		window[0] = 1
		return window
	}
	for i := range window {
		window[i] = 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(n-1))
	}
	return window
}

// windowSum is the coherent gain of a window.
func windowSum(window []float64) float64 {
	sum := 0.0
	for _, w := range window {
		sum += w
	}
	return sum
}
