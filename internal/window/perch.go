package window

import (
	"errors"
	"time"
)

type Geometry struct {
	ID                  uint32
	X, Y, Width, Height int
}
type Provider interface{ TopWindowGeometry() (Geometry, error) }

var ErrUnsupported = errors.New("window interaction unsupported")

type Percher struct {
	provider Provider
	checked  time.Time
	x, y     int
	ok       bool
}

func NewPercher(provider Provider) *Percher { return &Percher{provider: provider} }
func (p *Percher) PerchTarget(petWidth, petHeight int) (int, int, bool) {
	// INT-R09
	if p == nil || p.provider == nil {
		return 0, 0, false
	}
	now := time.Now()
	if now.Sub(p.checked) < 500*time.Millisecond {
		return p.x, p.y, p.ok
	}
	p.checked = now
	g, err := p.provider.TopWindowGeometry()
	if err != nil || g.Width < petWidth || g.Height <= 0 || g.Y < petHeight {
		p.ok = false
		return 0, 0, false
	}
	// INT-R10
	p.x = g.X + (g.Width-petWidth)/2
	p.y = g.Y - petHeight
	p.ok = true
	return p.x, p.y, true
}
