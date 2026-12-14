package tools

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/sketch"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// sketchResponse is what sketch_preset answers: the files it wrote, the draft
// itself for a caller that wants to look before playing it, and the assumptions
// behind it.
type sketchResponse struct {
	sketch.Written
	Preset xchange.Preset `json:"preset"`
}

func (r *Registrar) registerSketchTool(s *mcp.Server) {
	s.Register(mcp.Tool{
		Name:        "sketch_preset",
		Description: "Sketch a preset from a recording alone: no source preset is involved. analyze_audio's readings name the ingredients, the target device's catalog supplies the models, and the measured numbers set the effect knobs, so the draft is pedals in playing order, then the amp, then a cab. Writes <output_dir>/<name>.ir.json always (the neutral form: version, source sketch, a block per ingredient with its hint holding the measurement, the reason and the candidate models) and, for a device this tool writes, that device's own preset file too. Returns both paths, the draft itself, the assumptions it rests on (a cab nobody measured, a catalog that does not tag its amps by gain, a knob the device lacks) and what the target could not carry. Play the device_file as you would any preset, or feed the draft to map_preset to reach another modeler. A recording whose gain cannot be measured is refused rather than guessed, so give it 5-30 s of one instrument, DI or close-mic; `channel` reads a panned guitar through `side`.",
		InputSchema: objectSchema(map[string]any{
			"file":             stringSchema("Path to a WAV, RF64 or FLAC file of one instrument."),
			"target_device":    stringSchema("Device to draft for: gigboard (default), mooer, gp200, thr, wazaair or quad-cortex."),
			"target_model":     stringSchema("Device model, where the device has more than one: the Mooer's GE150, GE200 or GE100Pro."),
			"amp":              stringSchema("Optional amp model to use instead of the one the gain class picks - how a device whose catalog does not tag its amps still gets the one you want."),
			"cab":              stringSchema("Optional cabinet model to use instead of the one the draft picks."),
			"name":             stringSchema("Preset name (default: the recording's file name)."),
			"output_dir":       stringSchema("Directory to write into (default: the recording's own)."),
			"channel":          stringSchema("Channel to read: mix (default), left, right or side (L-R, which keeps a panned guitar and drops centred bass and drums)."),
			"start_seconds":    numberSchema("Optional seconds to skip from the beginning."),
			"duration_seconds": numberSchema("Optional length in seconds to analyze (omit for the rest of the file)."),
			"ir_only":          boolSchema("Write only the neutral draft, no device file."),
		}),
		Handler: r.sketchPreset,
	})
}

// sketchPreset reads the recording, drafts the preset and writes it out.
func (r *Registrar) sketchPreset(ctx context.Context, args map[string]any) (string, error) {
	path := argString(args, "file")
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("file is required: the recording to sketch from")
	}
	device := argString(args, "target_device")
	if strings.TrimSpace(device) == "" {
		device = convert.DeviceGigboard
	}
	channel, err := audio.ParseChannelKind(argString(args, "channel"))
	if err != nil {
		return "", err
	}
	profile, err := audio.AnalyzeFile(ctx, path, audio.Provenance{}, audio.FileOptions{
		Channel:             channel,
		Start:               audio.Seconds(argFloat(args, "start_seconds")),
		Length:              audio.Seconds(argFloat(args, "duration_seconds")),
		MaxEstimatedSeconds: audio.DefaultMaxEstimatedSeconds,
	})
	if err != nil {
		return "", err
	}

	model := argString(args, "target_model")
	catalogDevice, err := sketch.Device(device, model)
	if err != nil {
		return "", err
	}
	result, err := sketch.FromProfile(profile, catalogDevice, sketch.Name(argString(args, "name"), path),
		sketch.Choices(argString(args, "amp"), argString(args, "cab"))...)
	if err != nil {
		return "", err
	}

	outDir := argString(args, "output_dir")
	if strings.TrimSpace(outDir) == "" {
		outDir = filepath.Dir(path)
	}
	return marshalSketch(result, outDir, device, model, argBool(args, "ir_only", false))
}

// marshalSketch writes a drafted preset and answers with the files, the draft and
// the assumptions behind it. Both entrances - a recording and a library recipe -
// come through here.
func marshalSketch(result sketch.Result, outDir, device, model string, irOnly bool) (string, error) {
	written, err := sketch.Write(result, outDir, device, model, irOnly)
	if err != nil {
		return "", err
	}
	return marshal(sketchResponse{Written: written, Preset: result.Preset})
}
