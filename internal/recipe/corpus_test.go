package recipe

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/d-led/guitar-modeler-mcp/internal/audio"
)

// The EGFxSet corpus (CC-BY-4.0) is real effect hardware in front of a real
// Stratocaster, so it is the only way to check the gain class against something
// nobody here dialled:
//
//	scripts/audio-corpus.sh Clean RAT TubeScreamer
//	EGFXSET_DIR=.audio-samples/egfxset go test ./internal/recipe/ -run Corpus -v
//
// Neither the audio nor its provenance is committed.
const corpusEnv = "EGFXSET_DIR"

// corpusSamplePerEffect is how many clips each effect is measured on: enough to
// cross every pickup position, few enough to keep the run to a few seconds.
const corpusSamplePerEffect = 40

// Corpus expectations, measured on all 680 clips of each effect with
// `EGFXSET_DIR=... go test ./internal/recipe/ -run Corpus -v` and the harness in
// .audio-samples/harness. A fifth of the clean clips are flat or squashed enough
// to look driven - a low note on the neck pickup is bright and a five-second
// decay ends compressed - so the bound is a proportion, not every clip.
const (
	cleanReadsCleanAtLeast  = 0.90
	pedalReadsDrivenAtLeast = 0.95
)

// TestCorpusSeparatesACleanGuitarFromAPedal is the property a gain class exists
// for: a clean Stratocaster must mostly read clean, and a distortion pedal must
// almost always read driven. Measured over a steady window of each note,
// because the five-second tail of every clip is not what a preset is dialled on.
func TestCorpusSeparatesACleanGuitarFromAPedal(t *testing.T) {
	dir := corpusRoot(t)

	if share := drivenShare(t, filepath.Join(dir, "Clean")); share > 1-cleanReadsCleanAtLeast {
		t.Errorf("%.0f%% of the clean clips read driven, want %.0f%% at most",
			share*100, (1-cleanReadsCleanAtLeast)*100)
	}
	if share := drivenShare(t, filepath.Join(dir, "RAT")); share < pedalReadsDrivenAtLeast {
		t.Errorf("%.0f%% of the RAT2 clips read driven, want %.0f%% at least",
			share*100, pedalReadsDrivenAtLeast*100)
	}
}

// TestCorpusKeepsAnOverdriveBelowADistortion: the corpus ranks the pedals, and a
// tube screamer at overdrive full must not read like a distortion at full.
func TestCorpusKeepsAnOverdriveBelowADistortion(t *testing.T) {
	dir := corpusRoot(t)
	screamer := corpusClips(t, filepath.Join(dir, "TubeScreamer"), corpusSamplePerEffect)
	if len(screamer) == 0 {
		t.Skip("no TubeScreamer clips under " + dir)
	}
	highgain := 0
	for _, clip := range screamer {
		if classOf(t, clip) == "highgain" {
			highgain++
		}
	}
	if highgain > len(screamer)/4 {
		t.Fatalf("%d of %d tube-screamer clips read high gain, want a quarter at most",
			highgain, len(screamer))
	}
}

// drivenShare is the share of an effect's clips whose gain class is anything but
// clean.
func drivenShare(t *testing.T, dir string) float64 {
	t.Helper()
	clips := corpusClips(t, dir, corpusSamplePerEffect)
	if len(clips) == 0 {
		t.Skip("no clips under " + dir)
	}
	driven := 0
	for _, clip := range clips {
		if classOf(t, clip) != "clean" {
			driven++
		}
	}
	return float64(driven) / float64(len(clips))
}

// classOf reads one clip and returns the gain class it is given.
func classOf(t *testing.T, path string) string {
	t.Helper()
	profile, err := audio.AnalyzeFile(context.Background(), path,
		audio.Provenance{Input: audio.InputDI, Note: "egfxset"}, audio.FileOptions{
			Start:  audio.Seconds(0.3),
			Length: audio.Seconds(0.3),
		})
	if err != nil {
		t.Fatalf("analyse %s: %v", filepath.Base(path), err)
	}
	return FromProfile(profile).GainClass
}

