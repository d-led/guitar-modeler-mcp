# smol

A small instruction-tuned language model run in Go, so the chat can be tested on
sentences a real model wrote in proper English instead of sentences a test author
wrote by hand.

`smol` loads SmolLM2-135M-Instruct (Apache-2.0) in process: the weights straight
from the Hugging Face `model.safetensors` file, the model's own `tokenizer.json`,
and a greedy forward pass over them in Go. No server, no API key, no C toolchain;
once the three files are on disk nothing here touches the network.

It is its own module so the tokenizer and the tests' model runner never weigh on
the light binary, and nothing of it ships in a release.

## Get the model

```console
scripts/build-chat-llm.sh
```

The script fetches `config.json`, `tokenizer.json` and `model.safetensors` (262
MB) from one pinned revision into the user's cache
(`~/Library/Caches/guitar-modeler-mcp/llm/smollm2-135m-instruct` on macOS,
`~/.cache/guitar-modeler-mcp/llm/smollm2-135m-instruct` on Linux) and downloads
nothing on a second run. `CHAT_LLM_DIR` overrides the directory.

## Run the opt-in tests

The tests that need the model skip unless `CHAT_LLM_DIR` points at that
directory:

```console
cd smol
CHAT_LLM_DIR=~/Library/Caches/guitar-modeler-mcp/llm/smollm2-135m-instruct go test ./...
```

- `TestALanguageModelPlaysThePlayer` is the chat test: the model is told the tone
  a player would ask for and writes it back in one English sentence, the chat
  hears every answer the sentence names (crunch, plate, slapback, Mooer GE200),
  and the preset they draft is written as the GE200's `.mo`.
- `TestChatMLMakesTheIdsTheModelWasTrainedOn` holds the ChatML lay-out to the ids
  Hugging Face's tokenizer makes of the same prompt.
- `TestTheModelAnswersInProperEnglish` holds the greedy reply to the one Hugging
  Face's own model gives, token for token: a near miss means the forward pass
  reads the weights wrong.
- `TestReadSafetensorsRoundTrips` needs no model and always runs.

## Why the weights are read in Go

The idea started as `llama2.c`-style inference compiled to WebAssembly and run
under wazero. Measured against Hugging Face's own model:

- `smollm.c`'s C runner reproduces the model's greedy reply token for token when
  it is handed Hugging Face's token ids (which is what its Q8 weights amount to;
  Q4 drifts onto a different reply).
- Its tokenizer does not: `<|im_end|>` splits into bytes instead of token 2, and
  its BPE merges differ, so a ChatML prompt reaches the model as text it was
  never trained on and the reply is an empty turn. `smollm.c` also carries no
  license.
- The Go tokenizer (`sugarme/tokenizer`) reproduces the ids exactly, and with the
  ids prepared in Go a WebAssembly runtime buys nothing a Go forward pass does
  not give. Hence: tokenizer in Go, weights read from safetensors, forward pass
  in Go.
