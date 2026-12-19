package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-led/guitar-modeler-mcp/internal/fileutil"
	"github.com/d-led/guitar-modeler-mcp/internal/thr"
)

// newThrCmd groups the Yamaha THR commands. The MCP server has the same card as
// a tool; this is the path for a session where only the CLI is reachable.
func newThrCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "thr",
		Short: "Yamaha THR: write the setup card and the .thrl6p",
		Long: "Write a printable setup card for a Yamaha THR tone and, for the THR-II, the " +
			".thrl6p preset THR Remote imports. The knobs are the ones the chosen model " +
			"actually has, so a knob the model lacks is refused rather than written.",
	}
	cmd.AddCommand(newThrCardCmd(), newThrUsbCmd())
	return cmd
}

// thrCardArgs is the card command's state: the same selections and knobs the
// thr_setup_card tool takes.
type thrCardArgs struct {
	model      string
	name       string
	amp        string
	cab        string
	mod        string
	echo       string
	reverb     string
	note       string
	out        string
	compressor bool
	noiseGate  bool
	ampParams  thr.AmpParams
	modParams  thr.ModParams
	echoParams thr.EchoParams
	reverbArgs thr.ReverbParams
	compParams thr.CompressorParams
	gateParams thr.GateParams
}

func newThrCardCmd() *cobra.Command {
	a := &thrCardArgs{}
	cmd := &cobra.Command{
		Use:   "card",
		Short: "Write the THR setup card, and the .thrl6p for the THR-II",
		Long: "Write a printable HTML setup card for a THR tone and, on the THR-II, the " +
			".thrl6p preset file THR Remote imports. Selection names are resolved the way " +
			"the catalog writes them: an amp by its selector position (\"CLEAN CLASSIC\") or " +
			"by the real amplifier (\"Twin Reverb\").",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runThrCard(cmd, a)
		},
	}
	f := cmd.Flags()
	f.StringVar(&a.model, "model", "thr", "THR model: thr (THR-II), thr10, thr10c or thr10x")
	f.StringVar(&a.name, "name", "", "patch name")
	f.StringVar(&a.amp, "amp", "", "amp selector position, e.g. \"CLEAN CLASSIC\" (accepts \"Twin Reverb\")")
	f.StringVar(&a.cab, "cab", "", "THR-II cabinet, e.g. \"American 2x12\"")
	f.StringVar(&a.mod, "mod", "", "EFFECT: CHORUS, FLANGER, PHASER or TREMOLO")
	f.StringVar(&a.echo, "echo", "", "ECHO: Tape or \"Digital Delay\"")
	f.StringVar(&a.reverb, "reverb", "", "REVERB: Plate, Hall, Spring or Room")
	f.BoolVar(&a.compressor, "compressor", false, "switch the app compressor on")
	f.BoolVar(&a.noiseGate, "noise-gate", false, "switch the app noise gate on")
	f.IntVar(&a.ampParams.Gain, "gain", thr.Unset, "amp drive (0-100)")
	f.IntVar(&a.ampParams.Master, "master", thr.Unset, "amp master (0-100)")
	f.IntVar(&a.ampParams.Bass, "bass", thr.Unset, "amp bass (0-100)")
	f.IntVar(&a.ampParams.Mid, "mid", thr.Unset, "amp middle (0-100)")
	f.IntVar(&a.ampParams.Treble, "treble", thr.Unset, "amp treble (0-100)")
	f.IntVar(&a.modParams.Speed, "mod-speed", thr.Unset, "EFFECT speed (0-100)")
	f.IntVar(&a.modParams.Depth, "mod-depth", thr.Unset, "EFFECT depth (0-100)")
	f.IntVar(&a.modParams.PreDelay, "mod-predelay", thr.Unset, "EFFECT pre-delay (0-100)")
	f.IntVar(&a.modParams.Feedback, "mod-feedback", thr.Unset, "EFFECT feedback (0-100)")
	f.IntVar(&a.modParams.Mix, "mod-mix", thr.Unset, "EFFECT mix (0-100)")
	f.IntVar(&a.echoParams.Time, "echo-time", thr.Unset, "ECHO time in milliseconds")
	f.IntVar(&a.echoParams.Feedback, "echo-feedback", thr.Unset, "ECHO feedback (0-100)")
	f.IntVar(&a.echoParams.Bass, "echo-bass", thr.Unset, "ECHO bass (0-100)")
	f.IntVar(&a.echoParams.Treble, "echo-treble", thr.Unset, "ECHO treble (0-100)")
	f.IntVar(&a.echoParams.Mix, "echo-mix", thr.Unset, "ECHO mix (0-100)")
	f.IntVar(&a.reverbArgs.Decay, "reverb-decay", thr.Unset, "REVERB length (0-100)")
	f.IntVar(&a.reverbArgs.PreDelay, "reverb-predelay", thr.Unset, "REVERB pre-delay in milliseconds (Hall, Plate, Room)")
	f.IntVar(&a.reverbArgs.Tone, "reverb-tone", thr.Unset, "REVERB tone (0-100)")
	f.IntVar(&a.reverbArgs.Mix, "reverb-mix", thr.Unset, "REVERB mix (0-100); the wet amount")
	f.IntVar(&a.compParams.Sustain, "comp-sustain", thr.Unset, "compressor sustain (0-100)")
	f.IntVar(&a.compParams.Level, "comp-level", thr.Unset, "compressor level (0-100)")
	f.IntVar(&a.gateParams.Threshold, "gate-threshold", thr.Unset, "noise gate threshold (0-100)")
	f.IntVar(&a.gateParams.Decay, "gate-decay", thr.Unset, "noise gate decay (0-100)")
	f.StringVar(&a.note, "note", "", "prose for the bottom of the card")
	f.StringVar(&a.out, "out", ".", "output directory")
	return cmd
}

