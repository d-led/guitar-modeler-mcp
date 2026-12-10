package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReportTakesTheRigFileAsAnArgument: a person names the file the way every
// other reading command takes it, and the command used to ignore that argument
// and then complain its flag was not set.
func TestReportTakesTheRigFileAsAnArgument(t *testing.T) {
	dir := t.TempDir()
	if err := runCLI("design", "--name", "Report Me", "--amp", "Marshall JCM800", "--out", dir); err != nil {
		t.Fatalf("design: %v", err)
	}
	rig := filepath.Join(dir, "REPORT ME.rig")

	if _, err := runCLIOutput("report", rig, "--out", dir); err != nil {
		t.Fatalf("report: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "REPORT ME.gigboard.html")); err != nil {
		t.Fatalf("no report written: %v", err)
	}
}

// TestReportRefusesTwoDifferentFiles: the flag and the argument are the same
// question, so answering it twice with two files is the caller's mistake.
func TestReportRefusesTwoDifferentFiles(t *testing.T) {
	dir := t.TempDir()
	if err := runCLI("design", "--name", "Report Me", "--amp", "Marshall JCM800", "--out", dir); err != nil {
		t.Fatalf("design: %v", err)
	}
	rig := filepath.Join(dir, "REPORT ME.rig")

	err := runCLI("report", rig, "--rig", filepath.Join(dir, "Other.rig"), "--out", dir)
	if err == nil {
		t.Fatal("report accepted two different rig files")
	}
}
