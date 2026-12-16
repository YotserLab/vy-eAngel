//go:build linux

package window

import (
	"encoding/binary"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
)

type X11Provider struct{}

func activeWindow(conn *xgb.Conn, root xproto.Window) (xproto.Window, bool) {
	atomCookie := xproto.InternAtom(conn, true, uint16(len("_NET_ACTIVE_WINDOW")), "_NET_ACTIVE_WINDOW")
	atomReply, err := atomCookie.Reply()
	if err != nil || atomReply.Atom == xproto.AtomNone {
		return 0, false
	}
	prop, err := xproto.GetProperty(conn, false, root, atomReply.Atom, xproto.AtomWindow, 0, 1).Reply()
	if err != nil || len(prop.Value) < 4 {
		return 0, false
	}
	return xproto.Window(binary.LittleEndian.Uint32(prop.Value)), true
}

func geometryFor(conn *xgb.Conn, win xproto.Window) (Geometry, error) {
	attrs, err := xproto.GetWindowAttributes(conn, win).Reply()
	if err != nil || attrs.MapState != xproto.MapStateViewable {
		return Geometry{}, ErrUnsupported
	}
	geo, err := xproto.GetGeometry(conn, xproto.Drawable(win)).Reply()
	if err != nil {
		return Geometry{}, err
	}
	return Geometry{ID: uint32(win), X: int(geo.X), Y: int(geo.Y), Width: int(geo.Width), Height: int(geo.Height)}, nil
}

func (X11Provider) TopWindowGeometry() (Geometry, error) {
	// INT-R09
	conn, err := xgb.NewConn()
	if err != nil {
		return Geometry{}, err
	}
	defer conn.Close()
	root := xproto.Setup(conn).DefaultScreen(conn).Root
	if active, ok := activeWindow(conn, root); ok {
		if geometry, err := geometryFor(conn, active); err == nil && geometry.Width > 0 && geometry.Height > 0 {
			return geometry, nil
		}
	}
	tree, err := xproto.QueryTree(conn, root).Reply()
	if err != nil {
		return Geometry{}, err
	}
	var best Geometry
	bestArea := 0
	for _, win := range tree.Children {
		attrs, err := xproto.GetWindowAttributes(conn, win).Reply()
		if err != nil || attrs.MapState != xproto.MapStateViewable {
			continue
		}
		geo, err := xproto.GetGeometry(conn, xproto.Drawable(win)).Reply()
		if err != nil {
			continue
		}
		area := int(geo.Width) * int(geo.Height)
		if area > bestArea {
			best = Geometry{ID: uint32(win), X: int(geo.X), Y: int(geo.Y), Width: int(geo.Width), Height: int(geo.Height)}
			bestArea = area
		}
	}
	if bestArea == 0 {
		return Geometry{}, ErrUnsupported
	}
	return best, nil
}
func NewPlatformProvider() Provider { return X11Provider{} }
