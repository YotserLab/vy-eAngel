package pet

import (
	"sync"
	"image/color"
	"math/rand"
	"sync/atomic"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yotserlab/vy-eangel/internal/desktop"
)

type monitorProvider interface {
	Size() (int, int, bool)
}

type ebitenMonitor struct{ index int }

func (m ebitenMonitor) Size() (int, int, bool) {
	monitor := ebiten.Monitor()
	// INT-R07
	if m.index >= 0 {
		monitors := ebiten.AppendMonitors(nil)
		if m.index < len(monitors) {
			monitor = monitors[m.index]
		}
	}
	if monitor == nil {
		return 0, 0, false
	}
	width, height := monitor.Size()
	return width, height, true
}

type inputProvider interface {
	IsMouseButtonPressed(button ebiten.MouseButton) bool
	IsControlPressed() bool
	CursorPosition() (int, int)
	WindowPosition() (int, int)
}

type ebitenInput struct{}

func (ebitenInput) IsMouseButtonPressed(button ebiten.MouseButton) bool {
	return ebiten.IsMouseButtonPressed(button)
}

func (ebitenInput) IsControlPressed() bool {
	return ebiten.IsKeyPressed(ebiten.KeyControl)
}

func (ebitenInput) CursorPosition() (int, int) {
	return ebiten.CursorPosition()
}

func (ebitenInput) WindowPosition() (int, int) {
	return ebiten.WindowPosition()
}

type keyProvider interface {
	IsKeyPressed(key ebiten.Key) bool
}

type ebitenKeys struct{}

func (ebitenKeys) IsKeyPressed(key ebiten.Key) bool {
	return ebiten.IsKeyPressed(key)
}

type WindowPositioner interface {
	SetWindowPosition(x, y int)
}

type ebitenWindowPositioner struct{}

func (ebitenWindowPositioner) SetWindowPosition(x, y int) {
	ebiten.SetWindowPosition(x, y)
}

type windowResizer interface {
	SetWindowSize(width, height int)
}

type ebitenWindowResizer struct{}

func (ebitenWindowResizer) SetWindowSize(width, height int) {
	ebiten.SetWindowSize(width, height)
}

// syncWindowPosition writes absolute virtual desktop coordinates (MON-R03),
// so crossing monitor edges is continuous — no teleporting or flicker.
func syncWindowPosition(m *Model, positioner WindowPositioner) {
	// PET-R12
	positioner.SetWindowPosition(int(m.x), int(m.y))
}

type AlertAudio interface{ PlayAlert() }
type WindowPercher interface {
	PerchTarget(petWidth, petHeight int) (int, int, bool)
}

type Game struct {
	opaque      bool
	model       *Model
	positioner  WindowPositioner
	resizer     windowResizer
	input       inputProvider
	monitor     monitorProvider
	alerts      *desktop.AlertController
	alert       desktop.AlertState
	alertRef    atomic.Value
	exitWanted  func() bool
	audio       AlertAudio
	percher     WindowPercher
	lastAlert   bool
	dragging    bool
	perching    bool
	pressTick   int
	pressX      int
	pressY      int
	dragOffsetX int
	dragOffsetY int
	menu        *ContextMenu
	menuHandler func(MenuAction)
	affectionEnd int
	aboutLines   []string
	focus        *FocusController
	focusMinutes int
	breakMinutes int
	longBreakMinutes int
	monitorDetector func() ([]desktop.MonitorRect, error)
	lastMonitorRefresh int
	menuClickHeld    bool
	plaqueClickHeld  bool
	reminderCheck    func() string
	lastReminderScan int
	infoMu           sync.Mutex
	infoQueue        []string
	updateAvailableFn func() bool
	updateShown       bool
	aboutClickHeld    bool
	keys        keyProvider
	rightHeld   bool
	keyHeld     map[ebiten.Key]bool
}

func NewGame(screenW, screenH int, rng *rand.Rand) (*Game, error) {
	return &Game{
		model:      NewModel(screenW, screenH, rng),
		positioner: ebitenWindowPositioner{},
		resizer:    ebitenWindowResizer{},
		input:      ebitenInput{},
		monitor:    ebitenMonitor{index: -1},
		menu:       NewContextMenu(DefaultMenuItems()),
		keys:       ebitenKeys{},
		keyHeld:    map[ebiten.Key]bool{},
	}, nil
}

