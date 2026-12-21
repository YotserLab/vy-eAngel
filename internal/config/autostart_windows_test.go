//go:build windows

package config

import (
	"strings"
	"testing"
)

func TestWindowsAutostartPathUsesHKCURunKey(t *testing.T) {
	// INT-R14
	path, err := AutostartPath()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(path, `CurrentVersion\Run`) || !strings.Contains(path, "HKCU") {
		t.Fatalf("expected HKCU Run key path, got %q", path)
	}
}

func TestWindowsConfigureAutostartRejectsEmptyExecutable(t *testing.T) {
	if err := ConfigureAutostart("", true, ""); err == nil {
		t.Fatal("expected error for empty executable path")
	}
}
