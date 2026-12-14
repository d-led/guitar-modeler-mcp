# Listen, build, test, refine

A tone is an experiment: something you heard, something you wrote down, something
you played, and something you changed. This page follows that loop with the
commands that close it - for a person working alone, and for a person checking
whether a model actually hears what it claims to.

The occasion is the current crop of audio-native assistants (the rumours around
an "Astra" generation are the latest), but nothing here depends on one. The
tool's job is the part ears cannot repeat the same way twice: measurements in
canonical units, preset files each supported device can read, and a record of
what changed between two takes.

## The control take

Before anything else, record one performance and treat it as the control:

- 8 to 15 seconds of one instrument, DI or close-mic, with three articulations -
  palm-muted chugs, an open chord held for its tail, and a single-note bend.
- Play it once. Every later test replays this take through one change, so a
  difference in the result belongs to the change, not to your hands.
- Level-match before comparing anything. A louder take reads as a better one to
  people and to models; `analyze` reports integrated LUFS, true peak and
  loudness range so you can see the difference and remove it.

## Attaching the server to a model

You do not give this tool your model key, and it never asks for one. The model is
an MCP client; this binary is the server it spawns:

    guitar-modeler-mcp serve                           # MCP over stdio - what the client runs
    guitar-modeler-mcp mcp install                     # write the registration (VS Code profile)
    guitar-modeler-mcp mcp install --target workspace  # .vscode/mcp.json in this folder
    guitar-modeler-mcp mcp install --print             # show the entry without writing it

The entry a client needs is the same everywhere:

```json
{
  "servers": {
    "guitar-modeler-mcp": {
      "type": "stdio",
      "command": "/absolute/path/to/guitar-modeler-mcp",
      "args": ["serve"]
    }
  }
}
```

A client that can spawn a local process uses that entry as it is. A client that
attaches over a URL needs the transport its own documentation describes; nothing
here becomes a hosted service and nothing here holds a credential. The key, the
account and the billing stay in the model's client, on the user's side.

## 1. Listen

    guitar-modeler-mcp analyze take.wav --input di        # the profile: numbers, not impressions
    guitar-modeler-mcp analyze take.wav --describe        # the recording's shape: timeline, stops
    guitar-modeler-mcp analyze take.wav --suggest         # the front-panel knobs it implies
    guitar-modeler-mcp analyze take.wav --recipe          # the same reading as a recipe

Read the profile as claims with units: a gain class from the harmonic slope, a
delay time in milliseconds or `fx.unmeasured` saying the recording did not expose
one, a room time in seconds or nothing, `gap_level_db` for what fills the space
between notes. Effects are measured, never inferred, so an absent reading is
information: it says the take cannot answer that question, and the next take
must be played differently to answer it.

If a model is listening too, it can call `analyze_audio` itself - but for the
test, give it the file blind: no file name, no chain description. Ask for
structured claims: which categories changed, in which direction, how sure it is,
and permission to say "cannot tell". The profile is the ground truth those claims
are scored against. The server answers with numbers and files; it never calls a
model.

**Done when** you can say what the take is, in units, and what it refuses to say.

## 2. Build

    guitar-modeler-mcp sketch take.wav --device gp200 --name "Riff A"
    guitar-modeler-mcp configure --gain edge --room "small room" --echo slapback --device ge150pro
    guitar-modeler-mcp recipe search slapback
    guitar-modeler-mcp recipe apply "Rockabilly Slapback" --device ge150pro
    guitar-modeler-mcp recipe harvest my-preset.rig --library shelf.json

Each draft writes the neutral preset (`.ir.json`) and, for a device this tool
writes, that device's own file. The notes say what stood in and why: a cabinet
nobody measured, a catalog that does not tag its amps by gain, a knob the device
lacks. Those notes are the assumptions your test is about to check.

**Done when** `guitar-modeler-mcp validate "Riff A.ir.json"` says the chain plays as drawn, and
(for a Gigboard rig) `guitar-modeler-mcp level <file>.rig` finds the output sane.

## 3. Test