// menuScale adapts the menu to the monitor resolution: floor of 1.25x for
// readability (the 8pt base font is small even on 1080p), scaling up with
// screen height and capped at 2.5x.
func (g *Game) menuScale() float64 {
	scale := float64(g.model.screenH) / 1080.0
	if scale < 1.25 {
		scale = 1.25
	}
	if scale > 2.5 {
		scale = 2.5
	}
	// user-tuned: 50% above the original automatic sizing
	return scale * 1.5
}

func (g *Game) syncScreenSize() {
	monitor := g.monitor
	if monitor == nil {
		monitor = ebitenMonitor{}
	}
	width, height, ok := monitor.Size()
	// PET-R12
	if !ok {
		return
	}
	g.model.SetScreenSize(width, height)
}

func (g *Game) SetAlertController(controller *desktop.AlertController) {
	g.alerts = controller
}

// SetOpaqueBackground enables a sky-colored backdrop, used when the window
// cannot be transparent: without it the opaque window would show a black box.
func (g *Game) SetOpaqueBackground() {
	g.opaque = true
}

func (g *Game) SetMonitorIndex(index int) { g.monitor = ebitenMonitor{index: index} }

func (g *Game) SetMenuHandler(handler func(MenuAction)) { g.menuHandler = handler }
func (g *Game) Menu() *ContextMenu                      { return g.menu }

// SetFocusDurations configures pomodoro durations from the app config (POM-R08).
func (g *Game) SetFocusDurations(focus, breakM, longBreak int) {
	g.focusMinutes = focus
	g.breakMinutes = breakM
	g.longBreakMinutes = longBreak
}

// SetStaticMode forwards the freeze toggle to the movement model (PET-R07b).
func (g *Game) SetStaticMode(on bool) { g.model.SetStaticMode(on) }

// SetUpdateAvailabilitySource wires the update-check state into the menu
// (UPD-R03b); polled in the game loop.
func (g *Game) SetUpdateAvailabilitySource(f func() bool) { g.updateAvailableFn = f }

// NotifyInfo queues a completion-style trumpet message from any goroutine;
// the game loop drains it on the next tick (UPD-R03c).
func (g *Game) NotifyInfo(text string) {
	g.infoMu.Lock()
	defer g.infoMu.Unlock()
	g.infoQueue = append(g.infoQueue, text)
}

// SetReminderChecker installs the reminder scan hook; a non-empty return
// fires a completion-style trumpet alert (REM-R02).
func (g *Game) SetReminderChecker(check func() string) { g.reminderCheck = check }

// SetMonitorDetector installs the layout detection hook (MON-R01).
func (g *Game) SetMonitorDetector(detector func() ([]desktop.MonitorRect, error)) {
	g.monitorDetector = detector
}

// refreshMonitorLayout re-detects at most once every 1800 updates (~30s).
func (g *Game) refreshMonitorLayout() {
	if g.monitorDetector == nil {
		return
	}
	if g.model.tick-g.lastMonitorRefresh < 1800 && g.lastMonitorRefresh != 0 {
		return
	}
	g.lastMonitorRefresh = g.model.tick
	if rects, err := g.monitorDetector(); err == nil && len(rects) > 0 {
		g.model.SetMonitors(rects)
	}
}

func (g *Game) Focus() *FocusController {
	if g.focus == nil {
		g.focus = NewFocusController()
	}
	return g.focus
}

// MNU-R07: affection is bounded — it ends after at most 180 updates and the
// previous behavior resumes untouched, since the model state never changes.
func (g *Game) StartAffection() {
	g.affectionEnd = g.model.tick + 180
}

func (g *Game) AffectionActive() bool {
	return g.affectionEnd != 0 && g.model.tick < g.affectionEnd
}

// MNU-R08: the about panel shows version and repository information until
// dismissed with Escape or a click.
func (g *Game) ShowAbout(lines []string) { g.aboutLines = lines }
func (g *Game) AboutVisible() bool       { return len(g.aboutLines) > 0 }
func (g *Game) DismissAbout()            { g.aboutLines = nil }

