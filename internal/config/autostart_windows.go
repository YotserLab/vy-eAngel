//go:build windows

package config

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

const runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
const runValueName = "vy-eangel"

func AutostartPath() (string, error) {
	// INT-R14
	return fmt.Sprintf(`HKCU\%s\%s`, runKeyPath, runValueName), nil
}

func ConfigureAutostart(path string, enabled bool, execPath string) error {
	// INT-R14: autostart is opt-in; disabling removes the Run value.
	key, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()

	if !enabled {
		_ = key.DeleteValue(runValueName)
		return nil
	}
	if execPath == "" {
		return fmt.Errorf("empty executable path")
	}
	return key.SetStringValue(runValueName, execPath)
}
