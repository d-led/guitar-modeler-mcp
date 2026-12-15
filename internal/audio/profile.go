// Package audio turns an isolated guitar or bass recording into a
// device-independent tone profile: the estimated source (instrument, pickup,
// playing technique), the gain stage, the tone balance, the dynamics, the
// time-based effects and the delivery level (LUFS, dBTP), in canonical units
// (Hz, dB, ms, seconds, ratios).
//
// The profile is the left-hand side of a sound recipe. The cookbook maps
// ingredient tags to a device, and the profile supplies those tags from audio
// instead of from a human description, so the same profile can be realised on
// any supported modeler. Nothing here is device-specific.
package audio

import "math"

// Measurement is one estimated quantity in canonical units. Confidence is in
// [0, 1]; a confidence of zero means the quantity was not measured, which is
// different from a measured zero.
type Measurement struct {
	Value      float64 `json:"value"`
	Confidence float64 `json:"confidence"`
}

// Measured builds a measurement from a value and its confidence in [0, 1].
func Measured(value, confidence float64) Measurement {
	// A degenerate division in an estimator must read as "not measured", never
	// as a number: every reader of a profile treats a set confidence as a fact.
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return Measurement{}
	}
	return Measurement{Value: value, Confidence: confidence}
}

// Valid reports whether the quantity was measured.
func (m Measurement) Valid() bool { return m.Confidence > 0 }

// Provenance records how the sample was captured. It is not estimated: two
// profiles are only comparable when the input (DI, close mic, room mic or
// band mix) and the pickup switch match, because the same amp sounds
// different through each.
type Provenance struct {
	Input          InputKind `json:"input"`           // di, amp, mic or mix
	PickupPosition string    `json:"pickup_position"` // what the player used
	// Channel records which channel of the file the analysis read. AnalyzeFile
	// fills it; a profile measured on one side is not comparable to one
	// measured on the downmix or the other side.
	Channel ChannelKind `json:"channel,omitempty"`
	Note    string      `json:"note,omitempty"`
}

// Instrument is the source identity estimated from the sample.
type Instrument struct {
	Class           string      `json:"class"` // "guitar", "bass", "acoustic" or "unknown"
	ClassConfidence float64     `json:"class_confidence"`
	F0MedianHz      Measurement `json:"f0_median_hz"`
	F0MinHz         Measurement `json:"f0_min_hz"`
	F0MaxHz         Measurement `json:"f0_max_hz"`
	TuningCents     Measurement `json:"tuning_cents"`
}

// PickupPosition is the switch position a pickup occupies.
type PickupPosition string

const (
	PositionBridge  PickupPosition = "bridge"
	PositionMiddle  PickupPosition = "middle"
	PositionNeck    PickupPosition = "neck"
	PositionUnknown PickupPosition = "unknown"
)

// PositionFromRatio maps the scale-invariant pickup distance ratio
// rho = d/L (d = bridge-to-pickup distance, L = scale length) to the nearest
// switch position. The comb the pickup imposes has nulls at harmonic
// multiples of 1/rho, so rho is the fingerprint; this function only names it.
//
// Thresholds are the midpoints between the ratios seen on a Strat-style
// guitar (0.062 bridge, 0.147 middle, 0.239 neck) and a long-scale bass
// (0.11 bridge, 0.17 middle, 0.22 neck), so one mapping holds for both.
func PositionFromRatio(rho float64) PickupPosition {
	switch {
	case math.IsNaN(rho) || rho <= 0 || rho >= 0.45:
		// Outside the model: the pickup must sit between the bridge and
		// half the scale for a null to exist above the first harmonic.
		return PositionUnknown
	case rho < 0.13:
		return PositionBridge
	case rho < 0.20:
		return PositionMiddle
	default:
		return PositionNeck
	}
}

// Pickup is what the sample says about the instrument's pickups.
type Pickup struct {
	Ratio       Measurement    `json:"ratio"`    // rho = d/L
	Position    PickupPosition `json:"position"` // estimated from Ratio
	ResonanceHz Measurement    `json:"resonance_hz"`
	ResonanceQ  Measurement    `json:"resonance_q"`
	HumDB       Measurement    `json:"hum_db"` // 50/60 Hz hum relative to the signal
}

