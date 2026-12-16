//go:build linux

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

func AutostartPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", "vy-eangel.desktop"), nil
}
func ConfigureAutostart(path string, enabled bool, execPath string) error {
	// INT-R08
	if !enabled {
		_ = os.Remove(path)
		return nil
	}
	if execPath == "" {
		return fmt.Errorf("empty executable path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	body := fmt.Sprintf("[Desktop Entry]\nType=Application\nName=vy-eAngel\nExec=%s\nX-GNOME-Autostart-enabled=true\n", execPath)
	return os.WriteFile(path, []byte(body), 0600)
}
