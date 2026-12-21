package pet

import (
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
}

func NewGame(screenW, screenH int, rng *rand.Rand) (*Game, error) {
	return &Game{
		model:      NewModel(screenW, screenH, rng),
		positioner: ebitenWindowPositioner{},
		resizer:    ebitenWindowResizer{},
		input:      ebitenInput{},
		monitor:    ebitenMonitor{index: -1},
	}, nil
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
	width, height := NormalCanvasWidth, NormalCanvasHeight
	// DSK-R03
	if state.Visible {
		width, height = AlertCanvasWidth, AlertCanvasHeight
	}
	if g.resizer != nil {
		g.resizer.SetWindowSize(width, height)
	}
	// INT-R13
	if g.model.ClampToCanvas(width, height) && g.positioner != nil {
		syncWindowPosition(g.model, g.positioner)
	}
}

func (g *Game) Update() error {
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
	options := SceneOptions{Blinking: g.model.Blinking(), Wave: wave, Surprised: surprised, OpenWings: openWings, Action: g.model.CompanionAction()}
	// CMP-R02
	if cx, cy := g.input.CursorPosition(); cx >= -160 && cx <= WindowWidth+160 && cy >= -160 && cy <= WindowHeight+160 {
		options.GazeX = clampFloat(float64(cx-48)/40, -2, 2)
		options.GazeY = clampFloat(float64(cy-50)/40, -1.5, 1.5)
	}
	scene := BuildSceneWithOptions(g.model.state, g.model.tick, g.model.MirrorSprite(), g.alert.Visible, options)
	DrawScene(screen, scene)
	// DSK-R03
	if g.alert.Visible {
		DrawAlertMessage(screen, g.alert.PageText, g.alert.Message.Reference)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	// DSK-R03
	if g.alert.Visible {
		return AlertCanvasWidth, AlertCanvasHeight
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
