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
	ReminderLeadMinutes int `json:"reminder_lead_minutes"`
	ReminderICSPaths  []string `json:"reminder_ics_paths"`
	Reminders         []LocalReminder `json:"reminders"`
	// WEB-R08: inverted so configs predating the field default to enabled.
	WebDisabled bool `json:"web_disabled"`
	WebPort     int  `json:"web_port"`
	// PET-R07b: static mode — autonomous movement disabled.
	StaticMode bool `json:"static_mode"`
	// UPD-R05: inverted so configs predating the field default to enabled.
	UpdateCheckDisabled  bool   `json:"update_check_disabled"`
	UpdateLastNotifiedTag string `json:"update_last_notified_tag"`
	// DSK-R12e: user-configured custom messages URL.
	CustomMessagesURL string `json:"custom_messages_url"`
	// REM-R08c: days a fired reminder stays archived before auto-purge.
	ReminderArchiveDays int `json:"reminder_archive_days"`
}

// REM-R03: local reminders declared in the configuration file.
type LocalReminder struct {
	Time       string `json:"time"`
	Message    string `json:"message"`
	Recurrence string `json:"recurrence"`
	// REM-R08a: set after a one-time reminder fires; empty means active.
	FiredAt    string `json:"fired_at,omitempty"`
}

func Default() Config {
	// INT-R01
	return Config{AlertsEnabled: true, IdleThresholdMS: 60000, Frequency: "sparse", ThemeFilter: "all", Volume: 0.5, Monitor: -1, QuietStart: "22:00", QuietEnd: "07:00", FocusMinutes: 25, BreakMinutes: 5, LongBreakMinutes: 15, WebPort: 8461, ReminderArchiveDays: 30}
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
	// reminder lead must be a sane non-negative number
	if c.ReminderLeadMinutes < 0 || c.ReminderLeadMinutes > 120 {
		c.ReminderLeadMinutes = 0
	}
	// WEB-R01: panel port falls back to the default when absent or invalid
	if c.WebPort < 1024 || c.WebPort > 65535 {
		c.WebPort = 8461
	}
	// REM-R08c: archive retention falls back to 30 days
	if c.ReminderArchiveDays < 1 || c.ReminderArchiveDays > 365 {
		c.ReminderArchiveDays = 30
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
