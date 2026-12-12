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
		"UK 30 OD":    "edge of breakup",
		"J800":        "crunch",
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

// TestTheBassModelsCarryTheBassAmpKind: Mooer's naming cannot be trusted for
// guitar or bass - "59 US BASS" is a Fender '59 Bassman, a guitar amp - so the
// list is explicit, from the hardware each model states. The GE150 family lists
// no bass amplifier at all: its 55 models are 52 guitar channels and three
// acoustic simulations, so a bass tone drafted for one of those units stands a
// guitar amp in and says so.
func TestTheBassModelsCarryTheBassAmpKind(t *testing.T) {
	cases := map[string]bool{
		"AMPOG SVT 4":    true,
		"AMPOG B18 CL":   true,
		"MVRKBASS 500":   true,
		"HNK BASS POWER": true,
		"G-BASE 700+":    true,
		"59 US BASS":     false,
		"Bassman":        false,
		"65 US TW":       false,
		"BASS":           false,
	}
	for amp, want := range cases {
		if got := IsBassAmp(amp); got != want {
			t.Errorf("%s is a bass amp: %v, want %v", amp, got, want)
		}
	}
}

// TestEveryAmpOfATranscribedManualIsDecided: character.go is a transcription of
// the two manuals this package has, so every amp of those models must be decided -
// a bass amp, a gain class, or the unread list. The GE150 family is not a third
// transcription: its manuals print the same 55 names and "based on" text as the
// GE200's, so the GE200 table answers for those names too. The other Mooer models
// carry model names their manuals do not class; those borrow a class where
// another catalog states one.
func TestEveryAmpOfATranscribedManualIsDecided(t *testing.T) {
	for _, name := range []string{"ge200", "ge100pro"} {
		model, ok := ModelByName(name)
		if !ok {
			t.Fatalf("no model %s", name)
		}
		for _, amp := range model.Amps {
			if IsBassAmp(amp.Name) {
				continue
			}
			class, unread := GainClass(amp.Name), UnreadGain(amp.Name)
			if class != "" && unread {
				t.Errorf("%s/%s is both classed %q and listed as unread", name, amp.Name, class)
				continue
			}
			if class == "" && !unread {
				t.Errorf("%s/%s is neither a bass amp, classed, nor on the unread list", name, amp.Name)
			}
		}
	}
}
