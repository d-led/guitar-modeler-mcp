package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/mooer"
	"github.com/d-led/guitar-modeler-mcp/internal/presetmap"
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
		Long:  "Read a preset file for one device and write the equivalent preset for the other, translating amp, cab and effect models through their shared \"inspired by\" hardware. A .rig is written in the layout of the Mooer model named by --model, or as a Valeton GP-200 .prst, a Yamaha THR-II .thrl6p or a BOSS Waza Air .tsl with --to, each with a report of what did not travel; a .mo, .prst, .thrl6p, .tsl or .pb is read back into a Gigboard .rig.",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return runMap(args[0], from, to, out, model, serial)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", "source device (gigboard, mooer, gp200, thr, wazaair or quad-cortex; inferred from the file extension when omitted)")
	cmd.Flags().StringVar(&to, "to", "", "target device (gigboard, mooer, gp200, thr or wazaair; the opposite of the source when omitted)")
	cmd.Flags().StringVar(&out, "out", ".", "output directory")
	cmd.Flags().StringVar(&model, "model", "ge150pro", "Mooer model to write when mapping a .rig (ge150pro, ge200, ge150 or ge100pro)")
	cmd.Flags().StringVar(&serial, "serial", "", "Quad Cortex serial (9 characters) needed to decrypt a .pb; empty for a cloud file")
	return cmd
}

func runMap(path, from, to, out, model, serial string) error {
	a, err := newApp()
	if err != nil {
		return err
	}
	src, dst, err := resolveMapDevices(path, from, to)
	if err != nil {
		return err
	}
	return dispatchMap(a, path, out, src, dst, model, serial)
}

func resolveMapDevices(path, from, to string) (string, string, error) {
	src := from
	if src == "" {
		src = inferDevice(path)
	}
	dst := to
	if dst == "" {
		if src == presetmap.DeviceGigboard {
			dst = presetmap.DeviceMooer
		} else {
			dst = presetmap.DeviceGigboard
		}
	}
	if src == dst {
		return "", "", fmt.Errorf("source and target device are both %q", src)
	}
	return src, dst, nil
}

func dispatchMap(a *app, path, out, src, dst, model, serial string) error {
	conversions := map[string]func() error{
		presetmap.DeviceGigboard + "->" + presetmap.DeviceMooer: func() error {
			return mapGigboardToMooer(a, path, out, src, dst, model)
		},
		presetmap.DeviceMooer + "->" + presetmap.DeviceGigboard: func() error {
			return mapMooerToGigboard(a, path, out, src, dst)
		},
		presetmap.DeviceGigboard + "->" + gp200Device: func() error {
			return printConversion(convert.GigboardToGP200, path, out)
		},
		gp200Device + "->" + presetmap.DeviceGigboard: func() error {
			return printConversion(convert.GP200ToGigboard, path, out)
		},
		presetmap.DeviceGigboard + "->" + thrDevice: func() error {
			return printConversion(convert.GigboardToTHR, path, out)
		},
		thrDevice + "->" + presetmap.DeviceGigboard: func() error {
			return printConversion(convert.THRToGigboard, path, out)
		},
		presetmap.DeviceGigboard + "->" + wazaDevice: func() error {
			return printConversion(convert.GigboardToWaza, path, out)
		},
		wazaDevice + "->" + presetmap.DeviceGigboard: func() error {
			return printConversion(convert.WazaToGigboard, path, out)
		},
		qcDevice + "->" + presetmap.DeviceGigboard: func() error {
			result, err := convert.QCToGigboard(path, out, serial)
			if err != nil {
				return err
			}
			fmt.Print(result.ReportText())
			return nil
		},
	}
	run, ok := conversions[src+"->"+dst]
	if !ok {
		return fmt.Errorf("unsupported mapping %s -> %s", src, dst)
	}
	return run()
}

// printConversion runs a whole-preset conversion and prints its report.
func printConversion(convertFn func(string, string) (convert.Result, error), path, out string) error {
	result, err := convertFn(path, out)
	if err != nil {
		return err
	}
	fmt.Print(result.ReportText())
	return nil
}

func mapGigboardToMooer(a *app, path, out, src, dst, model string) error {
	m, ok := mooer.ModelByName(model)
	if !ok {
		return fmt.Errorf("unknown Mooer model %q; see 'device list'", model)
	}
	if !m.FileExchange {
		return fmt.Errorf("the %s does not exchange preset files", m.Display)
	}
	file, err := readRigFile(path)
	if err != nil {
		return err
	}
	p, err := presetmap.NewTable(a.cat, m).GigboardToMooer(file)
	if err != nil {
		return err
	}
	outPath := filepath.Join(out, sanitizeName(p.Name)+m.FileExt)
	if err := mooer.WriteMOFile(m, outPath, p); err != nil {
		return err
	}
	fmt.Printf("Mapped %s -> %s (%s): %s\n", src, dst, m.Display, outPath)
	return nil
}

func mapMooerToGigboard(a *app, path, out, src, dst string) error {
	detection, err := mooer.DetectMOFile(path)
	if err != nil {
		return err
	}
	p, err := mooer.ReadMOFile(detection.Model, path)
	if err != nil {
		return err
	}
	spec, err := presetmap.NewTable(a.cat, detection.Model).MooerToGigboard(p)
	if err != nil {
		return err
	}
	file, err := a.builder.Build(spec)
	if err != nil {
		return err
	}
	outPath, err := file.Write(out)
	if err != nil {
		return err
	}
	fmt.Printf("Mapped %s (%s) -> %s: %s\n", src, detection.Model.Display, dst, outPath)
	return nil
}

func inferDevice(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mo":
		return presetmap.DeviceMooer
	case ".prst":
		return gp200Device
	case ".thrl6p":
		return thrDevice
	case ".tsl":
		return wazaDevice
	case ".pb":
		return qcDevice
	default:
		return presetmap.DeviceGigboard
	}
}

// gp200Device is the CLI name of the Valeton GP-200 target.
const gp200Device = "gp200"

// thrDevice is the CLI name of the Yamaha THR target.
const thrDevice = "thr"

// wazaDevice is the CLI name of the BOSS Waza Air target.
const wazaDevice = "wazaair"

// qcDevice is the CLI name of the Quad Cortex source.
const qcDevice = "quad-cortex"

func sanitizeName(name string) string {
	if name == "" {
		return "preset"
	}
	return strings.ReplaceAll(name, "/", "-")
}
