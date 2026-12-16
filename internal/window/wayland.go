package window

import "os"

type WaylandProvider struct{}

func (WaylandProvider) TopWindowGeometry() (Geometry, error) {
	// INT-R11
	return Geometry{}, ErrUnsupported
}
func IsWayland() bool { return os.Getenv("WAYLAND_DISPLAY") != "" }
