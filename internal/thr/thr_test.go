package thr

import (
	"strings"
	"testing"
)

func TestDefaultDeviceShape(t *testing.T) {
	d := Default()
	wantEq(t, "name", d.Name, "thr")
	wantEq(t, "display", d.Display, "Yamaha THR-II")
	wantEq(t, "file exchange", d.FileExchange, true)
	wantEq(t, "file ext", d.FileExt, ".thrl6p")
	wantEq(t, "amp types", len(d.AmpTypes), 8)
	wantEq(t, "amp modes", len(d.AmpModes), 3)
	// 8 types × 3 modes = 24 cells, including three FLAT positions.
	wantEq(t, "amps", len(d.Amps), 24)
	wantEq(t, "modulation", len(d.Modulation), 4)
	wantEq(t, "echo", len(d.Echo), 2)
	wantEq(t, "reverb", len(d.Reverb), 4)
	wantEq(t, "cabs", len(d.Cabs), 16)
}

func wantEq[T comparable](t *testing.T, name string, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %v, want %v", name, got, want)
	}
}

// Every selector's display list must agree with its file encoding. An amp or
// effect whose name has no @asset would silently fall back to a default in
// marshalThrl6pTone, so a valid name would load the wrong model without any
// error. The cab list has its own order test (TestCabDisplayOrderMatchesSpkSimTypeIndex).
func TestCatalogAgreesWithFileEncoding(t *testing.T) {
	d := Default()
	if len(d.Amps) != len(ampAsset) {
		t.Fatalf("amp cells %d != ampAsset %d", len(d.Amps), len(ampAsset))
	}
	for _, a := range d.Amps {
		if _, ok := ampAsset[a.Name]; !ok {
			t.Fatalf("amp %q has no @asset key", a.Name)
		}
	}
	checks := []struct {
		items []Item
		asset map[string]string
		label string
	}{
		{d.Modulation, modAsset, "mod"},
		{d.Echo, echoAsset, "echo"},
		{d.Reverb, reverbAsset, "reverb"},
	}
	for _, c := range checks {
		if len(c.items) != len(c.asset) {
			t.Fatalf("%s items %d != asset map %d", c.label, len(c.items), len(c.asset))
		}
		for _, it := range c.items {
			if _, ok := c.asset[it.Name]; !ok {
				t.Fatalf("%s %q has no @asset key", c.label, it.Name)
			}
		}
	}
}

func TestResolveAmpByNameTypeAndInspiredBy(t *testing.T) {
	d := Default()

	s, err := d.Resolve(Spec{Amp: "CLEAN CLASSIC"})
	if err != nil || s.Amp != "CLEAN CLASSIC" {
		t.Fatalf("Resolve(CLEAN CLASSIC) = %q, %v", s.Amp, err)
	}

	s, err = d.Resolve(Spec{Amp: "clean"})
	if err != nil || s.Amp != "CLEAN CLASSIC" {
		t.Fatalf("Resolve(clean) = %q, %v; want CLEAN CLASSIC", s.Amp, err)
	}

	s, err = d.Resolve(Spec{Amp: "Twin Reverb"})
	if err != nil || s.Amp != "CLEAN CLASSIC" {
		t.Fatalf("Resolve(Twin Reverb) = %q, %v; want CLEAN CLASSIC", s.Amp, err)
	}

	// FLAT is a full selector group with three variants now.
	s, err = d.Resolve(Spec{Amp: "FLAT MODERN"})
	if err != nil || s.Amp != "FLAT MODERN" {
		t.Fatalf("Resolve(FLAT MODERN) = %q, %v", s.Amp, err)
	}
}

func TestResolveEffects(t *testing.T) {
	d := Default()
	s, err := d.Resolve(Spec{
		Amp:        "BROWN",
		Cab:        "brown 4x12",
		Mod:        "CHORUS",
		Echo:       "tape",
		Reverb:     "spring",
		Compressor: true,
		NoiseGate:  true,
	})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if s.Amp != "LEAD MODERN" {
		t.Fatalf("amp = %q, want LEAD MODERN (BROWN → EVH 5150-III)", s.Amp)
	}
	if s.Cab != "Brown 4x12" {
		t.Fatalf("cab = %q, want Brown 4x12", s.Cab)
	}
	if s.Mod != "CHORUS" || s.Echo != "Tape" || s.Reverb != "Spring" {
		t.Fatalf("mod/echo/reverb = %q/%q/%q", s.Mod, s.Echo, s.Reverb)
	}
	if !s.Compressor || !s.NoiseGate {
		t.Fatal("compressor/noise gate should be on")
	}
}

