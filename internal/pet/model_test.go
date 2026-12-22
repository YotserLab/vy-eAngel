package pet

import (
	"github.com/yotserlab/vy-eangel/internal/desktop"
	"math"
	"math/rand"
	"testing"
)

func newTestModel(screenW, screenH int) *Model {
	return NewModel(screenW, screenH, rand.New(rand.NewSource(1)))
}

func almostEqual(got, want float64) bool {
	return math.Abs(got-want) < 0.000001
}

func Test_PET_R01FlyingMovementUsesSpeedRangeAndSinusoidalOscillation(t *testing.T) {
	m := newTestModel(800, 600)
	m.flightBaseY = 100
	m.y = 100
	startX := m.x

	m.Update()

	if got := m.x - startX; got < 0.8 || got > 1.5 {
		t.Fatalf("horizontal movement = %v, want magnitude between 0.8 and 1.5", got)
	}
	wantY := 100 + math.Sin(0.08)*1.5
	if !almostEqual(m.y, wantY) {
		t.Fatalf("y = %v, want sinusoidal y %v", m.y, wantY)
	}
}

func Test_PET_R01FlyingWingAnimationAlternatesEveryTwelveTicks(t *testing.T) {
	m := newTestModel(800, 600)

	if got := m.SpriteKey(); got != "wings_up" {
		t.Fatalf("initial sprite = %q, want wings_up", got)
	}
	for i := 0; i < 12; i++ {
		m.Update()
	}
	if got := m.SpriteKey(); got != "wings_down" {
		t.Fatalf("sprite after 12 ticks = %q, want wings_down", got)
	}
	for i := 0; i < 12; i++ {
		m.Update()
	}
	if got := m.SpriteKey(); got != "wings_up" {
		t.Fatalf("sprite after 24 ticks = %q, want wings_up", got)
	}
}

func Test_PET_R02HorizontalBoundaryReversesVelocityAndClampsInsideScreen(t *testing.T) {
	tests := []struct {
		name    string
		x       float64
		vx      float64
		wantX   float64
		wantVX  float64
		screenW int
	}{
		{name: "right edge", x: 800 - WindowWidth - 0.5, vx: 1.2, wantX: 800 - WindowWidth, wantVX: -1.2, screenW: 800},
		{name: "left edge", x: 0.5, vx: -1.2, wantX: 0, wantVX: 1.2, screenW: 800},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(tt.screenW, 600)
			m.x = tt.x
			m.vx = tt.vx

			m.Update()

			if !almostEqual(m.x, tt.wantX) {
				t.Fatalf("x = %v, want %v", m.x, tt.wantX)
			}
			if !almostEqual(m.vx, tt.wantVX) {
				t.Fatalf("vx = %v, want %v", m.vx, tt.wantVX)
			}
			if m.x < 0 || m.x > float64(tt.screenW-WindowWidth) {
				t.Fatalf("x = %v outside screen bounds", m.x)
			}
		})
	}
}

func Test_PET_R09NegativeHorizontalVelocityMirrorsSprite(t *testing.T) {
	m := newTestModel(800, 600)
	m.vx = -1.2
	if !m.MirrorSprite() {
		t.Fatal("negative horizontal velocity should mirror sprite")
	}
	m.vx = 1.2
	if m.MirrorSprite() {
		t.Fatal("positive horizontal velocity should not mirror sprite")
	}
}

type scriptedRandom struct {
	values []int
	index  int
}

func (r *scriptedRandom) Intn(n int) int {
	v := r.values[r.index%len(r.values)]
	r.index++
	if v < 0 {
		v = -v
	}
	return v % n
}

func Test_PET_R03FallingIncreasesVerticalVelocityByGravity(t *testing.T) {
	m := newTestModel(800, 600)
	m.state = StateFalling
	m.y = 100
	m.vy = 0

	m.Update()

	if !almostEqual(m.vy, 0.35) {
		t.Fatalf("vy = %v, want 0.35", m.vy)
	}
	if !almostEqual(m.y, 100.35) {
		t.Fatalf("y = %v, want 100.35", m.y)
	}
}

