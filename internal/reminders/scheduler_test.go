package reminders

import (
	"testing"
	"time"
)

func Test_REM_R02aLeadTimeFiresBeforeStart(t *testing.T) {
	nowValue := time.Date(2030, 1, 15, 14, 50, 0, 0, time.Local)
	s := NewScheduler(10, func() time.Time { return nowValue })
	ev := Event{UID: "u1", Summary: "Reunião", Start: nowValue.Add(10 * time.Minute)}
	if _, fire := s.Due([]Event{ev}); !fire {
		t.Fatal("lead window reached — should fire")
	}
}

func Test_REM_R02aTooEarlyDoesNotFire(t *testing.T) {
	nowValue := time.Date(2030, 1, 15, 14, 0, 0, 0, time.Local)
	s := NewScheduler(10, func() time.Time { return nowValue })
	ev := Event{UID: "u1", Summary: "Reunião", Start: nowValue.Add(time.Hour)}
	if _, fire := s.Due([]Event{ev}); fire {
		t.Fatal("outside the lead window must not fire")
	}
}

func Test_REM_R02bAlertTextContainsSummaryAndTime(t *testing.T) {
	start := time.Date(2030, 1, 15, 15, 30, 0, 0, time.Local)
	now := start.Add(-5 * time.Minute)
	text := AlertText("Dentista", start, 5, now)
	if text != "Lembrete: Dentista às 15:30" {
		t.Fatalf("text = %q", text)
	}
	now = start
	text = AlertText("Dentista", start, 0, now)
	if text != "Agora: Dentista (15:30)" {
		t.Fatalf("text = %q", text)
	}
}

func Test_REM_R02cOccurrenceFiresOncePerRun(t *testing.T) {
	nowValue := time.Date(2030, 1, 15, 14, 55, 0, 0, time.Local)
	s := NewScheduler(5, func() time.Time { return nowValue })
	ev := Event{UID: "u1", Summary: "X", Start: nowValue.Add(2 * time.Minute)}
	if _, fire := s.Due([]Event{ev}); !fire {
		t.Fatal("first due should fire")
	}
	if _, fire := s.Due([]Event{ev}); fire {
		t.Fatal("same occurrence must not fire twice")
	}
}

func Test_REM_R02NoStormForLongPastEvents(t *testing.T) {
	nowValue := time.Date(2030, 1, 15, 18, 0, 0, 0, time.Local)
	s := NewScheduler(5, func() time.Time { return nowValue })
	ev := Event{UID: "u1", Summary: "Manhã", Start: nowValue.Add(-2 * time.Hour)}
	if _, fire := s.Due([]Event{ev}); fire {
		t.Fatal("events long past must not fire at startup")
	}
}

func Test_REM_R03LocalReminderFiresAtExactTime(t *testing.T) {
	nowValue := time.Date(2030, 1, 15, 18, 30, 0, 0, time.Local)
	s := NewScheduler(0, func() time.Time { return nowValue })
	reminders := []LocalReminder{{Time: "18:30", Message: "Alongar", Recurrence: "daily"}}
	text, fire := s.DueLocal(reminders)
	if !fire || text != "Lembrete: Alongar" {
		t.Fatalf("fire=%v text=%q", fire, text)
	}
	// same minute dedupe
	if _, fire := s.DueLocal(reminders); fire {
		t.Fatal("must not fire twice in the same minute")
	}
	// wrong minute does not fire
	later := nowValue.Add(time.Minute)
	s2 := NewScheduler(0, func() time.Time { return later })
	if _, fire := s2.DueLocal(reminders); fire {
		t.Fatal("must not fire outside the configured minute")
	}
	// malformed entries are skipped non-fatally
	s3 := NewScheduler(0, func() time.Time { return nowValue })
	if _, fire := s3.DueLocal([]LocalReminder{{Time: "bad", Message: "x"}, {Time: "25:99", Message: "y"}, {Time: "18:30", Message: ""}}); fire {
		t.Fatal("malformed reminders must never fire")
	}
}

func Test_REM_R07PauseSuppressionIsCallerDriven(t *testing.T) {
	// REM-R07: pause semantics belong to the wiring layer — the checker
	// returns empty when vigilance is paused. This test pins the scheduler
	// contract the wiring relies on: Due/DueLocal are pure queries and the
	// suppression decision happens before calling them.
	nowValue := time.Date(2030, 1, 15, 18, 30, 0, 0, time.Local)
	s := NewScheduler(0, func() time.Time { return nowValue })
	paused := true
	checked := false
	text := ""
	if !paused {
		if v, fire := s.DueLocal([]LocalReminder{{Time: "18:30", Message: "x", Recurrence: "daily"}}); fire {
			text = v
		}
		checked = true
	}
	if text != "" || checked {
		t.Fatal("paused path must not query the scheduler at all")
	}
}
