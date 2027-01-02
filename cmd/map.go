package cmd

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/devices"
	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/xchange/convert"
)

func newMapCmd() *cobra.Command {
	var (
		from   string
		to     string
		out    string
		model  string
		serial string
	)
	cmd := &cobra.Command{
		Use:   "map <file>",
		Short: "Map a preset from one device to another",
		Long:  "Read a preset file for one device and write the equivalent preset for another, translating amp, cab and effect models through their shared \"inspired by\" hardware: any supported pair works, with a report of what did not travel. The source comes from --from or the file extension; the target from --to, or the opposite device (a .rig goes to a Mooer preset in the layout of --model, anything else back to a Gigboard .rig). Naming a model of the same family moves a preset between two Mooer models - a GE200 file onto a GE150 Pro - and a selector such as a delay subdivision or a cab mic travels with it, because both sides count the same list. A Quad Cortex .pb is a source only - the unit takes presets through Cortex Cloud, not a file.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runMap(cmd.OutOrStdout(), args[0], from, to, out, model, serial)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "source device (gigboard, mooer, gp200, thr, wazaair, nux, nux-mk2 or quad-cortex; inferred from the file extension when omitted, and refused when it contradicts the extension)")
	cmd.Flags().StringVar(&to, "to", "", "target device (gigboard, mooer, gp200, thr, wazaair, nux or nux-mk2; mooer for a .rig source and gigboard for any other when omitted)")
	cmd.Flags().StringVar(&out, "out", ".", "output directory")
	cmd.Flags().StringVar(&model, "model", "", "model to write when the target names several units: a Mooer model (ge150pro, ge200, ge150 or ge100pro; default ge150pro), a NUX Mighty unit (mightyplugpro, mightyspace or mighty40mk2; default mightyplugpro) or a Mighty Amp unit (mightylitemk2 or mighty8btmk2; default mightylitemk2)")
	cmd.Flags().StringVar(&serial, "serial", "", "Quad Cortex serial (9 characters) needed to decrypt a .pb; empty for a cloud file")
	return cmd
}

func runMap(w io.Writer, path, from, to, out, model, serial string) error {
	src, dst, err := resolveMapDevices(path, from, to)
	if err != nil {
		return err
	}
	// A preset can move between two models of one family - a GE200 file onto a
	// GE150 Pro, a GE150 file onto a GE100 Pro - because each model is a different
	// list and, for the classic GE150, a different layout. Without a model there is
	// nothing to move to, and the map would be a copy under another name.
	if devices.ID(src) == devices.ID(dst) && strings.TrimSpace(model) == "" {
		return fmt.Errorf("the source and the target are both %s: name the model it goes to with --model",
			devices.Describe(dst))
	}
	src, _ = devices.WriteTarget(src, "")
	dst, model = devices.WriteTarget(dst, model)
	if dst == mooerDevice && strings.TrimSpace(model) == "" {
		model = mooer.Default().Name
	}
	return dispatchMap(w, path, out, src, dst, model, serial)
}

func resolveMapDevices(path, from, to string) (string, string, error) {
	src := from
	if src == "" {
		src = inferDevice(path)
	} else if declared, known := convert.DeclaredSource(path); known && !strings.EqualFold(declared, from) {
		return "", "", fmt.Errorf("the file is a %s preset (%s), not %s: drop --from or correct it",
			declared, strings.ToLower(filepath.Ext(path)), from)
	}
	dst := to
	if dst == "" {
		if src == gigboardDevice {
			dst = mooerDevice
		} else {
			dst = gigboardDevice
		}
	}
	return src, dst, nil
}

func dispatchMap(w io.Writer, path, out, src, dst, model, serial string) error {
	result, err := convert.Convert(src, dst, path, out, model, serial)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(w, result.ReportText())
	return err
}

// inferDevice names the device a preset file belongs to.
func inferDevice(path string) string {
	return convert.SourceDevice(path)
}

// The CLI names of the devices it maps between; they are the ids device_list
// reports.
const (
	gigboardDevice = convert.DeviceGigboard
	mooerDevice    = convert.DeviceMooer
	gp200Device    = convert.DeviceGP200
	thrDevice      = convert.DeviceTHR
	wazaDevice     = convert.DeviceWaza
	nuxDevice      = convert.DeviceNUX
	qcDevice       = convert.DeviceQC
)
