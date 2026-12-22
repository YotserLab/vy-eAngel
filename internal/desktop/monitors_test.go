package desktop

import (
	"testing"

	"github.com/godbus/dbus/v5"
)

// fixture mimicking the real Mutter GetCurrentState tuple for two
// side-by-side 1920x1080 monitors at scale 1.0
func twoMonitorState() []interface{} {
	mode := []interface{}{
		"1920x1080@60.000", int32(1920), int32(1080), 60.0, 1.0,
		[]interface{}{1.0},
		map[string]dbus.Variant{"is-current": dbus.MakeVariant(true)},
	}
	phys := func(connector string) []interface{} {
		return []interface{}{
			[]interface{}{connector, "VND", "Product", "0x01"},
			[]interface{}{mode},
			map[string]dbus.Variant{},
		}
	}
	logical := func(x int32, connector string) []interface{} {
		return []interface{}{
			x, int32(0), 1.0, uint32(0), x == 0,
			[]interface{}{[]interface{}{connector, "VND", "Product", "0x01"}},
			map[string]dbus.Variant{},
		}
	}
	return []interface{}{
		uint32(4),
		[]interface{}{phys("HDMI-1"), phys("DP-1")},
		[]interface{}{logical(0, "HDMI-1"), logical(1920, "DP-1")},
		map[string]dbus.Variant{},
	}
}

func Test_MON_R01ParsesLogicalMonitorRectangles(t *testing.T) {
	rects, err := ParseDisplayConfig(twoMonitorState())
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	if len(rects) != 2 {
		t.Fatalf("rects = %d, want 2", len(rects))
	}
	if rects[0] != (MonitorRect{X: 0, Y: 0, W: 1920, H: 1080}) {
		t.Fatalf("first rect = %+v", rects[0])
	}
	if rects[1] != (MonitorRect{X: 1920, Y: 0, W: 1920, H: 1080}) {
		t.Fatalf("second rect = %+v", rects[1])
	}
}

func Test_MON_R01ScaledMonitorDividesLogicalSize(t *testing.T) {
	state := twoMonitorState()
	// second logical monitor at scale 2.0 — logical size halves
	lm := state[2].([]interface{})
	tuple := lm[1].([]interface{})
	tuple[2] = 2.0
	rects, err := ParseDisplayConfig(state)
	if err != nil {
		t.Fatal(err)
	}
	if rects[1].W != 960 || rects[1].H != 540 {
		t.Fatalf("scaled rect = %+v, want 960x540 logical", rects[1])
	}
}

func Test_MON_R01GarbageInputDegradesNonFatally(t *testing.T) {
	if _, err := ParseDisplayConfig(nil); err == nil {
		t.Fatal("nil state must error so callers fall back")
	}
	if _, err := ParseDisplayConfig([]interface{}{uint32(1)}); err == nil {
		t.Fatal("truncated state must error")
	}
}

func Test_MON_R05SingleMonitorPhysicsUnchanged(t *testing.T) {
	// MON-R05: with one rect the virtual space is exactly the monitor —
	// containment helpers mirror single-monitor clamping.
	r := MonitorRect{X: 0, Y: 0, W: 1920, H: 1080}
	if !r.ContainsX(1919) || r.ContainsX(1920) {
		t.Fatal("horizontal containment broken")
	}
	if !r.OverlapsY(1079) || r.OverlapsY(1080) {
		t.Fatal("vertical containment broken")
	}
}
