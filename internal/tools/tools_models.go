package tools

import (
	"context"

	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
)

func (r *Registrar) registerModelsTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name: "list_models",
		Description: "List the model names a device can be asked for by name: the model, the " +
			"hardware it emulates, its tags and its knobs. Words narrow the list. Use it before " +
			"passing `amp` or `cab` to sketch_preset or recipe, since several catalogs do not tag " +
			"their amps by gain character and a draft then returns their first amp.",
		InputSchema: objectSchema(map[string]any{
			"device": stringSchema("Device whose models to list: a family - gigboard, mooer, gp200, thr, wazaair, quad-cortex, nux (the Mighty Plug Pro, Space and 40 MKII), nux-mk2 (the Mighty Lite MKII and 8BT MKII) - or one unit by id (ge150, mightyplugpro, mighty8btmk2)."),
			"kind":   stringSchema("Optional: amp (with the bass amps), cab or fx."),
			"words":  arraySchema("Optional words that must each appear in the model's name, an alias, the hardware it emulates or a tag, ignoring case and spacing: jtm45 finds JTM 45.", stringSchema("One word.")),
		}),
		Handler: r.listModels,
	})
}

// listModels answers with the names a device can be asked for.
func (r *Registrar) listModels(_ context.Context, args map[string]any) (string, error) {
	found, err := ingredients.Find(argString(args, "device"), argString(args, "kind"), argStrings(args["words"]))
	if err != nil {
		return "", err
	}
	return marshal(found)
}
