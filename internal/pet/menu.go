package pet

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// MNU-R02 dimensions: the menu reuses the window-resize pipeline like alerts.
const (
	MenuCanvasWidth  = 200
	MenuCanvasHeight = 178
	menuRowHeight    = 22
	menuRowGap       = 2
	menuPaddingX     = 10
	menuPaddingTop   = 24
)

type MenuAction int

const (
	MenuActionNone MenuAction = iota - 1
	MenuActionTestAlert
	MenuActionCopyReference
	MenuActionPause30
	MenuActionPet
	MenuActionAbout
	MenuActionExit
)

type MenuItem struct {
	Label  string
	Action MenuAction
}

// MNU-R03: exactly these actions in this order for the first increment.
func DefaultMenuItems() []MenuItem {
	return []MenuItem{
		{Label: "Testar alerta agora", Action: MenuActionTestAlert},
		{Label: "Copiar referencia", Action: MenuActionCopyReference},
		{Label: "Pausar por 30 min", Action: MenuActionPause30},
		{Label: "Abraçar", Action: MenuActionPet},
		{Label: "Sobre", Action: MenuActionAbout},
		{Label: "Sair", Action: MenuActionExit},
	}
}

type ContextMenu struct {
	items        []MenuItem
	open         bool
	focus        int
	feedback     string
	feedbackTick int
	tick         int
}

func NewContextMenu(items []MenuItem) *ContextMenu {
	return &ContextMenu{items: items}
}

// MNU-R01: right click toggles; opening never closes the application.
func (m *ContextMenu) Toggle() {
	m.open = !m.open
	if m.open {
		m.focus = 0
		m.feedback = ""
	}
}

func (m *ContextMenu) Close() { m.open = false }
func (m *ContextMenu) Open()  { m.open = true }

func (m *ContextMenu) IsOpen() bool { return m.open }

func (m *ContextMenu) FocusIndex() int { return m.focus }

// MNU-R02b: arrow-key navigation wraps within the item list.
func (m *ContextMenu) Move(delta int) {
	if len(m.items) == 0 {
		return
	}
	m.focus = (m.focus + delta + len(m.items)) % len(m.items)
}

// Activate returns the focused action; MNU-R02c: selecting closes the menu.
func (m *ContextMenu) Activate() MenuAction {
	if !m.open || len(m.items) == 0 {
		return MenuActionNone
	}
	action := m.items[m.focus].Action
	m.Close()
	return action
}

// SetFeedback shows a transient non-fatal message inside the menu (MNU-R06).
func (m *ContextMenu) SetFeedback(message string) {
	m.feedback = message
	m.feedbackTick = m.tick
}

func (m *ContextMenu) Feedback() string {
	if m.feedback == "" || m.tick-m.feedbackTick > 240 {
		return ""
	}
	return m.feedback
}

func (m *ContextMenu) Tick() { m.tick++ }

// RowBounds returns the rectangle of item i in canvas coordinates.
func RowBounds(i int) (x, y, w, h float32) {
	return menuPaddingX, menuPaddingTop + float32(i)*(menuRowHeight+menuRowGap), MenuCanvasWidth - 2*menuPaddingX, menuRowHeight
}

// ItemAt returns the item index at a canvas position, or -1.
func (m *ContextMenu) ItemAt(cx, cy int) int {
	for i := range m.items {
		x, y, w, h := RowBounds(i)
		if float32(cx) >= x && float32(cx) <= x+w && float32(cy) >= y && float32(cy) <= y+h {
			return i
		}
	}
	return -1
}

// FocusAt moves keyboard focus to a hovered row so mouse and keyboard stay in sync.
func (m *ContextMenu) FocusAt(index int) {
	if index >= 0 && index < len(m.items) {
		m.focus = index
	}
}

// MNU-R02a: procedural vector rendering, no external assets.
func DrawMenu(dst *ebiten.Image, m *ContextMenu) {
	if m == nil || !m.open {
		return
	}
	panel := color.RGBA{R: 20, G: 26, B: 44, A: 235}
	highlight := color.RGBA{R: 78, G: 108, B: 184, A: 255}
	rowBg := color.RGBA{R: 34, G: 42, B: 66, A: 255}
	fg := color.RGBA{R: 238, G: 242, B: 252, A: 255}
	titleColor := color.RGBA{R: 255, G: 218, B: 92, A: 255}

	vector.DrawFilledRect(dst, 0, 0, MenuCanvasWidth, MenuCanvasHeight, panel, false)
	vector.StrokeRect(dst, 1, 1, MenuCanvasWidth-2, MenuCanvasHeight-2, 1, highlight, false)

	face := alertTextFace(8)
	titleFace := alertTextFace(9)
	titleY := float32(menuPaddingTop) - 14
	op := &text.DrawOptions{}
	op.GeoM.Translate(menuPaddingX, float64(titleY))
	op.ColorScale.ScaleWithColor(titleColor)
	text.Draw(dst, "vy-eAngel", titleFace, op)

	for i, item := range m.items {
		x, y, w, h := RowBounds(i)
		bg := rowBg
		// MNU-R02b: the focused item is visually highlighted.
		if i == m.focus {
			bg = highlight
		}
		vector.DrawFilledRect(dst, x, y, w, h, bg, false)
		itemOp := &text.DrawOptions{}
		itemOp.GeoM.Translate(float64(x+6), float64(y+5))
		itemOp.ColorScale.ScaleWithColor(fg)
		text.Draw(dst, item.Label, face, itemOp)
	}

	if feedback := m.Feedback(); feedback != "" {
		fbOp := &text.DrawOptions{}
		fbOp.GeoM.Translate(menuPaddingX, MenuCanvasHeight-14)
		fbOp.ColorScale.ScaleWithColor(titleColor)
		text.Draw(dst, feedback, alertTextFace(6.5), fbOp)
	}
}