Put the file on the device, play the control take through it, record with the
same interface gain, and normalize to the same loudness as the control.

Offline checks first, because they are cheaper than a microphone:

    guitar-modeler-mcp read "Riff A.mo"                  # the file as the neutral chain, block by block
    guitar-modeler-mcp diff old.rig new.rig              # field by field, keyed by JSON path
    guitar-modeler-mcp compare take-a.wav take-b.wav     # is this the same take with only the level moved?

`compare` answers one question only - whether two recordings are the same
performance - so it catches a re-capture that drifted, before you blame the
preset for it.

Then the blind A/B, if a model is in the loop: both files, no names, one fresh
session per pair, the same structured questions as in step 1. Run the pair
twice - blind first, then again with the profiles in hand - to see whether the
numbers improve its answer or merely agree with it. Score five things:

| Dimension | Ground truth | The question |
| --- | --- | --- |
| Which categories changed | the preset diff | did it flag the block that changed, without inventing untouched ones? |
| Direction | canonical knob values | did it get the sign right - more gain, faster rate, darker cut? |
| Order and routing | the neutral chain | did it place a drive before or after a delay, and say which? |
| Agreement with measurement | `analyze` output | when the tool measures 375 ms, does the model agree or contradict hard data? |
| Calibration | pairs where nothing changed | does it report "no change" rather than invent a phantom tweak? |

Include pairs where the two files are identical, or differ only in level. A
model that scores well on changes and poorly on identical pairs is guessing.

**Done when** every difference in the result is attributable to the one thing
you changed, and you can name which of the model's claims the audio supports.

## 4. Refine

Change one thing - drive before the delay rather than after, a different
microphone, less presence - then run steps 1 to 3 again on the same control.

    guitar-modeler-mcp recipe harvest "Riff A.rig" --library shelf.json   # write down what worked
    guitar-modeler-mcp map "Riff A.rig" --to gp200 --out ./gp200          # carry it to another device
    guitar-modeler-mcp report --rig "Riff A.rig" --out ./reports          # a card a person can read

Keep the notebook in the same shape as the loop: take, profile, preset,
recording, verdict, next change. A verdict that cites its numbers can be checked
by somebody else; "it sounds better" cannot.

**Done when** the ears, the measurements, and - if used - the model agree, or the
disagreement is written down with the take that shows it.

## A worked loop

A player records a phrase through an amp and wants it on a GE150 Pro:

    guitar-modeler-mcp analyze riff-take.wav --input mic
    #   gain: edge (harmonic slope), delay: 375 ms, room: 1.6 s, gap_level_db: -9

    guitar-modeler-mcp sketch riff-take.wav --device ge150pro --name "Riff A"
    #   Riff A.ir.json + Riff A.mo, and a note: the cab is the cabinet of the
    #   amp's own make, because a recording does not say which one was played

    guitar-modeler-mcp validate "Riff A.ir.json"          # the chain plays as drawn
    guitar-modeler-mcp read "Riff A.mo"                   # 375 ms landed on the delay; reverb decay?

The take answered two questions and left one open, so the next take is played
with an exposed note-off - a chord that stops - which is what a room time needs.
The preset is not "wrong"; the recording was asked a question it could not answer.

## What this loop does not do

- It does not ask for, hold or transmit a model key, and it does not call a
  model. It is the server the model calls; the key and the account stay in the
  client. Scoring stays a judgement - the tools supply the readings and the
  files, and the verdict is checked against them.
- It does not upload to the Quad Cortex; that unit takes presets through Cortex
  Cloud, not a file.
- It does not infer an effect the recording did not expose. `fx.unmeasured` is a
  statement about the take, not a defect in the tool.
- It does not turn a model's answer into a measurement. A claim is a claim until
  a take and a number agree with it.

The same steps are MCP tools - `analyze_audio`, `sketch_preset`, `recipe`,
`map_preset`, `validate_preset`, `read_preset` - so attach the server to a model
(`guitar-modeler-mcp mcp install`) and it can run the loop itself: measure, draft,
validate, map. What it cannot do is make a claim true; that still takes a take and
a number.
