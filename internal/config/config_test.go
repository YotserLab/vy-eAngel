package config

import (
	"os"
	"path/filepath"
	"testing"
)

func Test_INT_R01DefaultsAndCorruptFallback(t *testing.T) {
	c := Default()
	if !c.AlertsEnabled || c.IdleThresholdMS != 60000 || c.Frequency != "sparse" || c.SoundEnabled {
		t.Fatalf("bad defaults %#v", c)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(path, []byte("{"), 0600)
	if got := Load(path); got != c {
		t.Fatalf("corrupt load=%#v want defaults", got)
	}
}
func Test_INT_R01ValidatedRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	c := Default()
	c.IdleThresholdMS = 30000
	c.Frequency = "frequent"
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != c {
		t.Fatalf("load=%#v want %#v", got, c)
	}
}
