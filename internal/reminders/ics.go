package reminders

import (
	"strings"
	"time"
)

// Event is one parsed calendar occurrence source (REM-R01).
type Event struct {
	UID       string
	Summary   string
	Start     time.Time
	Freq      string // "", "DAILY", "WEEKLY"
	Interval  int
	Until     time.Time
	Count     int
	AllDay    bool
}

// HorizonDays bounds occurrence expansion into the future (REM-R06).
const HorizonDays = 8

// ParseICS extracts VEVENT entries from iCalendar content. Malformed
// content degrades non-fatally: whatever parsed is returned (REM-R05).
func ParseICS(data string) []Event {
	unfolded := unfoldLines(data)
	var events []Event
	var cur *Event
	for _, line := range unfolded {
		upper := strings.ToUpper(line)
		switch {
		case upper == "BEGIN:VEVENT":
			cur = &Event{Interval: 1}
		case upper == "END:VEVENT":
			if cur != nil && cur.UID != "" && !cur.Start.IsZero() {
				events = append(events, *cur)
			}
			cur = nil
		case cur != nil:
			parseEventLine(cur, line)
		}
	}
	return events
}

// unfoldLines joins RFC 5545 folded lines (continuation lines start with
// a space or tab).
func unfoldLines(data string) []string {
	raw := strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n")
	var out []string
	for _, line := range raw {
		if len(line) > 0 && (line[0] == ' ' || line[0] == '\t') && len(out) > 0 {
			out[len(out)-1] += line[1:]
			continue
		}
		if strings.TrimSpace(line) != "" {
			out = append(out, strings.TrimRight(line, "\r"))
		}
	}
	return out
}

func parseEventLine(ev *Event, line string) {
	name, params, value := splitProperty(line)
	switch name {
	case "UID":
		ev.UID = value
	case "SUMMARY":
		ev.Summary = value
	case "DTSTART":
		ev.Start, ev.AllDay = parseICSTime(value, params)
	case "RRULE":
		parseRRule(ev, value)
	}
}

// splitProperty splits "NAME;PARAM=VAL:VALUE" into uppercased name,
// params map and value.
func splitProperty(line string) (string, map[string]string, string) {
	params := map[string]string{}
	idx := strings.Index(line, ":")
	if idx < 0 {
		return strings.ToUpper(line), params, ""
	}
	head, value := line[:idx], line[idx+1:]
	parts := strings.Split(head, ";")
	for _, p := range parts[1:] {
		if kv := strings.SplitN(p, "=", 2); len(kv) == 2 {
			params[strings.ToUpper(kv[0])] = kv[1]
		}
	}
	return strings.ToUpper(parts[0]), params, value
}

// parseICSTime handles UTC (…Z), local floating and date-only values.
func parseICSTime(value string, params map[string]string) (time.Time, bool) {
	value = strings.TrimSpace(value)
	if len(value) == 8 {
		// date-only: all-day event, interpreted in local time
		if t, err := time.ParseInLocation("20060102", value, time.Local); err == nil {
			return t, true
		}
		return time.Time{}, true
	}
	if strings.HasSuffix(value, "Z") {
		if t, err := time.Parse("20060102T150405Z", value); err == nil {
			return t.Local(), false
		}
		return time.Time{}, false
	}
	// floating or TZID-qualified — treated as local time
	if t, err := time.ParseInLocation("20060102T150405", value, time.Local); err == nil {
		return t, false
	}
	return time.Time{}, false
}

// parseRRule supports FREQ=DAILY/WEEKLY with INTERVAL, UNTIL and COUNT;
// anything else leaves Freq empty so the event is treated as a one-shot
// (REM-R04: complex recurrence never crashes parsing).
func parseRRule(ev *Event, value string) {
	for _, part := range strings.Split(value, ";") {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch strings.ToUpper(kv[0]) {
		case "FREQ":
			freq := strings.ToUpper(kv[1])
			if freq == "DAILY" || freq == "WEEKLY" {
				ev.Freq = freq
			}
		case "INTERVAL":
			if n := atoiSafe(kv[1]); n > 0 {
				ev.Interval = n
			}
		case "UNTIL":
			if t, allDay := parseICSTime(kv[1], nil); !t.IsZero() {
				ev.Until = t
				_ = allDay
			}
		case "COUNT":
			ev.Count = atoiSafe(kv[1])
		}
	}
}

func atoiSafe(s string) int {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

// Occurrences expands the event into concrete occurrences within
// [now, now+horizon). One-shot events in the past produce nothing
// (REM-R06); recurrence is capped by UNTIL/COUNT when present.
func (e Event) Occurrences(now time.Time, horizon time.Duration) []time.Time {
	end := now.Add(horizon)
	step := time.Duration(e.Interval) * 24 * time.Hour
	if e.Freq == "WEEKLY" {
		step *= 7
	}
	var out []time.Time
	if e.Freq == "" {
		if !e.Start.Before(now) && e.Start.Before(end) {
			out = append(out, e.Start)
		}
		return out
	}
	produced := 0
	for t := e.Start; t.Before(end); t = t.Add(step) {
		produced++
		if e.Count > 0 && produced > e.Count {
			break
		}
		if !e.Until.IsZero() && t.After(e.Until) {
			break
		}
		if !t.Before(now) {
			out = append(out, t)
		}
		// safety: interval zero would loop forever
		if e.Interval <= 0 {
			break
		}
	}
	return out
}
