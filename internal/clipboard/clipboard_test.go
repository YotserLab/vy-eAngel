package clipboard

import (
	"errors"
	"testing"
)

func fakeLook(available map[string]bool) looker {
	return func(name string) (string, error) {
		if available[name] {
			return "/usr/bin/" + name, nil
		}
		return "", errors.New("not found")
	}
}

func TestCopyUsesFirstAvailableHelper(t *testing.T) {
	// INT-R15
	helpers := []helper{{binary: "wl-copy"}, {binary: "xclip", args: []string{"-selection", "clipboard"}}}
	var ranWith string
	run := func(name string, args []string, stdin string) error {
		ranWith = name + stdin
		return nil
	}
	err := copyUsingHelpers("referência", helpers, fakeLook(map[string]bool{"xclip": true}), run)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ranWith != "/usr/bin/xclipreferência" {
		t.Fatalf("expected xclip to receive text, got %q", ranWith)
	}
}

func TestCopyPrefersWlCopyWhenBothExist(t *testing.T) {
	helpers := []helper{{binary: "wl-copy"}, {binary: "xclip"}}
	var used string
	run := func(name string, args []string, stdin string) error {
		used = name
		return nil
	}
	_ = copyUsingHelpers("v", helpers, fakeLook(map[string]bool{"wl-copy": true, "xclip": true}), run)
	if used != "/usr/bin/wl-copy" {
		t.Fatalf("expected wl-copy first, got %q", used)
	}
}

func TestCopyUnavailableIsNonFatalError(t *testing.T) {
	// INT-R15
	err := copyUsingHelpers("v", []helper{{binary: "wl-copy"}}, fakeLook(map[string]bool{}), execRunner)
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable, got %v", err)
	}
}

func TestWindowsHelpersUsePowerShellSetClipboard(t *testing.T) {
	// INT-R15: the Windows candidates must pipe stdin into Set-Clipboard.
	for _, candidate := range windowsTestHelpers() {
		joined := ""
		for _, a := range candidate.args {
			joined += a
		}
		if joined == "" || !containsSetClipboard(candidate.args) {
			t.Fatalf("windows helper %q missing Set-Clipboard command", candidate.binary)
		}
	}
}

func containsSetClipboard(args []string) bool {
	for _, a := range args {
		if len(a) > 13 && a[len(a)-13:] == "Set-Clipboard" || a == "[Console]::In.ReadToEnd() | Set-Clipboard" {
			return true
		}
	}
	return false
}
