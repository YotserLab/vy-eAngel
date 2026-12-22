package reminders

import (
	"testing"
	"time"
)

const sampleICS = `BEGIN:VCALENDAR
VERSION:2.0
BEGIN:VEVENT
UID:event-1@example.com
SUMMARY:Reunião de equipe
DTSTART:20300115T150000Z
END:VEVENT
BEGIN:VEVENT
UID:event-2@example.com
SUMMARY:Weekly sync with a very long title that the spec folds onto a seco
 nd line for folding coverage
DTSTART;TZID=America/Sao_Paulo:20300115T100000
RRULE:FREQ=WEEKLY;INTERVAL=1;COUNT=4
END:VEVENT
BEGIN:VEVENT
UID:event-3@example.com
SUMMARY:Complex recurrence
DTSTART:20300115T150000
RRULE:FREQ=MONTHLY;BYDAY=1MO
END:VEVENT
END:VCALENDAR`

func Test_REM_R01ParsesEventFields(t *testing.T) {
	events := ParseICS(sampleICS)
	if len(events) != 3 {
		t.Fatalf("events = %d, want 3", len(events))
	}
	if events[0].UID != "event-1@example.com" || events[0].Summary != "Reunião de equipe" {
		t.Fatalf("first event = %+v", events[0])
	}
	if events[0].Start.UTC().Hour() != 15 {
		t.Fatalf("start = %v, want 15:00 UTC", events[0].Start)
	}
	// folded lines join correctly
	if len(events[1].Summary) < 60 {
		t.Fatalf("folded summary truncated: %q", events[1].Summary)
	}
}

func Test_REM_R04WeeklyRecurrenceExpandsWithinHorizon(t *testing.T) {
	events := ParseICS(sampleICS)
	weekly := events[1]
	now := time.Date(2030, 1, 14, 12, 0, 0, 0, time.Local)
	occurrences := weekly.Occurrences(now, time.Duration(HorizonDays)*24*time.Hour)
	if len(occurrences) < 1 {
		t.Fatal("weekly event produced no occurrences")
	}
	// COUNT=4 bounds total expansion even with a huge horizon
	far := weekly.Occurrences(now, 90*24*time.Hour)
	if len(far) > 4 {
		t.Fatalf("count bound ignored: %d occurrences", len(far))
	}
}

func Test_REM_R04ComplexRecurrenceNeverCrashes(t *testing.T) {
	events := ParseICS(sampleICS)
	monthly := events[2]
	if monthly.Freq != "" {
		t.Fatal("unsupported frequency must be ignored")
	}
	// treated as one-shot
	now := time.Date(2030, 1, 14, 12, 0, 0, 0, time.Local)
	occ := monthly.Occurrences(now, time.Duration(HorizonDays)*24*time.Hour)
	if len(occ) != 1 {
		t.Fatalf("one-shot fallback occurrences = %d, want 1", len(occ))
	}
}

func Test_REM_R05MalformedContentDegradesNonFatally(t *testing.T) {
	events := ParseICS("this is not ical at all\nBEGIN:VEVENT\nSUMMARY:orphan\n")
	if len(events) != 0 {
		t.Fatal("garbage must produce no events, not a crash")
	}
	events = ParseICS("")
	if events == nil {
		// empty input must not panic; nil or empty slice are both fine
		return
	}
}

func Test_REM_R06PastEventsProduceNoOccurrences(t *testing.T) {
	ev := Event{UID: "x", Summary: "past", Start: time.Date(2020, 1, 1, 10, 0, 0, 0, time.Local)}
	now := time.Now()
	if occ := ev.Occurrences(now, time.Duration(HorizonDays)*24*time.Hour); len(occ) != 0 {
		t.Fatal("past one-shot events must not schedule")
	}
}
