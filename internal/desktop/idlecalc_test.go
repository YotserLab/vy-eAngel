package desktop

import "testing"

func TestWindowsIdleMillisecondsNormalInterval(t *testing.T) {
	// DSK-R15
	if got := windowsIdleMilliseconds(1000, 65000); got != 64000 {
		t.Fatalf("expected 64000ms idle, got %d", got)
	}
}

func TestWindowsIdleMillisecondsWraparound(t *testing.T) {
	// DSK-R15: tick counters wrap at 2^32; subtraction must remain correct.
	lastInput := uint32(0xFFFFFFF0)
	current := uint32(0x00000010)
	if got := windowsIdleMilliseconds(lastInput, current); got != 32 {
		t.Fatalf("expected 32ms idle across wraparound, got %d", got)
	}
}

func TestWindowsIdleMillisecondsZeroWhenFresh(t *testing.T) {
	if got := windowsIdleMilliseconds(500, 500); got != 0 {
		t.Fatalf("expected zero idle, got %d", got)
	}
}
