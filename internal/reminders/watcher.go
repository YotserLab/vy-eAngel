package reminders

import (
	"os"
	"path/filepath"
	"time"
)

// Watcher reloads ICS files at most once per minute and only when the
// file modification time changes (REM-R01).
type Watcher struct {
	paths    []string
	modtimes map[string]time.Time
	lastScan time.Time
	now      func() time.Time
}

func NewWatcher(paths []string, now func() time.Time) *Watcher {
	if now == nil {
		now = time.Now
	}
	return &Watcher{paths: paths, modtimes: map[string]time.Time{}, now: now}
}

// DefaultICSSearchPaths returns the evolution-data-server storage glob
// plus any user-configured extra paths (REM-R01).
func DefaultICSSearchPaths(home string, extra []string) []string {
	paths := []string{}
	matches, _ := filepath.Glob(filepath.Join(home, ".local/share/evolution/calendar/*/calendar.ics"))
	paths = append(paths, matches...)
	return append(paths, extra...)
}

// Events reparses changed files and returns all events found; unreadable
// or malformed files degrade non-fatally (REM-R05).
func (w *Watcher) Events() []Event {
	now := w.now()
	if now.Sub(w.lastScan) < time.Minute && w.lastScan.Unix() > 0 {
		return nil
	}
	w.lastScan = now
	var out []Event
	for _, path := range w.paths {
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if mod, ok := w.modtimes[path]; ok && mod.Equal(info.ModTime()) {
			continue
		}
		w.modtimes[path] = info.ModTime()
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		out = append(out, ParseICS(string(data))...)
	}
	return out
}

// RefreshPaths re-resolves the search paths so newly appearing calendar
// directories are picked up.
func (w *Watcher) RefreshPaths(paths []string) {
	for _, p := range paths {
		found := false
		for _, existing := range w.paths {
			if existing == p {
				found = true
				break
			}
		}
		if !found {
			w.paths = append(w.paths, p)
		}
	}
}

