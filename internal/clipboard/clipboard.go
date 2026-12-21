package clipboard

import (
	"errors"
	"os/exec"
	"strings"
)

var ErrUnavailable = errors.New("clipboard helper unavailable")

type helper struct {
	binary string
	args   []string
}

type runner func(name string, args []string, stdin string) error
type looker func(name string) (string, error)

func execRunner(name string, args []string, stdin string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(stdin)
	return cmd.Run()
}

func copyUsingHelpers(text string, helpers []helper, look looker, run runner) error {
	for _, candidate := range helpers {
		// INT-R15
		if path, err := look(candidate.binary); err == nil {
			return run(path, candidate.args, text)
		}
	}
	return ErrUnavailable
}

// CopyText copies text using the platform-appropriate clipboard helper.
// INT-R15: wl-copy or xclip on Linux, PowerShell Set-Clipboard on Windows;
// an unavailable helper degrades non-fatally with ErrUnavailable.
func CopyText(text string) error {
	return copyUsingHelpers(text, platformHelpers(), exec.LookPath, execRunner)
}
