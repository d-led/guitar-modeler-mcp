package tools

import (
	"context"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
	"github.com/d-led/guitar-modeler-mcp/internal/mcp"
	"github.com/d-led/guitar-modeler-mcp/internal/recipe"
	"github.com/d-led/guitar-modeler-mcp/internal/voicing"
)

type catalogItem struct {
	Index      int    `json:"index"`
	ID         int    `json:"id,omitempty"`
	Name       string `json:"name"`
	InspiredBy string `json:"inspired_by,omitempty"`
}

func (r *Registrar) registerCommonTools(s *mcp.Server) {
	r.registerSketchTool(s)
	r.registerRecipeTool(s)
	r.registerValidateTool(s)
	r.registerReadTool(s)
	r.registerModelsTool(s)
	s.Register(mcp.Tool{
		Name:        "get_guide",
		Description: "Return the agent guide, in three depths, because a caller's context is finite: `brief` is the short rule sheet (about 1.4 kB), `core` the opening plus a chapter index (about 18 kB, the default), and `full` the whole guide (about 83 kB - only when a person asked for it). It says how each device's signal chain works, the parallel routing constraints, the effect categories and the workflow, and it explains the profile field by field, including which readings the capture or the codec can fake. Call `brief` before a small task, `core` before designing a chain by hand, and one chapter with `topic` (ids come back in the core) before a step you are unsure about: `audio-analysis` before reading a profile, `choosing-effects` before picking an effect, a device chapter before writing its file.",
		InputSchema: objectSchema(map[string]any{
			"topic": stringSchema("Optional chapter id from the index, e.g. audio-analysis, choosing-effects, chain. Ignored when depth is full."),
			"depth": stringSchema("Optional depth when no topic is given: brief (about 1.4 kB), core (default, about 18 kB) or full (about 83 kB)."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			return guideText(argString(args, "topic"), argString(args, "depth"))
		},
	})
	s.Register(mcp.Tool{
		Name:        "analyze_audio",
		Description: "Analyze a monophonic guitar or bass WAV file into a device-independent tone profile: instrument class, pickup position, harmonic structure, frequency balance including how far the recording itself extends (usable_bandwidth_hz), dynamics, time-based effects and the delivery level (integrated LUFS, true peak in dBTP, loudness range per EBU R128), in canonical units. Read one channel with `channel`: `side` subtracts the two sides, cancelling centred bass and drums and keeping panned guitars, which is the cheapest way to measure the guitar in a mix. `start_seconds` and `duration_seconds` analyse one passage, and they are part of the claim: the same riff reads a different harmonic richness over 30 s and over the whole file, so name the window. The runtime is estimated first; a sample over max_seconds is refused instead of started. Set estimate_only to get just the estimate. Feed the profile to the catalog and design tools to build a recipe; the `uncertain` list names what to ask the player. Set suggest to get the front-panel knobs the profile implies (gain, bass, mid, treble, presence, mid_hz), each with the measurement behind it, the caveats that apply and, per device, which knobs that device has no control for — use those values instead of guessing knob positions. The loudness numbers are delivery levels against full scale: use them for a bounce or a streaming target, never as amp gain. Effects are measured, never inferred, and `fx.unmeasured` says where the recording did not let them be: `delay_ms` comes from repeats when they separate (with `feedback_db`, `wet_mix_db`) or, when the notes run together, from the comb an echo carves into the spectrum (up to about 370 ms, time only — a figure that repeats one identical note reads as a delay because that waveform is one); `reverb_rt60_s` is a tail fitted after an exposed note-off, with `drr_db` its direct-to-tail ratio and `reverb_damping` the high band's decay over the low band's — and under about 0.3 s the fit is the note stopping rather than a room; `tremolo_rate_hz` and `tremolo_depth` need one rate to dominate the envelope, so a riff's bar swing is not an effect; `gap_level_db` is the level between the notes — about -15 dB dry, a few dB when a room, a delay or legato playing fills them. Read `fx.unmeasured` before telling anyone a part is dry.",
		InputSchema: objectSchema(map[string]any{
			"file":             stringSchema("Path to a WAV, RF64 or FLAC file."),
			"input":            stringSchema("Capture kind: di, amp, mic, or mix. Expected audio is one instrument, single notes or a monophonic phrase; mix skips pitch and pickup."),
			"pickup":           stringSchema("Optional pickup used: bridge, middle or neck."),
			"channel":          stringSchema("Optional channel to read: mix (default), left, right or side (L-R, which cancels centred bass and drums and keeps panned guitars)."),
			"start_seconds":    numberSchema("Optional seconds to skip from the beginning of the file."),
			"duration_seconds": numberSchema("Optional length in seconds to analyse after start_seconds (omit for the rest of the file)."),
			"note":             stringSchema("Optional free-form note about the sample."),
			"max_seconds":      numberSchema("Refuse the sample when its estimated analysis time exceeds this many seconds (default 90)."),
			"estimate_only":    boolSchema("Return only the runtime estimate, without analysing."),
			"recipe":           boolSchema("Return the device-independent recipe (gain class and ingredients) instead of the raw profile; each fx ingredient carries the measurement as numbers under `params` (time_ms, feedback_db, wet_db, rt60_s, damping, rate_hz, depth, flatness), so a device block is set from the values and not from the reason sentence."),
			"suggest":          boolSchema("Return the front-panel knobs the profile implies, with reasons, caveats and a per-device view."),
		}),
		Handler: func(ctx context.Context, args map[string]any) (string, error) {
			path := argString(args, "file")
			kind, err := audio.ParseInputKind(argString(args, "input"))
			if err != nil {
				return "", err
			}
			channel, err := audio.ParseChannelKind(argString(args, "channel"))
			if err != nil {
				return "", err
			}
			provenance := audio.Provenance{
				Input:          kind,
				PickupPosition: argString(args, "pickup"),
				Note:           argString(args, "note"),
			}
			if argBool(args, "estimate_only", false) {
				signal, err := audio.OpenAudio(path)
				if err != nil {
					return "", err
				}
				return marshal(audio.EstimateWork(signal, provenance, audio.DefaultConfig))
			}
			maxSeconds := float64(audio.DefaultMaxEstimatedSeconds)
			if requested := argFloat(args, "max_seconds"); requested > 0 {
				maxSeconds = requested
			}
			profile, err := audio.AnalyzeFile(ctx, path, provenance, audio.FileOptions{
				Channel:             channel,
				Start:               audio.Seconds(argFloat(args, "start_seconds")),
				Length:              audio.Seconds(argFloat(args, "duration_seconds")),
				MaxEstimatedSeconds: maxSeconds,
			})
			if err != nil {
				return "", err
			}
			if argBool(args, "recipe", false) {
				return marshal(recipe.FromProfile(profile))
			}
			if argBool(args, "suggest", false) {
				return marshal(voicing.Suggest(profile))
			}
			return marshal(profile)
		},
	})
	s.Register(mcp.Tool{
		Name:        "compare_audio",
		Description: "Null-test two recordings of the same take, such as a reamp or a bounce against its source: analyze both with the same capture kind, compare every gain-invariant measurement against its own repeatability, and report the level difference in LU and dB. `same` is true only when nothing moved and no field is measured on one side alone; `differing` names the entries that did, so a tone change is not read as a level change. Compare takes recorded the same way (same input kind and pickup), or the difference is the capture, not the take.",
		InputSchema: objectSchema(map[string]any{
			"file_a":           stringSchema("Path to the first WAV, RF64 or FLAC file."),
			"file_b":           stringSchema("Path to the second WAV, RF64 or FLAC file."),
			"input":            stringSchema("Capture kind of both files: di, amp, mic, or mix."),
			"pickup":           stringSchema("Optional pickup used in both files: bridge, middle or neck."),
			"channel":          stringSchema("Optional channel to read in both files: mix (default), left, right or side."),
			"start_seconds":    numberSchema("Optional seconds to skip in both files."),
			"duration_seconds": numberSchema("Optional length in seconds of both files."),
			"max_seconds":      numberSchema("Refuse a file when its estimated analysis time exceeds this many seconds (default 90)."),
		}),
		Handler: compareAudio,
	})
	s.Register(mcp.Tool{
		Name:        "describe_audio",
		Description: "Report a recording's shape without measuring a tone on it: a 100 ms level timeline, where the performance stops (near-silence runs of 50 ms or more), the lags its envelope repeats at, how hot the file is (integrated LUFS, true peak) and how wide it is (correlation, side-to-mid in dB — far below about -20 dB means everything is centred, so reading a channel would gain nothing). Use it to choose the window to analyse and to tell a legato take from one with space; a stop's neighbours are where a reverb tail lives. The repeat lags are a hint and nothing more: two players and one echo look identical in an envelope, so analyze_audio reads the delay instead, from the repeats when they separate and from the spectral comb when they do not.",
		InputSchema: objectSchema(map[string]any{
			"file": stringSchema("Path to a WAV, RF64 or FLAC file."),
		}),
		Handler: func(_ context.Context, args map[string]any) (string, error) {
			signal, err := audio.OpenAudio(argString(args, "file"))
			if err != nil {
				return "", err
			}
			return marshal(audio.Describe(signal))
		},
	})
}

// compareAudio analyzes two files with the same capture context and null-tests
// them against each other.
func compareAudio(ctx context.Context, args map[string]any) (string, error) {
	kind, err := audio.ParseInputKind(argString(args, "input"))
	if err != nil {
		return "", err
	}
	provenance := audio.Provenance{Input: kind, PickupPosition: argString(args, "pickup")}
	channel, err := audio.ParseChannelKind(argString(args, "channel"))
	if err != nil {
		return "", err
	}
	maxSeconds := float64(audio.DefaultMaxEstimatedSeconds)
	if requested := argFloat(args, "max_seconds"); requested > 0 {
		maxSeconds = requested
	}
	opts := audio.FileOptions{
		Channel:             channel,
		Start:               audio.Seconds(argFloat(args, "start_seconds")),
		Length:              audio.Seconds(argFloat(args, "duration_seconds")),
		MaxEstimatedSeconds: maxSeconds,
	}
	a, err := audio.AnalyzeFile(ctx, argString(args, "file_a"), provenance, opts)
	if err != nil {
		return "", err
	}
	b, err := audio.AnalyzeFile(ctx, argString(args, "file_b"), provenance, opts)
	if err != nil {
		return "", err
	}
	return marshal(audio.Compare(a, b))
}
