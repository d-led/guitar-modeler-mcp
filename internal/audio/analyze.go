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
	if err := validateSignal(s); err != nil {
		return Profile{}, err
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

	stereo, err := stereoFrom(ctx, s, provenance, cfg)
	if err != nil {
		return Profile{}, err
	}

	profile := Profile{
		Instrument: instrumentFrom(track, spectrum),
		Pickup:     pickupFromEnvelope(envelope),
		Gain:       gainFromEnvelope(envelope),
		Tone:       toneFrom(spectrum),
		Stereo:     stereo,
		Dynamics: Dynamics{
			AttackMS:        EstimateAttack(s),
			DecayDBPerS:     EstimateDecay(s),
			LoudnessRangeDB: EstimateLoudnessRange(s),
			SustainRatio:    EstimateSustain(s),
		},
		Loudness: EstimateLoudness(s),
	}
	profile.Gain.CrestFactorDB = EstimateCrestFactor(s)
	applySpectrum(&profile, spectrum)
	profile.Pickup.HumDB = EstimateHum(s)
	profile.FX, err = fxFrom(ctx, s, instrumentPitchHz(profile))
	if err != nil {
		return Profile{}, err
	}
	profile.Uncertain = uncertainOf(profile)
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}
	return profile, nil
}

// applySpectrum adds the measurements that read the whole-signal spectrum: how
// noise-like it is and where the cabinet cuts it.
func applySpectrum(p *Profile, spectrum Spectrum) {
	if !spectrum.empty() {
		p.Gain.SpectralFlatness = Measured(spectrum.Flatness(), 1)
	}
	p.Tone.CabLowCutHz, p.Tone.CabHighRolloffHz = EstimateCabCutoffs(spectrum)
	p.Tone.UsableBandwidthHz = EstimateUsableBandwidth(spectrum)
}

// stereoFrom measures the stereo image and, for a single-instrument capture,
// whether the two channels carry one part or two. A caller who already said
// "mix" has declared several instruments, so the split is only for the case
// where they said one and the recording has more.
func stereoFrom(ctx context.Context, s Signal, provenance Provenance, cfg Config) (Stereo, error) {
	stereo, err := EstimateStereo(ctx, s, cfg.SpectrumFrame)
	if err != nil {
		return Stereo{}, err
	}
	if !provenance.Input.Monophonic() {
		return stereo, nil
	}
	stereo.PartSplitCents, err = EstimatePartSplit(ctx, s, cfg.Pitch)
	if err != nil {
		return Stereo{}, err
	}
	return stereo, nil
}

// validateSignal rejects a signal nothing can be measured on.
func validateSignal(s Signal) error {
	if s.SampleRate <= 0 {
		return errors.New("audio: signal has no sample rate")
	}
	if len(s.Samples) == 0 {
		return errors.New("audio: signal is empty")
	}
	return nil
}

// fxFrom measures the time-based effects. The pitch comes in only so the ripple
// reader can tell an echo's comb from the note's own harmonics; the effects
// themselves run on a mix as well as on a single instrument.
func fxFrom(ctx context.Context, s Signal, pitchHz float64) (FX, error) {
	var fx FX
	fx.DelayMS, fx.FeedbackDB, fx.WetMixDB = EstimateDelay(s)
	if !fx.DelayMS.Valid() {
		// The envelope has no repeats to read, so read the comb the copy carves
		// into the spectrum instead. It gives the time and not the feedback.
		fx.DelayMS = EstimateDelayFromRipple(s, pitchHz)
	}
	fx.ReverbRT60S, fx.DRRDB = EstimateReverbTail(s)
	if fx.ReverbRT60S.Valid() {
		fx.ReverbMethod = reverbMethodTail
	} else if edc, decays := EstimateReverbEDC(s); edc.Valid() && decays >= 2 {
		// A note's decay, integrated backwards, is Schroeder's energy decay
		// curve: its slope over 30 dB is the room's rate.
		fx.ReverbRT60S = edc
		fx.ReverbMethod = reverbMethodEDC
	} else if bed, notes := EstimateReverbFromBed(s); bed.Valid() && notes >= valleyMinCount {
		// The playing never stops, so there is no tail to fit. What fills the
		// gaps is the room, and how far it sits below the notes over the note
		// spacing is its decay rate. Said out loud, because it is a model.
		fx.ReverbRT60S = bed
		fx.ReverbMethod = reverbMethodBed
	}
	fx.GapLevelDB = EstimateGapLevel(s)
	fx.TailDecayDBPerS = EstimateTailDecay(s)
	partials, err := EstimateTailPartials(ctx, s)
	if err != nil {
		return FX{}, err
	}
	fx.TailPartials = partials
	fx.TremoloRateHz, fx.TremoloDepth = EstimateTremolo(s)
	fx.Unmeasured = unmeasuredEffects(s, fx)
	if !fx.ReverbRT60S.Valid() {
		return fx, nil
	}
	damping, err := EstimateReverbDamping(ctx, s)
	if err != nil {
		return FX{}, err
	}
	fx.DampingRatio = damping
	return fx, nil
}

