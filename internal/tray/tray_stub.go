//go:build !linux && !windows

package tray

import "errors"

var ErrUnsupported = errors.New("tray unsupported on this platform")

type Handle struct{}

func (h *Handle) Close() {}

func StartPlatform(requestExit, download func(), downloadEnabled bool, settingsCallbacks ...func(SettingsAction)) (*Handle, error) {
	// DSK-R14
	return nil, ErrUnsupported
}
