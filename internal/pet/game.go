package pet

import (
	"fmt"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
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

func syncWindowPosition(m *Model, positioner WindowPositioner) {
	// PET-R12
	positioner.SetWindowPosition(int(m.x), int(m.y))
}

type Game struct {
	model       *Model
	sprites     map[string]*ebiten.Image
	positioner  WindowPositioner
	input       inputProvider
	monitor     monitorProvider
	dragging    bool
	dragOffsetX int
	dragOffsetY int
}

func NewGame(screenW, screenH int, rng *rand.Rand) (*Game, error) {
	// PET-R10
	if err := ValidateSpriteDefinitions(); err != nil {
		return nil, fmt.Errorf("validate angel sprites: %w", err)
	}

	rgbaSprites := BuildSprites()
	sprites := make(map[string]*ebiten.Image, len(rgbaSprites))
	for name, img := range rgbaSprites {
		sprites[name] = ebiten.NewImageFromImage(img)
	}

	return &Game{
		model:      NewModel(screenW, screenH, rng),
		sprites:    sprites,
		positioner: ebitenWindowPositioner{},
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

func (g *Game) Update() error {
	g.syncScreenSize()

	input := g.input
	if input == nil {
		input = ebitenInput{}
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
	img := g.sprites[g.model.SpriteKey()]
	if img == nil {
		img = g.sprites["wings_up"]
	}

	op := &ebiten.DrawImageOptions{}
	if g.model.MirrorSprite() {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(WindowWidth, 0)
	}
	screen.DrawImage(img, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return WindowWidth, WindowHeight
}