func (g *Game) SetAlertAudio(audio AlertAudio)         { g.audio = audio }
func (g *Game) SetWindowPercher(percher WindowPercher) { g.percher = percher }
func (g *Game) AlertReference() string                 { return g.alert.Message.Reference }

func (g *Game) SetExitRequestSource(exitWanted func() bool) {
	g.exitWanted = exitWanted
}

func (g *Game) setAlertState(state desktop.AlertState) {
	if state.Visible == g.alert.Visible {
		g.alert = state
		return
	}
	if state.Visible && !g.lastAlert && g.audio != nil {
		g.audio.PlayAlert()
	}
	g.lastAlert = state.Visible
	g.alert = state
	g.alertRef.Store(state.Message.Reference)
	g.applyCanvasSize()
}

// applyCanvasSize resizes the window for the current mode; the menu takes
// precedence over the alert canvas while open (MNU-R02a).
func (g *Game) applyCanvasSize() {
	width, height := NormalCanvasWidth, NormalCanvasHeight
	// DSK-R03 / ALT-R01: the alert canvas renders at 1.8x so text stays readable.
	if g.alert.Visible {
		width, height = AlertDisplayWidth, AlertDisplayHeight
	}
	if g.menu != nil && g.menu.IsOpen() {
		scale := g.menuScale()
		width, height = int(float64(MenuCanvasWidth)*scale), int(float64(g.menu.Height())*scale)
	}
	if g.AboutVisible() {
		scale := g.menuScale()
		width, height = int(float64(AboutCanvasWidth)*scale), int(float64(AboutCanvasHeight)*scale)
	}
	if g.resizer != nil {
		g.resizer.SetWindowSize(width, height)
	}
	// INT-R13
	if g.model.ClampToCanvas(width, height) && g.positioner != nil {
		syncWindowPosition(g.model, g.positioner)
	}
}

func (g *Game) keyPressedEdge(keys keyProvider, key ebiten.Key) bool {
	pressed := keys.IsKeyPressed(key)
	held := g.keyHeld[key]
	g.keyHeld[key] = pressed
	return pressed && !held
}

func (g *Game) dispatchMenuAction(action MenuAction) {
	if action == MenuActionNone || g.menuHandler == nil {
		return
	}
	g.menuHandler(action)
}

