package nux

import (
	"fmt"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// QRSVG draws a MightyAmp link as an inline SVG QR code, so a printable card
// carries the preset itself: a scan of the paper page hands it to the app.
func QRSVG(link string) (string, error) {
	code, err := qrcode.New(link, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("draw the preset as a QR code: %w", err)
	}
	code.DisableBorder = false
	rows := code.Bitmap()
	size := len(rows)
	if size == 0 {
		return "", fmt.Errorf("draw the preset as a QR code: empty bitmap")
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" role="img" aria-label="preset QR code">`, size, size)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, size, size)
	for y, row := range rows {
		writeDarkRuns(&b, row, y)
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}

// writeDarkRuns appends the dark modules of one row as horizontal runs, which
// keeps the path short enough to sit inside a printable page.
func writeDarkRuns(b *strings.Builder, row []bool, y int) {
	for x := 0; x < len(row); {
		if !row[x] {
			x++
			continue
		}
		run := 1
		for x+run < len(row) && row[x+run] {
			run++
		}
		fmt.Fprintf(b, "M%d %dh%dv1h-%dz", x, y, run, run)
		x += run
	}
}
