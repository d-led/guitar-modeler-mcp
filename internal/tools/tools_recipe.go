package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func (r *Registrar) registerRecipeTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "recipe",
		Description: "The recipe library: starting points written down rather than read off a device, each with a gain class, the ingredients a tone is built from, the numbers between them and a note on where those numbers come from. action=list searches by any words given (a tag such as metal or ambient, the gain, the instrument, the name); action=show returns one entry in full; action=apply drafts it for a device through the same path sketch_preset takes, so the device's own models and limits apply, and writes the neutral preset plus the device's file where it takes one. Give `from` on apply and a recording also sets the front-panel knobs, so the recipe's chain meets the take's tone.",
		InputSchema: objectSchema(map[string]any{
			"action":        stringSchema("list, show or apply."),
			"name":          stringSchema("The recipe's name, for show and apply (e.g. High Gain Lead)."),
			"words":         arraySchema("Words to search for on list: any tag, the gain class, the instrument or part of a name.", stringSchema("One word.")),
			"target_device": stringSchema("Device to draft for, on apply: gigboard (default), mooer, gp200, thr, wazaair or quad-cortex."),
			"target_model":  stringSchema("Device model, where the device has more than one: the Mooer's GE150, GE200 or GE100Pro."),
			"from":          stringSchema("Optional recording to take the front-panel knobs from on apply."),
			"channel":       stringSchema("Channel to read of `from`: mix (default), left, right or side."),
			"output_dir":    stringSchema("Directory to write into on apply (default: the current directory)."),
			"preset_name":   stringSchema("Preset name on apply (default: the recipe's name)."),
			"ir_only":       boolSchema("Write only the neutral draft on apply, no device file."),
		}),
		Handler: r.recipe,
	})
}

// recipe answers the library's three actions.
func (r *Registrar) recipe(ctx context.Context, args map[string]any) (string, error) {
	entries, err := recipes.Load()
	if err != nil {
		return "", err
	}
	switch strings.ToLower(strings.TrimSpace(argString(args, "action"))) {
	case "", "list":
		return marshal(recipes.Find(entries, argStrings(args["words"])))
	case "show", "apply":
		return r.recipeEntry(ctx, entries, args)
	}
	return "", fmt.Errorf("action %q is not one of list, show or apply", argString(args, "action"))
}

// recipeEntry answers show and apply, which both need one named entry.
func (r *Registrar) recipeEntry(ctx context.Context, entries []recipes.Entry, args map[string]any) (string, error) {
	entry, ok := recipes.Get(entries, argString(args, "name"))
	if !ok {
		return "", fmt.Errorf("no recipe named %q; list shows the shelf", argString(args, "name"))
	}
	if strings.EqualFold(argString(args, "action"), "show") {
		return marshal(entry)
	}
	profile, err := profileOf(ctx, args)
	if err != nil {
		return "", err
	}
	device := argString(args, "target_device")
	if strings.TrimSpace(device) == "" {
		device = convert.DeviceGigboard
	}
	model := argString(args, "target_model")
	catalogDevice, err := sketch.Device(device, model)
	if err != nil {
		return "", err
	}
	result, err := recipes.Draft(entry, profile, catalogDevice, sketch.Name(argString(args, "preset_name"), entry.Name))
	if err != nil {
		return "", err
	}
	outDir := argString(args, "output_dir")
	if strings.TrimSpace(outDir) == "" {
		outDir = "."
	}
	return marshalSketch(result, outDir, device, model, argBool(args, "ir_only", false))
}

// profileOf analyses the optional recording a caller named.
func profileOf(ctx context.Context, args map[string]any) (*audio.Profile, error) {
	path := argString(args, "from")
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	channel, err := audio.ParseChannelKind(argString(args, "channel"))
	if err != nil {
		return nil, err
	}
	profile, err := audio.AnalyzeFile(ctx, path, audio.Provenance{}, audio.FileOptions{
		Channel:             channel,
		MaxEstimatedSeconds: audio.DefaultMaxEstimatedSeconds,
	})
	if err != nil {
		return nil, err
	}
	return &profile, nil
}
