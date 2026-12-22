package desktop

import (
	"errors"

	"github.com/godbus/dbus/v5"
)

// MonitorRect is a logical monitor rectangle in absolute virtual desktop
// coordinates (MON-R01).
type MonitorRect struct {
	X, Y, W, H int
}

func (r MonitorRect) ContainsX(x float64) bool {
	return x >= float64(r.X) && x < float64(r.X+r.W)
}

func (r MonitorRect) OverlapsY(y float64) bool {
	return y >= float64(r.Y) && y < float64(r.Y+r.H)
}

// MON-R05: a single-rectangle layout reproduces single-monitor physics —
// callers must treat one-rect virtual space as byte-identical behavior.
var ErrMonitorLayoutUnavailable = errors.New("monitor layout unavailable")

// MON-R01: logical monitor layout comes from the GNOME Mutter DisplayConfig
// D-Bus API; any failure degrades non-fatally to the caller's fallback.
func DetectMonitorLayout() ([]MonitorRect, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, ErrMonitorLayoutUnavailable
	}
	defer conn.Close()

	obj := conn.Object("org.gnome.Mutter.DisplayConfig", "/org/gnome/Mutter/DisplayConfig")
	var state []interface{}
	call := obj.Call("org.gnome.Mutter.DisplayConfig.GetCurrentState", 0)
	if call.Err != nil {
		return nil, ErrMonitorLayoutUnavailable
	}
	if err := call.Store(&state); err != nil {
		// some godbus versions decode complex nested variants poorly; fall
		// back to the raw body which is the same positional tuple
		state = call.Body
	}
	rects, err := ParseDisplayConfig(state)
	if err != nil || len(rects) == 0 {
		return nil, ErrMonitorLayoutUnavailable
	}
	return rects, nil
}

// sliceOf normalizes godbus nested-array decoding, which produces
// [][]interface{} for arrays of structs instead of []interface{}.
func sliceOf(v interface{}) ([]interface{}, bool) {
	switch t := v.(type) {
	case []interface{}:
		return t, true
	case [][]interface{}:
		out := make([]interface{}, len(t))
		for i, e := range t {
			out[i] = e
		}
		return out, true
	}
	return nil, false
}

// ParseDisplayConfig converts the GetCurrentState tuple into positioned
// logical rectangles. Kept pure for deterministic testing (MON-R01).
func ParseDisplayConfig(state []interface{}) ([]MonitorRect, error) {
	if len(state) < 3 {
		return nil, ErrMonitorLayoutUnavailable
	}
	physical, ok1 := sliceOf(state[1])
	logical, ok2 := sliceOf(state[2])
	if !ok1 || !ok2 {
		return nil, ErrMonitorLayoutUnavailable
	}

	// index physical monitors by connector -> current mode dimensions
	type modeSize struct{ w, h int32 }
	current := map[string]modeSize{}
	for _, pm := range physical {
		pmTuple, ok := pm.([]interface{})
		if !ok || len(pmTuple) < 2 {
			continue
		}
		meta, ok := sliceOf(pmTuple[0])
		if !ok || len(meta) < 1 {
			continue
		}
		connector, _ := meta[0].(string)
		modes, ok := sliceOf(pmTuple[1])
		if !ok {
			continue
		}
		for _, m := range modes {
			mode, ok := m.([]interface{})
			if !ok || len(mode) < 7 {
				continue
			}
			props, ok := mode[6].(map[string]dbus.Variant)
			if !ok {
				continue
			}
			isCurrent := false
			if v, ok := props["is-current"]; ok {
				isCurrent, _ = v.Value().(bool)
			}
			if isCurrent {
				w, _ := mode[1].(int32)
				h, _ := mode[2].(int32)
				current[connector] = modeSize{w, h}
			}
		}
	}

	rects := []MonitorRect{}
	for _, lm := range logical {
		tuple, ok := lm.([]interface{})
		if !ok || len(tuple) < 6 {
			continue
		}
		x, _ := tuple[0].(int32)
		y, _ := tuple[1].(int32)
		scale, _ := tuple[2].(float64)
		if scale <= 0 {
			scale = 1
		}
		refs, ok := sliceOf(tuple[5])
		if !ok || len(refs) == 0 {
			continue
		}
		first, ok := sliceOf(refs[0])
		if !ok || len(first) < 1 {
			continue
		}
		connector, _ := first[0].(string)
		size, ok := current[connector]
		if !ok || size.w == 0 || size.h == 0 {
			continue
		}
		rects = append(rects, MonitorRect{
			X: int(x), Y: int(y),
			W: int(float64(size.w) / scale),
			H: int(float64(size.h) / scale),
		})
	}
	if len(rects) == 0 {
		return nil, ErrMonitorLayoutUnavailable
	}
	return rects, nil
}
