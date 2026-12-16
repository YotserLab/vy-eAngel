//go:build linux

package desktop

import (
	"fmt"

	"github.com/godbus/dbus/v5"
)

type mutterDBusCaller struct {
	object dbus.BusObject
}

func (c mutterDBusCaller) Call(method string) (uint64, error) {
	// DSK-R01
	call := c.object.Call(method, 0)
	if call.Err != nil {
		return 0, call.Err
	}
	var value uint64
	if err := call.Store(&value); err != nil {
		return 0, fmt.Errorf("decode Mutter idle time: %w", err)
	}
	return value, nil
}

func NewPlatformIdleSource() (IdleSource, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, fmt.Errorf("connect session bus: %w", err)
	}
	// DSK-R01
	object := conn.Object("org.gnome.Mutter.IdleMonitor", "/org/gnome/Mutter/IdleMonitor/Core")
	// INT-R06
	return FallbackIdleSource{primary: NewMutterIdleSourceWithCaller(mutterDBusCaller{object: object}), secondary: XPrintIdleSource{}}, nil
}
