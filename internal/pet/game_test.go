package pet

import (
	"errors"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

type ignoredPositioner struct {
	calls int
}

func (p *ignoredPositioner) SetWindowPosition(x, y int) {
	p.calls++
}

func Test_PET_R12IgnoredWindowPositioningDoesNotStopAnimation(t *testing.T) {
	m := newTestModel(800, 600)
	positioner := &ignoredPositioner{}
	startTick := m.tick

	m.BeginDrag()
	m.DragTo(120, 130)
	syncWindowPosition(m, positioner)
	m.Update()
	syncWindowPosition(m, positioner)

	if positioner.calls != 2 {
		t.Fatalf("position sync calls = %d, want 2", positioner.calls)
	}
	if m.tick != startTick+1 {
		t.Fatalf("tick = %d, want %d", m.tick, startTick+1)
	}
	if m.state != StateDragging {
		t.Fatalf("state = %q, want dragging", m.state)
	}
	if m.SpriteKey() == "" {
		t.Fatal("sprite animation stopped after ignored window positioning")
	}
}

type fakeInput struct {
	leftPressed  bool
	rightPressed bool
	cursorX      int
	cursorY      int
	windowX      int
	windowY      int
}

func (i *fakeInput) IsMouseButtonPressed(button ebiten.MouseButton) bool {
	if button == ebiten.MouseButtonLeft {
		return i.leftPressed
	}
	if button == ebiten.MouseButtonRight {
		return i.rightPressed
	}
	return false
}

func (i *fakeInput) CursorPosition() (int, int) {
	return i.cursorX, i.cursorY
}

func (i *fakeInput) WindowPosition() (int, int) {
	return i.windowX, i.windowY
}

func Test_PET_R08RightMouseButtonClosesApplication(t *testing.T) {
	m := newTestModel(800, 600)
	game := &Game{
		model:      m,
		input:      &fakeInput{rightPressed: true},
		positioner: &ignoredPositioner{},
	}

	err := game.Update()

	if !errors.Is(err, ebiten.Termination) {
		t.Fatalf("Update error = %v, want ebiten.Termination", err)
	}
}

type fakeMonitor struct {
	width     int
	height    int
	available bool
}

func (m *fakeMonitor) Size() (int, int, bool) {
	return m.width, m.height, m.available
}

func Test_PET_R12UnavailableMonitorKeepsFallbackScreenSize(t *testing.T) {
	m := newTestModel(800, 600)
	game := &Game{
		model:      m,
		input:      &fakeInput{},
		positioner: &ignoredPositioner{},
		monitor:    &fakeMonitor{available: false},
	}

	game.syncScreenSize()

	if m.screenW != 800 || m.screenH != 600 {
		t.Fatalf("screen size = (%d,%d), want fallback (800,600)", m.screenW, m.screenH)
	}
}

func Test_PET_R12AvailableMonitorUpdatesScreenSize(t *testing.T) {
	m := newTestModel(800, 600)
	game := &Game{
		model:      m,
		input:      &fakeInput{},
		positioner: &ignoredPositioner{},
		monitor:    &fakeMonitor{width: 1024, height: 768, available: true},
	}

	game.syncScreenSize()

	if m.screenW != 1024 || m.screenH != 768 {
		t.Fatalf("screen size = (%d,%d), want (1024,768)", m.screenW, m.screenH)
	}
}

func Test_CMP_R03ShortClickTriggersBoundedWave(t *testing.T) {
	m := newTestModel(800, 600)
	input := &fakeInput{leftPressed: true, cursorX: 10, cursorY: 10}
	game := &Game{model: m, input: input, positioner: &ignoredPositioner{}}
	game.Update()
	input.leftPressed = false
	game.Update()
	wave, _, _ := m.Reaction()
	if !wave {
		t.Fatal("short click did not trigger wave")
	}
	for i := 0; i < 40; i++ {
		m.Update()
	}
	wave, _, _ = m.Reaction()
	if wave {
		t.Fatal("wave did not end")
	}
}

func Test_CMP_R04DragAndHighReleaseTriggerSurpriseAndOpenWings(t *testing.T) {
	m := newTestModel(800, 600)
	m.BeginDrag()
	m.DragTo(100, 100)
	m.EndDrag()
	_, surprised, open := m.Reaction()
	if !surprised || !open {
		t.Fatalf("reactions surprised=%v open=%v", surprised, open)
	}
}

func Test_INT_R07InvalidMonitorFallsBackToPrimary(t *testing.T) {
	if validMonitorIndex(3, 2) || validMonitorIndex(-1, 2) {
		t.Fatal("invalid monitor accepted")
	}
	if !validMonitorIndex(1, 2) {
		t.Fatal("valid monitor rejected")
	}
}
