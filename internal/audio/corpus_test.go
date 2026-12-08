package audio

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// The EGFxSet corpus (CC-BY-4.0) is real effect hardware in front of a real
// Stratocaster, so it is the only way to check our analysis against something
// nobody here dialled:
//
//	scripts/audio-corpus.sh RAT Clean
//	EGFXSET_DIR=.audio-samples/egfxset go test ./internal/audio/ -run Corpus -v
//
// Neither the audio nor its provenance is committed.
const corpusEnv = "EGFXSET_DIR"

// corpusSamplePerEffect is how many clips each side is measured on: enough to
// cross every pickup position, few enough to keep the run to a few seconds.
const corpusSamplePerEffect = 12

// TestCorpusSeparatesADistortionFromACleanGuitar holds the analysis to the one
// thing a gain class needs: a clipped signal must look different from a clean
// one. Harmonic richness does not do it on this corpus - a RAT2 at distortion
// full and a clean Strat both measured a median of about 0 dB, because the sum
// of harmonics is dominated by the first five and both guitars have those - so
// the property is stated on the harmonic slope, where the corpus leaves a gap
// of about 13 dB per octave (clean -24, distorted -11) with no overlap.
func TestCorpusSeparatesADistortionFromACleanGuitar(t *testing.T) {
	dir := corpusRoot(t)
	clean, ok := corpusSlopes(t, filepath.Join(dir, "Clean"))
	if !ok {
		t.Skip("no Clean clips under " + dir)
	}
	distorted, ok := corpusSlopes(t, filepath.Join(dir, "RAT"))
	if !ok {
		t.Skip("no RAT clips under " + dir)
	}

	if !(median(distorted) > median(clean)+6) {
		t.Fatalf("harmonic slope median: distorted %.1f dB/oct, clean %.1f dB/oct; "+
			"a clipped pedal has to be the shallower of the two, by 6 dB or more",
			median(distorted), median(clean))
	}
}

// corpusRoot finds the extracted corpus. A relative setting is read from the
// module root, because a package test starts in its own directory.
func corpusRoot(t *testing.T) string {
	t.Helper()
	dir := os.Getenv(corpusEnv)
	if dir == "" {
		t.Skip("set " + corpusEnv + " to an extracted EGFxSet to check the analysis against real pedals")
	}
	if filepath.IsAbs(dir) {
		return dir
	}
	root, err := moduleRoot()
	if err != nil {
		t.Fatalf("locate the module root for %s: %v", dir, err)
	}
	return filepath.Join(root, dir)
}

// moduleRoot walks up from the working directory to the folder holding go.mod.
func moduleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

// corpusSlopes measures the harmonic slope of a spread of clips in one effect's
// folder, reading the first half second of each note: the five-second tail is
// not what a preset is dialled on, and every clip carries the same tail.
func corpusSlopes(t *testing.T, dir string) ([]float64, bool) {
	t.Helper()
	clips := corpusClips(t, dir, corpusSamplePerEffect)
	if len(clips) == 0 {
		return nil, false
	}
	var slopes []float64
	for _, path := range clips {
		profile, err := AnalyzeFile(context.Background(), path,
			Provenance{Input: InputDI, Note: "egfxset"}, FileOptions{
				Start:  Seconds(0.3),
				Length: Seconds(0.3),
			})
		if err != nil {
			t.Fatalf("analyse %s: %v", filepath.Base(path), err)
		}
		if slope := profile.Gain.HarmonicSlopeDBOct; slope.Valid() {
			slopes = append(slopes, slope.Value)
		}
	}
	if len(slopes) == 0 {
		t.Fatalf("%s: no clip carried a measurable harmonic slope", dir)
	}
	return slopes, true
}

// corpusClips returns up to limit .wav files under dir, evenly spaced, so the
// sample crosses the pickup folders instead of only the first one.
func corpusClips(t *testing.T, dir string, limit int) []string {
	t.Helper()
	var files []string
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		if strings.EqualFold(filepath.Ext(path), ".wav") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	sort.Strings(files)
	if len(files) <= limit {
		return files
	}
	step := len(files) / limit
	out := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, files[i*step])
	}
	return out
}