func TestResolveCabRequiresThrII(t *testing.T) {
	if _, err := Default().Resolve(Spec{Amp: "CLEAN", Cab: "Not a cab"}); err == nil {
		t.Fatal("expected an error for an unknown cabinet")
	}
	legacy, _ := ModelByName("thr10")
	if _, err := legacy.Resolve(Spec{Amp: "Lead", Cab: "Brown 4x12"}); err == nil {
		t.Fatal("legacy THR10 should reject a cabinet")
	}
}

func TestResolveRequiresAmp(t *testing.T) {
	if _, err := Default().Resolve(Spec{Name: "No Amp"}); err == nil {
		t.Fatal("expected an error when no amp is given")
	}
	if _, err := Default().Resolve(Spec{Amp: "not an amp"}); err == nil {
		t.Fatal("expected an error for an unknown amp")
	}
}

func TestSetupCardHTML(t *testing.T) {
	d := Default()
	spec := NewSpec()
	spec.Name = "THR Clean"
	spec.Amp = "Twin Reverb"
	spec.Cab = "California 1x12"
	spec.Mod = "CHORUS"
	spec.Echo = "Tape"
	spec.Reverb = "Hall"
	spec.AmpParams = AmpParams{Gain: 42, Master: 68, Bass: 50, Mid: 45, Treble: 60}
	spec.EchoParams.Time = 380
	spec.EchoParams.Feedback = 32
	spec.EchoParams.Mix = 24
	spec.ReverbParams.Decay = 55
	spec.ReverbParams.Tone = 50
	spec.Levels = Levels{Guitar: 80, Audio: 75}
	s, err := d.Resolve(spec)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	html := d.SetupCardHTML(s)
	for _, want := range []string{
		"THR Clean", "Yamaha THR-II", "CLEAN CLASSIC", "Fender Twin Reverb",
		"California 1x12", "CHORUS", "Tape", "Hall",
		"Gain: 42", "Master: 68", "Bass: 50", "Mid: 45", "Treble: 60",
		"Time (ms): 380", "Feedback: 32", "Mix: 24",
		"Decay: 55", "Tone: 50",
		"Guitar: 80", "Audio: 75",
		"OFF",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("setup card missing %q", want)
		}
	}
	// The unset echo bass/treble and reverb mix must not leak zeros onto the card.
	for _, absent := range []string{"Bass: 0", "Treble: 0", "Mix: 0"} {
		if strings.Contains(html, absent) {
			t.Fatalf("setup card should not contain %q", absent)
		}
	}
}

// cardFor renders the card for a spec as given: a test that pins a module's
// knobs must not depend on Resolve choosing a model for it.
func cardFor(spec Spec) string {
	if spec.Amp == "" {
		spec.Amp = "CLEAN CLASSIC"
	}
	return Default().SetupCardHTML(spec)
}

// The spring reverb has one length knob (the app calls it Reverb), Tone and
// Mix. THR Remote shows no Level and no Pre-Delay on it, and the .thrl6p has no
// field for either, so the card must not ask for one.
func TestSetupCardGivesSpringItsThreeKnobs(t *testing.T) {
	card := cardFor(Spec{Reverb: "Spring", ReverbParams: ReverbParams{Decay: 30, Tone: 55, Mix: 20}})
	for _, want := range []string{"Reverb: 30", "Tone: 55", "Mix: 20"} {
		if !strings.Contains(card, want) {
			t.Fatalf("spring card missing %q:\n%s", want, card)
		}
	}
	for _, absent := range []string{"Pre-Delay", "Level", "Decay"} {
		if strings.Contains(card, absent) {
			t.Fatalf("the spring reverb has no %s knob, the card should not show one:\n%s", absent, card)
		}
	}
}

// Hall, plate and room carry Decay and a Pre-Delay in milliseconds, and still
// no Level.
func TestSetupCardGivesHallItsFourKnobs(t *testing.T) {
	card := cardFor(Spec{Reverb: "Hall", ReverbParams: ReverbParams{Decay: 45, PreDelay: 20, Tone: 50, Mix: 35}})
	for _, want := range []string{"Decay: 45", "Pre-Delay (ms): 20", "Tone: 50", "Mix: 35"} {
		if !strings.Contains(card, want) {
			t.Fatalf("hall card missing %q:\n%s", want, card)
		}
	}
	if strings.Contains(card, "Level") {
		t.Fatalf("no THR reverb has a Level knob:\n%s", card)
	}
}

