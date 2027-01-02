package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/ingredients"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/recipes"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func (r *Registrar) registerRecipeTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "recipe",
		Description: "The recipe library: starting points written down rather than read off a device, each with a gain class, the ingredients a tone is built from, the numbers between them and a note on where those numbers come from. action=list narrows the shelf to the entries matching every word given (any tag, the gain, the instrument, part of a name); action=search answers an idea instead - the words a player types when they do not know what the shelf calls it (\"ping pong\", \"slapback\") - ranked best first, each match saying which words it answered, with the words no recipe knows named in `missed`; action=show returns one entry in full; action=apply drafts it for a device through the sketch path, writing the neutral preset and the device's own file, with `from` also setting the front-panel knobs from a recording. action=harvest reads a preset the caller plays and writes it down as an entry: every block kept with the model it came from and the hardware that model stands for, the gain class read from whatever states it, values in canonical units, plus any `tags` given - printing it or adding it to the file named by `library`. A harvested entry can cross to any device. Name `library` on the other actions to search a harvested shelf beside the shipped one.",
		InputSchema: objectSchema(map[string]any{
			"action":        stringSchema("list, search, show, apply or harvest."),
			"library":       stringSchema("Additional library file to search or harvest into (harvest creates it)."),
			"preset_file":   stringSchema("Preset to harvest, on harvest: any format this tool decodes."),
			"catalog":       stringSchema("On harvest, the device catalog to place the models against, when the file is a neutral preset (its own source device otherwise)."),
			"name":          stringSchema("The recipe's name, for show and apply (e.g. High Gain Lead)."),
			"tags":          arraySchema("On harvest, tags to add beyond the gain class and the effects.", stringSchema("One tag.")),
			"words":         arraySchema("Words to search for on list and search: any tag, the gain class, the instrument or part of a name.", stringSchema("One word.")),
			"target_device": stringSchema("Device to draft for, on apply: gigboard (default), mooer, gp200, thr, wazaair, nux, nux-mk2 or quad-cortex."),
			"target_model":  stringSchema("Device model, where the device has more than one: the Mooer's GE150, GE200 or GE100Pro."),
			"amp":           stringSchema("Optional amp model to use instead of the one the gain class picks."),
			"cab":           stringSchema("Optional cabinet model to use instead of the one the draft picks."),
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
	entries, err := recipes.Shelf(argStrings(args["library"]))
	if err != nil {
		return "", err
	}
	switch strings.ToLower(strings.TrimSpace(argString(args, "action"))) {
	case "", "list":
		return marshal(recipes.Find(entries, argStrings(args["words"])))
	case "search":
		return marshal(recipes.Search(entries, argStrings(args["words"])))
	case "show", "apply":
		return r.recipeEntry(ctx, entries, args)
	case "harvest":
		return r.recipeHarvest(args)
	}
	return "", fmt.Errorf("action %q is not one of list, search, show, apply or harvest", argString(args, "action"))
}

// recipeHarvest reads a preset into an entry and, when a library file is named,
// adds it to that file.
func (r *Registrar) recipeHarvest(args map[string]any) (string, error) {
	path := argString(args, "preset_file")
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("preset_file is required on harvest")
	}
	source := argString(args, "source_device")
	if strings.TrimSpace(source) == "" {
		source = convert.SourceDevice(path)
	}
	catalog := argString(args, "catalog")
	if strings.TrimSpace(catalog) == "" {
		resolved, err := ingredients.CatalogOf(source, path)
		if err != nil {
			return "", err
		}
		catalog = resolved
	}
	preset, err := convert.Read(source, path, argString(args, "serial"))
	if err != nil {
		return "", err
	}
	name := argString(args, "name")
	if strings.TrimSpace(name) == "" {
		name = preset.Name
	}
	entry, err := recipes.Harvest(preset, catalog, name)
	if err != nil {
		return "", err
	}
	entry.Tags = append(entry.Tags, argStrings(args["tags"])...)
	library := argString(args, "library")
	if strings.TrimSpace(library) == "" {
		return marshal(entry)
	}
	if err := recipes.AddToFile(library, entry); err != nil {
		return "", err
	}
	return marshal(map[string]any{"library": library, "entry": entry})
}

// recipeEntry answers show and apply, which both need one named entry.
func (r *Registrar) recipeEntry(ctx context.Context, entries []recipes.Entry, args map[string]any) (string, error) {
	name := argString(args, "name")
	if strings.TrimSpace(name) == "" {
		return "", fmt.Errorf("name is required on %s: action=list shows the shelf, action=search finds one by an idea",
			argString(args, "action"))
	}
	entry, ok := recipes.Get(entries, name)
	if !ok {
		return "", fmt.Errorf("no recipe named %q: action=search finds one by an idea, and action=list shows the shelf", name)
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
	result, err := recipes.Draft(entry, profile, catalogDevice, sketch.Name(argString(args, "preset_name"), entry.Name),
		sketch.Choices(argString(args, "amp"), argString(args, "cab"))...)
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
