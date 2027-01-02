package nuxmk2

import "github.com/d-led/guitar-modeler-mcp/internal/nux"

// SetupCardHTML renders the printable setup card for a MKII preset. The payload
// is the same 113 bytes a Plug Pro QR link carries, so the chain, the knobs and
// the scannable code come from internal/nux; only the model list is the unit's
// own. A MKII payload carries no name, so title is what the card is headed with
// (the file's name, usually).
func SetupCardHTML(m Model, p Preset, title, note string) string {
	shared, err := nux.Unmarshal(padded(p.Marshal()))
	if err != nil {
		panic(err)
	}
	shared.Chain = p.Chain()
	return nux.RenderCard(Mighty, nux.Card{
		Preset: shared,
		Unit:   unitModel(m),
		Title:  title,
		Link:   nux.LinkText(m.QRID, p.Marshal()),
		Note:   note,
	})
}

// padded is a MKII payload as the 128-byte Mighty payload the shared reader
// takes: the bytes behind the 113 are the parts a MKII preset does not have.
func padded(payload []byte) []byte {
	data := make([]byte, nux.NumBytes)
	copy(data, payload)
	return data
}

// unitModel is the unit as the shared card names it.
func unitModel(m Model) nux.Model {
	return nux.Model{Name: m.Name, Display: m.Display, FileExt: m.FileExt, QRID: m.QRID}
}
