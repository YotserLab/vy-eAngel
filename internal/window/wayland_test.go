package window

import "testing"

func Test_INT_R11UnsupportedWaylandPreservesCoreBehavior(t *testing.T) {
	_, err := (WaylandProvider{}).TopWindowGeometry()
	if err != ErrUnsupported {
		t.Fatalf("err=%v", err)
	}
}
