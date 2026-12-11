package cmd

import (
	"strings"
	"testing"
)

// runCLIStreams runs one command line and returns both streams, so a test can
// read an answer beside the advice a command prints with it.
func runCLIStreams(args ...string) (stdout, stderr string, err error) {
	var out, errOut strings.Builder
	root := newRootCmd()
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(args)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

// TestACatalogQueryForADeviceSaysWhereItsModelsAre: `catalog` lists the Gigboard's
// own tables, so another device's id finds nothing there - and an empty list alone
// reads as "that model does not exist". The hint names the command that does list
// that device.
func TestACatalogQueryForADeviceSaysWhereItsModelsAre(t *testing.T) {
	stdout, stderr, err := runCLIStreams("catalog", "amps", "ge150pro")
	if err != nil {
		t.Fatalf("catalog amps ge150pro: %v", err)
	}
	if strings.TrimSpace(stdout) != "[]" {
		t.Fatalf("stdout = %q, want the empty list", stdout)
	}
	if !strings.Contains(stderr, "models ge150pro") {
		t.Fatalf("stderr = %q, want the command that lists that device's models", stderr)
	}
}

// TestEveryCatalogQueryGivesTheSameAnswerForADevice: cabs, mics and effects make
// the same mistake, so each names the same remedy.
func TestEveryCatalogQueryGivesTheSameAnswerForADevice(t *testing.T) {
	for _, args := range [][]string{
		{"catalog", "cabs", "thr"},
		{"catalog", "mics", "gp200"},
		{"catalog", "fx", "--query", "wazaair"},
	} {
		_, stderr, err := runCLIStreams(args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if !strings.Contains(stderr, "models") {
			t.Errorf("%v: stderr = %q, want the models remedy", args, stderr)
		}
	}
}

// TestACatalogQueryThatMatchesNothingElseStaysQuiet: a name nobody knows is not a
// device, so the empty list is the answer and no advice is due.
func TestACatalogQueryThatMatchesNothingElseStaysQuiet(t *testing.T) {
	for _, args := range [][]string{
		{"catalog", "amps", "No Such Amp"},
		{"catalog", "cabs", "No Such Cab"},
		{"catalog", "mics", "No Such Mic"},
		{"catalog", "fx", "--query", "no such effect"},
	} {
		_, stderr, err := runCLIStreams(args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if stderr != "" {
			t.Errorf("%v: stderr = %q, want no advice for a name that is not a device", args, stderr)
		}
	}
}

// TestAnEmptyCatalogAnswerIsAnEmptyList: a caller parsing the JSON gets one shape
// for "nothing" from every listing, so an empty answer is [] and never null.
func TestAnEmptyCatalogAnswerIsAnEmptyList(t *testing.T) {
	for _, args := range [][]string{
		{"catalog", "amps", "No Such Amp"},
		{"catalog", "cabs", "No Such Cab"},
		{"catalog", "mics", "No Such Mic"},
		{"catalog", "fx", "--query", "no such effect"},
	} {
		stdout, _, err := runCLIStreams(args...)
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		if got := strings.TrimSpace(stdout); got != "[]" {
			t.Errorf("%v printed %q, want []", args, got)
		}
	}
}

// TestACatalogQueryForAnotherDevicesModelSaysWhereItLives: `catalog` lists the
// Gigboard's own tables, so a model from another device answered nothing - and an
// empty list alone reads as "this tool has never heard of it".
func TestACatalogQueryForAnotherDevicesModelSaysWhereItLives(t *testing.T) {
	stdout, stderr, err := runCLIStreams("catalog", "amps", "foxy", "30")
	if err != nil {
		t.Fatalf("catalog amps: %v", err)
	}
	if strings.TrimSpace(stdout) != "[]" {
		t.Fatalf("stdout = %q, want the empty list the Gigboard catalog gives", stdout)
	}
	for _, want := range []string{"Foxy 30N", "models"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr %q does not mention %q", stderr, want)
		}
	}
}
