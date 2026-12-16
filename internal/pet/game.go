package pet

import (
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/yotserlab/vy-eangel/internal/desktop"
)

type monitorProvider interface {
	Size() (int, int, bool)
}

type ebitenMonitor struct{}

func (ebitenMonitor) Size() (int, int, bool) {
	monitor := ebiten.Monitor()
	if monitor == nil {
		return 0, 0, false
	}
	width, height := monitor.Size()
	return width, height, true
}

type inputProvider interface {
	IsMouseButtonPressed(button ebiten.MouseButton) bool
	CursorPosition() (int, int)
	WindowPosition() (int, int)
}

type ebitenInput struct{}

func (ebitenInput) IsMouseButtonPressed(button ebiten.MouseButton) bool {
	return ebiten.IsMouseButtonPressed(button)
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

type Game struct {
	model       *Model
	positioner  WindowPositioner
	resizer     windowResizer
	input       inputProvider
	monitor     monitorProvider
	alerts      *desktop.AlertController
	alert       desktop.AlertState
	exitWanted  func() bool
	dragging    bool
	dragOffsetX int
	dragOffsetY int
}

func NewGame(screenW, screenH int, rng *rand.Rand) (*Game, error) {
	return &Game{
		model:      NewModel(screenW, screenH, rng),
		positioner: ebitenWindowPositioner{},
		resizer:    ebitenWindowResizer{},
		input:      ebitenInput{},
		monitor:    ebitenMonitor{},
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

func (g *Game) SetExitRequestSource(exitWanted func() bool) {
	g.exitWanted = exitWanted
}

func (g *Game) setAlertState(state desktop.AlertState) {
	if state.Visible == g.alert.Visible {
		g.alert = state
		return
	}
	g.alert = state
	width, height := NormalCanvasWidth, NormalCanvasHeight
	// DSK-R03
	if state.Visible {
		width, height = AlertCanvasWidth, AlertCanvasHeight
	}
	if g.resizer != nil {
		g.resizer.SetWindowSize(width, height)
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
	if input.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		return ebiten.Termination
	}

	if input.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		cx, cy := input.CursorPosition()
		if !g.dragging {
			g.dragging = true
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
		g.model.EndDrag()
		syncWindowPosition(g.model, g.positioner)
		return nil
	}

	g.model.Update()
	syncWindowPosition(g.model, g.positioner)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	// PET-R10
	scene := BuildScene(g.model.state, g.model.tick, g.model.MirrorSprite(), g.alert.Visible)
	DrawScene(screen, scene)
	// DSK-R03
	if g.alert.Visible {
		DrawAlertMessage(screen, g.alert.Message.Text, g.alert.Message.Reference)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	// DSK-R03
	if g.alert.Visible {
		return AlertCanvasWidth, AlertCanvasHeight
	}
	return WindowWidth, WindowHeight
}