// f0SupportRatio is the minimum share of the spectral peak that the reported
// fundamental must have. An octave error puts f0 where no string sounds, so
// the bin holds only noise and every pitch claim built on it is wrong.
const f0SupportRatio = 0.005

// minHarmonicity is the share of the band power that must sit on harmonics of
// f0. A single note explains almost all of it; a chord leaves other notes'
// partials off the series, so it cannot be called monophonic.
const minHarmonicity = 0.6

// pitchAndHarmonics returns the pitch track and harmonic envelope, or zero
// values for a mix or a pitch the spectrum does not support.
func pitchAndHarmonics(ctx context.Context, s Signal, provenance Provenance, cfg Config) (F0Track, harmonicEnvelope, error) {
	if !provenance.Input.Monophonic() {
		return F0Track{}, harmonicEnvelope{}, nil
	}
	track, err := TrackF0(ctx, s, cfg.Pitch)
	if err != nil {
		return F0Track{}, harmonicEnvelope{}, err
	}
	track, err = validatePitchFrames(ctx, s, track)
	if err != nil {
		return F0Track{}, harmonicEnvelope{}, err
	}
	envelope, err := measureHarmonics(ctx, s, track)
	if err != nil {
		return F0Track{}, harmonicEnvelope{}, err
	}
	return track, envelope, nil
}

// validatePitchFrames keeps only frames whose own spectrum is explained by
// their f0. A performance changes pitch, so the whole-file spectrum cannot
// validate one median f0; each frame can validate itself.
func validatePitchFrames(ctx context.Context, s Signal, track F0Track) (F0Track, error) {
	kept := make([]framePitch, 0, len(track.frames))
	for _, frame := range track.frames {
		ok, err := pitchFrameSupported(ctx, s, frame, track.FrameLen)
		if err != nil {
			return F0Track{}, err
		}
		if ok {
			kept = append(kept, frame)
		}
	}
	track.frames = kept
	track.Voiced = len(kept)
	track.summarise()
	return track, nil
}

// pitchFrameSupported validates one frame against its own spectrum.
func pitchFrameSupported(ctx context.Context, s Signal, frame framePitch, frameLen int) (bool, error) {
	if frameLen <= 0 || frame.Start+frameLen > len(s.Samples) {
		return false, nil
	}
	window := Signal{SampleRate: s.SampleRate, Samples: s.Samples[frame.Start : frame.Start+frameLen]}
	spectrum, err := SpectrumOf(ctx, window, frameLen)
	if err != nil {
		return false, err
	}
	return pitchSupported(spectrum, frame.Hz), nil
}

