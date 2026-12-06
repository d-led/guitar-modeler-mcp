package audio

import (
	"context"
	"errors"
	"math"
)

// Config controls the analysis windows.
type Config struct {
	Pitch         PitchConfig
	SpectrumFrame int
}

// DefaultConfig analyses guitar and bass at any sample rate.
var DefaultConfig = Config{Pitch: DefaultPitchConfig, SpectrumFrame: DefaultSpectrumFrame}

// Analyze turns a monophonic guitar or bass sample into a Profile. Capture
// metadata is the caller's to fill: the input type and the pickup switch are
// facts about the recording, not measurements of it. A mix skips the pitch and
// pickup stages, which cannot be measured across several instruments.
// Cancellation is checked between the expensive stages.
func Analyze(ctx context.Context, s Signal, provenance Provenance, cfg Config) (Profile, error) {
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}
	if s.SampleRate <= 0 {
		return Profile{}, errors.New("audio: signal has no sample rate")
	}
	if len(s.Samples) == 0 {
		return Profile{}, errors.New("audio: signal is empty")
	}
	cfg = cfg.withDefaults()

	spectrum, err := SpectrumOf(ctx, s, cfg.SpectrumFrame)
	if err != nil {
		return Profile{}, err
	}
	track, envelope, err := pitchAndHarmonics(ctx, s, provenance, cfg)
	if err != nil {
		return Profile{}, err
	}
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}

	profile := Profile{
		Instrument: instrumentFrom(track, spectrum),
		Pickup:     pickupFromEnvelope(envelope),
		Gain:       gainFromEnvelope(envelope),
		Tone:       toneFrom(spectrum),
		Dynamics: Dynamics{
			AttackMS:        EstimateAttack(s),
			LoudnessRangeDB: EstimateLoudnessRange(s),
			SustainRatio:    EstimateSustain(s),
		},
	}
	if !spectrum.empty() {
		profile.Gain.SpectralFlatness = Measured(spectrum.Flatness(), 1)
	}
	profile.Tone.CabLowCutHz, profile.Tone.CabHighRolloffHz = EstimateCabCutoffs(spectrum)
	profile.Pickup.HumDB = EstimateHum(s)
	profile.FX.DelayMS, profile.FX.FeedbackDB = EstimateDelay(s)
	profile.FX.ReverbT30S, profile.FX.DRRDB = EstimateReverbTail(s)
	profile.FX.TremoloRateHz, profile.FX.TremoloDepth = EstimateTremolo(s)
	profile.Uncertain = uncertainOf(profile)
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}
	return profile, nil
}

// pitchAndHarmonics returns the pitch track and harmonic envelope, or zero
// values for a mix, where neither can be measured.
func pitchAndHarmonics(ctx context.Context, s Signal, provenance Provenance, cfg Config) (F0Track, harmonicEnvelope, error) {
	if !provenance.Input.Monophonic() {
		return F0Track{}, harmonicEnvelope{}, nil
	}
	track, err := TrackF0(ctx, s, cfg.Pitch)
	if err != nil {
		return F0Track{}, harmonicEnvelope{}, err
	}
	envelope, err := measureHarmonics(ctx, s, track)
	if err != nil {
		return F0Track{}, harmonicEnvelope{}, err
	}
	return track, envelope, nil
}

// AnalyzeFile loads a WAV file and analyses it with the default settings. The
// caller supplies the capture metadata, since it is a fact about the
// recording rather than a measurement. A sample whose estimated runtime
// exceeds maxEstimatedSeconds is refused with an *EstimateError instead of
// being analysed; pass zero to disable the budget.
func AnalyzeFile(ctx context.Context, path string, provenance Provenance, maxEstimatedSeconds float64) (Profile, error) {
	signal, err := OpenWAV(path)
	if err != nil {
		return Profile{}, err
	}
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}

	if maxEstimatedSeconds > 0 {
		if work := EstimateWork(signal, provenance, DefaultConfig); work.EstimatedSeconds > maxEstimatedSeconds {
			return Profile{}, &EstimateError{Work: work, Budget: maxEstimatedSeconds}
		}
	}

	profile, err := Analyze(ctx, signal, provenance, DefaultConfig)
	if err != nil {
		return Profile{}, err
	}
	profile.Provenance = provenance
	profile.RefreshUncertain()
	return profile, nil
}

// RefreshUncertain recomputes Uncertain from the current measurements and
// provenance. Call it after setting Provenance on a profile returned by
// Analyze.
func (p *Profile) RefreshUncertain() {
	p.Uncertain = uncertainOf(*p)
}

