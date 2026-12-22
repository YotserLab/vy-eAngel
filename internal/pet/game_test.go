package pet

import (
	"errors"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yotserlab/vy-eangel/internal/desktop"
	"github.com/yotserlab/vy-eangel/internal/messages"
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
	ctrlPressed  bool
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

func (i *fakeInput) IsControlPressed() bool { return i.ctrlPressed }

func (i *fakeInput) CursorPosition() (int, int) {
	return i.cursorX, i.cursorY
}

func (i *fakeInput) WindowPosition() (int, int) {
	return i.windowX, i.windowY
}

func Test_PET_R08PlainRightMouseButtonDoesNotCloseApplication(t *testing.T) {
	m := newTestModel(800, 600)
	game := &Game{
		model:      m,
		input:      &fakeInput{rightPressed: true},
		positioner: &ignoredPositioner{},
	}

	if err := game.Update(); err != nil {
		t.Fatalf("Update error = %v, want nil for plain right click", err)
	}
}

func Test_PET_R08CtrlRightMouseButtonClosesApplication(t *testing.T) {
	m := newTestModel(800, 600)
	game := &Game{
		model:      m,
		input:      &fakeInput{rightPressed: true, ctrlPressed: true},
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

type recordingResizer struct {
	width  int
	height int
}

func (r *recordingResizer) SetWindowSize(width, height int) {
	r.width = width
	r.height = height
}

func Test_INT_R13AlertCanvasClampsOriginInsideMonitor(t *testing.T) {
	m := newTestModel(800, 600)
	m.x = 700
	m.y = 488
	game := &Game{model: m, positioner: &ignoredPositioner{}, resizer: &recordingResizer{}}
	game.setAlertState(desktop.AlertState{Visible: true})
	if m.x != 332 || m.y != 240 {
		t.Fatalf("clamped origin=(%v,%v), want (332,240) for the upscaled alert canvas", m.x, m.y)
	}
}

type staticIdleSource struct{ idle uint64 }

func (s staticIdleSource) IdleMilliseconds() (uint64, error) { return s.idle, nil }

func Test_INT_R03GameShowsTrayPreviewAlert(t *testing.T) {
	m := newTestModel(800, 600)
	resizer := &recordingResizer{}
	game := &Game{model: m, input: &fakeInput{}, positioner: &ignoredPositioner{}, monitor: &fakeMonitor{width: 800, height: 600, available: true}, resizer: resizer}
	settings := desktop.NewAlertSettings()
	scheduler := desktop.NewAlertScheduler(nil, time.Now)
	scheduler.SetSettings(settings)
	poller := desktop.NewIdlePoller(staticIdleSource{}, time.Now)
	library := messages.NewLibrarySet(messages.Library{Version: 1, Messages: []messages.Message{{ID: "one", Text: "texto", Reference: "Apocalipse 3:2"}}})
	game.SetAlertController(desktop.NewAlertController(poller, scheduler, library))
	settings.RequestPreview()
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if !game.alert.Visible || resizer.width != AlertDisplayWidth || resizer.height != AlertDisplayHeight {
		t.Fatalf("visible=%v size=(%d,%d)", game.alert.Visible, resizer.width, resizer.height)
	}
}

type fakeKeys struct {
	pressed map[ebiten.Key]bool
}

func (k *fakeKeys) IsKeyPressed(key ebiten.Key) bool {
	return k.pressed[key]
}

type fakeResizer struct {
	width  int
	height int
}

func (r *fakeResizer) SetWindowSize(w, h int) { r.width, r.height = w, h }

func newMenuTestGame(input *fakeInput, keys *fakeKeys) (*Game, *fakeResizer) {
	resizer := &fakeResizer{}
	game := &Game{
		model:       newTestModel(800, 600),
		input:       input,
		keys:        keys,
		resizer:     resizer,
		positioner:  &ignoredPositioner{},
		menu:        NewContextMenu(DefaultMenuItems()),
		keyHeld:     map[ebiten.Key]bool{},
		menuHandler: nil,
	}
	return game, resizer
}

func Test_MNU_R01RightClickTogglesMenuWithoutExiting(t *testing.T) {
	input := &fakeInput{rightPressed: true}
	game, resizer := newMenuTestGame(input, &fakeKeys{pressed: map[ebiten.Key]bool{}})
	if err := game.Update(); err != nil {
		t.Fatalf("plain right click must not terminate: %v", err)
	}
	if !game.menu.IsOpen() {
		t.Fatal("right click must open the menu")
	}
	scale := game.menuScale()
	wantW := int(float64(MenuCanvasWidth) * scale)
	wantH := int(float64(MenuHeight(len(DefaultMenuItems()))) * scale)
	if resizer.width != wantW || resizer.height != wantH {
		t.Fatalf("window must resize to scaled menu canvas %dx%d, got %dx%d", wantW, wantH, resizer.width, resizer.height)
	}
	// holding the button must not toggle repeatedly
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if !game.menu.IsOpen() {
		t.Fatal("menu must stay open while button is held")
	}
	input.rightPressed = false
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	input.rightPressed = true
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if game.menu.IsOpen() {
		t.Fatal("second right click must close the menu")
	}
}

func Test_MNU_R02cEscapeClosesMenu(t *testing.T) {
	keys := &fakeKeys{pressed: map[ebiten.Key]bool{}}
	input := &fakeInput{rightPressed: true}
	game, _ := newMenuTestGame(input, keys)
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if !game.menu.IsOpen() {
		t.Fatal("menu must be open")
	}
	input.rightPressed = false
	keys.pressed[ebiten.KeyEscape] = true
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if game.menu.IsOpen() {
		t.Fatal("escape must close the menu")
	}
}

func Test_MNU_R02bKeyboardNavigationActivatesFocusedItem(t *testing.T) {
	keys := &fakeKeys{pressed: map[ebiten.Key]bool{}}
	input := &fakeInput{rightPressed: true}
	game, _ := newMenuTestGame(input, keys)
	activated := MenuActionNone
	game.menuHandler = func(a MenuAction) { activated = a }
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	input.rightPressed = false
	keys.pressed[ebiten.KeyArrowDown] = true
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	keys.pressed[ebiten.KeyArrowDown] = false
	if game.menu.FocusIndex() != 1 {
		t.Fatalf("focus = %d, want 1", game.menu.FocusIndex())
	}
	keys.pressed[ebiten.KeyEnter] = true
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if activated != MenuActionCopyReference {
		t.Fatalf("activated = %v, want copy reference", activated)
	}
	if game.menu.IsOpen() {
		t.Fatal("menu must close after enter activation")
	}
}

func Test_MNU_R02dPhysicsPauseWhileMenuOpen(t *testing.T) {
	input := &fakeInput{rightPressed: true}
	game, _ := newMenuTestGame(input, &fakeKeys{pressed: map[ebiten.Key]bool{}})
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	input.rightPressed = false
	tickBefore := game.model.tick
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if game.model.tick != tickBefore {
		t.Fatalf("physics must pause while menu open: tick %d -> %d", tickBefore, game.model.tick)
	}
}

func Test_MNU_R02cClickOutsideItemsClosesMenu(t *testing.T) {
	input := &fakeInput{rightPressed: true}
	game, _ := newMenuTestGame(input, &fakeKeys{pressed: map[ebiten.Key]bool{}})
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	input.rightPressed = false
	input.leftPressed = true
	input.cursorX = 1
	input.cursorY = 1
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if game.menu.IsOpen() {
		t.Fatal("click outside the items must close the menu")
	}
}

func Test_MNU_R02cClickItemActivatesAndCloses(t *testing.T) {
	input := &fakeInput{rightPressed: true}
	game, _ := newMenuTestGame(input, &fakeKeys{pressed: map[ebiten.Key]bool{}})
	activated := MenuActionNone
	game.menuHandler = func(a MenuAction) { activated = a }
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	input.rightPressed = false
	x, y, w, h := RowBounds(0)
	input.leftPressed = true
	// clicks arrive in window coordinates — logical row center scaled up
	scale := game.menuScale()
	input.cursorX = int((x + w/2) * float32(scale))
	input.cursorY = int((y + h/2) * float32(scale))
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if activated != MenuActionTestAlert {
		t.Fatalf("activated = %v, want test alert", activated)
	}
	if game.menu.IsOpen() {
		t.Fatal("menu must close after click selection")
	}
}

func Test_MNU_R07AffectionAnimationBoundedAndBehaviorResumes(t *testing.T) {
	input := &fakeInput{}
	game, _ := newMenuTestGame(input, &fakeKeys{pressed: map[ebiten.Key]bool{}})
	previousState := game.model.state
	previousAction := game.model.CompanionAction()

	game.StartAffection()
	if !game.AffectionActive() {
		t.Fatal("affection should be active after StartAffection")
	}

	// run fewer than the 180-update bound — still active, state untouched.
	for i := 0; i < 100; i++ {
		if err := game.Update(); err != nil {
			t.Fatalf("update error: %v", err)
		}
	}
	if !game.AffectionActive() {
		t.Fatal("affection ended before its bound")
	}
	if game.model.state != previousState {
		t.Fatalf("behavior state changed during affection: %q != %q", game.model.state, previousState)
	}

	// MNU-R07: at most 180 updates — after the bound the animation ends and
	// the previous behavior resumes (state machine never left it).
	for i := 0; i < 120; i++ {
		_ = game.Update()
	}
	if game.AffectionActive() {
		t.Fatal("affection did not end within 180 updates")
	}
	if game.model.state != previousState {
		t.Fatalf("behavior did not resume unchanged: %q != %q", game.model.state, previousState)
	}
	_ = previousAction
}

func Test_MNU_R08AboutPanelShowsAndDismisses(t *testing.T) {
	keys := &fakeKeys{pressed: map[ebiten.Key]bool{}}
	input := &fakeInput{}
	game, _ := newMenuTestGame(input, keys)

	lines := []string{"vy-eAngel", "v0.2.2", "github.com/YotserLab/vy-eAngel"}
	game.ShowAbout(lines)
	if !game.AboutVisible() {
		t.Fatal("about panel should be visible after ShowAbout")
	}

	// a plain update keeps the panel up.
	if err := game.Update(); err != nil {
		t.Fatalf("update error: %v", err)
	}
	if !game.AboutVisible() {
		t.Fatal("about panel dismissed without user action")
	}

	// MNU-R08: Escape dismisses.
	keys.pressed[ebiten.KeyEscape] = true
	if err := game.Update(); err != nil {
		t.Fatalf("update error: %v", err)
	}
	keys.pressed[ebiten.KeyEscape] = false
	if game.AboutVisible() {
		t.Fatal("about panel should be dismissed by Escape")
	}

	// MNU-R08: a click also dismisses.
	game.ShowAbout(lines)
	input.leftPressed = true
	if err := game.Update(); err != nil {
		t.Fatalf("update error: %v", err)
	}
	if game.AboutVisible() {
		t.Fatal("about panel should be dismissed by click")
	}
}

func Test_MNU_R08AboutSurvivesTheOpeningClick(t *testing.T) {
	// MNU-R08 regression: the click that selects "Sobre" in the menu spans
	// several frames; the panel must stay visible until a NEW click edge.
	g := &Game{model: newTestModel(800, 600), input: &fakeInput{leftPressed: true}, positioner: &ignoredPositioner{}, menu: NewContextMenu(DefaultMenuItems()), keyHeld: map[ebiten.Key]bool{}}
	// frame 0: the menu click happens — menu processing activates the panel
	// mid-frame while the baseline is synced in the not-visible path
	input := &fakeInput{leftPressed: true}
	g.input = input
	_ = g.Update()
	g.ShowAbout([]string{"vy-eAngel", "v0.3.0"})
	// frames 1-3: the opening click is still physically held
	for i := 0; i < 3; i++ {
		_ = g.Update()
		if !g.AboutVisible() {
			t.Fatalf("about dismissed on held-click frame %d", i)
		}
	}
	// button released
	g.input = &fakeInput{}
	_ = g.Update()
	if !g.AboutVisible() {
		t.Fatal("about must survive until a new click")
	}
	// a fresh click edge dismisses
	g.input = &fakeInput{leftPressed: true}
	_ = g.Update()
	if g.AboutVisible() {
		t.Fatal("a fresh click must dismiss the about panel")
	}
}
