package desktop

import (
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
	Visible bool
	Message messages.Message
}

type AlertScheduler struct {
	rng          AlertRandomSource
	now          func() time.Time
	started      bool
	visible      bool
	visibleUntil time.Time
	nextAt       time.Time
	message      messages.Message
}

func NewAlertScheduler(rng AlertRandomSource, now func() time.Time) *AlertScheduler {
	if now == nil {
		now = time.Now
	}
	return &AlertScheduler{rng: rng, now: now}
}

func (s *AlertScheduler) Update(idle IdleStatus, library messages.Library) AlertState {
	now := s.now()
	// DSK-R02b
	// DSK-R06
	if !idle.Available || idle.IdleMilliseconds < AlertIdleThresholdMilliseconds || len(library.Messages) == 0 {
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
		return s.state()
	}

	// DSK-R04
	if s.visible {
		if now.Before(s.visibleUntil) {
			return s.state()
		}
		s.visible = false
		interval := AlertMinRecurrence
		// DSK-R05
		if s.rng != nil {
			interval += time.Duration(s.rng.Intn(AlertRecurrenceRangeSeconds)) * time.Second
		}
		s.nextAt = now.Add(interval)
		return AlertState{}
	}

	// DSK-R05
	if !s.nextAt.IsZero() && !now.Before(s.nextAt) {
		s.show(now, library)
		return s.state()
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

func (s *AlertScheduler) state() AlertState {
	return AlertState{Visible: s.visible, Message: s.message}
}

type AlertController struct {
	poller    *IdlePoller
	scheduler *AlertScheduler
	library   *messages.LibrarySet
}

func NewAlertController(poller *IdlePoller, scheduler *AlertScheduler, library *messages.LibrarySet) *AlertController {
	return &AlertController{poller: poller, scheduler: scheduler, library: library}
}

func (c *AlertController) Update() AlertState {
	if c == nil || c.poller == nil || c.scheduler == nil || c.library == nil {
		return AlertState{}
	}
	library := c.library.Active()
	if len(library.Messages) == 0 {
		return AlertState{}
	}
	return c.scheduler.Update(c.poller.Status(), library)
}
