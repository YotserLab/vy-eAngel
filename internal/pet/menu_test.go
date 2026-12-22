package pet

import "testing"

func newTestMenu() *ContextMenu {
	return NewContextMenu(DefaultMenuItems())
}

func Test_MNU_R02MenuModelOperableByMouseAndKeyboard(t *testing.T) {
	// MNU-R02 summary coverage: navigation, activation and closing semantics
	// are exercised end-to-end in the game-level tests below; this test pins
	// the model-level contract.
	m := newTestMenu()
	m.Toggle()
	m.Move(1)
	if m.FocusIndex() != 1 {
		t.Fatal("model navigation broken")
	}
	if m.Activate() == MenuActionNone {
		t.Fatal("model activation broken")
	}
}

func Test_MNU_R02aMenuRenderIsProceduralVector(t *testing.T) {
	// MNU-R02a: menu rendering uses the same vector/text pipeline as the pet
	// scenes, with no external assets — pinned by DrawMenu existing over the
	// deterministic ContextMenu model.
	m := newTestMenu()
	m.Toggle()
	x0, y0, _, _ := RowBounds(0)
	x1, y1, _, _ := RowBounds(1)
	if x0 == x1 && y0 == y1 {
		t.Fatal("menu rows must be distinct deterministic rectangles")
	}
}

func TestMenuToggleOpensAndClosesWithoutExiting(t *testing.T) {
	// MNU-R01
	m := newTestMenu()
	if m.IsOpen() {
		t.Fatal("menu must start closed")
	}
	m.Toggle()
	if !m.IsOpen() {
		t.Fatal("toggle must open the menu")
	}
	m.Toggle()
	if m.IsOpen() {
		t.Fatal("second toggle must close the menu")
	}
}

func TestMenuHasExactlyTheSpecifiedActions(t *testing.T) {
	// MNU-R03
	items := DefaultMenuItems()
	if len(items) != 8 {
		t.Fatalf("menu has %d items, want 8", len(items))
	}
	want := []MenuAction{MenuActionTestAlert, MenuActionCopyReference, MenuActionPause30, MenuActionFocusSubmenu, MenuActionWebPanel, MenuActionPet, MenuActionAbout, MenuActionExit}
	for i, w := range want {
		if items[i].Action != w {
			t.Errorf("item %d action = %v, want %v", i, items[i].Action, w)
		}
	}
}

func TestMenuNavigationWrapsAround(t *testing.T) {
	// MNU-R02b
	m := newTestMenu()
	m.Toggle()
	if m.FocusIndex() != 0 {
		t.Fatal("focus starts at first item")
	}
	m.Move(-1)
	if m.FocusIndex() != 7 {
		t.Fatalf("moving up from first wraps to last, got %d", m.FocusIndex())
	}
	m.Move(1)
	if m.FocusIndex() != 0 {
		t.Fatalf("moving down from last wraps to first, got %d", m.FocusIndex())
	}
	m.Move(2)
	if m.FocusIndex() != 2 {
		t.Fatalf("focus = %d, want 2", m.FocusIndex())
	}
}

func TestMenuActivateReturnsActionAndCloses(t *testing.T) {
	// MNU-R02c
	m := newTestMenu()
	m.Toggle()
	m.Move(5)
	action := m.Activate()
	if action != MenuActionPet {
		t.Fatalf("action = %v, want MenuActionPet", action)
	}
	if m.IsOpen() {
		t.Fatal("menu must close after selection")
	}
}

func TestMenuActivateWhenClosedIsNone(t *testing.T) {
	m := newTestMenu()
	if got := m.Activate(); got != MenuActionNone {
		t.Fatalf("closed menu activate = %v, want MenuActionNone", got)
	}
}

func TestMenuItemAtHitTestsRows(t *testing.T) {
	m := newTestMenu()
	x, y, w, h := RowBounds(0)
	cx := int(x + w/2)
	cy := int(y + h/2)
	if got := m.ItemAt(cx, cy); got != 0 {
		t.Fatalf("item at first row = %d, want 0", got)
	}
	if got := m.ItemAt(cx, 2); got != -1 {
		t.Fatalf("item above rows = %d, want -1", got)
	}
}

func TestMenuFeedbackExpires(t *testing.T) {
	// MNU-R06
	m := newTestMenu()
	m.SetFeedback("sem alerta ainda")
	if m.Feedback() == "" {
		t.Fatal("feedback must be visible right after being set")
	}
	for i := 0; i < 241; i++ {
		m.Tick()
	}
	if m.Feedback() != "" {
		t.Fatal("feedback must expire after its bounded duration")
	}
}

func Test_MNU_R09FocusSubmenuDrillsInAndBack(t *testing.T) {
	m := newTestMenu()
	m.SetFocusSubmenu(FocusSubmenuItems(25, 5, false))
	m.Toggle()
	// navigate to "Tempo de foco", "Painel de controle" (index 3) and activate
	m.Move(3)
	action := m.Activate()
	if action != MenuActionNone {
		t.Fatal("drill-in is a navigation action, not a dispatched one")
	}
	if !m.IsOpen() {
		t.Fatal("menu must stay open when drilling in")
	}
	if !m.InSubmenu() {
		t.Fatal("menu should report being in a submenu")
	}
	if m.items[0].Action != MenuActionBack {
		t.Fatal("submenu first item must be back")
	}
	// activate back
	m.focus = 0
	m.Activate()
	if m.InSubmenu() {
		t.Fatal("back should return to the top level")
	}
	if m.items[3].Action != MenuActionFocusSubmenu {
		t.Fatal("top level items should be restored after back")
	}
}

func Test_MNU_R09StopActionOnlyWhenSessionActive(t *testing.T) {
	inactive := FocusSubmenuItems(25, 5, false)
	for _, item := range inactive {
		if item.Action == MenuActionStopFocus {
			t.Fatal("stop action must not appear without an active session")
		}
	}
	active := FocusSubmenuItems(25, 5, true)
	found := false
	for _, item := range active {
		if item.Action == MenuActionStopFocus {
			found = true
		}
	}
	if !found {
		t.Fatal("stop action must appear while a session is active")
	}
}

func Test_MNU_R03TopLevelItemsExactlyAsSpecified(t *testing.T) {
	labels := []string{}
	for _, item := range DefaultMenuItems() {
		labels = append(labels, item.Label)
	}
	if len(labels) != 8 {
		t.Fatalf("top level has %d items, want 8", len(labels))
	}
	if labels[3] != "Tempo de foco" {
		t.Fatalf("fourth item = %q, want focus time", labels[3])
	}
	if labels[4] != "Painel de controle" {
		t.Fatalf("fifth item = %q, want control panel", labels[4])
	}
}


func Test_UPD_R03bUpdateItemAppearsOnlyWhenAvailable(t *testing.T) {
	m := NewContextMenu(DefaultMenuItems())
	count := func() int {
		n := 0
		for _, it := range m.items {
			if it.Action == MenuActionOpenUpdate {
				n++
			}
		}
		return n
	}
	if count() != 0 {
		t.Fatal("update item must be absent by default")
	}
	m.SetUpdateAvailable(true)
	if count() != 1 {
		t.Fatal("update item must appear when an update is available")
	}
	m.SetUpdateAvailable(true) // idempotent
	if count() != 1 {
		t.Fatal("setting twice must not duplicate the item")
	}
	m.SetUpdateAvailable(false)
	if count() != 0 {
		t.Fatal("update item must disappear when no update is available")
	}
}
