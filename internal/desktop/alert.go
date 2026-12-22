package desktop

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yotserlab/vy-eangel/internal/messages"
)

const (
	AlertIdleThresholdMilliseconds = 60000
	AlertVisibleDuration           = 12 * time.Second
	AlertMinRecurrence             = 120 * time.Second
	AlertRecurrenceRangeSeconds    = 181
)

type AlertRandomSource interface {
	Intn(n int) int
}

type AlertState struct {
	Visible   bool
	Message   messages.Message
	PageText  string
	PageIndex int
}

type AlertSettings struct {
	mu           sync.RWMutex
	threshold    uint64
	minInterval  time.Duration
	maxInterval  time.Duration
	enabled      atomic.Bool
	preview      atomic.Bool
	pauseUntil   time.Time
	ThemeFilter  string
	QuietEnabled bool
	QuietStart   string
	QuietEnd     string
}

func NewAlertSettings() *AlertSettings {
	a := &AlertSettings{threshold: 60000, minInterval: 120 * time.Second, maxInterval: 300 * time.Second}
	a.enabled.Store(true)
	return a
}
func (a *AlertSettings) SetProfile(threshold uint64, min, max time.Duration) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.threshold = threshold
	a.minInterval = min
	a.maxInterval = max
}
func (a *AlertSettings) Profile() (uint64, time.Duration, time.Duration) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.threshold, a.minInterval, a.maxInterval
}
func (a *AlertSettings) SetContent(filter string, quiet bool, start, end string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.ThemeFilter = filter
	a.QuietEnabled = quiet
	a.QuietStart = start
	a.QuietEnd = end
}
func (a *AlertSettings) Content() (string, bool, string, string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.ThemeFilter, a.QuietEnabled, a.QuietStart, a.QuietEnd
}
func (a *AlertSettings) SetEnabled(v bool) { a.enabled.Store(v) }
func (a *AlertSettings) ToggleEnabled() bool {
	old := a.enabled.Load()
	a.enabled.Store(!old)
	return !old
}
func (a *AlertSettings) RequestPreview() { /* INT-R03 */ a.preview.Store(true) }

// MNU-R05a: vigilance pauses are bounded and expire without user intervention.
func (a *AlertSettings) PauseFor(d time.Duration, now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pauseUntil = now.Add(d)
}

func (a *AlertSettings) Paused(now time.Time) bool {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return !a.pauseUntil.IsZero() && now.Before(a.pauseUntil)
}

func FilterLibrary(library messages.Library, theme string) messages.Library {
	// ALT-R02
	if theme == "" || theme == "all" {
		return library
	}
	out := library
	out.Messages = nil
	for _, m := range library.Messages {
		if (theme == "revelation" && len(m.Reference) >= 10 && m.Reference[:10] == "Apocalipse") || messages.NormalizeTheme(m.Theme) == theme {
			out.Messages = append(out.Messages, m)
		}
	}
	return out
}

func QuietHoursActive(enabled bool, start, end string, now time.Time) bool {
	// ALT-R05
	if !enabled {
		return false
	}
	st, e := parseHM(start), parseHM(end)
	cur := now.Hour()*60 + now.Minute()
	if st == e {
		return true
	}
	if st < e {
		return cur >= st && cur < e
	}
	return cur >= st || cur < e
}
func parseHM(v string) int {
	var h, m int
	if n, _ := fmt.Sscanf(v, "%d:%d", &h, &m); n != 2 {
		return 0
	}
	return h*60 + m
}

type AlertScheduler struct {
	rng          AlertRandomSource
	now          func() time.Time
	started      bool
	visible      bool
	previewing   bool
	visibleUntil time.Time
	nextAt       time.Time
	settings     *AlertSettings
	message      messages.Message
}

func (s *AlertScheduler) SetSettings(settings *AlertSettings) { s.settings = settings }

func NewAlertScheduler(rng AlertRandomSource, now func() time.Time) *AlertScheduler {
	if now == nil {
		now = time.Now
	}
	return &AlertScheduler{rng: rng, now: now, settings: NewAlertSettings()}
}

