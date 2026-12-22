package pet

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// MNU-R02 dimensions: the menu reuses the window-resize pipeline like alerts.
const (
	MenuCanvasWidth = 200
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
	MenuActionFocusSubmenu
	MenuActionBack
	MenuActionPomodoro
	MenuActionBreak
	MenuActionTimer5
	MenuActionTimer10
	MenuActionTimer15
	MenuActionTimer30
	MenuActionStopwatch
	MenuActionStopFocus
	MenuActionWebPanel
	MenuActionOpenUpdate
)

type MenuItem struct {
	Label  string
	Action MenuAction
}

// MNU-R03: exactly these top level actions in this order.
func DefaultMenuItems() []MenuItem {
	return []MenuItem{
		{Label: "Testar alerta agora", Action: MenuActionTestAlert},
		{Label: "Copiar referencia", Action: MenuActionCopyReference},
		{Label: "Pausar por 30 min", Action: MenuActionPause30},
		{Label: "Tempo de foco", Action: MenuActionFocusSubmenu},
		{Label: "Painel de controle", Action: MenuActionWebPanel},
		{Label: "Abraçar", Action: MenuActionPet},
		{Label: "Sobre", Action: MenuActionAbout},
		{Label: "Sair", Action: MenuActionExit},
	}
}

// MNU-R09: the focus submenu drills in with a back item first; a stop action
// appears only while a session is active.
func FocusSubmenuItems(focusMinutes, breakMinutes int, sessionActive bool) []MenuItem {
	items := []MenuItem{
		{Label: "Voltar", Action: MenuActionBack},
		{Label: formatMinutes("Pomodoro", focusMinutes), Action: MenuActionPomodoro},
		{Label: formatMinutes("Pausa", breakMinutes), Action: MenuActionBreak},
		{Label: "Timer 5 min", Action: MenuActionTimer5},
		{Label: "Timer 10 min", Action: MenuActionTimer10},
		{Label: "Timer 15 min", Action: MenuActionTimer15},
		{Label: "Timer 30 min", Action: MenuActionTimer30},
		{Label: "Cronometro", Action: MenuActionStopwatch},
	}
	if sessionActive {
		items = append(items, MenuItem{Label: "Parar sessao", Action: MenuActionStopFocus})
	}
	return items
}

func formatMinutes(label string, minutes int) string {
	return label + " " + itoa(minutes) + " min"
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	digits := ""
	for v > 0 {
		digits = string(rune('0'+v%10)) + digits
		v /= 10
	}
	return digits
}

type ContextMenu struct {
	items        []MenuItem
	stack        [][]MenuItem
	submenuItems []MenuItem
	open         bool
	focus        int
	feedback     string
	feedbackTick int
	tick         int
}

func NewContextMenu(items []MenuItem) *ContextMenu {
	return &ContextMenu{items: items}
}

// SetUpdateAvailable inserts or removes the update item after the control
// panel entry — present only while an update is available (UPD-R03b).
func (m *ContextMenu) SetUpdateAvailable(available bool) {
	has := false
	for _, it := range m.items {
		if it.Action == MenuActionOpenUpdate {
			has = true
		}
	}
	if available == has {
		return
	}
	if !available {
		filtered := m.items[:0]
		for _, it := range m.items {
			if it.Action != MenuActionOpenUpdate {
				filtered = append(filtered, it)
			}
		}
		m.items = filtered
		return
	}
	out := make([]MenuItem, 0, len(m.items)+1)
	for _, it := range m.items {
		out = append(out, it)
		if it.Action == MenuActionWebPanel {
			out = append(out, MenuItem{Label: "Atualizacao disponivel", Action: MenuActionOpenUpdate})
		}
	}
	m.items = out
}