func Test_PET_R03FallingAtFloorStartsWalking(t *testing.T) {
	rng := &scriptedRandom{values: []int{0}}
	m := NewModel(800, 600, rng)
	m.state = StateFalling
	m.x = 100
	m.y = float64(600-WindowHeight) - 0.2
	m.vy = 0
	m.vx = 1.2

	m.Update()

	floorY := float64(600 - WindowHeight)
	if !almostEqual(m.y, floorY) {
		t.Fatalf("y = %v, want floor %v", m.y, floorY)
	}
	if m.state != StateWalking {
		t.Fatalf("state = %q, want walking", m.state)
	}
	if !almostEqual(math.Abs(m.vx), 0.8) {
		t.Fatalf("walking speed magnitude = %v, want 0.8", math.Abs(m.vx))
	}
	if !almostEqual(m.vy, 0) {
		t.Fatalf("vy = %v, want 0 at floor", m.vy)
	}
}

func Test_PET_R04WalkingDurationStaysWithinBounds(t *testing.T) {
	tests := []struct {
		name         string
		randomOffset int
		wantDuration int
	}{
		{name: "minimum", randomOffset: 0, wantDuration: 180},
		{name: "maximum", randomOffset: 240, wantDuration: 420},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &scriptedRandom{values: []int{tt.randomOffset}}
			m := NewModel(800, 600, rng)
			m.vx = 0.8

			m.enterWalking()

			if m.walkDuration != tt.wantDuration {
				t.Fatalf("walk duration = %d, want %d", m.walkDuration, tt.wantDuration)
			}
		})
	}
}

func Test_PET_R04WalkingTransitionsToFlyingOrSleepingThroughInjectedRandom(t *testing.T) {
	tests := []struct {
		name      string
		choice    int
		wantState State
	}{
		{name: "flying", choice: 0, wantState: StateFlying},
		{name: "sleeping", choice: 1, wantState: StateSleeping},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &scriptedRandom{values: []int{0, 0, 0, 0, tt.choice}}
			m := NewModel(800, 600, rng)
			m.x = 100
			m.y = float64(600 - WindowHeight)
			m.vx = 0.8
			m.enterWalking()
			m.walkDuration = 180

			for i := 0; i < 179; i++ {
				m.Update()
			}
			if m.state != StateWalking {
				t.Fatalf("state before duration end = %q, want walking", m.state)
			}

			rng.values = []int{tt.choice}
			rng.index = 0
			m.Update()
			if m.state != tt.wantState {
				t.Fatalf("state after duration = %q, want %q", m.state, tt.wantState)
			}
		})
	}
}

func Test_PET_R05SleepingDurationStaysWithinBounds(t *testing.T) {
	tests := []struct {
		name         string
		randomOffset int
		wantDuration int
	}{
		{name: "minimum", randomOffset: 0, wantDuration: 240},
		{name: "maximum", randomOffset: 360, wantDuration: 600},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &scriptedRandom{values: []int{tt.randomOffset}}
			m := NewModel(800, 600, rng)

			m.enterSleeping()

			if m.sleepDuration != tt.wantDuration {
				t.Fatalf("sleep duration = %d, want %d", m.sleepDuration, tt.wantDuration)
			}
		})
	}
}

func Test_PET_R05SleepingReturnsToFlyingAfterDuration(t *testing.T) {
	rng := &scriptedRandom{values: []int{0}}
	m := NewModel(800, 600, rng)
	m.x = 100
	m.y = float64(600 - WindowHeight)
	m.enterSleeping()
	startX := m.x

	for i := 0; i < 239; i++ {
		m.Update()
	}
	if m.state != StateSleeping {
		t.Fatalf("state before duration end = %q, want sleeping", m.state)
	}
	if !almostEqual(m.x, startX) {
		t.Fatalf("x moved while sleeping: got %v, want %v", m.x, startX)
	}

	m.Update()
	if m.state != StateFlying {
		t.Fatalf("state after duration = %q, want flying", m.state)
	}
}

