package audio

import (
	"encoding/binary"
	"math"
	"testing"

	wav "github.com/tphakala/go-wav"
)

func TestDecodeSampleConvertsEverySupportedWidth(t *testing.T) {
	pcmInfo := wav.StreamInfo{Format: wav.SampleFormatPCM}
	floatInfo := wav.StreamInfo{Format: wav.SampleFormatFloat}
	f32 := make([]byte, 4)
	binary.LittleEndian.PutUint32(f32, math.Float32bits(0.5))
	f64 := make([]byte, 8)
	binary.LittleEndian.PutUint64(f64, math.Float64bits(-0.25))

	cases := []struct {
		name string
		info wav.StreamInfo
		data []byte
		want float64
	}{
		{"8-bit minimum", pcmInfo, []byte{0}, -1},
		{"8-bit midpoint", pcmInfo, []byte{128}, 0},
		{"8-bit maximum", pcmInfo, []byte{255}, 127.0 / 128},
		{"16-bit minimum", pcmInfo, []byte{0x00, 0x80}, -1},
		{"24-bit minimum", pcmInfo, []byte{0x00, 0x00, 0x80}, -1},
		{"24-bit maximum", pcmInfo, []byte{0xFF, 0xFF, 0x7F}, 8388607.0 / 8388608},
		{"32-bit minimum", pcmInfo, []byte{0x00, 0x00, 0x00, 0x80}, -1},
		{"float32", floatInfo, f32, 0.5},
		{"float64", floatInfo, f64, -0.25},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := decodeSample(c.data, c.info); math.Abs(got-c.want) > 1e-9 {
				t.Fatalf("decodeSample = %v, want %v", got, c.want)
			}
		})
	}
}

func TestDecodeSampleRejectsAnUnknownWidth(t *testing.T) {
	pcmInfo := wav.StreamInfo{Format: wav.SampleFormatPCM}
	if got := decodeSample([]byte{1, 2, 3, 4, 5}, pcmInfo); !math.IsNaN(got) {
		t.Fatalf("decodeSample = %v, want NaN for an unknown width", got)
	}
	floatInfo := wav.StreamInfo{Format: wav.SampleFormatFloat}
	if got := decodeSample([]byte{1, 2}, floatInfo); !math.IsNaN(got) {
		t.Fatalf("decodeSample = %v, want NaN for a short float", got)
	}
}
