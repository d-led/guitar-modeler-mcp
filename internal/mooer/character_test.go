package mooer

import "testing"

// TestEveryGE200AmpIsClassedOrDocumentedAsUnread: a new amp cannot slip into the
// catalog without someone deciding what its gain is or writing down that the
// manual places it nowhere.
func TestEveryGE200AmpIsClassedOrDocumentedAsUnread(t *testing.T) {
	for _, amp := range ge200().Amps {
		class, unread := GainClass(amp.Name), UnreadGain(amp.Name)
		if class != "" && unread {
			t.Errorf("%s is both classed %q and listed as unread", amp.Name, class)
			continue
		}
		if class == "" && !unread {
			t.Errorf("%s has no gain class and is not on the unread list", amp.Name)
		}
	}
}

// TestTheClassesAreTheCatalogsOwnWords: cookbook turns a catalog's gain into a
// recipe tag, and it knows these words only.
func TestTheClassesAreTheCatalogsOwnWords(t *testing.T) {
	known := map[string]bool{"clean": true, "edge of breakup": true, "crunch": true, "high gain": true}
	for amp, class := range ampGainClass {
		if !known[class] {
			t.Errorf("%s is classed %q, which cookbook does not know", amp, class)
		}
	}
}

// TestTheManualsChannelsReadAsTheyAreNamed: Mooer writes the channel into the
// model name, and the manual's starting settings name the single-channel ones.
func TestTheManualsChannelsReadAsTheyAreNamed(t *testing.T) {
	cases := map[string]string{
		"HT CLUB DS":  "high gain",
		"MARK V CL":   "clean",
		"UK30 OD":     "edge of breakup",
		"800":         "crunch",
		"JAZZ 120":    "clean",
		"SLOW 100 DS": "high gain",
		"acoustic 1":  "",
	}
	for amp, want := range cases {
		if got := GainClass(amp); got != want {
			t.Errorf("GainClass(%q) = %q, want %q", amp, got, want)
		}
	}
}

// TestEveryGE100ProAmpIsClassedOrDocumentedAsUnread: the same rule as the GE200's
// catalog, so a model cannot slip in without someone deciding its gain.
func TestEveryGE100ProAmpIsClassedOrDocumentedAsUnread(t *testing.T) {
	for _, name := range ge100ProAmpNames {
		class, unread := GainClass(name), UnreadGain(name)
		if class != "" && unread {
			t.Errorf("%s is both classed %q and listed as unread", name, class)
			continue
		}
		if class == "" && !unread {
			t.Errorf("%s has no gain class and is not on the unread list", name)
		}
	}
}

// TestTheGE100ProsChannelsReadAsTheManualNamesThem: each row of the manual's amp
// table names the channel it models, and the model's own name says which one it
// is - clean, drive, overdrive, crunch, lead or distortion.
func TestTheGE100ProsChannelsReadAsTheManualNamesThem(t *testing.T) {
	cases := map[string]string{
		"US BLUES CL":    "clean",           // clean preamp channel
		"MATCHBOX 30 OD": "edge of breakup", // drive preamp channel
		"CAA OD100 CH2":  "edge of breakup", // overdrive preamp channel
		"CALI BLD CR":    "crunch",          // crunch preamp channel
		"E650 DS":        "high gain",       // lead preamp channel
		"POWER BELL DS":  "high gain",       // distortion preamp channel
		"AMPOG SVT 4":    "",                // a bass preamp, not a guitar stage
		"55 US TD":       "",                // one voice, and the manual says which only by name
		"ACOUSTIC 1":     "",
	}
	for amp, want := range cases {
		if got := GainClass(amp); got != want {
			t.Errorf("%s reads %q, want %q", amp, got, want)
		}
	}
}