// The EFFECT knob's models do not share a knob set: a flanger has a depth, a
// phaser has a feedback, and neither has the chorus's Pre-Delay.
func TestSetupCardGivesEachEffectModelItsOwnKnobs(t *testing.T) {
	flanger := cardFor(Spec{Mod: "FLANGER", ModParams: ModParams{Speed: 40, Depth: 60, Mix: 30}})
	for _, want := range []string{"Speed: 40", "Depth: 60", "Mix: 30"} {
		if !strings.Contains(flanger, want) {
			t.Fatalf("flanger card missing %q:\n%s", want, flanger)
		}
	}
	for _, absent := range []string{"Feedback", "Pre-Delay"} {
		if strings.Contains(flanger, absent) {
			t.Fatalf("a flanger has no %s knob:\n%s", absent, flanger)
		}
	}

	phaser := cardFor(Spec{Mod: "PHASER", ModParams: ModParams{Speed: 40, Feedback: 60, Mix: 30}})
	if strings.Contains(phaser, "Depth") {
		t.Fatalf("a phaser has no Depth knob:\n%s", phaser)
	}
	for _, want := range []string{"Speed: 40", "Feedback: 60", "Mix: 30"} {
		if !strings.Contains(phaser, want) {
			t.Fatalf("phaser card missing %q:\n%s", want, phaser)
		}
	}
}

// A module that is switched off has no dial-in values: the card must not ask
// for the five noon positions of a bypassed echo.
func TestSetupCardOmitsTheKnobsOfABypassedModule(t *testing.T) {
	card := cardFor(Spec{})
	for _, absent := range []string{"Time (ms)", "Feedback", "Speed", "Pre-Delay", "Decay"} {
		if strings.Contains(card, absent) {
			t.Fatalf("a bypassed module asked for %q:\n%s", absent, card)
		}
	}
	if !strings.Contains(card, "OFF") {
		t.Fatalf("the bypassed modules should say OFF:\n%s", card)
	}
}

func TestSetupCardFillsUnsetKnobsAtNoon(t *testing.T) {
	d := Default()
	spec := NewSpec()
	spec.Name = "Bare"
	spec.Amp = "CLEAN"
	spec.AmpParams.Gain = 42
	s, err := d.Resolve(spec)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	html := d.SetupCardHTML(s)
	if !strings.Contains(html, "Gain: 42") {
		t.Fatal("setup card should show the amp gain value")
	}
	// The card is self-contained: every amp knob is present, the unset ones at
	// noon.
	for _, want := range []string{"Master (noon): 50", "Bass (noon): 50", "Treble (noon): 50"} {
		if !strings.Contains(html, want) {
			t.Fatalf("setup card missing unset knob %q", want)
		}
	}
}

// TestSetupCardRendersNoteAtBottom guards the per-tone note: the THR has no
// preset file, so the note is the card-only place for the tone's story. The
// note is printed verbatim at the bottom of the card, not converted to HTML.
func TestSetupCardRendersNoteAtBottom(t *testing.T) {
	d := Default()
	spec := NewSpec()
	spec.Name = "Noted"
	spec.Amp = "Twin Reverb"
	spec.Note = "Play it on the **neck** pickup.\n\n- verses: clean\n- solo: roll the guitar volume to 8"
	s, err := d.Resolve(spec)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	html := d.SetupCardHTML(s)
	note := "<p class=\"note-text\">" + spec.Note + "</p>"
	if !strings.Contains(html, note) {
		t.Fatalf("setup card missing the note:\n%s", html)
	}
	if strings.Contains(html, "<strong>") {
		t.Fatal("the note must stay plain text, not be rendered as Markdown")
	}
	if strings.LastIndex(html, note) < strings.LastIndex(html, "Knob values are 0") {
		t.Fatal("the note must be printed at the bottom of the card")
	}
	s.Note = ""
	if strings.Contains(d.SetupCardHTML(s), `class="note-text"`) {
		t.Fatal("an empty note should not render a note block")
	}
}

func TestLegacyModelsPartial(t *testing.T) {
	for _, name := range []string{"thr10", "thr10c", "thr10x"} {
		m, ok := ModelByName(name)
		if !ok {
			t.Fatalf("model %q not registered", name)
		}
		if m.FileExchange {
			t.Fatalf("%s should be card-only", name)
		}
		if m.Note == "" {
			t.Fatalf("%s should flag its partial catalog", name)
		}
		if len(m.Amps) == 0 {
			t.Fatalf("%s has no amps", name)
		}
	}
}

func TestModelsRegistry(t *testing.T) {
	if len(Models()) != 4 {
		t.Fatalf("Models() = %d, want 4", len(Models()))
	}
	if _, ok := ModelByName("Yamaha THR-II"); !ok {
		t.Fatal("ModelByName(display name) should match")
	}
}
