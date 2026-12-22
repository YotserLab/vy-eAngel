package reminders

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeICS(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, "calendar.ics")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func Test_REM_R01WatcherReadsChangedFilesOnly(t *testing.T) {
	dir := t.TempDir()
	nowValue := time.Now()
	path := writeICS(t, dir, "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:a\nSUMMARY:A\nDTSTART:20300115T150000Z\nEND:VEVENT\nEND:VCALENDAR")

	w := NewWatcher([]string{path}, func() time.Time { return nowValue })
	if events := w.Events(); len(events) != 1 {
		t.Fatalf("first scan events = %d, want 1", len(events))
	}
	// within the same minute — no reparse even if forced
	if events := w.Events(); events != nil {
		t.Fatal("scan within a minute must be skipped")
	}
	// same mtime after a minute — nothing new
	nowValue = nowValue.Add(2 * time.Minute)
	if events := w.Events(); len(events) != 0 {
		t.Fatal("unchanged file must not reparse")
	}
	// modify file — reparsed
	time.Sleep(20 * time.Millisecond)
	writeICS(t, dir, "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:b\nSUMMARY:B\nDTSTART:20300115T150000Z\nEND:VEVENT\nEND:VCALENDAR\nBEGIN:VEVENT\nUID:c\nSUMMARY:C\nDTSTART:20300116T150000Z\nEND:VEVENT\nEND:VCALENDAR")
	os.Chtimes(path, nowValue, nowValue.Add(time.Second))
	nowValue = nowValue.Add(2 * time.Minute)
	if events := w.Events(); len(events) == 0 {
		t.Fatal("changed file must reparse")
	}
}

func Test_REM_R05MissingFileIsNonFatal(t *testing.T) {
	nowValue := time.Now()
	w := NewWatcher([]string{"/nonexistent/calendar.ics"}, func() time.Time { return nowValue })
	if events := w.Events(); len(events) != 0 {
		t.Fatal("missing file must degrade silently")
	}
}

func Test_REM_R01DefaultPathsDiscoverEvolutionDirs(t *testing.T) {
	home := t.TempDir()
	calDir := filepath.Join(home, ".local/share/evolution/calendar/system")
	if err := os.MkdirAll(calDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeICS(t, calDir, "BEGIN:VCALENDAR\nEND:VCALENDAR")
	paths := DefaultICSSearchPaths(home, []string{"/extra/file.ics"})
	if len(paths) != 2 {
		t.Fatalf("paths = %v, want evolution glob + extra", paths)
	}
}
