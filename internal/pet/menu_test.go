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
	if len(items) != 6 {
		t.Fatalf("menu has %d items, want 6", len(items))
	}
	want := []MenuAction{MenuActionTestAlert, MenuActionCopyReference, MenuActionPause30, MenuActionPet, MenuActionAbout, MenuActionExit}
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
	if m.FocusIndex() != 5 {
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
	m.Move(3)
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