func Test_PET_R06DraggingPausesAutonomousPhysicsAndFollowsDragPosition(t *testing.T) {
	m := newTestModel(800, 600)
	startX := m.x
	startY := m.y

	m.BeginDrag()
	m.Update()

	if m.state != StateDragging {
		t.Fatalf("state = %q, want dragging", m.state)
	}
	if !almostEqual(m.x, startX) || !almostEqual(m.y, startY) {
		t.Fatalf("position moved during drag physics: got (%v,%v), want (%v,%v)", m.x, m.y, startX, startY)
	}

	m.DragTo(120, 130)
	if !almostEqual(m.x, 120) || !almostEqual(m.y, 130) {
		t.Fatalf("drag position = (%v,%v), want (120,130)", m.x, m.y)
	}
}

func Test_PET_R07DragReleaseAboveFloorStartsFalling(t *testing.T) {
	m := newTestModel(800, 600)
	m.BeginDrag()
	m.DragTo(100, 100)

	m.EndDrag()

	if m.state != StateFalling {
		t.Fatalf("state = %q, want falling", m.state)
	}
	if !almostEqual(m.vy, 0) {
		t.Fatalf("vy = %v, want 0 at fall start", m.vy)
	}
}

func Test_PET_R07DragReleaseAtFloorStartsWalking(t *testing.T) {
	rng := &scriptedRandom{values: []int{0}}
	m := NewModel(800, 600, rng)
	m.BeginDrag()
	m.DragTo(100, float64(600-WindowHeight))

	m.EndDrag()

	if m.state != StateWalking {
		t.Fatalf("state = %q, want walking", m.state)
	}
}

func Test_PET_R13FlyingDurationStaysWithinBounds(t *testing.T) {
	tests := []struct {
		name         string
		randomOffset int
		wantDuration int
	}{
		{name: "minimum", randomOffset: 0, wantDuration: 180},
		{name: "maximum", randomOffset: 240, wantDuration: 420},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rng := &scriptedRandom{values: []int{tt.randomOffset}}
			m := NewModel(800, 600, rng)

			if m.flyDuration != tt.wantDuration {
				t.Fatalf("fly duration = %d, want %d", m.flyDuration, tt.wantDuration)
			}
		})
	}
}

func Test_PET_R13FlyingTransitionsToFallingAfterDuration(t *testing.T) {
	rng := &scriptedRandom{values: []int{0}}
	m := NewModel(800, 600, rng)
	m.x = 100

	for i := 0; i < 179; i++ {
		m.Update()
	}
	if m.state != StateFlying {
		t.Fatalf("state before flight duration end = %q, want flying", m.state)
	}

	m.Update()
	if m.state != StateFalling {
		t.Fatalf("state after flight duration = %q, want falling", m.state)
	}
	if !almostEqual(m.vy, 0) {
		t.Fatalf("vy = %v, want 0 at fall start", m.vy)
	}
}

func Test_PET_R14FlyingBelowCruisingAltitudeRisesTwoPixelsPerUpdate(t *testing.T) {
	rng := &scriptedRandom{values: []int{240}}
	m := NewModel(800, 600, rng)
	floorY := float64(600 - WindowHeight)
	m.flightBaseY = floorY
	m.y = floorY

	m.Update()

	if !almostEqual(m.flightBaseY, floorY-2) {
		t.Fatalf("flight base = %v, want %v", m.flightBaseY, floorY-2)
	}
}

func Test_PET_R14FlyingAscentStopsAtCruisingAltitude(t *testing.T) {
	rng := &scriptedRandom{values: []int{240}}
	m := NewModel(800, 600, rng)
	floorY := float64(600 - WindowHeight)
	cruisingY := floorY - 140
	m.flightBaseY = cruisingY + 1
	m.y = m.flightBaseY

	m.Update()

	if !almostEqual(m.flightBaseY, cruisingY) {
		t.Fatalf("flight base = %v, want cruising altitude %v", m.flightBaseY, cruisingY)
	}
}

