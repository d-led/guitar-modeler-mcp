package nux

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	qrcode "github.com/skip2/go-qrcode"
)

// A preset written as a QR link reads back as the same bytes: the link is the
// preset's only hand-over format on the Mighty 40 MKII, so what it holds has to
// survive the trip intact.
func TestAPresetSurvivesTheQRLinkRoundTrip(t *testing.T) {
	for _, name := range []string{"mighty40mk2", "mightyplugpro"} {
		unit := mustModel(t, name)
		t.Run(name, func(t *testing.T) {
			given := cardPreset(t)

			// when it goes out as the link the app scans
			path := filepath.Join(t.TempDir(), "Round Trip.nuxqr")
			if err := WriteQRFile(path, unit, given); err != nil {
				t.Fatalf("WriteQRFile: %v", err)
			}

			// and comes back through the reader
			back, from, err := ReadQRFile(path)
			if err != nil {
				t.Fatalf("ReadQRFile: %v", err)
			}

			// then it is the same preset, byte for byte, on the same unit
			if got, want := back.Marshal()[:patchSlice], given.Marshal()[:patchSlice]; string(got) != string(want) {
				t.Errorf("the link came back as % X, wrote % X", got, want)
			}
			if from.Name != unit.Name {
				t.Errorf("the link names %s, want %s", from.Name, unit.Name)
			}
		})
	}
}

// A preset that goes out as the card's embedded code comes back through the
// same reader as the file did: the code on the page and the file say the same
// thing.
func TestTheCardsEmbeddedLinkReadsBackAsThePreset(t *testing.T) {
	unit := mustModel(t, "mighty40mk2")
	given := cardPreset(t)

	html := SetupCardHTML(Mighty40, unit, given, "")

	link := betweenPrefix(t, html, QRPrefix)
	back, from, err := ParseQR(link)
	if err != nil {
		t.Fatalf("ParseQR of the card's link: %v", err)
	}
	if got, want := back.Marshal()[:patchSlice], given.Marshal()[:patchSlice]; string(got) != string(want) {
		t.Errorf("the card's link holds % X, the preset is % X", got, want)
	}
	if from.Name != unit.Name {
		t.Errorf("the card's link names %s, want %s", from.Name, unit.Name)
	}
}

// The SVG on the card draws the matrix the encoder produced for the link: a
// page that prints cannot carry a code that scans as something else.
func TestTheCardsQRCodeDrawsTheLinksMatrix(t *testing.T) {
	link := QRText(mustModel(t, "mighty40mk2"), cardPreset(t))

	svg, err := QRSVG(link)
	if err != nil {
		t.Fatalf("QRSVG: %v", err)
	}

	got := svgModules(t, svg)
	code, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		t.Fatalf("encode the link: %v", err)
	}
	want := code.Bitmap()
	if len(got) != len(want) {
		t.Fatalf("the code is drawn %d rows tall, the matrix is %d", len(got), len(want))
	}
	for y := range want {
		for x := range want[y] {
			if got[y][x] != want[y][x] {
				t.Fatalf("module %d,%d is %v in the drawing, %v in the matrix", x, y, got[y][x], want[y][x])
			}
		}
	}
}

// betweenPrefix returns the link a card prints, from the scheme to the end of
// its base64 run.
func betweenPrefix(t *testing.T, html, prefix string) string {
	t.Helper()
	at := strings.Index(html, prefix)
	if at < 0 {
		t.Fatalf("the page holds no %s link", prefix)
	}
	end := at + len(prefix)
	for end < len(html) && isBase64Rune(rune(html[end])) {
		end++
	}
	return html[at:end]
}

var svgRun = regexp.MustCompile(`M(\d+) (\d+)h(\d+)v1h-\d+z`)

// svgModules rebuilds the module grid out of the SVG's path: every dark run the
// drawing carries is one row of the code.
func svgModules(t *testing.T, svg string) [][]bool {
	t.Helper()
	size := svgSide(t, svg)
	grid := make([][]bool, size)
	for y := range grid {
		grid[y] = make([]bool, size)
	}
	for _, m := range svgRun.FindAllStringSubmatch(svg, -1) {
		x := atoi(t, m[1])
		y := atoi(t, m[2])
		run := atoi(t, m[3])
		for i := 0; i < run; i++ {
			grid[y][x+i] = true
		}
	}
	return grid
}

var svgViewBox = regexp.MustCompile(`viewBox="0 0 (\d+) (\d+)"`)

func svgSide(t *testing.T, svg string) int {
	t.Helper()
	m := svgViewBox.FindStringSubmatch(svg)
	if m == nil {
		t.Fatal("the QR SVG has no viewBox")
	}
	return atoi(t, m[1])
}

func atoi(t *testing.T, s string) int {
	t.Helper()
	n, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("not a number: %q", s)
	}
	return n
}
