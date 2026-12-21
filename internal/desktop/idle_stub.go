//go:build !linux && !windows

package desktop

import "errors"

var ErrIdleUnsupported = errors.New("idle monitoring unsupported on this platform")

func NewPlatformIdleSource() (IdleSource, error) {
	// DSK-R14
	return nil, ErrIdleUnsupported
}