// corpusRoot finds the extracted corpus. A relative setting is read from the
// module root, because a package test starts in its own directory.
func corpusRoot(t *testing.T) string {
	t.Helper()
	dir := os.Getenv(corpusEnv)
	if dir == "" {
		t.Skip("set " + corpusEnv + " to an extracted EGFxSet to check the gain class against real pedals")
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

// TestCorpusDoesNotInventAnEchoOnACleanGuitar: a single plucked note is not a
// train of repeats, and the ripple reader used to report one anyway - a 329 Hz
// tone came back with a 24 ms delay that was eight of its own harmonic periods.
// A tenth of the clean clips still read a delay from a held note's own beating;
// the bound states that and no more.
func TestCorpusDoesNotInventAnEchoOnACleanGuitar(t *testing.T) {
	dir := corpusRoot(t)
	clips := corpusClips(t, filepath.Join(dir, "Clean"), corpusSamplePerEffect)
	if len(clips) == 0 {
		t.Skip("no Clean clips under " + dir)
	}
	measured := 0
	for _, clip := range clips {
		if delayMeasured(t, clip) {
			measured++
		}
	}
	if share := float64(measured) / float64(len(clips)); share > 0.15 {
		t.Fatalf("%.0f%% of the clean clips reported a delay, want 15%% at most", share*100)
	}
}

// TestCorpusNeverInventsTheWrongDelayOnATapeEcho: the Line 6 tape echo on the
// corpus is set to a note value at 120 BPM, which is 500 ms. A held note rarely
// separates into repeats, so the delay is usually unmeasured - but whenever one
// is reported it has to be somewhere near that beat and not a comb of the note.
// The window is wide on purpose: a tape model speeds up and slows down, and the
// one clip that did measure reads 589 ms.
func TestCorpusNeverInventsTheWrongDelayOnATapeEcho(t *testing.T) {
	dir := corpusRoot(t)
	const beatMS = 500.0
	clips := corpusClips(t, filepath.Join(dir, "TapeEcho"), corpusSamplePerEffect)
	if len(clips) == 0 {
		t.Skip("no TapeEcho clips under " + dir)
	}
	for _, clip := range clips {
		profile := corpusProfile(t, clip)
		if !profile.FX.DelayMS.Valid() {
			continue
		}
		if got := profile.FX.DelayMS.Value; got < 0.5*beatMS || got > 1.5*beatMS {
			t.Fatalf("%s: delay = %.0f ms, want somewhere near the %.0f ms the pedal is set to",
				filepath.Base(clip), got, beatMS)
		}
	}
}

// TestCorpusNeverReportsAnImpossibleRoomTime: a plate reverb on a held note has
// no note-off to fit, so a room time is rarely measured; when one is, it has to
// be a time a plate can have.
func TestCorpusNeverReportsAnImpossibleRoomTime(t *testing.T) {
	dir := corpusRoot(t)
	clips := corpusClips(t, filepath.Join(dir, "Plate Reverb"), corpusSamplePerEffect)
	if len(clips) == 0 {
		t.Skip("no Plate Reverb clips under " + dir)
	}
	for _, clip := range clips {
		profile := corpusProfile(t, clip)
		if !profile.FX.ReverbRT60S.Valid() {
			continue
		}
		if got := profile.FX.ReverbRT60S.Value; got < 0.2 || got > 10 {
			t.Fatalf("%s: room time = %.2f s, want 0.2 to 10 s", filepath.Base(clip), got)
		}
	}
}

// delayMeasured reports whether a clip was given a delay.
func delayMeasured(t *testing.T, path string) bool {
	t.Helper()
	return corpusProfile(t, path).FX.DelayMS.Valid()
}

// corpusProfile reads one clip the way the corpus tests always do.
func corpusProfile(t *testing.T, path string) audio.Profile {
	t.Helper()
	profile, err := audio.AnalyzeFile(context.Background(), path,
		audio.Provenance{Input: audio.InputDI, Note: "egfxset"}, audio.FileOptions{
			Start:  audio.Seconds(0.3),
			Length: audio.Seconds(4.5),
		})
	if err != nil {
		t.Fatalf("analyse %s: %v", filepath.Base(path), err)
	}
	return profile
}
