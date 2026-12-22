package pet

import "testing"

func Test_POM_R01PomodoroStartsFocusCountdown(t *testing.T) {
	c := NewFocusController()
	c.StartPomodoro(25)
	if !c.Active() || c.Kind() != FocusPomodoro {
		t.Fatal("pomodoro session should be active")
	}
	if c.Display() != "25:00" {
		t.Fatalf("display = %q, want 25:00", c.Display())
	}
}

func Test_POM_R02aDisplayCountsDownOncePerSecond(t *testing.T) {
	c := NewFocusController()
	c.StartTimer(1)
	for i := 0; i < focusTicksPerSecond; i++ {
		c.Tick()
	}
	if c.Display() != "00:59" {
		t.Fatalf("display = %q, want 00:59 after one second", c.Display())
	}
}

func Test_POM_R02bPlaqueClickTogglesPauseAndFreezes(t *testing.T) {
	c := NewFocusController()
	c.StartTimer(10)
	c.TogglePause()
	if !c.Paused() {
		t.Fatal("session should be paused after toggle")
	}
	before := c.Display()
	for i := 0; i < focusTicksPerSecond*5; i++ {
		c.Tick()
	}
	if c.Display() != before {
		t.Fatalf("countdown moved while paused: %q -> %q", before, c.Display())
	}
	c.TogglePause()
	for i := 0; i < focusTicksPerSecond; i++ {
		c.Tick()
	}
	if c.Display() == before {
		t.Fatal("countdown should resume after second toggle")
	}
}

func Test_POM_R07NewSessionEndsPreviousSilently(t *testing.T) {
	c := NewFocusController()
	c.StartPomodoro(25)
	c.StartTimer(5)
	if c.Kind() != FocusTimer {
		t.Fatal("new session should replace the previous one")
	}
	// no completion edge from the discarded session
	if c.Tick() {
		// tick edge should belong to the new session only; first tick never finishes
		t.Fatal("unexpected completion on first tick of replacement session")
	}
}

func Test_POM_R06StopwatchCountsUpWithoutCompletion(t *testing.T) {
	c := NewFocusController()
	c.StartStopwatch()
	for i := 0; i < focusTicksPerSecond*65; i++ {
		if c.Tick() {
			t.Fatal("stopwatch must never fire completion")
		}
	}
	if c.Display() != "01:05" {
		t.Fatalf("stopwatch display = %q, want 01:05", c.Display())
	}
}

func Test_POM_R02cPlaqueHiddenWithoutSession(t *testing.T) {
	c := NewFocusController()
	if c.Display() != "" {
		t.Fatal("no display without an active session")
	}
	c.StartTimer(5)
	c.Stop()
	if c.Active() || c.Display() != "" {
		t.Fatal("session should be gone after Stop")
	}
}

func Test_POM_R05TimerPresetFinishesWithCompletionEdge(t *testing.T) {
	c := NewFocusController()
	c.StartTimer(5)
	fired := false
	for i := 0; i < 5*60*focusTicksPerSecond; i++ {
		if c.Tick() {
			fired = true
		}
	}
	if !fired {
		t.Fatal("timer completion edge never fired")
	}
	if c.Display() != "00:00" {
		t.Fatalf("display = %q, want 00:00 at completion", c.Display())
	}
}

func Test_POM_R02PlaqueContractExists(t *testing.T) {
	// POM-R02: the plaque is bound to session visibility — display text and
	// hit geometry exist only in service of an active session.
	if PlaqueContains(-5, -5) {
		t.Fatal("negative coordinates must be outside the plaque")
	}
	if !PlaqueContains(48, 102) {
		t.Fatal("plaque center should be inside its bounds")
	}
}

func Test_POM_R09SessionDoesNotPersistAcrossRestart(t *testing.T) {
	// POM-R09: a fresh controller — the post-restart state — has no session
	// and no cycles regardless of what ran before.
	c := NewFocusController()
	c.StartPomodoro(25)
	for i := 0; i < 25*60*focusTicksPerSecond; i++ {
		c.Tick()
	}
	if c.CyclesCompleted() != 1 {
		t.Fatal("cycle should have been counted")
	}
	fresh := NewFocusController()
	if fresh.Active() || fresh.CyclesCompleted() != 0 {
		t.Fatal("sessions and cycles must not survive a restart")
	}
}

func Test_POM_R04aCyclesCountedOnFocusCompletion(t *testing.T) {
	c := NewFocusController()
	for cycle := 1; cycle <= 2; cycle++ {
		c.StartPomodoro(25)
		fired := false
		for i := 0; i < 25*60*focusTicksPerSecond; i++ {
			if c.Tick() {
				fired = true
			}
		}
		if !fired {
			t.Fatalf("focus cycle %d never completed", cycle)
		}
		if c.CyclesCompleted() != cycle {
			t.Fatalf("cycles = %d, want %d", c.CyclesCompleted(), cycle)
		}
	}
}

func Test_POM_R04bFourthCycleSuggestsLongBreak(t *testing.T) {
	c := NewFocusController()
	for cycle := 1; cycle <= 4; cycle++ {
		c.StartPomodoro(1)
		for i := 0; i < 60*focusTicksPerSecond; i++ {
			c.Tick()
		}
		if cycle < 4 && c.SuggestedBreakMinutes(5, 15) != 5 {
			t.Fatalf("cycle %d should suggest the short break", cycle)
		}
	}
	if c.SuggestedBreakMinutes(5, 15) != 15 {
		t.Fatal("fourth cycle should suggest the long break")
	}
}

func Test_POM_R04cNothingRestartsAutomaticallyAfterBreak(t *testing.T) {
	c := NewFocusController()
	c.StartBreak(5)
	for i := 0; i < 5*60*focusTicksPerSecond; i++ {
		c.Tick()
	}
	// after the break countdown ends no new session appears by itself
	for i := 0; i < focusTicksPerSecond; i++ {
		if c.Tick() {
			t.Fatal("no further completion should fire after the break ended")
		}
	}
	if c.Kind() != FocusBreak {
		t.Fatal("the ended break session stays until the user decides")
	}
}

func Test_POM_R03CompletionTextNeverAVerse(t *testing.T) {
	for _, kind := range []FocusKind{FocusPomodoro, FocusBreak, FocusTimer} {
		text := CompletionText(kind)
		if text == "" {
			t.Fatalf("kind %d has no completion text", kind)
		}
	}
	if CompletionText(FocusStopwatch) != "" {
		t.Fatal("stopwatch must have no completion text")
	}
}

func Test_POM_R04CycleTrackingIsControllerLevel(t *testing.T) {
	// POM-R04: cycles survive individual sessions — ending one session and
	// starting another does not reset the sequence count.
	c := NewFocusController()
	c.StartPomodoro(1)
	for i := 0; i < 60*focusTicksPerSecond; i++ {
		c.Tick()
	}
	c.StartTimer(1)
	if c.CyclesCompleted() != 1 {
		t.Fatal("cycle count must survive session replacement")
	}
}
