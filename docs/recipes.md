# Recipes: finding one, and adding one

A recipe is a tone written down rather than read off a device: a gain class, the
ingredients a tone is built from, the numbers between them, and a note saying
where those numbers come from. Applying one drafts the preset through the same
path a recording takes, so the target device's own models and limits apply.

The content is ours. Every parameter was dialled here, on our own takes or on the
published quick-reference sheets cited in an entry's note. Nothing in the shelf
is copied from somebody else's preset collection, and a contribution that is
cannot be taken.

## Finding one by an idea

    guitar-modeler-mcp recipe search ping pong
    guitar-modeler-mcp recipe search slapback
    guitar-modeler-mcp recipe search swell

The search answers the words a player types when they do not know what the shelf
calls it. The best match comes first and says which of the words it answered; a
word no recipe knows is named on the error stream, so an idea the shelf has never
had is said out loud rather than answered with an empty list. `guitar-modeler-mcp recipe list`
shows the whole shelf, and narrows it when given words every entry has to match.

Words are matched at their start, so `slap` finds *Rockabilly Slapback* and `ping`
does not find a note about damping.

## Applying one

    guitar-modeler-mcp recipe apply "Panning Delays" --device ge150pro
    guitar-modeler-mcp recipe apply "Ambient Swell" --device gp200 --from take.wav

`--from` sets the front-panel knobs from a recording, so the recipe supplies the
chain and the take supplies the amp's settings; without it the device's own
defaults stand and the draft says so. `--amp` / `--cab` override what the gain
class or the catalog's order would have picked, and `--ir-only` writes the
neutral preset and no device file.

## Adding one

The shelf is `internal/recipes/data/`. One file per idea — a contribution is a
new file, not an edit of a shared one — and a file may hold several entries:

```json
[
  {
    "name": "Panning Delays",
    "version": 1,
    "tags": ["delay", "stereo", "rhythm", "space"],
    "keywords": ["ping pong", "delays that bounce", "stereo delay"],
    "when": "Reach for it when the repeats should answer each other across the field.",
    "note": "Where the numbers come from, in your own words.",
    "recipe": {
      "gain_class": "edge",
      "instrument": "guitar",
      "ingredients": [
        {"kind": "amp", "tag": "edge", "reason": "why this amp class"},
        {"kind": "fx", "tag": "delay", "name": "PINGPONG",
         "ref": "Stereo Ping-Pong Delay", "reason": "why this effect",
         "params": {"time_ms": 375}}
      ]
    }
  }
]
```

What the build holds a contribution to, so a wrong entry is caught here rather
than in somebody's editor:

- `note` says where the numbers come from; `keywords` and `when` are what a
  search answers, so a recipe nobody can find by its idea is not finished.
- every keyword finds its own entry, and no two shipped files name the same
  recipe.
- the entry drafts on **every device that takes a preset file**, as a playable
  chain, and the file each device writes reads back with that device's own
  decoder (`TestEveryRecipeInTheShelfReachesEveryDevice`).

## Making an idea travel

A recipe is portable because it names **hardware or numbers, never one device's
model**. Two ways to say the same thing, in order of preference:

1. **Name the hardware.** An effect ingredient's `name` and `ref` are matched
   against what each catalog says its models stand for, so *Stereo Ping-Pong
   Delay* is drafted as the GP-200's `Ping Pong` and the Mooer family's
   `PINGPONG`, and a device without one gets its nearest delay and says so. A tie
   between two models that hold the same measured values goes to the named
   hardware; a model that holds *more* of the numbers still wins, so a named
   hardware never costs a measurement.
2. **Name the numbers.** `time_ms`, `rt60_s`, `rate_hz`, `gain` and the rest of
   `recipe.ParamNames()` are in canonical units, and each device knob takes a
   value only when it measures the same thing. Arithmetic belongs in the note:
   a dotted eighth at 120 BPM is 375 ms, and the rail that carries it is the
   recipe's `tempo_bpm`.

Model tags choose what is left: `clean`, `edge`, `crunch`, `highgain`, `drive`,
`fuzz`, `delay`, `reverb`, `tremolo`, and `bassamp` for a bass amp.

## What a recipe cannot say yet

- **One echo and one room per recipe, one effect of each kind.** Most devices
  here have one delay block and one reverb block, so a second delay would be a
  chain they cannot hold; the library and the configurator hold one of each, and
  the build refuses a shipped entry that names two effects of one kind
  (`TestNoRecipeInTheShelfAsksForTwoOfOneKind`). The Gigboard's eleven chain
  slots are free and take a second delay, and a draft onto a fixed chain reports
  the block it could not place rather than dropping it. A panning delay is one
  *model* that pans its repeats (`PINGPONG`, `Ping Pong`, `Panner`), not two
  delays placed left and right. A part that wants a plate behind it and only on
  the neck, or two amps at once, is written by hand in the neutral preset.

## Your own tones

`guitar-modeler-mcp recipe harvest <preset>` reads a preset you already play into an entry: every
block keeps the model it came from and the hardware that model stands for, so it
crosses to any device. With `--library shelf.json` it adds the entry to your own
file, and `--library` on `list`, `search`, `show` and `apply` searches your shelf
beside the shipped one; a personal entry of the same name wins.
