package main

import (
	"testing"
	"time"
)

func Test_INT_R12DiagnosticFlagsParseForCurrentProcess(t *testing.T) {
	opts, err := parseCLI([]string{"--test-alert", "--exit-after=1500ms", "--no-tray", "--no-perch"})
	if err != nil {
		t.Fatal(err)
	}
	if !opts.TestAlert || !opts.NoTray || !opts.NoPerch || opts.ExitAfter != 1500*time.Millisecond {
		t.Fatalf("opts=%+v", opts)
	}
}

func Test_INT_R12InvalidDiagnosticDurationFails(t *testing.T) {
	if _, err := parseCLI([]string{"--exit-after=abc"}); err == nil {
		t.Fatal("invalid duration accepted")
	}
}

func Test_INT_R12DiagnosticDefaultsAreDisabled(t *testing.T) {
	opts, err := parseCLI(nil)
	if err != nil {
		t.Fatal(err)
	}
	if opts.TestAlert || opts.NoTray || opts.NoPerch || opts.ExitAfter != 0 {
		t.Fatalf("defaults=%+v", opts)
	}
}
