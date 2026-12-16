package desktop

import "time"

type IdleStatus struct {
	Available        bool
	IdleMilliseconds uint64
}

type IdleSource interface {
	IdleMilliseconds() (uint64, error)
}

type IdlePoller struct {
	source   IdleSource
	now      func() time.Time
	polled   bool
	lastPoll time.Time
	cached   IdleStatus
}

func NewIdlePoller(source IdleSource, now func() time.Time) *IdlePoller {
	if now == nil {
		now = time.Now
	}
	return &IdlePoller{source: source, now: now}
}

func (p *IdlePoller) Status() IdleStatus {
	// DSK-R02
	if p.source == nil {
		return IdleStatus{Available: false}
	}

	now := p.now()
	// DSK-R02a
	if p.polled && now.Sub(p.lastPoll) < time.Second {
		return p.cached
	}

	value, err := p.source.IdleMilliseconds()
	p.polled = true
	p.lastPoll = now
	// DSK-R02b
	if err != nil {
		p.cached = IdleStatus{Available: false}
		return p.cached
	}
	p.cached = IdleStatus{Available: true, IdleMilliseconds: value}
	return p.cached
}

type MutterCaller interface {
	Call(method string) (uint64, error)
}

type MutterIdleSource struct {
	caller MutterCaller
}

const MutterGetIdleTimeMethod = "org.gnome.Mutter.IdleMonitor.GetIdletime"

func NewMutterIdleSourceWithCaller(caller MutterCaller) *MutterIdleSource {
	return &MutterIdleSource{caller: caller}
}

func (s *MutterIdleSource) IdleMilliseconds() (uint64, error) {
	// DSK-R01
	return s.caller.Call(MutterGetIdleTimeMethod)
}