func (s *AlertScheduler) Update(idle IdleStatus, library messages.Library) AlertState {
	now := s.now()
	// DSK-R02b
	// DSK-R06
	// MNU-R04: the menu-triggered test alert fires immediately,
	// regardless of idle time (preview path).
	preview := s.settings != nil && s.settings.preview.Swap(false)
	threshold := uint64(AlertIdleThresholdMilliseconds)
	enabled := true
	if s.settings != nil {
		threshold, _, _ = s.settings.Profile()
		enabled = s.settings.enabled.Load()
	}
	if preview && len(library.Messages) > 0 {
		s.started = true
		s.previewing = true
		s.show(now, library)
		return s.state(now)
	}
	// INT-R03
	if s.previewing {
		if now.Before(s.visibleUntil) {
			return s.state(now)
		}
		s.previewing = false
		s.started = false
		s.visible = false
		s.visibleUntil = time.Time{}
		s.nextAt = time.Time{}
		return AlertState{}
	}
	// MNU-R05: vigilance can be suspended from the pet context menu.
	// MNU-R05b: while paused, monitoring continues but new alerts are
	// suppressed; MNU-R05c: the reset mirrors returning from activity.
	paused := s.settings != nil && s.settings.Paused(now)
	if paused || !enabled || !idle.Available || idle.IdleMilliseconds < threshold || len(library.Messages) == 0 {
		s.started = false
		s.visible = false
		s.visibleUntil = time.Time{}
		s.nextAt = time.Time{}
		return AlertState{}
	}

	// DSK-R03
	if !s.started {
		s.started = true
		s.show(now, library)
		return s.state(now)
	}

	// DSK-R04
	if s.visible {
		if now.Before(s.visibleUntil) {
			return s.state(now)
		}
		s.visible = false
		interval := AlertMinRecurrence
		if s.settings != nil {
			_, interval, _ = s.settings.Profile()
		}
		// DSK-R05
		if s.rng != nil {
			span := AlertRecurrenceRangeSeconds
			if s.settings != nil {
				_, minI, maxI := s.settings.Profile()
				span = int(maxI.Seconds()-minI.Seconds()) + 1
			}
			interval += time.Duration(s.rng.Intn(span)) * time.Second
		}
		s.nextAt = now.Add(interval)
		return AlertState{}
	}

	// DSK-R05
	if !s.nextAt.IsZero() && !now.Before(s.nextAt) {
		s.show(now, library)
		return s.state(now)
	}
	return AlertState{}
}

func (s *AlertScheduler) show(now time.Time, library messages.Library) {
	index := 0
	// DSK-R03
	if s.rng != nil {
		index = s.rng.Intn(len(library.Messages))
	}
	s.message = library.Messages[index]
	s.visible = true
	// DSK-R04
	s.visibleUntil = now.Add(AlertVisibleDuration)
	s.nextAt = time.Time{}
}

// POM-R03: focus session completions present a custom message instead of a
// biblical verse, through the same visibility rules as any alert.
func (s *AlertScheduler) ShowCompletion(text string) {
	now := s.now()
	s.message = messages.Message{ID: "focus-completion", Text: text, Reference: ""}
	s.started = true
	s.previewing = true
	s.visible = true
	s.visibleUntil = now.Add(AlertVisibleDuration)
	s.nextAt = time.Time{}
}

func (s *AlertScheduler) state(now time.Time) AlertState {
	pageText := s.message.Text
	pageIndex := 0
	if s.visible {
		pages := messages.PaginateText(s.message.Text, 160)
		elapsed := AlertVisibleDuration - s.visibleUntil.Sub(now)
		// ALT-R04
		pageIndex = int(elapsed / (3 * time.Second))
		if pageIndex >= len(pages) {
			pageIndex = len(pages) - 1
		}
		if pageIndex < 0 {
			pageIndex = 0
		}
		pageText = pages[pageIndex]
	}
	return AlertState{Visible: s.visible, Message: s.message, PageText: pageText, PageIndex: pageIndex}
}

type AlertController struct {
	poller    *IdlePoller
	scheduler *AlertScheduler
	library   *messages.LibrarySet
}

func NewAlertController(poller *IdlePoller, scheduler *AlertScheduler, library *messages.LibrarySet) *AlertController {
	return &AlertController{poller: poller, scheduler: scheduler, library: library}
}

// POM-R03
func (c *AlertController) ShowCompletion(text string) {
	if c != nil && c.scheduler != nil {
		c.scheduler.ShowCompletion(text)
	}
}

func (c *AlertController) Update() AlertState {
	if c == nil || c.poller == nil || c.scheduler == nil || c.library == nil {
		return AlertState{}
	}
	library := c.library.Active()
	if len(library.Messages) == 0 {
		return AlertState{}
	}
	if c.scheduler.settings != nil {
		// ALT-R02
		filter, quiet, start, end := c.scheduler.settings.Content()
		library = FilterLibrary(library, filter)
		// ALT-R05
		if QuietHoursActive(quiet, start, end, time.Now()) {
			return AlertState{}
		}
	}
	return c.scheduler.Update(c.poller.Status(), library)
}