func runThrCard(cmd *cobra.Command, a *thrCardArgs) error {
	d, ok := thr.ModelByName(a.model)
	if !ok {
		return fmt.Errorf("unknown THR model %q", a.model)
	}
	resolved, err := d.Resolve(a.spec())
	if err != nil {
		return err
	}
	if strings.TrimSpace(resolved.Name) == "" {
		resolved.Name = "New Patch"
	}
	base := fileutil.SanitizeName(resolved.Name)
	cardPath := filepath.Join(a.out, base+"."+d.Name+".html")
	if err := fileutil.WriteFile(cardPath, []byte(d.SetupCardHTML(resolved))); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s setup card to %s\n", d.Display, cardPath) //nolint:errcheck // a write to stdout cannot be recovered
	if d.FileExchange {
		presetPath := filepath.Join(a.out, base+d.FileExt)
		if err := fileutil.WriteFile(presetPath, thr.MarshalThrl6p(resolved)); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Wrote %s preset to %s\n", d.Display, presetPath) //nolint:errcheck // see above
	}
	for _, caveat := range d.Caveats(resolved) {
		fmt.Fprintf(cmd.OutOrStdout(), "Note: %s\n", caveat) //nolint:errcheck // see above
	}
	return nil
}

// spec is the flag state as the device package takes it.
func (a *thrCardArgs) spec() thr.Spec {
	s := thr.NewSpec()
	s.Name = a.name
	s.Amp = a.amp
	s.Cab = a.cab
	s.Mod = a.mod
	s.Echo = a.echo
	s.Reverb = a.reverb
	s.Compressor = a.compressor
	s.NoiseGate = a.noiseGate
	s.AmpParams = a.ampParams
	s.ModParams = a.modParams
	s.EchoParams = a.echoParams
	s.ReverbParams = a.reverbArgs
	s.CompParams = a.compParams
	s.GateParams = a.gateParams
	s.Note = a.note
	return s
}