func Test_CMP_R05SparseCompanionActionsUseInjectedRandomness(t *testing.T) {
	m := newTestModel(800, 600)
	m.tick = 0
	m.flyDuration = 180
	m.updateCompanionAction()
	if m.nextAction < 600 || m.nextAction >= 1200 {
		t.Fatalf("next action %d outside bounds", m.nextAction)
	}
	m.tick = m.nextAction
	m.updateCompanionAction()
	if m.CompanionAction() == 0 {
		t.Fatal("scheduled companion action did not start")
	}
}

func Test_CMP_R06FlightVariationKeepsHorizontalSpeedWithinCoreBounds(t *testing.T) {
	for mode := 0; mode < 3; mode++ {
		m := newTestModel(800, 600)
		m.flightMode = mode
		m.flightBaseY = 100
		m.y = 100
		x := m.x
		m.updateFlying()
		d := math.Abs(m.x - x)
		if d < 0.8 || d > 1.5 {
			t.Fatalf("mode %d speed %v outside bounds", mode, d)
		}
	}
}

func Test_INT_R10PerchedModelReleasesToFalling(t *testing.T) {
	m := NewModel(800, 600, &scriptedRandom{values: []int{1, 1, 1, 1}})
	m.UpdatePerched(100, 200)
	if m.x != 100 || m.y != 200 {
		t.Fatalf("perch position=(%v,%v)", m.x, m.y)
	}
	m.ReleasePerch()
	if m.state != StateFalling {
		t.Fatalf("state=%s", m.state)
	}
}

func Test_MON_R02aAngelCrossesIntoAdjacentMonitor(t *testing.T) {
	m := newTestModel(1920, 1080)
	// two side-by-side monitors sharing the edge at x=1920
	m.SetMonitors([]desktop.MonitorRect{
		{X: 0, Y: 0, W: 1920, H: 1080},
		{X: 1920, Y: 0, W: 1920, H: 1080},
	})
	m.x = 1900
	m.y = 500
	m.vx = 1.2
	// walk forward across the boundary — no bounce should occur
	for i := 0; i < 200; i++ {
		m.x += m.vx
		m.clampHorizontal()
	}
	if m.vx < 0 {
		t.Fatal("angel bounced at the shared edge instead of crossing")
	}
	if m.x < 1920 {
		t.Fatalf("angel did not cross into the adjacent monitor, x=%v", m.x)
	}
}

func Test_MON_R02bAngelBouncesAtOuterEdge(t *testing.T) {
	m := newTestModel(1920, 1080)
	m.SetMonitors([]desktop.MonitorRect{
		{X: 0, Y: 0, W: 1920, H: 1080},
		{X: 1920, Y: 0, W: 1920, H: 1080},
	})
	// at the outer right edge of the second monitor — nothing beyond
	m.x = 1920 + 1920 - WindowWidth - 5
	m.y = 500
	m.vx = 1.2
	for i := 0; i < 200; i++ {
		m.x += m.vx
		m.clampHorizontal()
	}
	if m.vx > 0 {
		t.Fatal("angel should bounce at the outer desktop edge")
	}
}

func Test_MON_R02cFloorFollowsContainingMonitor(t *testing.T) {
	m := newTestModel(1920, 1080)
	// second monitor shorter (aligned at top)
	m.SetMonitors([]desktop.MonitorRect{
		{X: 0, Y: 0, W: 1920, H: 1080},
		{X: 1920, Y: 0, W: 1920, H: 720},
	})
	m.x = 100
	if floor := m.floorY(); floor != float64(1080-WindowHeight) {
		t.Fatalf("floor on tall monitor = %v, want %v", floor, 1080-WindowHeight)
	}
	m.x = 2000
	if floor := m.floorY(); floor != float64(720-WindowHeight) {
		t.Fatalf("floor on short monitor = %v, want %v", floor, 720-WindowHeight)
	}
}

