package smol

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
)

// TestReadSafetensorsRoundTrips: the reader holds the Hugging Face format - an
// 8-byte header length, a JSON header of names, shapes and byte ranges, then
// bfloat16 data - and gives the values back as float32.
func TestReadSafetensorsRoundTrips(t *testing.T) {
	path := writeSafetensors(t, "weight", []int{2, 2}, []float32{1, -2, 0.5, 0})

	tensors, err := readSafetensors(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	got, ok := tensors["weight"]
	if !ok {
		t.Fatal("the tensor the header names is missing")
	}
	if len(got.shape) != 2 || got.shape[0] != 2 || got.shape[1] != 2 {
		t.Errorf("shape = %v, want [2 2]", got.shape)
	}
	for i, want := range []float32{1, -2, 0.5, 0} {
		if got.data[i] != want {
			t.Errorf("value %d = %v, want %v", i, got.data[i], want)
		}
	}
}

// writeSafetensors writes one bfloat16 tensor, so a test can hold the reader to
// the format without the model's 262 MB file.
func writeSafetensors(t *testing.T, name string, shape []int, values []float32) string {
	t.Helper()
	header, err := json.Marshal(map[string]headerEntry{
		name: {DType: "BF16", Shape: shape, DataOffsets: [2]int{0, 2 * len(values)}},
	})
	if err != nil {
		t.Fatalf("the header: %v", err)
	}

	var body bytes.Buffer
	var length [8]byte
	binary.LittleEndian.PutUint64(length[:], uint64(len(header)))
	body.Write(length[:])
	body.Write(header)
	for _, v := range values {
		var bfloat [2]byte
		binary.LittleEndian.PutUint16(bfloat[:], uint16(math.Float32bits(v)>>16))
		body.Write(bfloat[:])
	}

	path := filepath.Join(t.TempDir(), "model.safetensors")
	if err := os.WriteFile(path, body.Bytes(), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	return path
}
