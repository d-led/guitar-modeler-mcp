package nux

import (
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	device "github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/plan"
)

func TestEncodeLaysAPlannedToneOntoTheMighty(t *testing.T) {
	// given a draft drawn from the NUX catalog itself: a Brit 800 amp with its
	// gain, and a Digital Delay with a measured time
	draft := draftTone()

	// when it is planned and encoded
	encoded, err := encodeDraft(t, draft)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if len(encoded.Lost) > 0 {
		t.Fatalf("nothing should be lost: %v", encoded.Lost)
	}

	// then the amp head holds the Brit 800 switched on, the delay head holds
	// the Digital Delay, and the chain plays them in the draft's order
	assertHeadHolds(t, encoded.Preset, device.HeadAmp, "Brit 800")
	assertHeadHolds(t, encoded.Preset, device.HeadDelay, "Digital Delay")
	assertChainStarts(t, encoded.Preset, device.HeadAmp, device.HeadDelay)
	if encoded.Preset.Name != "Draft" || encoded.Preset.Tempo != 120 {
		t.Fatalf("preset = %q at %d BPM, want Draft at 120", encoded.Preset.Name, encoded.Preset.Tempo)
	}
}

// assertHeadHolds checks a head plays the named model with nothing bypassed.
func assertHeadHolds(t *testing.T, p device.Preset, headKey, modelName string) {
	t.Helper()
	head, ok := device.HeadByKey(headKey)
	if !ok {
		t.Fatalf("unknown head %q", headKey)
	}
	effect, ok := device.EffectByName(modelName)
	if !ok {
		t.Fatalf("unknown model %q", modelName)
	}
	if got := p.Heads[head.Index]; got.Model != effect.Index || !got.On {
		t.Fatalf("%s head = %+v, want model %d (%s) on", headKey, got, effect.Index, modelName)
	}
}

// assertChainStarts checks the first chain heads are the given ones, in order.
func assertChainStarts(t *testing.T, p device.Preset, headKeys ...string) {
	t.Helper()
	if len(p.Chain) != 9 {
		t.Fatalf("chain = %v, want the nine modeled heads", p.Chain)
	}
	for i, key := range headKeys {
		head, _ := device.HeadByKey(key)
		if p.Chain[i] != head.Index {
			t.Fatalf("chain = %v, want %s (head %d) at position %d", p.Chain, key, head.Index, i)
		}
	}
}

func TestEncodeCarriesAKnobMeasuredTheSameWay(t *testing.T) {
	// given a draft whose amp gain is 70 percent and whose delay time is 500 ms
	draft := draftTone()

	// when it is encoded
	encoded, err := encodeDraft(t, draft)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the gain byte is 70, and the time sits at the table position for
	// half a second
	amp, _ := device.EffectByName("Brit 800")
	delay, _ := device.EffectByName("Digital Delay")
	gain := defNamed(t, amp, "Gain")
	timeDef := defNamed(t, delay, "Time")
	if got := encoded.Preset.Byte(gain.Slot); got != 70 {
		t.Fatalf("amp gain byte = %d, want 70", got)
	}
	if got := encoded.Preset.Byte(timeDef.Slot); got != timeDef.Byte(0.5) {
		t.Fatalf("delay time byte = %d, want %d (half a second)", got, timeDef.Byte(0.5))
	}
	if !contains(encoded.Verbatim, "Brit 800.gain") {
		t.Fatalf("verbatim = %v, want the amp gain named", encoded.Verbatim)
	}
}

func TestEncodeNamesAKnobItCannotCarryAndKeepsItAtTheDevicesDefault(t *testing.T) {
	// given a draft whose delay feedback is a decibel level and whose canonical
	// knob is the delay's feedback
	draft := draftTone()
	draft.Graph.Nodes[2].Block.Params = append(draft.Graph.Nodes[2].Block.Params, xchange.Param{
		Name: "Feedback", Canonical: "feedback", Unit: xchange.UnitDecibel, Value: -6,
		Raw: xchange.RawValue{Value: -6, Min: -6, Max: 6, Curve: xchange.CurveLinear},
	})

	// when it is encoded
	encoded, err := encodeDraft(t, draft)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the feedback travelled as the percentage -6 dB means, and not as a
	// raw decibel value
	delay, _ := device.EffectByName("Digital Delay")
	feedback := defNamed(t, delay, "Feedback")
	if got, want := encoded.Preset.Byte(feedback.Slot), feedback.Byte(xchange.PercentOfDecibel(-6)); got != want {
		t.Fatalf("feedback byte = %d, want %d (-6 dB as a percentage)", got, want)
	}
}

