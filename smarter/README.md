# smarter

The chat's second matcher. Same vocabulary, same conversation, same written
preset as `guitar-modeler-mcp chat`, but words are compared as **sentence
embeddings** from a small transformer encoder instead of as character n-grams.

It is a separate module so the encoder and its runtime never weigh on the light
binary: `guitar-modeler-mcp` stays one download with no model, no CGO and no
runtime cache; this one is bigger and slower and understands more.

## Build and run

```console
cd smarter
go build -o guitar-modeler-smarter .
./guitar-modeler-smarter -say "a warm clean with a big hall and a slapback, for a gigboard" -out ./out
```

A release archive carries both binaries: `guitar-modeler-smarter` sits beside
`guitar-modeler-mcp`, and the `latest-binaries` CI artifacts carry it too.

Without `-say` it is the same console as `chat`, and it opens with the same
example sentences:

```
say what it should sound like, for example:
  a warm clean with a hall and a slapback, for the Mooer GE200
  tight djent into the Gigboard
  edge of breakup with a plate and an eighth note delay at 140, on the Quad Cortex
`write` when it sounds right, `quit` to stop
> a tone like early Gilmour with soft repeats
heard: echo wash
what gain character? clean, edge, crunch, highgain, bass
```

`help` lists every word it hears beside the answer it fills, so the vocabulary is one
keystroke away instead of a page to find.

`-download` is the encoder's fetch on its own: it loads (and so converts) the model,
prints where the directory is, and exits without a preset.

## What a conversation leaves on the console

After `write`, the console's stream names the preset, both files, and draws the
chain the written file plays — rendered with
[mermaid-ascii](https://github.com/AlexanderGrooff/mermaid-ascii) and fitted to
the terminal's width:

```
wrote "Highgain" for Mooer GE200
  neutral: ~/out/Highgain.ir.json
  preset:  ~/out/Highgain.mo
chain:
┌────┐    ┌─────────┐    ┌────────────┐    ┌─────┐
│    │    │         │    │            │    │     │
│ IN ├───►│ E650 DS ├───►│ US DLX 112 ├───►│ OUT │
│    │    │         │    │            │    │     │
└────┘    └─────────┘    └────────────┘    └─────┘
```

stdout stays the machine-readable report, so `smarter ... | jq` still works.

## The model

`sentence-transformers/all-MiniLM-L6-v2` (Apache-2.0), loaded through
[cybertron](https://github.com/nlpodyssey/cybertron) (BSD-2, pure Go). The first
run downloads it from Hugging Face and converts it once into the user's cache
directory (`-models` or `GUITAR_MODELER_MODELS` overrides the location):

- `~/Library/Caches/guitar-modeler-mcp/models` on macOS,
- `~/.cache/guitar-modeler-mcp/models` on Linux.

Nothing of the model is committed or shipped in a release. The first run needs
the network; later runs are offline.

## What is shared and what is not

`internal/chat` holds the vocabulary, the conversation, the miss list and the
console; `Scorer` is the seam. The light binary plugs in the n-gram matcher; this
binary plugs in the embedding matcher. Both produce the same `configure.Answers`
and go through the same `configure.Build` → `sketch.FromRecipe` → `sketch.Write`
path, so a sentence and the equivalent flags meet at the same preset.

## Tests

The embedding tests need the model and skip without it:

```console
SMARTER_MODEL_DIR=~/Library/Caches/guitar-modeler-mcp/models go test ./...
```

CI builds the module, vets it and runs these tests for real: it points
`SMARTER_MODEL_DIR` at `.models` and caches that directory under the key
`smarter-minilm-l6-v2-v1`, so the encoder is downloaded once and every later run
restores it. Bump the key when the model changes.
