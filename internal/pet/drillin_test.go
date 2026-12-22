package pet

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestDrillInEndToEnd(t *testing.T) {
	input := &fakeInput{rightPressed: true}
	keys := &fakeKeys{pressed: map[ebiten.Key]bool{}}
	game, _ := newMenuTestGame(input, keys)
	game.SetFocusDurations(25, 5, 15)

	// open menu
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if !game.menu.IsOpen() {
		t.Fatal("menu should open")
	}
	if len(game.menu.submenuItems) == 0 {
		t.Fatal("submenu items were never installed on open")
	}
	input.rightPressed = false
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}

	// click the "Tempo de foco" row (index 3) in scaled window coordinates
	x, y, w, h := RowBounds(3)
	scale := game.menuScale()
	input.leftPressed = true
	input.cursorX = int((x + w/2) * float32(scale))
	input.cursorY = int((y + h/2) * float32(scale))
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if !game.menu.IsOpen() {
		t.Fatal("menu closed instead of drilling in")
	}
	if !game.menu.InSubmenu() {
		t.Fatalf("not in submenu; focus=%d items0=%v", game.menu.FocusIndex(), game.menu.items[0])
	}
	if game.menu.items[1].Action != MenuActionPomodoro {
		t.Fatalf("submenu item 1 = %v, want pomodoro", game.menu.items[1].Action)
	}
}

// regression test: a physical click spans multiple frames — without edge
// detection the same click activates whatever row appears under the cursor
// after drilling in, making the submenu unusable.
func TestClickHeldAcrossFramesDoesNotDoubleActivate(t *testing.T) {
	input := &fakeInput{rightPressed: true}
	keys := &fakeKeys{pressed: map[ebiten.Key]bool{}}
	game, _ := newMenuTestGame(input, keys)
	game.SetFocusDurations(25, 5, 15)
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	input.rightPressed = false
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}

	x, y, w, h := RowBounds(3)
	scale := game.menuScale()
	input.leftPressed = true
	input.cursorX = int((x + w/2) * float32(scale))
	input.cursorY = int((y + h/2) * float32(scale))

	// frame 1: drill-in happens
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if !game.menu.InSubmenu() {
		t.Fatal("first frame should drill in")
	}
	// frames 2-8: button still held — nothing further may happen
	for i := 0; i < 7; i++ {
		if err := game.Update(); err != nil {
			t.Fatal(err)
		}
	}
	if !game.menu.IsOpen() || !game.menu.InSubmenu() {
		t.Fatal("held click activated rows in the new submenu level")
	}
	// release, then click "Voltar" — back to top level
	input.leftPressed = false
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	x, y, w, h = RowBounds(0)
	input.leftPressed = true
	input.cursorX = int((x + w/2) * float32(scale))
	input.cursorY = int((y + h/2) * float32(scale))
	if err := game.Update(); err != nil {
		t.Fatal(err)
	}
	if game.menu.InSubmenu() {
		t.Fatal("back click should return to the top level")
	}
	if !game.menu.IsOpen() {
		t.Fatal("menu should stay open after back navigation")
	}
}