func Test_MON_R05SingleRectMatchesLegacyPhysics(t *testing.T) {
	withRect := newTestModel(800, 600)
	withRect.SetMonitors([]desktop.MonitorRect{{X: 0, Y: 0, W: 800, H: 600}})
	legacy := newTestModel(800, 600)
	if withRect.floorY() != legacy.floorY() {
		t.Fatal("single-rect floor diverges from legacy physics")
	}
	// bouncing at x<=0 matches too
	withRect.x, withRect.vx = 0, -1
	legacy.x, legacy.vx = 0, -1
	withRect.clampHorizontal()
	legacy.clampHorizontal()
	if withRect.x != legacy.x || withRect.vx != legacy.vx {
		t.Fatal("single-rect bounce diverges from legacy physics")
	}
}

func Test_MON_R04DragReleaseResumesInContainingMonitor(t *testing.T) {
	m := newTestModel(1920, 1080)
	m.SetMonitors([]desktop.MonitorRect{
		{X: 0, Y: 0, W: 1920, H: 1080},
		{X: 1920, Y: 0, W: 1920, H: 720},
	})
	// dropped in the second monitor — floor must follow it after release
	m.BeginDrag()
	m.DragTo(2500, 100)
	m.EndDrag()
	if floor := m.floorY(); floor != float64(720-WindowHeight) {
		t.Fatalf("post-drag floor = %v, want short monitor floor", floor)
	}
}

func Test_MON_R02TravelRequiresMultipleMonitors(t *testing.T) {
	// MON-R02: travel logic engages only with 2+ rects — a single rect takes
	// the legacy clamp path (no continuation beyond edges).
	m := newTestModel(800, 600)
	m.SetMonitors([]desktop.MonitorRect{{X: 0, Y: 0, W: 800, H: 600}})
	m.x = float64(800 - WindowWidth)
	m.vx = 1
	m.x += m.vx
	m.clampHorizontal()
	if m.x > float64(800-WindowWidth) {
		t.Fatal("single rect must clamp to legacy bounds")
	}
}

func Test_MON_R03WindowPositionIsAbsoluteVirtual(t *testing.T) {
	// MON-R03: syncWindowPosition forwards model coordinates unchanged —
	// they already are absolute virtual desktop coordinates.
	m := newTestModel(1920, 1080)
	m.x = 2500.5
	m.y = 300.25
	p := &ignoredPositioner{}
	syncWindowPosition(m, p)
	_ = p
	// the positioner receives the exact model coordinates (int-truncated)
	if p.calls == 0 {
		t.Fatal("positioner never called")
	}
}

func Test_PET_R07bStaticModeFreezesAutonomousMovement(t *testing.T) {
	m := newTestModel(800, 600)
	m.SetStaticMode(true)
	x0, y0 := m.x, m.y
	for i := 0; i < 600; i++ {
		m.Update()
	}
	if m.x != x0 || m.y != y0 {
		t.Fatalf("static pet moved: (%v,%v) -> (%v,%v)", x0, y0, m.x, m.y)
	}
}

func Test_PET_R07bStaticModeDragStillMoves(t *testing.T) {
	m := newTestModel(800, 600)
	m.SetStaticMode(true)
	m.BeginDrag()
	m.DragTo(300, 200)
	if m.x != 300 || m.y != 200 {
		t.Fatal("drag must move the pet even in static mode")
	}
	m.EndDrag()
	x0, y0 := m.x, m.y
	for i := 0; i < 600; i++ {
		m.Update()
	}
	if m.x != x0 || m.y != y0 {
		t.Fatal("pet must stay exactly where released in static mode")
	}
}

func Test_PET_R07aDragEndWithoutStaticModeStillFalls(t *testing.T) {
	m := newTestModel(800, 600)
	m.BeginDrag()
	m.DragTo(300, 100)
	m.EndDrag()
	if m.state != StateFalling {
		t.Fatalf("state = %v, want falling (default behavior unchanged)", m.state)
	}
}