// Gain is the nonlinear character of the chain, from the harmonic structure
// of the notes rather than from their level.
type Gain struct {
	HarmonicRichnessDB Measurement `json:"harmonic_richness_db"`
	// CrestFactorDB is how far the peaks stand above the RMS, which is what
	// distortion lifts: a clean pick has a tall crest, a saturated one sits near
	// a sine's 3 dB.
	CrestFactorDB      Measurement `json:"crest_factor_db"`
	HarmonicSlopeDBOct Measurement `json:"harmonic_slope_db_oct"`
	OddEvenDB          Measurement `json:"odd_even_db"`
	SpectralFlatness   Measurement `json:"spectral_flatness"`
}

// OctaveBandCentersHz are the centres of Tone.OctaveBandsDB, in order.
var OctaveBandCentersHz = []float64{63, 125, 250, 500, 1000, 2000, 4000, 8000}

// Tone is the frequency balance and the speaker/microphone signature.
type Tone struct {
	OctaveBandsDB    [8]Measurement `json:"octave_bands_db"`
	PeakHz           Measurement    `json:"peak_hz"`
	PeakQ            Measurement    `json:"peak_q"`
	PeakDB           Measurement    `json:"peak_db"`
	CabLowCutHz      Measurement    `json:"cab_low_cut_hz"`
	CabHighRolloffHz Measurement    `json:"cab_high_rolloff_hz"`
	MicDistanceM     Measurement    `json:"mic_distance_m"`
	// UsableBandwidthHz is how far the recording itself extends. A capture
	// capped by a lossy codec stops early, and the bands above the cap hold no
	// information about the source.
	UsableBandwidthHz Measurement `json:"usable_bandwidth_hz"`
}

// Dynamics is the amplitude envelope and the compression the chain applies.
type Dynamics struct {
	AttackMS        Measurement `json:"attack_ms"`
	DecayDBPerS     Measurement `json:"decay_db_s"` // level loss over the first 10 dB of the fall
	LoudnessRangeDB Measurement `json:"loudness_range_db"`
	SustainRatio    Measurement `json:"sustain_ratio"`
}

// Stereo is how the two channels relate. A mono source leaves every field
// empty.
type Stereo struct {
	Correlation Measurement `json:"correlation"`   // 1 mono, 0 uncorrelated, -1 out of phase
	WidthDB     Measurement `json:"width_db"`      // broadband side-to-mid power ratio
	LowWidthDB  Measurement `json:"low_width_db"`  // below 250 Hz
	MidWidthDB  Measurement `json:"mid_width_db"`  // 250 Hz to 2 kHz
	HighWidthDB Measurement `json:"high_width_db"` // above 2 kHz
	// PartSplitCents is how far the two channels' median pitches are apart: a
	// wide value means the sides carry different lines, not one part through a
	// stereo effect.
	PartSplitCents Measurement `json:"part_split_cents"`
	// Windows walks Correlation across the take a second at a time. One number
	// for the whole file cannot tell a mono chord from the wide tail behind it.
	Windows []WindowCorrelation `json:"windows,omitempty"`
}

// WindowCorrelation is the channels' correlation over one second of the take.
type WindowCorrelation struct {
	AtSeconds   float64     `json:"at_s"`
	Correlation Measurement `json:"correlation"`
}

// FX is the time-based and modulation content of the sample.
type FX struct {
	DelayMS     Measurement `json:"delay_ms"`
	FeedbackDB  Measurement `json:"feedback_db"`   // repeat-to-repeat level drop
	WetMixDB    Measurement `json:"wet_mix_db"`    // first repeat relative to the dry note
	ReverbRT60S Measurement `json:"reverb_rt60_s"` // time to fall 60 dB
	// ReverbMethod says which measurement produced the room time: "tail" when a
	// note-off left one to fit, "gap bed" when the room was read from the level
	// between notes because the playing never stopped.
	ReverbMethod string      `json:"reverb_method,omitempty"`
	DampingRatio Measurement `json:"reverb_damping"` // high-band RT60 over low-band RT60
	DRRDB        Measurement `json:"drr_db"`
	GapLevelDB   Measurement `json:"gap_level_db"` // gaps below the notes; the room standing in them
	// TailDecayDBPerS is the fall after a stop, in dB per second. It is reported
	// even when the RT60 fit refuses the tail: a room longer than the take, or
	// one that wobbles too much to extrapolate sixty decibels from, still fell
	// at this rate.
	TailDecayDBPerS Measurement `json:"tail_decay_db_s"`
	// TailPartials are the strongest frequencies the tail still sounds, loudest
	// first and relative to the loudest. A room behind a chord reads back as
	// that chord's own partials, damped in the highs; a hum or a howl reads as
	// one frequency that was not in the note.
	TailPartials  []TailPartial `json:"tail_partials,omitempty"`
	TremoloRateHz Measurement   `json:"tremolo_rate_hz"`
	TremoloDepth  Measurement   `json:"tremolo_depth"`
	// Unmeasured names the effect entries this recording could not support,
	// e.g. "fx.delay_ms" under a wall of notes. An unmeasured effect is not an
	// absent one, and a caller must not read the two alike.
	Unmeasured []string `json:"unmeasured,omitempty"`
}

