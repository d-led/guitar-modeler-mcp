package smol

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

// The model the tests run, pinned to one revision of the Hugging Face repo, so
// a test that passes today passes on the same weights tomorrow.
const (
	modelRepo     = "HuggingFaceTB/SmolLM2-135M-Instruct"
	modelRevision = "12fd25f77366fa6b3b4b768ec3050bf629380bac"
)

// modelFile is one file of the model: how big the pinned revision's copy is,
// and - where the hub publishes one - the sha256 its contents hash to.
type modelFile struct {
	name   string
	bytes  int64
	sha256 string
}

// modelFiles are the three files the model is read from: its shape, its
// tokenizer, and its weights.
var modelFiles = []modelFile{
	{name: "config.json", bytes: 861},
	{name: "tokenizer.json", bytes: 2104556},
	{name: "model.safetensors", bytes: 269060552, sha256: "5af571cbf074e6d21a03528d2330792e532ca608f24ac70a143f6b369968ab8c"},
}

// ensureModel puts the model in dir: every file that is missing, or is not the
// size the pinned revision has, is fetched from Hugging Face. A file already
// there is kept, so only the first run downloads, and the weights are held to
// the checksum the hub publishes before they are trusted.
func ensureModel(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	for _, file := range modelFiles {
		if err := ensureFile(dir, file); err != nil {
			return err
		}
	}
	return nil
}

// ensureFile is one file of the model, fetched into the directory unless the
// copy already there has the right size.
func ensureFile(dir string, file modelFile) error {
	path := filepath.Join(dir, file.name)
	if info, err := os.Stat(path); err == nil && info.Size() == file.bytes {
		return nil
	}

	url := fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s", modelRepo, modelRevision, file.name)
	resp, err := http.Get(url) // #nosec G107 -- the url is the pinned model file
	if err != nil {
		return fmt.Errorf("fetch %s: %w", file.name, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch %s: %s", file.name, resp.Status)
	}

	tmp := path + ".part"
	if err := saveModelFile(tmp, resp.Body, file); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// saveModelFile reads a download to disk, holding it to the size and checksum
// the pinned revision has, so a truncated or wrong file never lands under the
// real name.
func saveModelFile(path string, body io.Reader, file modelFile) error {
	out, err := os.Create(path)
	if err != nil {
		return err
	}
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(out, digest), body)
	closeErr := out.Close()
	if err != nil {
		return fmt.Errorf("fetch %s: %w", file.name, err)
	}
	if closeErr != nil {
		return closeErr
	}
	if size != file.bytes {
		return fmt.Errorf("%s is %d bytes, want %d", file.name, size, file.bytes)
	}
	if sum := hex.EncodeToString(digest.Sum(nil)); file.sha256 != "" && sum != file.sha256 {
		return fmt.Errorf("%s hashes to %s, want %s", file.name, sum, file.sha256)
	}
	return nil
}
