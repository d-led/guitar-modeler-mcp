package waza

import "strings"

// ApplySpec writes a resolved spec onto a template patch: the specified blocks
// and knobs are applied, everything else stays off. It is the one place that
// knows how a Spec maps onto the patch's parameter records, shared by the
// write tool and the cross-device encoder.
func ApplySpec(tmpl Patch, spec Spec) Patch {
	name := strings.TrimSpace(spec.Name)
	if name == "" {
		name = "New Patch"
	}
	return tmpl.WriteParams(Params{
		AmpType:          spec.Amp,
		AmpGain:          spec.Gain,
		AmpVolume:        spec.Volume,
		AmpBass:          spec.Bass,
		AmpMiddle:        spec.Middle,
		AmpTreble:        spec.Treble,
		AmpPresence:      spec.Presence,
		BoosterType:      spec.Booster,
		BoosterOn:        spec.BoosterOn,
		BoosterDrive:     spec.BoosterDrive,
		BoosterBottom:    spec.BoosterBottom,
		BoosterTone:      spec.BoosterTone,
		BoosterSolo:      spec.BoosterSolo,
		BoosterSoloLevel: spec.BoosterSoloLevel,
		BoosterLevel:     spec.BoosterLevel,
		BoosterDirectMix: spec.BoosterDirectMix,
		ModType:          spec.Mod,
		ModOn:            spec.ModOn,
		ModParams:        spec.ModParams,
		FXType:           spec.FX,
		FXOn:             spec.FXOn,
		FXParams:         spec.FXParams,
		DelayType:        spec.Delay,
		DelayOn:          spec.DelayOn,
		DelayTime:        spec.DelayTime,
		DelayFeedback:    spec.DelayFeedback,
		DelayHighCut:     spec.DelayHighCut,
		DelayLevel:       spec.DelayLevel,
		DelayDirectMix:   spec.DelayDirectMix,
		ReverbType:       spec.Reverb,
		ReverbOn:         spec.ReverbOn,
		ReverbTime:       spec.ReverbTime,
		ReverbPreDelay:   spec.ReverbPreDelay,
		ReverbLevel:      spec.ReverbLevel,
		ReverbDirectMix:  spec.ReverbDirectMix,
		Position:         spec.Position,
		GuitarPosition:   spec.GuitarPosition,
		Ambience:         spec.Ambience,
		AmbienceLevel:    spec.AmbienceLevel,
		Mode:             spec.Mode,
		NSOn:             spec.NSOn,
		NSThreshold:      spec.NSThreshold,
		NSRelease:        spec.NSRelease,
	}).WithName(name)
}
