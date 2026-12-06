package tools

import "github.com/d-led/guitar-modeler-mcp/internal/headrush/catalog"

func objectSchema(props map[string]any) map[string]any {
	return map[string]any{
		"type":       "object",
		"properties": props,
	}
}

func stringSchema(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func noteSchema() map[string]any {
	return stringSchema("Optional note printed at the bottom of the setup card — why this tone is voiced this way, how to play it, and the rest of the rig and hardware.")
}

func numberSchema(desc string) map[string]any {
	return map[string]any{"type": "number", "description": desc}
}

func boolSchema(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func arraySchema(desc string, items map[string]any) map[string]any {
	return map[string]any{"type": "array", "description": desc, "items": items}
}

func floatMapSchema(desc string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"description":          desc,
		"additionalProperties": map[string]any{"type": "number"},
	}
}

func paramMapSchema(desc string) map[string]any {
	return map[string]any{"type": "object", "description": desc}
}

func mergeMaps(maps ...map[string]any) map[string]any {
	out := map[string]any{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func fxItemSchema() map[string]any {
	return objectSchema(map[string]any{
		"type":     stringSchema("Effect module display name, e.g. \"Tape Echo\"."),
		"enabled":  map[string]any{"type": "boolean", "description": "Whether the effect is on."},
		"params":   map[string]any{"type": "object", "description": "Parameter overrides; values are numbers, booleans or strings."},
		"colour":   stringSchema("Optional module slot colour, one of: " + catalog.ColourList() + ". Empty gives the factory-conventional colour for the effect's category (drives/EQ yellow, compressors red, delays green, reverbs blue, wahs orange, …)."),
		"position": stringSchema("Optional placement override: \"pre\" (before the amp) or \"post\" (after the amp). Empty = the effect category's conventional placement."),
		"slot":     numberSchema("Optional absolute 1-based chain slot (serial routing only) — pin the effect to an exact slot, e.g. 1 for a volume pedal at the front of the chain."),
	})
}

func footswitchItemSchema() map[string]any {
	return objectSchema(map[string]any{
		"module":    stringSchema("Module instance name to control, e.g. \"Wham\" or \"Amp 2\". Optional for a Scene switch: a scene recalls a multi-block snapshot, so the module is only the on-screen anchor (defaults to the first block the scene turns on)."),
		"operation": stringSchema("What the switch controls; \"On\" toggles the module on/off (default)."),
		"mode":      stringSchema("Switch type: \"Toggle\" (default) or \"Scene\" (recalls a multi-block on/off snapshot). Scene switches are mutually exclusive and cannot be toggled off; the first Scene switch is the one engaged when the preset loads."),
		"label":     stringSchema("Optional on-screen text for the switch, e.g. \"DRIVE\"."),
		"scene": objectSchema(map[string]any{
			"on":  arraySchema("Modules the scene turns ON (instance names).", stringSchema("Module instance name.")),
			"off": arraySchema("Modules the scene turns OFF (instance names).", stringSchema("Module instance name.")),
		}),
	})
}

func pedalItemSchema() map[string]any {
	return objectSchema(map[string]any{
		"module": stringSchema("Module instance name to control, e.g. \"Black Wah\", \"Wham\" or \"Volume\"."),
		"param":  stringSchema("Controller target, e.g. \"Pedal\" (wah sweep), \"Pitch\" (whammy) or \"Volume\"."),
		"min":    numberSchema("Optional controller minimum (default 0)."),
		"max":    numberSchema("Optional controller maximum (default 100)."),
	})
}
