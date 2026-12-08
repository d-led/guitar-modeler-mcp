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
