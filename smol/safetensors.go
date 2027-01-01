package smol

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
)

// tensor is one named block of weights once it is in memory, as float32.
type tensor struct {
	shape []int
	data  []float32
}

// headerEntry is what a safetensors header says about one tensor: how it is
// stored, how it is shaped, and where its bytes sit in the file after the
// header.
type headerEntry struct {
	DType       string `json:"dtype"`
	Shape       []int  `json:"shape"`
	DataOffsets [2]int `json:"data_offsets"`
}

// readSafetensors reads a Hugging Face safetensors file into float32 tensors.
// The format is an 8-byte little-endian header length, a JSON header naming
// every tensor and its byte range, then the data.
func readSafetensors(path string) (map[string]tensor, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(body) < 8 {
		return nil, fmt.Errorf("%s is too short to be a safetensors file", path)
	}
	headerLen := binary.LittleEndian.Uint64(body[:8])
	header := body[8 : 8+headerLen]

	var entries map[string]headerEntry
	if err := json.Unmarshal(header, &entries); err != nil {
		return nil, fmt.Errorf("read the safetensors header of %s: %w", path, err)
	}

	data := body[8+headerLen:]
	tensors := make(map[string]tensor, len(entries))
	for name, entry := range entries {
		if name == "__metadata__" {
			continue
		}
		raw := data[entry.DataOffsets[0]:entry.DataOffsets[1]]
		values, err := decodeTensor(raw, entry.DType)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		tensors[name] = tensor{shape: entry.Shape, data: values}
	}
	return tensors, nil
}

// decodeTensor turns the raw bytes of one tensor into float32. SmolLM2-135M
// stores bfloat16, which is the top half of a float32: the same exponent bits
// and the seven mantissa bits a float32 leads with.
func decodeTensor(raw []byte, dtype string) ([]float32, error) {
	switch dtype {
	case "BF16":
		out := make([]float32, len(raw)/2)
		for i := range out {
			bits := uint32(binary.LittleEndian.Uint16(raw[2*i:])) << 16
			out[i] = math.Float32frombits(bits)
		}
		return out, nil
	case "F32":
		out := make([]float32, len(raw)/4)
		for i := range out {
			out[i] = math.Float32frombits(binary.LittleEndian.Uint32(raw[4*i:]))
		}
		return out, nil
	}
	return nil, fmt.Errorf("unsupported tensor dtype %q", dtype)
}