// instrumentFrom fills the source identity from the pitch track and the
// spectral centroid.
func instrumentFrom(track F0Track, spectrum Spectrum) Instrument {
	if track.Voiced == 0 {
		return Instrument{Class: "unknown"}
	}
	confidence := clamp01(float64(track.Voiced) / float64(maxInt(track.Frames, 1)))
	class, classConfidence := classifyInstrument(track, spectrum.CentroidHz())
	return Instrument{
		Class:           class,
		ClassConfidence: classConfidence,
		F0MedianHz:      Measured(track.MedianHz, confidence),
		F0MinHz:         Measured(track.MinHz, confidence),
		F0MaxHz:         Measured(track.MaxHz, confidence),
		TuningCents:     Measured(tuningCents(track.MedianHz), confidence),
	}
}

// classifyInstrument separates bass from guitar on register and brightness.
// The thresholds are a first pass for the corpus to replace; an ambiguous
// sample (a drop-tuned guitar in bass register) stays unknown so the caller
// asks the player.
func classifyInstrument(track F0Track, centroidHz float64) (string, float64) {
	if track.MedianHz <= 0 {
		return "unknown", 0
	}
	bass := registerBassScore(track.MedianHz) + brightnessBassScore(centroidHz)
	guitar := registerGuitarScore(track.MedianHz) + brightnessGuitarScore(centroidHz)
	switch {
	case bass-guitar >= 0.5:
		return "bass", clamp01(bass - guitar)
	case guitar-bass >= 0.5:
		return "guitar", clamp01(guitar - bass)
	}
	return "unknown", 0
}

// registerBassScore is how far the median pitch sits in bass register.
func registerBassScore(medianHz float64) float64 {
	switch {
	case medianHz < 60:
		return 0.95
	case medianHz < 95:
		return 0.6
	case medianHz < 130:
		return 0.35
	}
	return 0
}

// registerGuitarScore is how far the median pitch sits in guitar register.
func registerGuitarScore(medianHz float64) float64 {
	if medianHz >= 130 {
		return 0.7
	}
	return 0
}

// brightnessBassScore adds bass evidence from a dark spectrum.
func brightnessBassScore(centroidHz float64) float64 {
	if centroidHz > 0 && centroidHz < 400 {
		return 0.25
	}
	return 0
}

// brightnessGuitarScore adds guitar evidence from a bright spectrum.
func brightnessGuitarScore(centroidHz float64) float64 {
	if centroidHz > 900 {
		return 0.25
	}
	return 0
}

// tuningCents is the deviation of a pitch from the nearest equal-tempered
// note in A440, in the range [-50, 50].
func tuningCents(hz float64) float64 {
	if hz <= 0 {
		return 0
	}
	midi := 69 + 12*math.Log2(hz/440)
	return 100 * (midi - math.Round(midi))
}

// pickupFromEnvelope fits the pickup comb to a measured harmonic envelope. A
// position is only named when the fit is confident; otherwise the ratio stays
// as an uncertain measurement and the position is unknown.
func pickupFromEnvelope(envelope harmonicEnvelope) Pickup {
	fit, ok := fitPickupRatio(envelope.Amplitudes)
	if !ok {
		return Pickup{Position: PositionUnknown}
	}
	pickup := Pickup{Ratio: Measured(fit.Rho, fit.Confidence), Position: PositionUnknown}
	if fit.Confidence >= minPickupConfidence {
		pickup.Position = PositionFromRatio(fit.Rho)
	}
	return pickup
}

// toneFrom fills the frequency balance from the averaged spectrum.
func toneFrom(spectrum Spectrum) Tone {
	if spectrum.empty() {
		return Tone{}
	}
	var tone Tone
	bands := spectrum.OctaveBandsDB(OctaveBandCentersHz)
	for i := range tone.OctaveBandsDB {
		if i < len(bands) {
			tone.OctaveBandsDB[i] = Measured(bands[i], 1)
		}
	}
	if hz, q, shareDB, ok := spectrum.Peak(); ok {
		tone.PeakHz = Measured(hz, 1)
		tone.PeakDB = Measured(shareDB, 1)
		if q > 0 {
			tone.PeakQ = Measured(q, 1)
		}
	}
	return tone
}

// uncertainOf names the entries a caller should confirm with the player.
func uncertainOf(p Profile) []string {
	var uncertain []string
	if p.Instrument.Class == "unknown" {
		uncertain = append(uncertain, "instrument.class")
	}
	if p.Pickup.Position == PositionUnknown || p.Pickup.Ratio.Confidence < 0.5 {
		uncertain = append(uncertain, "pickup.position")
	}
	if p.Provenance.Input == "" {
		uncertain = append(uncertain, "provenance.input")
	}
	return uncertain
}
