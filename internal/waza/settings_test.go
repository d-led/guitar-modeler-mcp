package waza

import "testing"

// The card lists the rig-level settings in the order the device's own menu
// runs, and only the ones that carry a value: an unset setting is absent, not
// printed blank.
func TestSettingsRowsListTheDialledSettingsInDisplayOrder(t *testing.T) {
	on := true
	rows := settingsRows(Spec{
		CabResonance:   "VINTAGE",
		Ambience:       "STAGE",
		Position:       "SURROUND",
		Mode:           "REVERB",
		NSOn:           &on,
		NSThreshold:    40,
		NSRelease:      30,
		GuitarPosition: 60,
		AmbienceLevel:  45,
	})

	want := []settingRow{
		{"CABINET RESONANCE", "VINTAGE"},
		{"AMBIENCE", "STAGE"},
		{"POSITION", "SURROUND"},
		{"MODE", "REVERB"},
		{"NOISE SUPPRESSOR", "ON"},
		{"NS THRESHOLD", "40"},
		{"NS RELEASE", "30"},
		{"GUITAR POSITION", "60"},
		{"AMBIENCE LEVEL", "45"},
	}
	assertRows(t, rows, want)
}

// Only the settings a caller dialled in reach the card, so a reader is never
// sent looking for a control the tone does not use.
func TestSettingsRowsOmitWhatWasNotDialledIn(t *testing.T) {
	off := false
	rows := settingsRows(Spec{CabResonance: "MODERN", NSOn: &off})

	assertRows(t, rows, []settingRow{
		{"CABINET RESONANCE", "MODERN"},
		{"NOISE SUPPRESSOR", "OFF"},
	})
}

func assertRows(t *testing.T, got, want []settingRow) {
	t.Helper()
	wantEq(t, "row count", len(got), len(want))
	for i := range want {
		wantEq(t, "row "+want[i].Name, got[i], want[i])
	}
}
