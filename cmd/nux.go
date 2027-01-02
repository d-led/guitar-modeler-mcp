package cmd

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/nux"
	"github.com/d-led/guitar-modeler-mcp/internal/nuxcard"
)

// newNuxCmd groups the NUX Mighty commands: dial a tone straight into a preset
// file, and render the printable setup card of a preset.
func newNuxCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nux",
		Short: "NUX Mighty: dial a tone into a preset and render its setup card",
		Long: "Design a NUX Mighty preset from model names and knob values, or render the " +
			"printable setup card of a preset this tool or the app wrote. The unit decides " +
			"the file: a QR link for the Mighty 40 MKII, the MightyAmp patch container for " +
			"the Plug Pro and the Space.",
	}
	cmd.AddCommand(newNuxDesignCmd(), newNuxCardCmd())
	return cmd
}

// nuxDesignArgs is the design command's state.
type nuxDesignArgs struct {
	model string
	name  string
	amp   string
	cab   string
	tempo int
	level int
	fx    []string
	note  string
	out   string
}

func newNuxDesignCmd() *cobra.Command {
	a := &nuxDesignArgs{level: nux.UnsetLevel}
	cmd := &cobra.Command{
		Use:   "design",
		Short: "Dial a tone into a Mighty preset file, with its setup card",
		Long: "Write a NUX Mighty preset from the models it runs. --amp and --cab name one " +
			"block each; --fx names an effect, optionally with knobs as MODEL:Knob=Value: " +
			"`--fx \"Rose Comp:Level=75,Sustain=35\"`. Every knob not named stays at its " +
			"model's default.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runNuxDesign(cmd, a)
		},
	}
	f := cmd.Flags()
	f.StringVar(&a.model, "model", "mightyplugpro", "the unit (mightyplugpro, mightyspace or mighty40mk2)")
	f.StringVar(&a.name, "name", "", "preset name")
	f.StringVar(&a.amp, "amp", "", "amp model, e.g. \"Tweedy\"")
	f.StringVar(&a.cab, "cab", "", "cabinet model, e.g. \"DR112\" (units with cabinets)")
	f.StringArrayVar(&a.fx, "fx", nil, "effect to switch on: MODEL or MODEL:Knob=Value,...")
	f.IntVar(&a.tempo, "tempo", 0, "preset tempo in BPM")
	f.IntVar(&a.level, "level", nux.UnsetLevel, "patch level position 0-100 (50 = 0 dB)")
	f.StringVar(&a.note, "note", "", "prose for the bottom of the setup card")
	f.StringVar(&a.out, "out", ".", "output directory")
	return cmd
}

func runNuxDesign(cmd *cobra.Command, a *nuxDesignArgs) error {
	unit, ok := nux.ModelByName(a.model)
	if !ok {
		return fmt.Errorf("unknown NUX Mighty unit %q", a.model)
	}
	spec, err := nuxSpec(a)
	if err != nil {
		return err
	}
	preset, err := nux.Build(unit.Tables(), spec)
	if err != nil {
		return err
	}
	if strings.TrimSpace(preset.Name) == "" {
		preset.Name = "New Preset"
	}
	base := fileutil.SanitizeName(preset.Name)
	presetPath := filepath.Join(a.out, base+unit.FileExt)
	if err := nux.WriteFor(presetPath, unit, preset); err != nil {
		return err
	}
	cardPath := filepath.Join(a.out, base+".nux.html")
	if err := fileutil.WriteFile(cardPath, []byte(nux.SetupCardHTML(unit.Tables(), unit, preset, a.note))); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s preset to %s\n", unit.Display, presetPath)   //nolint:errcheck // a write to stdout cannot be recovered
	fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s setup card to %s\n", unit.Display, cardPath) //nolint:errcheck // see above
	return nil
}

// nuxSpec turns the design flags into the blocks to build, the amp and cabinet
// first and the effects after them.
func nuxSpec(a *nuxDesignArgs) (nux.Spec, error) {
	spec := nux.Spec{Name: strings.TrimSpace(a.name), Level: a.level}
	if a.tempo > 0 {
		spec.Tempo = uint16(a.tempo) // #nosec G115 -- a tempo in BPM is positive and small
	}
	for _, named := range append([]string{a.amp, a.cab}, a.fx...) {
		if strings.TrimSpace(named) == "" {
			continue
		}
		block, err := parseNuxBlock(named)
		if err != nil {
			return nux.Spec{}, err
		}
		spec.Blocks = append(spec.Blocks, block)
	}
	return spec, nil
}

// parseNuxBlock reads "MODEL" or "MODEL:Knob=Value,Knob=Value".
func parseNuxBlock(text string) (nux.Block, error) {
	model, knobs, _ := strings.Cut(text, ":")
	block := nux.Block{Model: strings.TrimSpace(model)}
	if strings.TrimSpace(knobs) == "" {
		return block, nil
	}
	block.Params = map[string]float64{}
	for _, pair := range strings.Split(knobs, ",") {
		key, value, ok := strings.Cut(pair, "=")
		if !ok {
			return nux.Block{}, fmt.Errorf("knob %q of %s is not Knob=Value", strings.TrimSpace(pair), block.Model)
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
		if err != nil {
			return nux.Block{}, fmt.Errorf("knob %s of %s: %q is not a number", strings.TrimSpace(key), block.Model, value)
		}
		block.Params[strings.TrimSpace(key)] = v
	}
	return block, nil
}

// nuxCardArgs is the card command's state.
type nuxCardArgs struct {
	model string
	note  string
	out   string
}

func newNuxCardCmd() *cobra.Command {
	a := &nuxCardArgs{}
	cmd := &cobra.Command{
		Use:   "card <preset>",
		Short: "Write the printable setup card of a Mighty preset",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runNuxCard(cmd, a, args[0])
		},
	}
	f := cmd.Flags()
	f.StringVar(&a.model, "model", "", "the unit a .mppropatch or .mspatch patch belongs to; a QR link carries its unit's id")
	f.StringVar(&a.note, "note", "", "prose for the bottom of the card")
	f.StringVar(&a.out, "out", ".", "output directory")
	return cmd
}

func runNuxCard(cmd *cobra.Command, a *nuxCardArgs, path string) error {
	card, err := nuxcard.ForFile(path, a.model, a.note)
	if err != nil {
		return err
	}
	cardPath := filepath.Join(a.out, fileutil.SanitizeName(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))+".nux.html")
	if err := fileutil.WriteFile(cardPath, []byte(card.HTML)); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s setup card to %s\n", card.Unit, cardPath) //nolint:errcheck // a write to stdout cannot be recovered
	return nil
}
