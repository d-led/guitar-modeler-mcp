// Package voicing turns a tone profile into the knob settings a device needs,
// with the measurement behind each one.
//
// The anchors are piecewise linear and were fitted against profiles we
// measured, not against taste. They are deliberately coarse: a device's knob is
// not linear in dB, and claiming a precise mapping would be inventing
// resolution the measurement does not have.
package voicing

import (
	"fmt"
	"math"
	"sort"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// Knob is one device-neutral setting: the value on the common 0-100 scale and
// the measurement that produced it.
type Knob struct {
	Value  int    `json:"value"`
	Reason string `json:"reason"`
}

// Suggestion is what a profile implies for a device's front panel.
type Suggestion struct {
	Knobs   map[string]Knob `json:"knobs"`
	Caveats []string        `json:"caveats,omitempty"`
	Devices []DeviceView    `json:"devices"`
}

// DeviceView is one device's panel, filled in as far as its controls allow.
type DeviceView struct {
	Device  string         `json:"device"`
	Display string         `json:"display"`
	Knobs   map[string]int `json:"knobs"`
	Dropped []string       `json:"dropped,omitempty"`
	Notes   []string       `json:"notes,omitempty"`
}

// anchor is one point of a piecewise-linear mapping.
type anchor struct {
	at    float64
	value float64
}

// The anchors. Each was checked against a measured tone: a high-gain reference
// (richness 19.3 dB), a clean country lick (8.3 dB), a single clean note
// (-11.9 dB) and a compressed lesson solo (4.9 dB). A gain knob is not linear
// in harmonic richness, so the curve is steeper at the bottom than the top.
var (
	gainAnchors     = []anchor{{-12, 25}, {0, 42}, {5, 55}, {10, 68}, {19, 85}}
	bassAnchors     = []anchor{{0, 60}, {10, 45}, {20, 35}, {30, 25}}
	midAnchors      = []anchor{{0, 60}, {6, 52}, {12, 45}}
	trebleAnchors   = []anchor{{0, 60}, {10, 52}, {20, 44}}
	presenceAnchors = []anchor{{0, 60}, {5, 50}, {10, 42}}
)

// minSymmetricClipDB is the odd-over-even balance at which the signal is
// symmetrically clipped, i.e. driven. Richness alone under-reads on a
// compressed recording, but the odd/even balance survives the compression.
const minSymmetricClipDB = 6.0

// Suggest reads the profile and returns the knobs it implies.
func Suggest(p audio.Profile) Suggestion {
	s := Suggestion{Knobs: map[string]Knob{}}
	_, deficits, bandsOK := bandDeficits(p)
	if bandsOK {
		s.add("bass", interpolate(bassAnchors, deficits[band63]), deficitReason(deficits[band63], "63 Hz"))
		s.add("mid", interpolate(midAnchors, deficits[band500]), deficitReason(deficits[band500], "500 Hz"))
		s.add("treble", interpolate(trebleAnchors, deficits[band8000]), deficitReason(deficits[band8000], "8 kHz"))
		s.add("presence", interpolate(presenceAnchors, (deficits[band2000]+deficits[band4000])/2),
			fmt.Sprintf("2 kHz and 4 kHz sit %.1f dB below the strongest band", (deficits[band2000]+deficits[band4000])/2))
		s.addMidFrequency(p)
	}
	s.addGain(p)
	s.Caveats = append(s.Caveats, gainCaveats(p)...)
	s.Devices = devices(s.Knobs)
	return s
}

// add records one knob.
func (s *Suggestion) add(name string, value int, reason string) {
	s.Knobs[name] = Knob{Value: value, Reason: reason}
}

// addGain maps the drive. Harmonic richness sets the value; an odd-dominant
// harmonic series is the signature of symmetric clipping, so it raises the
// floor rather than the value.
func (s *Suggestion) addGain(p audio.Profile) {
	richness := p.Gain.HarmonicRichnessDB
	oddEven := p.Gain.OddEvenDB
	switch {
	case !richness.Valid() && !oddEven.Valid():
		return
	case !richness.Valid():
		s.add("gain", 55, fmt.Sprintf("odd-over-even %+.1f dB: the signal is clipped symmetrically, but the harmonic envelope was not measurable", oddEven.Value))
		return
	}
	gain := interpolate(gainAnchors, richness.Value)
	reason := fmt.Sprintf("harmonic richness %.1f dB", richness.Value)
	if oddEven.Valid() && oddEven.Value >= minSymmetricClipDB {
		gain = maxInt(gain, 55)
		reason += fmt.Sprintf(", odd-over-even %+.1f dB (driven)", oddEven.Value)
	}
	s.add("gain", gain, reason)
}

// midFrequencyMarginDB is how far the strongest band must stand above the next
// one before the mid control is placed on it. The octave bands of a dense part
// sit within a decibel of each other, and a pick decided by 0.2 dB names a
// frequency the next measurement moves an octave: measured on one track, the
// downmix put the mid at 250 Hz and a stem of the same 30 s at 2000 Hz.
const midFrequencyMarginDB = 1.5

// addMidFrequency places the mid control on the strongest band in the guitar's
// range, so a device with a sweepable mid sits where the energy is. A pool of
// near-ties is left to the player rather than guessed.
func (s *Suggestion) addMidFrequency(p audio.Profile) {
	centre, margin, ok := leadingMidBand(p, band250, band2000)
	if !ok || margin < midFrequencyMarginDB {
		return
	}
	s.add("mid_hz", int(centre), fmt.Sprintf(
		"%.0f Hz stands %.1f dB above the next band between 250 Hz and 2 kHz", centre, margin))
}

// captureName names the capture in a sentence. A caller that did not say what it
// recorded gets a sentence that says so, rather than a hole where the word goes.
func captureName(kind audio.InputKind) string {
	if kind == "" {
		return "an unstated capture"
	}
	return string(kind)
}

// gainCaveats names the ways a measured gain can be wrong.
func gainCaveats(p audio.Profile) []string {
	var caveats []string
	if p.Provenance.Input != audio.InputDI {
		caveats = append(caveats, fmt.Sprintf(
			"captured as %s, not as a DI: harmonic richness under-reads on a compressed mix, so gain is a floor — raise it by ear if the tone is thin", captureName(p.Provenance.Input)))
	}
	if rolloff := p.Tone.CabHighRolloffHz; rolloff.Valid() && rolloff.Value < 7000 {
		caveats = append(caveats, fmt.Sprintf(
			"the recording's top is already %.0f Hz down 6 dB: treble above this fights the cabinet", rolloff.Value))
	}
	caveats = append(caveats, "master is a level, not a tone, so no measurement sets it")
	return caveats
}

// interpolate maps x along the anchors, clamped at both ends.
func interpolate(anchors []anchor, x float64) int {
	if len(anchors) == 0 {
		return 0
	}
	if x <= anchors[0].at {
		return int(anchors[0].value)
	}
	for i := 1; i < len(anchors); i++ {
		if x > anchors[i].at {
			continue
		}
		span := anchors[i].at - anchors[i-1].at
		fraction := (x - anchors[i-1].at) / span
		return int(anchors[i-1].value + fraction*(anchors[i].value-anchors[i-1].value))
	}
	return int(anchors[len(anchors)-1].value)
}

// Octave band indices of OctaveBandCentersHz.
const (
	band63 = iota
	band125
	band250
	band500
	band1000
	band2000
	band4000
	band8000
)

// bandDeficits returns the strongest band and how far each band sits below it,
// which is the profile's shape with its absolute level divided out.
func bandDeficits(p audio.Profile) (float64, [8]float64, bool) {
	var deficits [8]float64
	strongest := -1000.0
	for _, band := range p.Tone.OctaveBandsDB {
		if !band.Valid() {
			return 0, deficits, false
		}
		strongest = maxFloat(strongest, band.Value)
	}
	for i, band := range p.Tone.OctaveBandsDB {
		deficits[i] = strongest - band.Value
	}
	return strongest, deficits, true
}

// leadingMidBand is the strongest band between two indices and how far it
// stands above the next one, which is what makes the pick worth reporting.
func leadingMidBand(p audio.Profile, low, high int) (centre, margin float64, ok bool) {
	best, runnerUp := math.Inf(-1), math.Inf(-1)
	for i := low; i <= high; i++ {
		band := p.Tone.OctaveBandsDB[i]
		if !band.Valid() {
			continue
		}
		switch {
		case band.Value > best:
			runnerUp, best = best, band.Value
			centre = audio.OctaveBandCentersHz[i]
		case band.Value > runnerUp:
			runnerUp = band.Value
		}
	}
	if math.IsInf(best, -1) || math.IsInf(runnerUp, -1) {
		return 0, 0, false
	}
	return centre, best - runnerUp, true
}

// deficitReason names a band's shortfall in the same words as the knob.
func deficitReason(deficit float64, band string) string {
	return fmt.Sprintf("%s sits %.1f dB below the strongest band", band, deficit)
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// capabilities is the panel of every device whose knobs we have checked
// against its catalog. A device absent here has no verified row, which is
// different from having no knobs.
func capabilities() []struct {
	device, display string
	knobs           []string
	notes           []string
} {
	return []struct {
		device, display string
		knobs           []string
		notes           []string
	}{
		{
			device: "gigboard", display: "HeadRush Gigboard",
			knobs: []string{"gain", "bass", "mid", "mid_hz", "treble", "presence"},
			notes: []string{"the amp block carries both GainA and GainB", "MidFreq is in Hz, so the mid control sits on the measured band"},
		},
		{
			device: "thr", display: "Yamaha THR-II",
			knobs: []string{"gain", "bass", "mid", "treble"},
			notes: []string{"no presence and no mid-frequency control", "the .thrl6p carries no output level: loudness is Drive, Master and the app compressor's Level"},
		},
		{
			device: "ge150", display: "Mooer GE150",
			knobs: []string{"gain", "bass", "mid", "treble", "presence"},
			notes: []string{
				"no mid-frequency control", "preset names are capped at 14 characters",
				"the GE150 Pro, the GE200 and the GE100 Pro store the same amp module, so this row describes them too",
			},
		},
		{
			device: "gp200", display: "Valeton GP-200",
			knobs: []string{"gain", "bass", "mid", "treble", "presence"},
			notes: []string{"61 amp models carry Middle and 46 carry Presence; the rest have only bass and treble", "Volume is the amp's output, so it is not a tone knob", "the GP-200 LT carries the same amp models, so this row describes it too"},
		},
		{
			device: "wazaair", display: "BOSS Waza Air",
			knobs: []string{"gain", "bass", "mid", "treble", "presence"},
			notes: []string{"Volume is the amp's output, so it is not a tone knob", "the Air models no cabinet, so a speaker cannot be set"},
		},
	}
}

// devices fills each verified panel with the knobs it has, and names the ones
// the device cannot take.
func devices(knobs map[string]Knob) []DeviceView {
	caps := capabilities()
	views := make([]DeviceView, 0, len(caps))
	names := make([]string, 0, len(knobs))
	for name := range knobs {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, c := range caps {
		view := DeviceView{Device: c.device, Display: c.display, Knobs: map[string]int{}, Notes: c.notes}
		has := map[string]bool{}
		for _, knob := range c.knobs {
			has[knob] = true
			if value, ok := knobs[knob]; ok {
				view.Knobs[knob] = value.Value
			}
		}
		for _, name := range names {
			if !has[name] {
				view.Dropped = append(view.Dropped, name)
			}
		}
		views = append(views, view)
	}
	return views
}
