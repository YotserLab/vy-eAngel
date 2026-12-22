package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Config struct {
	AlertsEnabled   bool    `json:"alerts_enabled"`
	IdleThresholdMS int     `json:"idle_threshold_ms"`
	Frequency       string  `json:"frequency"`
	ThemeFilter     string  `json:"theme_filter"`
	SoundEnabled    bool    `json:"sound_enabled"`
	Volume          float64 `json:"volume"`
	Monitor         int     `json:"monitor"`
	QuietEnabled    bool    `json:"quiet_enabled"`
	QuietStart      string  `json:"quiet_start"`
	QuietEnd        string  `json:"quiet_end"`
	FocusMinutes    int     `json:"focus_minutes"`
	BreakMinutes    int     `json:"break_minutes"`
	LongBreakMinutes int    `json:"long_break_minutes"`
}

func Default() Config {
	// INT-R01
	return Config{AlertsEnabled: true, IdleThresholdMS: 60000, Frequency: "sparse", ThemeFilter: "all", Volume: 0.5, Monitor: -1, QuietStart: "22:00", QuietEnd: "07:00", FocusMinutes: 25, BreakMinutes: 5, LongBreakMinutes: 15}
}

func Valid(c Config) bool {
	// INT-R01
	if c.IdleThresholdMS != 30000 && c.IdleThresholdMS != 60000 && c.IdleThresholdMS != 120000 {
		return false
	}
	if c.Frequency != "sparse" && c.Frequency != "normal" && c.Frequency != "frequent" {
		return false
	}
	if c.Volume < 0 || c.Volume > 1 {
		return false
	}
	return true
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "vy-eangel", "config.json"), nil
}

func Load(path string) Config {
	data, err := os.ReadFile(path)
	if err != nil {
		return Default()
	}
	var c Config
	// INT-R01
	if json.Unmarshal(data, &c) != nil || !Valid(c) {
		return Default()
	}
	defaults := Default()
	// POM-R08: invalid or absent focus durations fall back to the defaults.
	if c.FocusMinutes < 1 || c.FocusMinutes > 180 {
		c.FocusMinutes = defaults.FocusMinutes
	}
	if c.BreakMinutes < 1 || c.BreakMinutes > 60 {
		c.BreakMinutes = defaults.BreakMinutes
	}
	if c.LongBreakMinutes < 1 || c.LongBreakMinutes > 120 {
		c.LongBreakMinutes = defaults.LongBreakMinutes
	}
	return c
}

func Save(path string, c Config) error {
	// INT-R01
	if !Valid(c) {
		return fmt.Errorf("invalid configuration")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0600)
}
