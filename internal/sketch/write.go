package sketch

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

// Name is the preset name: the one a caller asked for, or the recording's own
// file name, made safe to write.
func Name(name, path string) string {
	if strings.TrimSpace(name) != "" {
		return fileutil.SanitizeName(name)
	}
	return fileutil.SanitizeName(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
}

// Written is what a sketch leaves on disk.
type Written struct {
	// Device is the target's proper name, as a person would say it.
	Device string `json:"device"`
	// Intermediate is the neutral draft, always written.
	Intermediate string `json:"intermediate"`
	// DeviceFile is the target's own preset, empty when the device takes none.
	DeviceFile string `json:"device_file,omitempty"`
	// Notes are the assumptions the draft rests on.
	Notes []string `json:"notes,omitempty"`
	// NotCarried is what the target could not take from the draft.
	NotCarried []string `json:"not_carried,omitempty"`
}

// Write puts a draft on disk as <name>.ir.json and, unless irOnly, as the
// target device's own preset too. A target that takes no file - the Quad Cortex
// is fed through Cortex Cloud - keeps the draft alone, and says so in the
// report rather than failing: the neutral form is what a person types in.
func Write(result Result, outDir, target, model string, irOnly bool) (Written, error) {
	irPath := filepath.Join(outDir, result.Preset.Name+".ir.json")
	if err := xchange.WriteFile(irPath, result.Preset); err != nil {
		return Written{}, err
	}
	written := Written{Device: devices.Describe(target), Intermediate: irPath, Notes: result.Notes}
	if irOnly {
		return written, nil
	}
	family, writeModel := devices.WriteTarget(target, model)
	if strings.EqualFold(family, convert.DeviceQC) {
		written.NotCarried = []string{
			"the Quad Cortex takes presets through Cortex Cloud, not a file: the draft stops at the neutral preset",
		}
		return written, nil
	}
	if !devices.TakesPresetFile(target, model) {
		written.NotCarried = []string{fmt.Sprintf(
			"%s takes no preset file of the kind this tool writes: the draft stops at the neutral preset",
			written.Device)}
		return written, nil
	}
	converted, err := convert.Convert(convert.DeviceIR, family, irPath, outDir, writeModel, "")
	if err != nil {
		return Written{}, fmt.Errorf("write the %s preset: %w", target, err)
	}
	written.DeviceFile = converted.Path
	written.NotCarried = converted.Lost
	return written, nil
}
