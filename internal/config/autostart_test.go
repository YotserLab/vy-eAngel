package config

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_INT_R08AutostartDisabledByDefaultAndOptional(t *testing.T) {
	path := filepath.Join(t.TempDir(), "autostart", "vy-eangel.desktop")
	if err := ConfigureAutostart(path, false, "/bin/vy-eangel"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("autostart enabled by default operation")
	}
	if err := ConfigureAutostart(path, true, "/bin/vy-eangel"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("autostart not written")
	}
}
