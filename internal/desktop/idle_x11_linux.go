//go:build linux

package desktop

import (
	"os/exec"
	"strconv"
	"strings"
)

type XPrintIdleSource struct{}

func (XPrintIdleSource) IdleMilliseconds() (uint64, error) {
	// INT-R06
	out, err := exec.Command("xprintidle").Output()
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64)
}

type FallbackIdleSource struct{ primary, secondary IdleSource }

func (f FallbackIdleSource) IdleMilliseconds() (uint64, error) {
	v, err := f.primary.IdleMilliseconds()
	if err == nil {
		return v, nil
	}
	// INT-R06
	if f.secondary == nil {
		return 0, err
	}
	return f.secondary.IdleMilliseconds()
}
