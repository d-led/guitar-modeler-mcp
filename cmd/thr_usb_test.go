package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestThrUsbRefusesBadInputBeforeOpeningTheDevice(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"setting 0", []string{"thr", "usb", "select", "0"}, "1..5"},
		{"setting 6", []string{"thr", "usb", "select", "6"}, "1..5"},
		{"missing preset", []string{"thr", "usb", "upload", filepath.Join(t.TempDir(), "missing.thrl6p")}, "no such file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := runCLI(tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%v error = %v, want it to mention %q", tc.args, err, tc.want)
			}
		})
	}
}

func TestThrUsbValidatesTheSlotAndPresetBeforeOpeningTheDevice(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.thrl6p")
	if err := os.WriteFile(bad, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := runCLI("thr", "usb", "upload", bad); err == nil {
		t.Fatal("upload accepted a non-JSON preset")
	}

	valid := filepath.Join("..", "internal", "thr", "testdata", "kj1.thrl6p")
	err := runCLI("thr", "usb", "upload", valid, "--slot", "9")
	if err == nil || !strings.Contains(err.Error(), "slot") {
		t.Fatalf("slot 9 error = %v, want a slot error", err)
	}
}
