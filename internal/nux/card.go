package nux

import (
	"embed"
	"fmt"
	"html/template"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/cardchain"
)

//go:embed css.tmpl html.tmpl
var cardFS embed.FS

var (
	cardCSS  = cardFile("css.tmpl")
	cardTmpl = template.Must(template.New("nux-card").Parse(cardFile("html.tmpl")))
)

func cardFile(name string) string {
	b, err := cardFS.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// UnitCatalog is a unit's own model tables as its card and its preset builder
// read them: which head a payload offset carries, which model a head byte
// names, which heads the unit has a block for, what a model stands for and
// which head a named model sits on. Both the shared catalog and the Mighty
// 40's own answer it.
type UnitCatalog interface {
	HeadAt(index int) (Head, bool)
	HeadByKey(key string) (Head, bool)
	Effects(head string) []Effect
	EffectOn(head string, index int) (Effect, bool)
	EffectByName(name string) (Effect, bool)
	InspiredBy(e Effect) string
}

// CardParam is one knob as the card prints it: the value the payload stores,
// in the knob's own unit, and whether it is away from the model's default.
type CardParam struct {
	Name    string
	Value   string
	Changed bool
}

// CardModule is one block of the preset's chain as the card prints it: the
// head the payload addresses, the model its head byte names, what that model
// stands for and the knobs it has.
type CardModule struct {
	Slot       int
	Module     string
	Effect     string
	InspiredBy string
	Enabled    bool
	Params     []CardParam
}

// State is the block's on/off word on the card.
func (m CardModule) State() string {
	if m.Enabled {
		return "on"
	}
	return "off"
}

// ChainSlot names the step for the chain strip: the head's module group and
// the model on it.
func (m CardModule) ChainSlot() (string, string) { return m.Module, m.Effect }

// Describe flattens a preset into the blocks its chain runs, in play order,
// read through the unit's own catalog. A head the unit has no model for is not
// a block of its chain and is left out.
func Describe(t UnitCatalog, p Preset) []CardModule {
	out := make([]CardModule, 0, len(p.Chain))
	for _, head := range p.Chain {
		h, ok := t.HeadAt(head)
		if !ok || len(t.Effects(h.Key)) == 0 {
			continue
		}
		state := p.Heads[head]
		m := CardModule{Slot: head, Module: h.Group, Effect: "(no model)", Enabled: state.On}
		if e, ok := t.EffectOn(h.Key, state.Model); ok {
			m.Effect = e.Name
			m.InspiredBy = t.InspiredBy(e)
			m.Params = cardParams(p, e)
		}
		out = append(out, m)
	}
	return out
}

// cardParams lists a model's knobs at the values the payload holds, in the
// model's own knob order.
func cardParams(p Preset, e Effect) []CardParam {
	out := make([]CardParam, 0, len(e.Params))
	for _, def := range e.Params {
		b := p.Byte(def.Slot)
		out = append(out, CardParam{
			Name:    def.Name,
			Value:   knobText(def, b),
			Changed: knobText(def, b) != knobText(def, def.Byte(def.Default)),
		})
	}
	return out
}

// knobText renders a stored byte in the knob's own unit: the stored position
// for a plain dial, and decibels, milliseconds, hertz or the option's name
// where the knob means one.
func knobText(def ParamDef, b byte) string {
	switch def.Kind {
	case FormatSwitch:
		if i := int(b); i < len(def.Options) {
			return def.Options[i]
		}
		return fmt.Sprintf("#%d", b)
	case FormatDecibel:
		return fmt.Sprintf("%.1f dB", def.Value(b))
	case FormatTempo:
		ms := def.Value(b) * 1000
		if ms >= 1000 {
			return fmt.Sprintf("%.2f s", ms/1000)
		}
		return fmt.Sprintf("%.0f ms", ms)
	case FormatHertz:
		return fmt.Sprintf("%.0f Hz", def.Value(b))
	case FormatHertzLog:
		hz := def.Value(b)
		if hz >= 1000 {
			return fmt.Sprintf("%.1f kHz", hz/1000)
		}
		return fmt.Sprintf("%.0f Hz", hz)
	}
	return fmt.Sprintf("%d", b)
}

// page is what the card template renders.
type page struct {
	Title    string
	H1       string
	H2       string
	Summary  string
	CSS      template.CSS
	ChainCSS template.CSS
	Chain    template.HTML
	Modules  []CardModule
	Note     string
	// QR is the preset drawn as a scannable code, Link the same preset as the
	// text the code carries.
	QR   template.HTML
	Link string
}

// Card is what a setup card is rendered from: the preset, the unit it is for,
// the title the page is headed with, the MightyAmp link its QR code carries and
// the prose printed at the bottom.
type Card struct {
	Preset Preset
	Unit   Model
	Title  string
	// Link is the link the QR code carries; empty draws no code, which is what
	// a unit with no QR id gets: a code stamped with another unit's id is
	// refused by the app.
	Link string
	Note string
}

// SetupCardHTML renders the printable setup card of a Mighty preset on its
// unit: the chain it runs in, every block with the model its head names, the
// knobs at the values the payload stores and the preset itself as the QR link
// the app scans (when a source names the unit's id). Note is optional prose
// printed at the bottom of the card.
func SetupCardHTML(t UnitCatalog, m Model, p Preset, note string) string {
	link := ""
	if m.QRID != 0 {
		link = QRText(m, p)
	}
	return RenderCard(t, Card{Preset: p, Unit: m, Title: p.Name, Link: link, Note: note})
}

// RenderCard draws a card from its parts. A family whose payload is not this
// one's (the MKII pair's) hands in the link it built itself, so the code on the
// page is the preset the file holds.
func RenderCard(t UnitCatalog, c Card) string {
	modules := Describe(t, c.Preset)
	var qr template.HTML
	if svg, err := QRSVG(c.Link); err == nil && c.Link != "" {
		qr = template.HTML(svg) // #nosec G203 -- a path of squares drawn over the link
	}
	var b strings.Builder
	if err := cardTmpl.Execute(&b, page{
		Title:    c.Title + " — " + c.Unit.Display,
		H1:       c.Title,
		H2:       c.Unit.Display + " — setup card",
		Summary:  summary(c.Preset, c.Unit),
		CSS:      template.CSS(cardCSS),              // #nosec G203 -- trusted package CSS
		ChainCSS: template.CSS(cardchain.CSS),        // #nosec G203 -- trusted package CSS
		Chain:    template.HTML(chainStrip(modules)), // #nosec G203 -- built from the catalog's own names
		Modules:  modules,
		Note:     c.Note,
		QR:       qr,
		Link:     c.Link,
	}); err != nil {
		panic(err)
	}
	return b.String()
}

// chainStrip draws the chain as numbered steps.
func chainStrip(modules []CardModule) string {
	return cardchain.RenderSerial(modules)
}

// summary is the line under the heading: the preset's own numbers.
func summary(p Preset, m Model) string {
	parts := []string{fmt.Sprintf("Patch level %d", p.Byte(MasterSlot))}
	if p.Tempo > 0 {
		parts = append(parts, fmt.Sprintf("tempo %d BPM", p.Tempo))
	}
	if m.QRFile() {
		parts = append(parts, "exchanged as a QR link")
	}
	return strings.Join(parts, " · ")
}