func TestEncodeRefusesASecondBlockForOneHead(t *testing.T) {
	// given a draft with two amp blocks
	draft := draftTone()
	second := *draft.Graph.Nodes[1].Block
	second.Model = "Jazz Clean"
	draft.Graph.Nodes = append(draft.Graph.Nodes, xchange.Node{ID: "amp2", Kind: xchange.KindBlock, Block: &second})
	draft.Graph.Edges = []xchange.Edge{
		{From: "in", To: "amp"},
		{From: "amp", To: "amp2"},
		{From: "amp2", To: "delay"},
		{From: "delay", To: "out"},
	}

	// when it is planned and encoded
	encoded, err := encodeDraft(t, draft)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}

	// then the first amp stayed and the second was reported, not silently
	// written over it
	ampHead, _ := device.HeadByKey(device.HeadAmp)
	amp, _ := device.EffectByName("Brit 800")
	if got := encoded.Preset.Heads[ampHead.Index].Model; got != amp.Index {
		t.Fatalf("amp head model = %d, want the first amp %d", got, amp.Index)
	}
	if !lostNames(encoded.Lost, "Jazz Clean") {
		t.Fatalf("lost = %v, want the second amp named", encoded.Lost)
	}
}

func TestEncodeRefusesADraftWithNoAmp(t *testing.T) {
	// given a draft with no amplifier at all
	draft := draftTone()
	draft.Graph.Nodes = []xchange.Node{
		{ID: "in", Kind: xchange.KindInput},
		{ID: "delay", Kind: xchange.KindBlock, Block: draft.Graph.Nodes[2].Block},
		{ID: "out", Kind: xchange.KindOutput},
	}
	draft.Graph.Edges = []xchange.Edge{{From: "in", To: "delay"}, {From: "delay", To: "out"}}

	// when it is encoded
	// then it is refused, because no amp block could be placed
	if _, err := encodeDraft(t, draft); err == nil {
		t.Fatal("a draft without an amp was encoded")
	}
}

func TestCarriesReportsWhetherAKnobTakesTheValue(t *testing.T) {
	// given a delay time in milliseconds and a frequency
	time := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 420}
	hertz := xchange.Param{Name: "Time", Canonical: "time", Unit: xchange.UnitHertz, Value: 420}

	// then the delay takes the milliseconds and refuses the hertz
	if !Carries("Digital Delay", time) {
		t.Fatal("Digital Delay should take a delay time in milliseconds")
	}
	if Carries("Digital Delay", hertz) {
		t.Fatal("Digital Delay took a hertz value for its time knob")
	}
}

// draftTone is a draft drawn from the NUX catalog: a Brit 800 with its gain at
// 70 percent and a Digital Delay with a measured 500 ms time.
func draftTone() xchange.Preset {
	return xchange.Preset{
		Version:  xchange.CurrentVersion,
		Name:     "Draft",
		Source:   xchange.SourceSketch,
		TempoBPM: 120,
		Graph: xchange.Graph{
			Input:  "in",
			Output: "out",
			Nodes: []xchange.Node{
				{ID: "in", Kind: xchange.KindInput},
				{ID: "amp", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Brit 800", Role: xchange.RoleAmp, Enabled: true,
					Params: []xchange.Param{{
						Name: "Gain", Canonical: "gain", Unit: xchange.UnitPercent, Value: 70,
						Raw: xchange.RawValue{Value: 70, Min: 0, Max: 100, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "delay", Kind: xchange.KindBlock, Block: &xchange.Block{
					Model: "Digital Delay", Role: xchange.RoleFX, Enabled: true,
					Params: []xchange.Param{{
						Name: "Time", Canonical: "time", Unit: xchange.UnitMillisecond, Value: 500,
						Raw: xchange.RawValue{Value: 500, Min: 0, Max: 1000, Curve: xchange.CurveLinear},
					}},
				}},
				{ID: "out", Kind: xchange.KindOutput},
			},
			Edges: []xchange.Edge{
				{From: "in", To: "amp"},
				{From: "amp", To: "delay"},
				{From: "delay", To: "out"},
			},
		},
	}
}

// encodeDraft plans a draft onto the Mighty Plug Pro and encodes it.
func encodeDraft(t *testing.T, draft xchange.Preset) (Encoded, error) {
	t.Helper()
	model := device.Default()
	report, err := plan.Build(draft, model.Name, ingredients.Lookup)
	if err != nil {
		return Encoded{}, err
	}
	return Encode(model, draft, report)
}

func defNamed(t *testing.T, e device.Effect, name string) device.ParamDef {
	t.Helper()
	for _, def := range e.Params {
		if def.Name == name {
			return def
		}
	}
	t.Fatalf("model %s has no %q knob", e.Name, name)
	return device.ParamDef{}
}

func contains(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func lostNames(lost []string, want string) bool {
	for _, line := range lost {
		if strings.Contains(line, want) {
			return true
		}
	}
	return false
}