// MNU-R01: right click toggles; opening never closes the application.
func (m *ContextMenu) Toggle() {
	m.open = !m.open
	if m.open {
		m.focus = 0
		m.feedback = ""
		for len(m.stack) > 0 {
			m.items = m.stack[len(m.stack)-1]
			m.stack = m.stack[:len(m.stack)-1]
		}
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
// MNU-R09: drill-in and back are navigation actions — the menu stays open.
func (m *ContextMenu) Activate() MenuAction {
	if !m.open || len(m.items) == 0 {
		return MenuActionNone
	}
	action := m.items[m.focus].Action
	switch action {
	case MenuActionFocusSubmenu:
		if len(m.submenuItems) > 0 {
			m.stack = append(m.stack, m.items)
			m.items = m.submenuItems
			m.focus = 0
		}
		return MenuActionNone
	case MenuActionBack:
		if len(m.stack) > 0 {
			m.items = m.stack[len(m.stack)-1]
			m.stack = m.stack[:len(m.stack)-1]
			m.focus = 0
		}
		return MenuActionNone
	}
	m.Close()
	return action
}

// SetFocusSubmenu installs the dynamic focus submenu items (MNU-R09).
func (m *ContextMenu) SetFocusSubmenu(items []MenuItem) { m.submenuItems = items }

// InSubmenu reports whether the menu is showing a drill-in level.
func (m *ContextMenu) InSubmenu() bool { return len(m.stack) > 0 }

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

// MenuHeight computes the canvas height for a given item count, keeping
// room for the title and the feedback line.
func MenuHeight(itemCount int) int {
	return menuPaddingTop + itemCount*(menuRowHeight+menuRowGap) + 20
}

// Height returns the canvas height for the current menu level.
func (m *ContextMenu) Height() int { return MenuHeight(len(m.items)) }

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
	DrawMenuScaled(dst, m, 1)
}

// DrawMenuScaled renders the menu with geometry and font rasterized at the
// final display size — the same crisp-scaling approach as the alert mode.
func DrawMenuScaled(dst *ebiten.Image, m *ContextMenu, scale float64) {
	if m == nil || !m.open {
		return
	}
	sc := func(v float64) float32 { return float32(v * scale) }
	panel := color.RGBA{R: 20, G: 26, B: 44, A: 235}
	highlight := color.RGBA{R: 78, G: 108, B: 184, A: 255}
	rowBg := color.RGBA{R: 34, G: 42, B: 66, A: 255}
	fg := color.RGBA{R: 238, G: 242, B: 252, A: 255}
	titleColor := color.RGBA{R: 255, G: 218, B: 92, A: 255}

	vector.DrawFilledRect(dst, 0, 0, sc(MenuCanvasWidth), sc(float64(m.Height())), panel, false)
	vector.StrokeRect(dst, sc(1), sc(1), sc(MenuCanvasWidth-2), sc(float64(m.Height())-2), float32(scale), highlight, false)

	face := alertTextFace(8 * scale)
	titleFace := alertTextFace(9 * scale)
	titleY := float32(menuPaddingTop)*float32(scale) - 14*float32(scale)
	op := &text.DrawOptions{}
	op.GeoM.Translate(menuPaddingX*scale, float64(titleY))
	op.ColorScale.ScaleWithColor(titleColor)
	text.Draw(dst, "vy-eAngel", titleFace, op)

	for i, item := range m.items {
		x, y, w, h := RowBounds(i)
		bg := rowBg
		// MNU-R02b: the focused item is visually highlighted.
		if i == m.focus {
			bg = highlight
		}
		vector.DrawFilledRect(dst, sc(float64(x)), sc(float64(y)), sc(float64(w)), sc(float64(h)), bg, false)
		itemOp := &text.DrawOptions{}
		itemOp.GeoM.Translate(float64(x+6)*scale, float64(y+5)*scale)
		itemOp.ColorScale.ScaleWithColor(fg)
		text.Draw(dst, item.Label, face, itemOp)
	}

	if feedback := m.Feedback(); feedback != "" {
		fbOp := &text.DrawOptions{}
		fbOp.GeoM.Translate(menuPaddingX*scale, float64(m.Height())*scale-14*scale)
		fbOp.ColorScale.ScaleWithColor(titleColor)
		text.Draw(dst, feedback, alertTextFace(6.5*scale), fbOp)
	}
}
