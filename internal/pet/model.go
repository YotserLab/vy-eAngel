package pet

import (
	"github.com/yotserlab/vy-eangel/internal/desktop"
	"math"
	"math/rand"
	"time"
)

type State string

const (
	StateFlying   State = "flying"
	StateFalling  State = "falling"
	StateWalking  State = "walking"
	StateSleeping State = "sleeping"
	StateDragging State = "dragging"
)

type RandomSource interface {
	Intn(n int) int
}

type Model struct {
	staticMode    bool
	x             float64
	y             float64
	vx            float64
	vy            float64
	state         State
	tick          int
	stateTick     int
	screenW       int
	screenH       int
	monitors      []desktop.MonitorRect
	flightBaseY   float64
	walkDuration  int
	sleepDuration int
	flyDuration   int
	nextBlink     int
	blinkEnd      int
	blinkDuration int
	waveEnd       int
	surprisedEnd  int
	openWingsEnd  int
	nextAction    int
	actionEnd     int
	actionKind    int
	flightMode    int
	rng           RandomSource
}

func NewModel(screenW, screenH int, rng RandomSource) *Model {
	if rng == nil {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	y := float64(screenH - WindowHeight - 100)
	if y < 0 {
		y = 0
	}
	m := &Model{
		x:       float64(screenW) / 2,
		y:       y,
		vx:      1.2,
		screenW: screenW,
		screenH: screenH,
		rng:     rng,
	}
	m.scheduleBlink()
	m.enterFlying()
	return m
}

func (m *Model) SetScreenSize(width, height int) {
	m.screenW = width
	m.screenH = height
}

func (m *Model) ClampToCanvas(width, height int) bool {
	maxX := float64(m.screenW - width)
	maxY := float64(m.screenH - height)
	if maxX < 0 {
		maxX = 0
	}
	if maxY < 0 {
		maxY = 0
	}
	x := math.Max(0, math.Min(m.x, maxX))
	y := math.Max(0, math.Min(m.y, maxY))
	changed := x != m.x || y != m.y
	m.x = x
	m.y = y
	return changed
}

// SetStaticMode toggles the frozen behavior (PET-R07b).
func (m *Model) SetStaticMode(on bool) {
	m.staticMode = on
	// entering static mode mid-flight rests the pet in place
	if on && m.state != StateDragging {
		m.state = StateSleeping
		m.stateTick = 0
	}
}

func (m *Model) UpdatePerched(x, y int) {
	m.tick++
	m.stateTick++
	m.updateBlink()
	m.updateCompanionAction()
	m.x = float64(x)
	m.y = float64(y)
	m.vy = 0
}

func (m *Model) ReleasePerch() {
	// INT-R10
	m.state = StateFalling
	m.stateTick = 0
	m.vy = 0
}

func (m *Model) Update() {
	m.tick++
	m.stateTick++
	m.updateBlink()
	m.updateCompanionAction()

	// PET-R07b: static mode freezes all autonomous movement; only drag
	// interactions change the position.
	if m.staticMode && m.state != StateDragging {
		return
	}

	switch m.state {
	case StateFlying:
		m.updateFlying()
	case StateFalling:
		m.updateFalling()
	case StateWalking:
		m.updateWalking()
	case StateSleeping:
		m.updateSleeping()
	}
}

func (m *Model) updateFlying() {
	// PET-R14
	cruisingY := m.cruisingY()
	if m.flightBaseY > cruisingY {
		m.flightBaseY = math.Max(cruisingY, m.flightBaseY-2)
	}

	// PET-R01
	// CMP-R06
	if m.flightMode == 1 {
		m.x += math.Copysign(0.8, m.vx)
	} else if m.flightMode == 2 {
		m.x += math.Copysign(1.5, m.vx)
	} else {
		m.x += m.vx
	}
	m.y = m.flightBaseY + math.Sin(float64(m.tick)*0.08)*1.5
	m.clampHorizontal()

	// PET-R13
	if m.stateTick >= m.flyDuration {
		m.state = StateFalling
		m.stateTick = 0
		m.vy = 0
	}
}

func (m *Model) BeginDrag() {
	// CMP-R04
	m.surprisedEnd = m.tick + 45
	// PET-R06
	m.state = StateDragging
	m.stateTick = 0
	m.vy = 0
}

func (m *Model) DragTo(x, y float64) {
	// PET-R06
	if m.state != StateDragging {
		return
	}
	m.x = x
	m.y = y
}

func (m *Model) EndDrag() {
	if m.state != StateDragging {
		return
	}

	// PET-R07b: in static mode the pet rests exactly where released.
	if m.staticMode {
		m.state = StateSleeping
		m.stateTick = 0
		return
	}

	// PET-R07/PET-R07a
	if m.y >= m.floorY() {
		m.y = m.floorY()
		m.enterWalking()
		return
	}
	m.state = StateFalling
	m.stateTick = 0
	m.vy = 0
	// CMP-R04
	if m.y < m.floorY()-120 {
		m.openWingsEnd = m.tick + 30
	}
}

func (m *Model) StartWave() {
	// CMP-R03
	m.waveEnd = m.tick + 38
}

func (m *Model) Reaction() (wave, surprised, openWings bool) {
	return m.tick < m.waveEnd, m.tick < m.surprisedEnd, m.tick < m.openWingsEnd
}

func (m *Model) cruisingY() float64 {
	cruising := m.floorY() - 140
	if cruising < 0 {
		return 0
	}
	return cruising
}

// SetMonitors installs the virtual desktop layout (MON-R01). A single
// rectangle reproduces legacy single-monitor physics exactly (MON-R05).
func (m *Model) SetMonitors(rects []desktop.MonitorRect) {
	m.monitors = rects
}

func (m *Model) centerX() float64 { return m.x + WindowWidth/2 }

// MON-R04: drags are never edge-clamped — after release the physics resume
// in whichever monitor contains the horizontal center (currentRect).
// MON-R02c: the rect containing the angel horizontal center, or the nearest
// one when crossing a gap — vertical clamping follows that monitor.
func (m *Model) currentRect() (desktop.MonitorRect, bool) {
	if len(m.monitors) == 0 {
		return desktop.MonitorRect{X: 0, Y: 0, W: m.screenW, H: m.screenH}, false
	}
	cx := m.centerX()
	for _, r := range m.monitors {
		if r.ContainsX(cx) {
			return r, true
		}
	}
	// nearest rect by horizontal distance — used mid-gap while crossing
	best := m.monitors[0]
	bestDist := 1e18
	for _, r := range m.monitors {
		d := math.Abs(float64(r.X+r.W/2) - cx)
		if d < bestDist {
			bestDist = d
			best = r
		}
	}
	return best, false
}

func (m *Model) floorY() float64 {
	if len(m.monitors) > 0 {
		r, _ := m.currentRect()
		floor := float64(r.Y+r.H) - WindowHeight
		if floor < float64(r.Y) {
			return float64(r.Y)
		}
		return floor
	}
	floor := float64(m.screenH - WindowHeight)
	if floor < 0 {
		return 0
	}
	return floor
}

func (m *Model) updateFalling() {
	// PET-R03
	m.vy += 0.35
	m.y += m.vy
	if m.y >= m.floorY() {
		m.enterWalking()
	}
}

func (m *Model) enterWalking() {
	m.state = StateWalking
	m.stateTick = 0
	m.y = m.floorY()
	m.vy = 0

	// PET-R04
	if m.vx == 0 {
		if m.rng.Intn(2) == 0 {
			m.vx = -0.8
		} else {
			m.vx = 0.8
		}
	} else {
		m.vx = math.Copysign(0.8, m.vx)
	}
	m.walkDuration = 180 + m.rng.Intn(241)
}

func (m *Model) updateWalking() {
	// PET-R04
	m.x += m.vx
	m.clampHorizontal()
	if m.stateTick >= m.walkDuration {
		if m.rng.Intn(2) == 0 {
			m.enterFlying()
		} else {
			m.enterSleeping()
		}
	}
}

func (m *Model) enterSleeping() {
	m.state = StateSleeping
	m.stateTick = 0
	m.y = m.floorY()
	m.vx = 0
	m.vy = 0

	// PET-R05
	m.sleepDuration = 240 + m.rng.Intn(361)
}

func (m *Model) updateSleeping() {
	// PET-R05
	m.y = m.floorY()
	if m.stateTick >= m.sleepDuration {
		m.enterFlying()
	}
}

func (m *Model) enterFlying() {
	m.state = StateFlying
	m.stateTick = 0
	m.flightBaseY = m.y
	m.vy = 0

	// PET-R13
	m.flyDuration = 180 + m.rng.Intn(241)
	if m.vx == 0 {
		if m.rng.Intn(2) == 0 {
			m.vx = -1.2
		} else {
			m.vx = 1.2
		}
	} else {
		m.vx = math.Copysign(1.2, m.vx)
	}
	// CMP-R06
	m.flightMode = m.rng.Intn(3)
}

func (m *Model) clampHorizontal() {
	// MON-R02: cross-monitor travel happens only in multi-monitor layouts.
	// MON-R02a/MON-R02b: with multiple monitors the angel continues into an
	// adjacent monitor when one covers its position beyond the edge, and
	// bounces only where no monitor exists.
	if len(m.monitors) > 1 {
		cx := m.centerX()
		covered := false
		for _, r := range m.monitors {
			if r.ContainsX(cx) && r.OverlapsY(m.y+WindowHeight/2) {
				covered = true
				break
			}
		}
		if !covered {
			// step back inside the nearest monitor and reverse direction
			r, _ := m.currentRect()
			if cx < float64(r.X) {
				m.x = float64(r.X) + 1
				m.vx = math.Abs(m.vx)
			} else {
				m.x = float64(r.X+r.W) - WindowWidth - 1
				m.vx = -math.Abs(m.vx)
			}
		}
		return
	}
	maxX := float64(m.screenW - WindowWidth)
	if maxX < 0 {
		maxX = 0
	}

	// PET-R02
	if m.x <= 0 {
		m.x = 0
		m.vx = math.Abs(m.vx)
	} else if m.x >= maxX {
		m.x = maxX
		m.vx = -math.Abs(m.vx)
	}
}

func (m *Model) SpriteKey() string {
	switch m.state {
	case StateFlying, StateFalling:
		if (m.tick/12)%2 == 1 {
			return "wings_down"
		}
		return "wings_up"
	case StateWalking:
		if (m.tick/16)%2 == 1 {
			return "walk_right"
		}
		return "walk_left"
	case StateSleeping:
		return "sleeping"
	default:
		return "wings_up"
	}
}

func (m *Model) MirrorSprite() bool {
	// PET-R09
	return m.vx < 0
}

func (m *Model) scheduleBlink() {
	// CMP-R01
	m.nextBlink = m.tick + 180 + m.rng.Intn(421)
	m.blinkDuration = 6 + m.rng.Intn(5)
	m.blinkEnd = 0
}

func (m *Model) updateBlink() {
	// CMP-R01
	if m.blinkEnd == 0 && m.tick >= m.nextBlink {
		m.blinkEnd = m.tick + m.blinkDuration
	}
	if m.blinkEnd != 0 && m.tick >= m.blinkEnd {
		m.scheduleBlink()
	}
}

func (m *Model) Blinking() bool {
	return m.blinkEnd != 0 && m.tick < m.blinkEnd
}

func (m *Model) updateCompanionAction() {
	if m.nextAction == 0 {
		// CMP-R05
		m.nextAction = m.tick + 600 + m.flyDuration%600
	}
	if m.actionEnd == 0 && m.tick >= m.nextAction {
		// CMP-R05
		m.actionKind = m.rng.Intn(3)
		m.actionEnd = m.tick + 90 + m.rng.Intn(91)
	}
	if m.actionEnd != 0 && m.tick >= m.actionEnd {
		m.actionEnd = 0
		// CMP-R05
		m.nextAction = m.tick + 600 + m.rng.Intn(601)
	}
}

func (m *Model) CompanionAction() int {
	if m.tick < m.actionEnd {
		return m.actionKind + 1
	}
	return 0
}