// pitchSupported reports whether the spectrum carries energy at f0 and is
// explained by its harmonic series. A chord or an octave error fails one of
// the two; an empty spectrum cannot tell, so it is trusted.
func pitchSupported(spectrum Spectrum, f0 float64) bool {
	if f0 <= 0 || spectrum.empty() {
		return true
	}

	peak := 0.0
	for bin := 1; bin < len(spectrum.PowerDB); bin++ {
		if freq := spectrum.FreqHz(bin); freq >= 40 && freq <= 8000 {
			peak = math.Max(peak, spectrum.power(bin))
		}
	}
	if peak <= 0 {
		return true
	}

	// octaveDominance is how much stronger the octave above f0 may be before f0
	// is called a subharmonic artefact. A bridge pickup can lift the second
	// harmonic by about 6 dB; 18 dB is not a note.
	const octaveDominance = 8

	// The window must span at least the main lobe of a bin, or a pitch that
	// falls between bins looks unsupported.
	tolerance := math.Max(f0*0.02, spectrum.BinHz*2.5)
	atF0 := spectrum.powerNear(f0, tolerance)
	if atF0/peak < f0SupportRatio {
		return false
	}
	if spectrum.powerNear(2*f0, tolerance) > atF0*octaveDominance {
		return false
	}
	return harmonicity(spectrum, f0, tolerance) >= minHarmonicity
}

// harmonicity is the share of the 40 Hz to 8 kHz power that sits on harmonics
// of f0.
func harmonicity(spectrum Spectrum, f0, tolerance float64) float64 {
	total, explained := 0.0, 0.0
	for bin := 1; bin < len(spectrum.PowerDB); bin++ {
		freq := spectrum.FreqHz(bin)
		if freq < 40 || freq > 8000 {
			continue
		}
		power := spectrum.power(bin)
		total += power
		if onHarmonic(freq, f0, tolerance) {
			explained += power
		}
	}
	if total <= 0 {
		return 1
	}
	return explained / total
}

// onHarmonic reports whether a frequency is within tolerance of a harmonic of
// f0.
func onHarmonic(freq, f0, tolerance float64) bool {
	harmonic := math.Round(freq / f0)
	return harmonic >= 1 && math.Abs(freq-harmonic*f0) <= tolerance
}

// AnalyzeFile loads an audio file (WAV, RF64 or FLAC) and analyses the selected
// part of it with the default settings. The caller supplies the capture
// metadata, since it is a fact about the recording rather than a measurement.
// A sample whose estimated runtime exceeds the budget is refused with an
// *EstimateError instead of being analysed.
func AnalyzeFile(ctx context.Context, path string, provenance Provenance, opts FileOptions) (Profile, error) {
	signal, err := OpenAudio(path)
	if err != nil {
		return Profile{}, err
	}
	if signal, err = signal.Window(opts.Start, opts.Length); err != nil {
		return Profile{}, err
	}
	if signal, err = signal.Channel(opts.Channel); err != nil {
		return Profile{}, err
	}
	if err := ctx.Err(); err != nil {
		return Profile{}, err
	}

	if opts.MaxEstimatedSeconds > 0 {
		if work := EstimateWork(signal, provenance, DefaultConfig); work.EstimatedSeconds > opts.MaxEstimatedSeconds {
			return Profile{}, &EstimateError{Work: work, Budget: opts.MaxEstimatedSeconds}
		}
	}

	profile, err := Analyze(ctx, signal, provenance, DefaultConfig)
	if err != nil {
		return Profile{}, err
	}
	if opts.Channel != ChannelMix {
		provenance.Channel = opts.Channel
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
	tone.MicDistanceM = EstimateMicDistance(spectrum)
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
	if p.Stereo.PartSplitCents.Valid() && p.Stereo.PartSplitCents.Value >= minPartSplitCents {
		uncertain = append(uncertain, "instrument.multi")
	}
	return append(uncertain, p.FX.Unmeasured...)
}

// instrumentPitchHz is the pitch the analysis measured, or zero when it measured
// none, so a reader that needs to know a note's harmonic spacing can ask.
func instrumentPitchHz(p Profile) float64 {
	if !p.Instrument.F0MedianHz.Valid() {
		return 0
	}
	return p.Instrument.F0MedianHz.Value
}