// TailPartial is one frequency the tail still sounds, in Hz, with its level in
// dB relative to the tail's loudest partial.
type TailPartial struct {
	Hz float64 `json:"hz"`
	DB float64 `json:"db"`
}

// Profile is one sample's tone, in canonical units.
type Profile struct {
	Provenance Provenance `json:"provenance"`
	Instrument Instrument `json:"instrument"`
	Pickup     Pickup     `json:"pickup"`
	Gain       Gain       `json:"gain"`
	Tone       Tone       `json:"tone"`
	Dynamics   Dynamics   `json:"dynamics"`
	Loudness   Loudness   `json:"loudness"`
	Stereo     Stereo     `json:"stereo"`
	FX         FX         `json:"fx"`
	// Uncertain names the entries a caller should confirm with the player
	// instead of trusting, e.g. the pickup position on a low-confidence fit.
	Uncertain []string `json:"uncertain,omitempty"`
}

// feature is one entry of the profile's fixed-order feature vector. The
// accessor returns the whole measurement, so value and confidence always come
// from the same field and the two views cannot drift apart. Tolerance is how
// far apart two measurements of this quantity may sit and still count as the
// same take: the repeatability of the estimator, not a threshold of hearing.
type feature struct {
	name      string
	tolerance float64
	get       func(Profile) Measurement
}

// measurementValue is the vector view of a measurement: absent is NaN, so a
// learner can impute it instead of reading a fake zero.
func measurementValue(m Measurement) float64 {
	if !m.Valid() {
		return math.NaN()
	}
	return m.Value
}

