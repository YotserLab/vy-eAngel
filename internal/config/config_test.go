package config

import (
	"reflect"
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
	if got := Load(path); !reflect.DeepEqual(got, c) {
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
	if got := Load(path); !reflect.DeepEqual(got, c) {
		t.Fatalf("load=%#v want %#v", got, c)
	}
}

func Test_POM_R08InvalidFocusDurationsFallBackToDefaults(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/config.json"
	// invalid durations: zero, negative and out of bounds
	raw := `{"alerts_enabled":true,"idle_threshold_ms":60000,"frequency":"sparse","volume":0.5,"monitor":-1,"focus_minutes":0,"break_minutes":99,"long_break_minutes":-3}`
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	c := Load(path)
	if c.FocusMinutes != 25 || c.BreakMinutes != 5 || c.LongBreakMinutes != 15 {
		t.Fatalf("durations = (%d,%d,%d), want defaults (25,5,15)", c.FocusMinutes, c.BreakMinutes, c.LongBreakMinutes)
	}
	// the rest of the config must survive — no whole-config reset
	if c.IdleThresholdMS != 60000 {
		t.Fatal("valid fields must be preserved")
	}
}
