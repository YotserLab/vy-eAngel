package reminders

import (
	"fmt"
	"time"
)

// Scheduler computes due occurrences and dedupes fired ones (REM-R02c).
type Scheduler struct {
	leadMinutes int
	fired       map[string]bool
	now         func() time.Time
}

func NewScheduler(leadMinutes int, now func() time.Time) *Scheduler {
	if now == nil {
		now = time.Now
	}
	return &Scheduler{leadMinutes: leadMinutes, fired: map[string]bool{}, now: now}
}

// Due returns the alert text for the first occurrence whose alert time
// has arrived, marking it fired. The alert time is start minus the
// configured lead (REM-R02a).
func (s *Scheduler) Due(events []Event) (string, bool) {
	now := s.now()
	horizon := time.Duration(HorizonDays) * 24 * time.Hour
	for _, ev := range events {
		for _, start := range ev.Occurrences(now, horizon) {
			key := ev.UID + "|" + start.Format(time.RFC3339)
			if s.fired[key] {
				continue
			}
			alertAt := start.Add(-time.Duration(s.leadMinutes) * time.Minute)
			if now.Before(alertAt) {
				continue
			}
			// do not fire for occurrences long past — avoids a storm when
			// the app starts after several lead windows elapsed (REM-R06)
			if now.Sub(start) > 30*time.Minute {
				s.fired[key] = true
				continue
			}
			s.fired[key] = true
			return AlertText(ev.Summary, start, s.leadMinutes, now), true
		}
	}
	return "", false
}

// AlertText builds the balloon message with summary and start time
// (REM-R02b).
func AlertText(summary string, start time.Time, leadMinutes int, now time.Time) string {
	when := start.Format("15:04")
	if leadMinutes > 0 && now.Before(start) {
		return fmt.Sprintf("Lembrete: %s às %s", summary, when)
	}
	return fmt.Sprintf("Agora: %s (%s)", summary, when)
}

// DueLocal checks config-file reminders firing exactly at their configured
// wall-clock time (REM-R03). Recurrence "daily" fires every day, "weekly"
// on the same weekday as first fired, empty means once per run.
func (s *Scheduler) DueLocal(reminders []LocalReminder) (string, bool) {
	text, fire, _ := s.DueLocalKeyed(reminders)
	return text, fire
}

func (s *Scheduler) dueOne(r LocalReminder) (string, bool) {
	now := s.now()
	// REM-R08a: fired one-time reminders never fire again unless reactivated.
	if r.Recurrence == "" && r.FiredAt != "" {
		return "", false
	}
	hour, minute, ok := parseHHMM(r.Time)
	if !ok || r.Message == "" {
		return "", false
	}
	if now.Hour() != hour || now.Minute() != minute {
		return "", false
	}
	key := "local|" + r.Time + "|" + r.Message + "|" + now.Format("2006-01-02")
	if r.Recurrence == "weekly" {
		key += "|week" + fmt.Sprint(weekOfYear(now))
	} else if r.Recurrence == "" {
		key = "local-once|" + r.Time + "|" + r.Message
	}
	if s.fired[key] {
		return "", false
	}
	s.fired[key] = true
	return "Lembrete: " + r.Message, true
}

// REM-R08: one-time reminders carry a full lifecycle — fire once, archive,
// purge after retention.
// Purgeable reports which indexes are fired one-time reminders older than
// the retention window (REM-R08c); recurring reminders never purge.
func Purgeable(reminders []LocalReminder, archiveDays int, now time.Time) []int {
	var out []int
	for i, r := range reminders {
		if r.Recurrence != "" || r.FiredAt == "" {
			continue
		}
		firedAt, err := time.Parse(time.RFC3339, r.FiredAt)
		if err != nil {
			continue
		}
		if now.Sub(firedAt) >= time.Duration(archiveDays)*24*time.Hour {
			out = append(out, i)
		}
	}
	return out
}

// LocalReminder mirrors the config shape without importing config.
type LocalReminder struct {
	Time       string
	Message    string
	Recurrence string
	FiredAt    string
}

// FiredKey identifies the reminder that just fired so the caller can
// persist its timestamp (REM-R08a). Empty when nothing fired.
func (s *Scheduler) DueLocalKeyed(reminders []LocalReminder) (string, bool, int) {
	for i, r := range reminders {
		text, fire := s.dueOne(r)
		if fire {
			return text, true, i
		}
	}
	return "", false, -1
}

func parseHHMM(v string) (int, int, bool) {
	var h, m int
	if len(v) != 5 || v[2] != ':' {
		return 0, 0, false
	}
	h = (int(v[0]-'0')*10 + int(v[1]-'0'))
	m = (int(v[3]-'0')*10 + int(v[4]-'0'))
	if h > 23 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

func weekOfYear(t time.Time) int {
	_, w := t.ISOWeek()
	return w
}
