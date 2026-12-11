package catalog

import "strings"

// Catalog aggregates the device model data and provides lookups.
type Catalog struct {
	amps map[string]Amp
	cabs map[string]Cab
	mics map[string]Mic
	fx   map[string]FX
}

// New builds a Catalog from the embedded data.
func New() *Catalog {
	c := &Catalog{
		amps: make(map[string]Amp, len(amps)),
		cabs: make(map[string]Cab, len(cabs)),
		mics: make(map[string]Mic, len(mics)),
		fx:   make(map[string]FX, len(fx)),
	}
	for _, a := range amps {
		c.amps[strings.ToLower(a.Model)] = a
	}
	for _, cb := range cabs {
		c.cabs[strings.ToLower(cb.Model)] = cb
	}
	for _, m := range mics {
		c.mics[strings.ToLower(m.Model)] = m
	}
	for _, f := range fx {
		c.fx[strings.ToLower(f.Name)] = f
	}
	return c
}

// Amps returns all amp models.
func (c *Catalog) Amps() []Amp { return amps }

// Cabs returns all cabinet models.
func (c *Catalog) Cabs() []Cab { return cabs }

// Mics returns all microphone models.
func (c *Catalog) Mics() []Mic { return mics }

// FX returns all effect modules.
func (c *Catalog) FX() []FX { return fx }

// bassAmps is the set of models the catalog marks bass-oriented, keyed the way
// Amp looks a model up.
var bassAmps = func() map[string]bool {
	out := make(map[string]bool, len(amps))
	for _, a := range amps {
		if a.Bass {
			out[strings.ToLower(a.Model)] = true
		}
	}
	return out
}()

// IsBassAmp reports whether the catalog marks a model as a bass amplifier: a
// rig slot says only "Amp", so the model the slot loads decides.
func IsBassAmp(model string) bool {
	return bassAmps[strings.ToLower(model)]
}

// Amp returns the amp with the given device model name (case-insensitive).
func (c *Catalog) Amp(model string) (Amp, bool) {
	a, ok := c.amps[strings.ToLower(model)]
	return a, ok
}

// Cab returns the cab with the given device model name (case-insensitive).
func (c *Catalog) Cab(model string) (Cab, bool) {
	cb, ok := c.cabs[strings.ToLower(model)]
	return cb, ok
}

// Mic returns the mic with the given device model name (case-insensitive).
func (c *Catalog) Mic(model string) (Mic, bool) {
	m, ok := c.mics[strings.ToLower(model)]
	return m, ok
}

// FX returns the effect with the given device module name (case-insensitive).
func (c *Catalog) FXByName(name string) (FX, bool) {
	f, ok := c.fx[strings.ToLower(name)]
	return f, ok
}

// categoryOrder is the canonical, stable presentation order of the effect
// categories, mirroring the Gigboard Hints reference subdivision.
var categoryOrder = []string{
	"distortion", "dynamics", "eq", "expression", "modulation", "delay", "reverb", "utility",
}

// Categories returns every effect category with its module count, in a stable
// order.
func (c *Catalog) Categories() []Category {
	counts := make(map[string]int, len(categoryOrder))
	for _, f := range fx {
		counts[f.Category]++
	}
	out := make([]Category, 0, len(categoryOrder))
	for _, name := range categoryOrder {
		out = append(out, Category{Name: name, Count: counts[name]})
	}
	return out
}

// FXByCategory returns the effects in the given category. Matching is
// case-insensitive and accepts either the canonical name or its natural
// singular/plural form ("delay", "delays", "reverb", "reverbs", ...).
func (c *Catalog) FXByCategory(category string) []FX {
	canon, ok := normalizeCategory(category)
	if !ok {
		return nil
	}
	out := make([]FX, 0)
	for _, f := range fx {
		if f.Category == canon {
			out = append(out, f)
		}
	}
	return out
}

// FXByFamily returns the effects in the given family (variant group), matching
// case-insensitively. An unknown family returns nil.
func (c *Catalog) FXByFamily(family string) []FX {
	q := strings.ToLower(strings.TrimSpace(family))
	if q == "" {
		return nil
	}
	out := make([]FX, 0)
	for _, f := range fx {
		if strings.ToLower(f.Family) == q {
			out = append(out, f)
		}
	}
	return out
}

// VariantsOf returns the other models in the same family as the named effect —
// the alternatives an agent can swap in — excluding the effect itself. A name
// with no known family (or an unknown name) yields nil.
func (c *Catalog) VariantsOf(name string) []FX {
	f, ok := c.FXByName(name)
	if !ok || f.Family == "" {
		return nil
	}
	out := make([]FX, 0)
	for _, g := range fx {
		if g.Family == f.Family && !strings.EqualFold(g.Name, f.Name) {
			out = append(out, g)
		}
	}
	return out
}

// normalizeCategory resolves a free-form category string to the canonical name.
func normalizeCategory(category string) (string, bool) {
	q := strings.ToLower(strings.TrimSpace(category))
	if q == "" {
		return "", false
	}
	// Match the canonical name first — "dynamics" already ends in "s" and must
	// not be trimmed to "dynamic" before it is looked up.
	if name, ok := matchCategory(q); ok {
		return name, true
	}
	// Fall back to the singular form ("delays" → "delay", "reverbs" → "reverb").
	if strings.HasSuffix(q, "s") {
		if name, ok := matchCategory(strings.TrimSuffix(q, "s")); ok {
			return name, true
		}
	}
	return "", false
}

// matchCategory reports whether q is a canonical category name, returning the
// canonical form.
func matchCategory(q string) (string, bool) {
	for _, name := range categoryOrder {
		if q == name || q == strings.ReplaceAll(name, "/", " ") {
			return name, true
		}
	}
	return "", false
}

// AmpsMatching filters amps by a case-insensitive substring query across all
// searchable fields. An empty query returns the full list.
func (c *Catalog) AmpsMatching(query string) []Amp {
	if strings.TrimSpace(query) == "" {
		return amps
	}
	q := strings.ToLower(query)
	var out []Amp
	for _, a := range amps {
		hay := strings.ToLower(a.Model + " " + a.Brand + " " + a.RealModel + " " + a.Channel + " " + a.Wattage + " " + a.Gain + " " + strings.Join(a.Style, " ") + " " + a.Description)
		if strings.Contains(hay, q) {
			out = append(out, a)
		}
	}
	return out
}

// CabsMatching filters cabs by a case-insensitive substring query.
func (c *Catalog) CabsMatching(query string) []Cab {
	if strings.TrimSpace(query) == "" {
		return cabs
	}
	q := strings.ToLower(query)
	out := make([]Cab, 0)
	for _, cb := range cabs {
		hay := strings.ToLower(cb.Model + " " + cb.Speakers + " " + cb.SpeakersRef + " " + cb.Description)
		if strings.Contains(hay, q) {
			out = append(out, cb)
		}
	}
	return out
}

// MicsMatching filters mics by a case-insensitive substring query.
func (c *Catalog) MicsMatching(query string) []Mic {
	if strings.TrimSpace(query) == "" {
		return mics
	}
	q := strings.ToLower(query)
	out := make([]Mic, 0)
	for _, m := range mics {
		hay := strings.ToLower(m.Model + " " + m.Kind + " " + m.RealModel + " " + m.Description)
		if strings.Contains(hay, q) {
			out = append(out, m)
		}
	}
	return out
}