// features is the single source of truth for FeatureNames, Vector,
// Confidences and Compare.
var features = []feature{
	{"instrument.f0_median_hz", 5, func(p Profile) Measurement { return p.Instrument.F0MedianHz }},
	{"instrument.f0_min_hz", 5, func(p Profile) Measurement { return p.Instrument.F0MinHz }},
	{"instrument.f0_max_hz", 5, func(p Profile) Measurement { return p.Instrument.F0MaxHz }},
	{"instrument.tuning_cents", 5, func(p Profile) Measurement { return p.Instrument.TuningCents }},

	{"pickup.ratio", 0.005, func(p Profile) Measurement { return p.Pickup.Ratio }},
	{"pickup.resonance_hz", 50, func(p Profile) Measurement { return p.Pickup.ResonanceHz }},
	{"pickup.resonance_q", 0.3, func(p Profile) Measurement { return p.Pickup.ResonanceQ }},
	{"pickup.hum_db", 3, func(p Profile) Measurement { return p.Pickup.HumDB }},

	{"gain.harmonic_richness_db", 0.5, func(p Profile) Measurement { return p.Gain.HarmonicRichnessDB }},
	{"gain.harmonic_slope_db_oct", 0.5, func(p Profile) Measurement { return p.Gain.HarmonicSlopeDBOct }},
	{"gain.odd_even_db", 0.5, func(p Profile) Measurement { return p.Gain.OddEvenDB }},
	{"gain.crest_factor_db", 1, func(p Profile) Measurement { return p.Gain.CrestFactorDB }},
	{"gain.spectral_flatness", 0.0005, func(p Profile) Measurement { return p.Gain.SpectralFlatness }},

	{"tone.octave_band_63_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[0] }},
	{"tone.octave_band_125_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[1] }},
	{"tone.octave_band_250_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[2] }},
	{"tone.octave_band_500_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[3] }},
	{"tone.octave_band_1k_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[4] }},
	{"tone.octave_band_2k_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[5] }},
	{"tone.octave_band_4k_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[6] }},
	{"tone.octave_band_8k_hz_db", 0.5, func(p Profile) Measurement { return p.Tone.OctaveBandsDB[7] }},
	{"tone.peak_hz", 20, func(p Profile) Measurement { return p.Tone.PeakHz }},
	{"tone.peak_q", 0.5, func(p Profile) Measurement { return p.Tone.PeakQ }},
	{"tone.peak_db", 0.5, func(p Profile) Measurement { return p.Tone.PeakDB }},
	{"tone.cab_low_cut_hz", 10, func(p Profile) Measurement { return p.Tone.CabLowCutHz }},
	{"tone.cab_high_rolloff_hz", 100, func(p Profile) Measurement { return p.Tone.CabHighRolloffHz }},
	{"tone.mic_distance_m", 0.01, func(p Profile) Measurement { return p.Tone.MicDistanceM }},
	{"tone.usable_bandwidth_hz", 500, func(p Profile) Measurement { return p.Tone.UsableBandwidthHz }},

	{"dynamics.attack_ms", 3, func(p Profile) Measurement { return p.Dynamics.AttackMS }},
	{"dynamics.decay_db_s", 5, func(p Profile) Measurement { return p.Dynamics.DecayDBPerS }},
	{"dynamics.loudness_range_db", 0.5, func(p Profile) Measurement { return p.Dynamics.LoudnessRangeDB }},
	{"dynamics.sustain_ratio", 0.03, func(p Profile) Measurement { return p.Dynamics.SustainRatio }},

	{"loudness.integrated_lufs", 0, func(p Profile) Measurement { return p.Loudness.IntegratedLUFS }},
	{"loudness.true_peak_dbtp", 0, func(p Profile) Measurement { return p.Loudness.TruePeakDBTP }},
	{"loudness.short_term_max_lufs", 0, func(p Profile) Measurement { return p.Loudness.ShortTermMaxLUFS }},
	{"loudness.range_lu", 0, func(p Profile) Measurement { return p.Loudness.RangeLU }},

	{"stereo.correlation", 0.02, func(p Profile) Measurement { return p.Stereo.Correlation }},
	{"stereo.width_db", 0.5, func(p Profile) Measurement { return p.Stereo.WidthDB }},
	{"stereo.low_width_db", 0.5, func(p Profile) Measurement { return p.Stereo.LowWidthDB }},
	{"stereo.mid_width_db", 0.5, func(p Profile) Measurement { return p.Stereo.MidWidthDB }},
	{"stereo.high_width_db", 0.5, func(p Profile) Measurement { return p.Stereo.HighWidthDB }},
	{"stereo.part_split_cents", 10, func(p Profile) Measurement { return p.Stereo.PartSplitCents }},

	{"fx.delay_ms", 5, func(p Profile) Measurement { return p.FX.DelayMS }},
	{"fx.feedback_db", 0.5, func(p Profile) Measurement { return p.FX.FeedbackDB }},
	{"fx.wet_mix_db", 0.5, func(p Profile) Measurement { return p.FX.WetMixDB }},
	{"fx.reverb_rt60_s", 0.05, func(p Profile) Measurement { return p.FX.ReverbRT60S }},
	{"fx.reverb_damping", 0.1, func(p Profile) Measurement { return p.FX.DampingRatio }},
	{"fx.drr_db", 0.5, func(p Profile) Measurement { return p.FX.DRRDB }},
	{"fx.gap_level_db", 1, func(p Profile) Measurement { return p.FX.GapLevelDB }},
	{"fx.tail_decay_db_s", 1, func(p Profile) Measurement { return p.FX.TailDecayDBPerS }},
	{"fx.tremolo_rate_hz", 0.2, func(p Profile) Measurement { return p.FX.TremoloRateHz }},
	{"fx.tremolo_depth", 0.03, func(p Profile) Measurement { return p.FX.TremoloDepth }},
}

// FeatureNames returns the vector entry names in Vector order.
func FeatureNames() []string {
	names := make([]string, len(features))
	for i, f := range features {
		names[i] = f.name
	}
	return names
}

// Vector returns the profile as a fixed-order feature vector. Unmeasured
// entries are NaN so a learner can impute them instead of reading a zero.
func (p Profile) Vector() []float64 {
	v := make([]float64, len(features))
	for i, f := range features {
		v[i] = measurementValue(f.get(p))
	}
	return v
}

// Confidences returns the confidence of every Vector entry, in the same order.
func (p Profile) Confidences() []float64 {
	c := make([]float64, len(features))
	for i, f := range features {
		c[i] = f.get(p).Confidence
	}
	return c
}

// Missing returns the names of the entries that were not measured.
func (p Profile) Missing() []string {
	var names []string
	for _, f := range features {
		if !f.get(p).Valid() {
			names = append(names, f.name)
		}
	}
	return names
}

// LowConfidence returns the names of the measured entries whose confidence is
// below threshold.
func (p Profile) LowConfidence(threshold float64) []string {
	var names []string
	for _, f := range features {
		if c := f.get(p).Confidence; c > 0 && c < threshold {
			names = append(names, f.name)
		}
	}
	return names
}