func (g *Game) Update() error {
	g.refreshMonitorLayout()
	g.syncScreenSize()
	if g.alerts != nil {
		g.setAlertState(g.alerts.Update())
	}

	input := g.input
	if input == nil {
		input = ebitenInput{}
	}

	// DSK-R11
	if g.exitWanted != nil && g.exitWanted() {
		return ebiten.Termination
	}

	// PET-R08
	if input.IsMouseButtonPressed(ebiten.MouseButtonRight) && input.IsControlPressed() {
		return ebiten.Termination
	}

	keysEarly := g.keys
	if keysEarly == nil {
		keysEarly = ebitenKeys{}
	}

	// MNU-R08: while the about panel is visible, Escape or any click
	// dismisses it; other input is consumed by the panel. The click must be
	// edge-detected — the press that selected the menu item spans several
	// frames and would otherwise dismiss the panel instantly.
	if g.AboutVisible() {
		clickHeld := input.IsMouseButtonPressed(ebiten.MouseButtonLeft) ||
			input.IsMouseButtonPressed(ebiten.MouseButtonRight)
		clickEdge := clickHeld && !g.aboutClickHeld
		g.aboutClickHeld = clickHeld
		dismiss := g.keyPressedEdge(keysEarly, ebiten.KeyEscape) || clickEdge
		if dismiss {
			g.DismissAbout()
			g.applyCanvasSize()
		}
		return nil
	}
	// keep the edge baseline in sync while the panel is closed so the first
	// frame after opening never counts as a fresh click
	g.aboutClickHeld = input.IsMouseButtonPressed(ebiten.MouseButtonLeft) ||
		input.IsMouseButtonPressed(ebiten.MouseButtonRight)

	keys := g.keys
	if keys == nil {
		keys = ebitenKeys{}
	}

	// MNU-R01: plain right click toggles the menu (edge-triggered); it never
	// closes the application.
	rightPressed := input.IsMouseButtonPressed(ebiten.MouseButtonRight) && !input.IsControlPressed()
	if rightPressed && !g.rightHeld && g.menu != nil {
		g.menu.Toggle()
		// MNU-R09: submenu items reflect live session state at open time.
		if g.menu.IsOpen() {
			breakM := g.breakMinutes
			if g.focus != nil {
				breakM = g.focus.SuggestedBreakMinutes(g.breakMinutes, g.longBreakMinutes)
			}
			active := g.focus != nil && g.focus.Active()
			g.menu.SetFocusSubmenu(FocusSubmenuItems(g.focusMinutes, breakM, active))
		}
		g.applyCanvasSize()
	}
	g.rightHeld = input.IsMouseButtonPressed(ebiten.MouseButtonRight)

	if g.menu != nil && g.menu.IsOpen() {
		g.menu.Tick()
		cx, cy := input.CursorPosition()
		scale := g.menuScale()
		cx, cy = int(float64(cx)/scale), int(float64(cy)/scale)
		// MNU-R02c: Escape closes the menu.
		if g.keyPressedEdge(keys, ebiten.KeyEscape) {
			g.menu.Close()
			g.applyCanvasSize()
			return nil
		}
		// MNU-R02b: keyboard navigation and activation.
		if g.keyPressedEdge(keys, ebiten.KeyArrowDown) {
			g.menu.Move(1)
		}
		if g.keyPressedEdge(keys, ebiten.KeyArrowUp) {
			g.menu.Move(-1)
		}
		if g.keyPressedEdge(keys, ebiten.KeyEnter) {
			g.dispatchMenuAction(g.menu.Activate())
			g.applyCanvasSize()
			return nil
		}
		if hovered := g.menu.ItemAt(cx, cy); hovered >= 0 {
			g.menu.FocusAt(hovered)
		}
		// a physical click spans multiple frames — act only on the press
		// edge, otherwise one click activates rows in the level that just
		// opened (drill-in) or toggles twice.
		leftPressed := input.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		clickEdge := leftPressed && !g.menuClickHeld
		g.menuClickHeld = leftPressed
		if clickEdge {
			if hovered := g.menu.ItemAt(cx, cy); hovered >= 0 {
				g.menu.FocusAt(hovered)
				// MNU-R02c: selecting an item closes the menu.
				g.dispatchMenuAction(g.menu.Activate())
			} else {
				// MNU-R02c: clicking outside the items closes the menu.
				g.menu.Close()
			}
			g.applyCanvasSize()
			return nil
		}
		// MNU-R02d: physics pause while the menu is open.
		return nil
	}

	// POM-R02b: plaque clicks are edge-triggered so one physical click does
	// not flip pause repeatedly; the held flag must update on release frames
	// too, so it is tracked outside the pressed-only branch.
	leftNow := input.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	plaqueEdge := leftNow && !g.plaqueClickHeld
	g.plaqueClickHeld = leftNow
	if plaqueEdge {
		cx, cy := input.CursorPosition()
		if !g.dragging && g.focus != nil && g.focus.Active() && !g.alert.Visible && PlaqueContains(cx, cy) {
			g.focus.TogglePause()
			return nil
		}
	}
	if input.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		cx, cy := input.CursorPosition()
		if !g.dragging {
			g.dragging = true
			g.pressTick = g.model.tick
			g.pressX, g.pressY = cx, cy
			g.dragOffsetX = cx
			g.dragOffsetY = cy
			g.model.BeginDrag()
		}

		wx, wy := input.WindowPosition()
		g.model.DragTo(float64(wx+cx-g.dragOffsetX), float64(wy+cy-g.dragOffsetY))
		syncWindowPosition(g.model, g.positioner)
		return nil
	}

	if g.dragging {
		g.dragging = false
		cx, cy := input.CursorPosition()
		// CMP-R03
		if g.model.tick-g.pressTick < 15 && absInt(cx-g.pressX)+absInt(cy-g.pressY) < 8 {
			g.model.StartWave()
		}
		g.model.EndDrag()
		syncWindowPosition(g.model, g.positioner)
		return nil
	}

	// INT-R10
	if g.percher != nil && g.model.CompanionAction() == 1 {
		if x, y, ok := g.percher.PerchTarget(WindowWidth, WindowHeight); ok {
			g.perching = true
			g.model.UpdatePerched(x, y)
			syncWindowPosition(g.model, g.positioner)
			return nil
		}
	}
	if g.perching {
		g.perching = false
		g.model.ReleasePerch()
	}
	// MNU-R07: bounded affection expiry — the previous behavior state resumes.
	if g.affectionEnd != 0 && g.model.tick >= g.affectionEnd {
		g.affectionEnd = 0
	}
	// UPD-R03b: keep the menu update item in sync with availability.
	if g.updateAvailableFn != nil {
		if avail := g.updateAvailableFn(); avail != g.updateShown {
			g.updateShown = avail
			g.menu.SetUpdateAvailable(avail)
		}
	}
	// drain cross-goroutine info notifications
	g.infoMu.Lock()
	if len(g.infoQueue) > 0 && g.alerts != nil {
		for _, text := range g.infoQueue {
			g.alerts.ShowCompletion(text)
		}
		g.infoQueue = nil
	} else {
		g.infoQueue = nil
	}
	g.infoMu.Unlock()
	// REM-R02: reminder scan at most twice per second.
	if g.reminderCheck != nil && g.model.tick-g.lastReminderScan >= 30 {
		g.lastReminderScan = g.model.tick
		if text := g.reminderCheck(); text != "" && g.alerts != nil {
			g.alerts.ShowCompletion(text)
		}
	}
	// POM-R02a: focus sessions advance with the game loop.
	if g.focus != nil {
		// POM-R03: countdown completions fire the trumpet alert with a
		// completion message instead of a verse.
		if g.focus.Tick() && g.alerts != nil {
			g.alerts.ShowCompletion(CompletionText(g.focus.Kind()))
		}
	}
	g.model.Update()
	syncWindowPosition(g.model, g.positioner)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// PET-R10
	if g.opaque {
		screen.Fill(color.RGBA{R: 168, G: 213, B: 240, A: 255})
	}
	wave, surprised, openWings := g.model.Reaction()
	options := SceneOptions{Blinking: g.model.Blinking(), Wave: wave, Surprised: surprised, OpenWings: openWings, Action: g.model.CompanionAction(), Affection: g.AffectionActive()}
	// CMP-R02
	if cx, cy := g.input.CursorPosition(); cx >= -160 && cx <= WindowWidth+160 && cy >= -160 && cy <= WindowHeight+160 {
		options.GazeX = clampFloat(float64(cx-48)/40, -2, 2)
		options.GazeY = clampFloat(float64(cy-50)/40, -1.5, 1.5)
	}
	scene := BuildSceneWithOptions(g.model.state, g.model.tick, g.model.MirrorSprite(), g.alert.Visible, options)
	// ALT-R01: alert mode draws vector primitives and text scaled at the
	// source, so everything stays crisp — no bitmap upscaling.
	if g.alert.Visible {
		DrawSceneScaled(screen, scene, AlertRenderScale)
		DrawAlertMessageScaled(screen, g.alert.PageText, g.alert.Message.Reference, AlertRenderScale)
	} else {
		DrawScene(screen, scene)
		// POM-R02c: the plaque only appears while a session is active.
		if g.focus != nil && g.focus.Active() {
			DrawPlaque(screen, g.focus.Display(), g.focus.Paused())
		}
	}
	DrawMenuScaled(screen, g.menu, g.menuScale())
	// MNU-R08: about panel drawn above everything else.
	if g.AboutVisible() {
		DrawAboutPanel(screen, g.aboutLines, g.menuScale())
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	if g.AboutVisible() {
		scale := g.menuScale()
		return int(float64(AboutCanvasWidth) * scale), int(float64(AboutCanvasHeight) * scale)
	}
	if g.menu != nil && g.menu.IsOpen() {
		scale := g.menuScale()
		return int(float64(MenuCanvasWidth) * scale), int(float64(g.menu.Height()) * scale)
	}
	// DSK-R03
	if g.alert.Visible {
		return AlertDisplayWidth, AlertDisplayHeight
	}
	return WindowWidth, WindowHeight
}

func clampFloat(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func validMonitorIndex(index, count int) bool {
	// INT-R07
	return index >= 0 && index < count
}
